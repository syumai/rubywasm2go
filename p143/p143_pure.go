package p143

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p133"
	"unsafe"
)

func Fn172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, f, W, X, Y, Z, aa, c, z, o, d int32
	var D, ab, ac, ad, ae, af, ag, ah, g, ai, e, aj, p, q, h, ak int32
	var E, al, F, am, an, ao, G, r, ap, H, I, A, s, t, aq, u int32
	var B, C, ar, J, as, at, K, au, L, av, N, i, j, k, aw, ax int32
	var ay, O, P, Q, az, aA, aB, v, w, x, y, aC, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	z = l1
	o = n
	d = n
	D = n
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	g = n
f:
	ai = m.G1
	if ai != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	q = o
	h = e
j:
	ak = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	r = q
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	A = r
	s = d
	t = h
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	C = A
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	K = C
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	i = K
	j = s
	k = t
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	O = i
	P = j
	Q = k
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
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
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = W
	z = X
	o = Y
	d = aa
	D = Z
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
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
	e = D
	goto h
i:
	if e != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	if c&3 != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		i = p
		j = d
		k = e
		goto b
	}
	q = p
	h = base.B2i32(p&16415 != 16389)
	goto j
k:
	E = ak
	goto l
m:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(g == F) != 0 {
		goto E
	}
F:
	an = m.G1
	if an != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ao
H:
	r = G
	goto n
E:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = q
		w = d
		x = h
		y = 0
		goto a
	}
	goto F
G:
	G = q
	goto H
o:
	if r&31 != 12 {
		O = r
		P = d
		Q = h
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	A = I
	s = H
	t = I
	goto p
q:
	u = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17199632 {
		K = u
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if B != 0 {
		u = B
		goto I
	}
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, t, 17199632)
	a = m.M
	b = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		v = C
		w = s
		x = t
		y = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	L = c + 20
	if s&1 != 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	N = av
K:
	*(*uint8)(unsafe.Add(a, uint32(N)+39)) = uint8(base.B2i32(z&-3 != 0))
	m.StepsLeft = b
	return 2
J:
	N = L
	goto K
x:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16869803)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		v = O
		w = P
		x = Q
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, f, W, X, Y, Z, aa, c, z, o, d int32
	var D, ab, ac, ad, ae, af, ag, ah, g, ai, e, aj, p, q, h, ak int32
	var E, al, F, am, an, ao, G, r, ap, H, I, A, s, t, aq, u int32
	var B, C, ar, J, as, at, K, au, L, av, N, i, j, k, aw, ax int32
	var ay, O, P, Q, az, aA, aB, v, w, x, y, aC, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	z = l1
	o = n
	d = n
	D = n
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	g = n
f:
	ai = m.G1
	if ai != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	q = o
	h = e
j:
	ak = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	r = q
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	A = r
	s = d
	t = h
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	C = A
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	K = C
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	i = K
	j = s
	k = t
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	O = i
	P = j
	Q = k
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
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
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = W
	z = X
	o = Y
	d = aa
	D = Z
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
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
	e = D
	goto h
i:
	if e != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	if c&3 != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		i = p
		j = d
		k = e
		goto b
	}
	q = p
	h = base.B2i32(p&16415 != 16389)
	goto j
k:
	E = ak
	goto l
m:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(g == F) != 0 {
		goto E
	}
F:
	an = m.G1
	if an != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ao
H:
	r = G
	goto n
E:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = q
		w = d
		x = h
		y = 0
		goto a
	}
	goto F
G:
	G = q
	goto H
o:
	if r&31 != 12 {
		O = r
		P = d
		Q = h
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	A = I
	s = H
	t = I
	goto p
q:
	u = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17199632 {
		K = u
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if B != 0 {
		u = B
		goto I
	}
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, t, 17199632)
	a = m.M
	b = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		v = C
		w = s
		x = t
		y = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	L = c + 20
	if s&1 != 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	N = av
K:
	*(*uint8)(unsafe.Add(a, uint32(N)+40)) = uint8(base.B2i32(z&-3 != 0))
	m.StepsLeft = b
	return 2
J:
	N = L
	goto K
x:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16869803)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		v = O
		w = P
		x = Q
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, f, W, X, Y, Z, aa, c, z, o, d int32
	var D, ab, ac, ad, ae, af, ag, ah, g, ai, e, aj, p, q, h, ak int32
	var E, al, F, am, an, ao, G, r, ap, H, I, A, s, t, aq, u int32
	var B, C, ar, J, as, at, K, au, L, av, N, i, j, k, aw, ax int32
	var ay, O, P, Q, az, aA, aB, v, w, x, y, aC, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	z = l1
	o = n
	d = n
	D = n
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	g = n
f:
	ai = m.G1
	if ai != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	q = o
	h = e
j:
	ak = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	r = q
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	A = r
	s = d
	t = h
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	C = A
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	K = C
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	i = K
	j = s
	k = t
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	O = i
	P = j
	Q = k
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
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
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = W
	z = X
	o = Y
	d = aa
	D = Z
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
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
	e = D
	goto h
i:
	if e != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	if c&3 != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		i = p
		j = d
		k = e
		goto b
	}
	q = p
	h = base.B2i32(p&16415 != 16389)
	goto j
k:
	E = ak
	goto l
m:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(g == F) != 0 {
		goto E
	}
F:
	an = m.G1
	if an != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ao
H:
	r = G
	goto n
E:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = q
		w = d
		x = h
		y = 0
		goto a
	}
	goto F
G:
	G = q
	goto H
o:
	if r&31 != 12 {
		O = r
		P = d
		Q = h
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	A = I
	s = H
	t = I
	goto p
q:
	u = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17199632 {
		K = u
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if B != 0 {
		u = B
		goto I
	}
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, t, 17199632)
	a = m.M
	b = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		v = C
		w = s
		x = t
		y = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	L = c + 20
	if s&1 != 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	N = av
K:
	*(*uint8)(unsafe.Add(a, uint32(N)+37)) = uint8(base.B2i32(z&-3 != 0))
	m.StepsLeft = b
	return 2
J:
	N = L
	goto K
x:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16869803)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		v = O
		w = P
		x = Q
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, f, W, X, Y, Z, aa, c, z, o, d int32
	var D, ab, ac, ad, ae, af, ag, ah, g, ai, e, aj, p, q, h, ak int32
	var E, al, F, am, an, ao, G, r, ap, H, I, A, s, t, aq, u int32
	var B, C, ar, J, as, at, K, au, L, av, N, i, j, k, aw, ax int32
	var ay, O, P, Q, az, aA, aB, v, w, x, y, aC, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	z = l1
	o = n
	d = n
	D = n
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	g = n
f:
	ai = m.G1
	if ai != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	q = o
	h = e
j:
	ak = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	r = q
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	A = r
	s = d
	t = h
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	C = A
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	K = C
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	i = K
	j = s
	k = t
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	O = i
	P = j
	Q = k
A:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aB = m.G1
	if aB == 0 {
		goto D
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
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = W
	z = X
	o = Y
	d = aa
	D = Z
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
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
	e = D
	goto h
i:
	if e != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	if c&3 != 0 {
		i = o
		j = d
		k = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		i = p
		j = d
		k = e
		goto b
	}
	q = p
	h = base.B2i32(p&16415 != 16389)
	goto j
k:
	E = ak
	goto l
m:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(g == F) != 0 {
		goto E
	}
F:
	an = m.G1
	if an != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ao
H:
	r = G
	goto n
E:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		v = q
		w = d
		x = h
		y = 0
		goto a
	}
	goto F
G:
	G = q
	goto H
o:
	if r&31 != 12 {
		O = r
		P = d
		Q = h
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	A = I
	s = H
	t = I
	goto p
q:
	u = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17199632 {
		K = u
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if B != 0 {
		u = B
		goto I
	}
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, t, 17199632)
	a = m.M
	b = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		v = C
		w = s
		x = t
		y = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	L = c + 20
	if s&1 != 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	N = av
K:
	*(*uint8)(unsafe.Add(a, uint32(N)+38)) = uint8(base.B2i32(z&-3 != 0))
	m.StepsLeft = b
	return 2
J:
	N = L
	goto K
x:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16869803)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		v = O
		w = P
		x = Q
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, T, U, V, W, X, s, Y, Z, aa, d, i, t, ab, ac, ad int32
	var ae, af, ag, ah, e, ai, F, aj, ak, G, al, c, n, am, H, an int32
	var ao, o, ap, aq, j, ar, I, as, at, J, au, u, av, k, aw, K int32
	var ax, ay, p, az, aA, aB, v, aC, l, q, aD, L, aE, aF, aG, aH int32
	var aI, w, aJ, aK, aL, r, x, y, aM, aN, aO, aP, aQ, aR, aS, z int32
	var aT, N, aU, aV, A, aW, O, aX, aY, P, Q, aZ, a0, a1, a2, a3 int32
	var a4, B, a5, a6, a7, a8, a9, R, S, ba, bb, C, bc, bd, be, f int32
	var g, h, bf, bg, bh, bi, bj, bk, D, bl, bm, bn int32
	E = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	d = l0
	i = l1
	t = l2
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	e = E
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	F = base.B2i32(d < 0)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	c = d
	n = i
k:
	am = m.G1
	H = 0
	if base.B2i32(am == H)|base.B2i32(e == H) != 0 {
		goto l
	}
	o = n
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	j = o
o:
	ar = m.G1
	if j != 0 {
		goto p
	}
	I = 1
q:
	if I != 0 {
		goto r
	}
	k = j
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	p = c
u:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	v = p
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	l = v
	q = k
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 4) != 0 {
		goto y
	}
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	R = l
	S = q
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	C = R
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 5) != 0 {
		goto E
	}
F:
	be = m.G1
	if be == 0 {
		goto G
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
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = Y
	i = Z
	t = aa
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = h
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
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
	e = ah
	goto g
h:
	F = E
	goto i
j:
	if F != 0 {
		l = d
		q = i
		goto b
	}
	if d != 0 {
		goto H
	}
	G = 3
I:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	c = G
	n = al
	goto k
H:
	if d != 1 {
		l = d
		q = i
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ak
	goto I
l:
	m.StepsLeft = b - 1
	an = Fn7537(m, c, n)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		f = c
		g = n
		h = 0
		goto a
	}
	o = an
	goto m
n:
	if o == 0 {
		R = c
		S = o
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	j = aq
	goto o
p:
	I = ar
	goto q
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	u = j
K:
	av = m.G1
	if av == 0 {
		goto L
	}
M:
	k = u
	goto s
J:
	m.StepsLeft = b - 1
	at = Fn9884(m, 16939201, 2)
	a = m.M
	b = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		f = c
		g = j
		h = J
		goto a
	}
	u = at
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[2])) = u
	goto M
t:
	K = 0
	m.StepsLeft = b - 1
	ax = Fn10772(m, c, k, K, K)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		f = c
		g = k
		h = 2
		goto a
	}
	p = ax
	goto u
v:
	m.StepsLeft = b - 1
	aA = Fn389(m, t, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		f = p
		g = k
		h = 3
		goto a
	}
	v = aA
	goto w
x:
	m.StepsLeft = b
	return v
y:
	L = 0
	aE = m.G1
	if aE == 2 {
		goto N
	}
	r = l
	x = L
	y = 1
O:
	aM = m.G1
	if aM == 2 {
		goto P
	}
	z = L
Q:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(z == N) != 0 {
		goto R
	}
	A = r
S:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(z == 1) != 0 {
		goto T
	}
U:
	aY = m.G1
	if aY == 0 {
		goto V
	}
W:
	a8 = m.G1
	if a8 == 1 {
		f = l
		g = q
		h = 4
		goto a
	}
	goto z
N:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	r = aJ
	x = aK
	y = aL
	goto O
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Q
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	goto W
P:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto Q
R:
	m.StepsLeft = b - 1
	aU = Fn10738(m, r, x, y)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		P = r
		Q = 0
		goto c
	}
	A = aU
	goto S
T:
	m.StepsLeft = b - 1
	Fn5150(m, A)
	a = m.M
	b = m.StepsLeft
	O = 1
	aX = m.G1
	if aX == O {
		P = A
		Q = O
		goto c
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
C:
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bb
	goto D
E:
	m.StepsLeft = b - 1
	Fn4979(m, C, 16909247, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		f = C
		g = S
		h = 5
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, g, Q, R, S, T, U, h, d, u, v int32
	var w, V, W, X, Y, Z, aa, ab, n, ac, ad, x, ae, o, e, i int32
	var af, y, ag, ah, j, ai, aj, z, A, ak, al, B, am, c, an, ao int32
	var C, D, E, F, G, H, ap, p, aq, I, ar, as, J, f, at, q int32
	var r, s, t, au, av, aw, ax, ay, az, k, aA, aB, aC int32
	l = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	h = l0
	d = l1
	u = l
	v = l
	w = l
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	n = l
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	o = u
	e = v
	i = w
i:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(n == y) != 0 {
		goto j
	}
	j = o
k:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto l
	}
	z = base.B2i32(j == 0)
m:
	if z != 0 {
		goto n
	}
	A = 1
o:
	if A == 0 {
		f = e
		goto a
	}
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	c = d
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	p = h
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	J = e
u:
	f = J
a:
	at = m.G1
	if at == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = Q
	d = U
	u = R
	v = S
	w = T
	goto e
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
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
	n = ab
	goto g
h:
	ad = m.G0
	x = ad - 16
	m.G0 = x
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	o = ae
	e = 0
	i = x
	goto i
j:
	m.StepsLeft = b - 1
	ag = Fn7537(m, d, o)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = h
		r = d
		s = o
		t = 0
		goto b
	}
	j = ag
	goto k
l:
	z = j
	goto m
n:
	A = ai
	goto o
p:
	m.StepsLeft = b - 1
	al = Fn398(m, h, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	am = m.G1
	if am == B {
		q = h
		r = d
		s = j
		t = B
		goto b
	}
	c = al
	goto q
r:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ao & 31
w:
	switch E - 10 {
	case 0:
		f = e
		goto a
	default:
	case 5:
		goto x
	case 11:
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	p = ap
	goto s
x:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G&1 == 0 {
		f = e
		goto a
	}
	if uint32(G) < 2 {
		goto A
	}
	H = 0
B:
	f = H
	goto a
y:
	if uint32(c) < 2 {
		goto C
	}
	F = 0
D:
	f = F
	goto a
c:
	C = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(C)%32)&43 != 0 {
		goto E
	}
	D = 0
F:
	if D != 0 {
		goto z
	}
	E = c&1 | 20
	goto w
E:
	D = base.B2i32(uint32(C) <= 5)
	goto F
C:
	F = 6
	goto D
A:
	H = 6
	goto B
t:
	I = 1
	m.StepsLeft = b - 1
	ar = Fn10772(m, c, p, I, i)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == I {
		q = p
		r = c
		s = j
		t = 2
		goto b
	}
	J = ar
	goto u
v:
	m.G0 = i + 16
	m.StepsLeft = b
	return f
}
func Fn576(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, i, am, an, ao, ap, aq, e, O, B, P int32
	var f, ar, as, at, au, av, aw, ax, j, ay, Q, R, az, q, d, aA int32
	var S, C, aB, aC, aD, aE, aF, k, aG, aH, aI, aJ, aK, D, E, r int32
	var T, U, aL, aM, aN, aO, aP, aQ, aR, V, aS, aT, F, W, aU, aV int32
	var aW, G, H, aX, X, aY, aZ, Y, a0, a1, a2, a3, a4, a5, a6, l int32
	var a7, a8, a9, Z, ba, c, bb, g, bc, bd, aa, ab, I, n, o, be int32
	var s, J, K, bf, ac, bg, bh, ad, bi, bj, L, bk, ae, bl, N, af int32
	var ag, bm, bn, bo, t, u, v, bp, bq, br, w, x, y, z, A, bs int32
	var bt, bu, bv, bw, bx, p, by, bz, bA int32
	h = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	e = l0
	O = h
	B = h
	P = h
	f = h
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
	q = O
	d = P
i:
	aA = m.G1
	S = 0
	if base.B2i32(aA == S)|base.B2i32(j == S) != 0 {
		goto j
	}
	c = B
k:
	bb = m.G1
	if bb != 0 {
		goto l
	}
	g = base.B2i32(c == 0)
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	I = g
	n = d
	o = f
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	K = I
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	ad = K
u:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto v
	}
	L = c + 20
	if o&1 != 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	ae = bk
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = e
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = L
	af = bl & 8
y:
	if af != 0 {
		goto z
	}
	ag = 1
A:
	if ag != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	t = N
	u = n
	v = o
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	br = m.G1
	if br == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = am
	O = aq
	B = ap
	P = an
	f = ao
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = A
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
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
	Q = 1
	if uint32(e) <= uint32(Q) {
		goto H
	}
	R = e
I:
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	q = az
	d = R<<2 + 16
	goto i
H:
	R = Q
	goto I
j:
	C = 0
	aB = m.G1
	if aB == 2 {
		goto J
	}
	D = q
	E = d
	r = 17223072
	T = C
	U = C
K:
	aL = m.G1
	if aL == 2 {
		goto L
	}
	V = C
M:
	aS = m.G1
	if aS == 0 {
		goto N
	}
	G = T
	H = U
O:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(V == X) != 0 {
		goto P
	}
	Y = r
Q:
	a0 = m.G1
	if a0 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		w = q
		x = B
		y = d
		z = f
		A = 0
		goto a
	}
	c = Z
	goto k
J:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	D = aG
	E = aH
	r = aI
	T = aK
	U = aJ
	goto K
S:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	Z = 0
	goto c
L:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	V = aR
	goto M
N:
	aT = m.G0
	F = aT - 16
	m.G0 = F
	m.StepsLeft = b - 1
	W = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	aU = *(*int32)(unsafe.Add(a, uint32(W+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	G = aW
	H = F
	goto O
P:
	m.StepsLeft = b - 1
	aY = Fn5553(m, G, D, E, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto S
	}
	Y = aY
	goto Q
R:
	m.G0 = H + 16
	Z = Y
	goto c
l:
	g = q
	goto m
n:
	if g != 0 {
		t = g
		u = d
		v = f
		goto b
	}
	if c&3 != 0 {
		t = g
		u = d
		v = f
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		t = g
		u = d
		v = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = aa & -2
	I = ab
	n = ab
	o = aa
	goto o
p:
	s = I
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17223072 {
		ad = s
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if J != 0 {
		s = J
		goto T
	}
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, n, 17223072)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bg = m.G1
	if bg == ac {
		w = K
		x = c
		y = n
		z = o
		A = ac
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = ad
	af = e
	goto y
w:
	ae = L
	goto x
z:
	ag = bi
	goto A
B:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	goto C
U:
	m.StepsLeft = b - 1
	Fn10498(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		w = N
		x = c
		y = n
		z = o
		A = 2
		goto a
	}
	goto V
D:
	m.StepsLeft = b
	return c
E:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16853070)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		w = t
		x = c
		y = u
		z = v
		A = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn707(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aT, aU, aV, aW, aX, aY, aZ, s, a0, a1, a2, a3, a4, a5, a6 int32
	var c, a7, aa, t, a8, a9, ba, bb, bc, u, bd, be, bf, f, ab, ac int32
	var bg, bh, bi, bj, bk, bl, bm, ad, bn, bo, bp, v, w, bq, ae, af int32
	var br, bs, ag, bt, bu, bv, bw, bx, by, bz, x, bA, bB, bC, ah, bD int32
	var l, bE, bF, y, bG, bH, bI, bJ, bK, z, bL, bM, bN, g, ai, aj int32
	var bO, bP, bQ, bR, bS, bT, bU, ak, bV, bW, bX, A, B, bY, al, am int32
	var bZ, b0, an, b1, b2, b3, b4, b5, b6, b7, C, b8, b9, ca, ao, ap int32
	var cb, n, cc, cd, D, ce, cf, cg, ch, ci, E, cj, ck, cl, h, aq int32
	var ar, cm, cn, co, cp, cq, cr, cs, as, ct, cu, cv, F, G, cw, at int32
	var au, cx, cy, av, cz, cA, cB, cC, cD, cE, cF, H, cG, cH, cI, aw int32
	var cJ, o, cK, cL, I, cM, cN, cO, cP, cQ, J, cR, cS, cT, i, ax int32
	var ay, cU, cV, cW, cX, cY, cZ, c0, az, c1, c2, c3, K, L, c4, aA int32
	var aB, c5, c6, aC, c7, c8, c9, da, db, dc, dd, N, de, df, dg, aD int32
	var dh, p, di, dj, O, dk, dl, dm, dn, do, P, dp, dq, dr, j, aE int32
	var aF, ds, dt, du, dv, dw, dx, dy, aG, dz, dA, dB, Q, R, dC, aH int32
	var aI, dD, dE, aJ, dF, dG, dH, dI, dJ, dK, dL, S, dM, dN, dO, aK int32
	var dP, q, dQ, dR, T, dS, dT, dU, dV, dW, U, dX, dY, dZ, k, aL int32
	var aM, d0, d1, d2, d3, d4, d5, d6, aN, d7, d8, d9, V, W, ea, aO int32
	var aP, eb, ec, aQ, ed, ee, ef, eg, eh, ei, ej, X, ek, el, em, aR int32
	var en, r, eo, ep, eq, er, Y, es, et, eu, d, e, ev, ew, ex, ey int32
	var ez, aS, eA, eB, eC, eD, eE int32
	Z = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	s = Z
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	c = Z
l:
	a7 = m.G1
	aa = 0
	if base.B2i32(a7 == aa)|base.B2i32(c == aa) != 0 {
		goto m
	}
	l = s
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
p:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(c == 1) != 0 {
		goto q
	}
	n = l
r:
	cc = m.G1
	if cc == 0 {
		goto s
	}
t:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
	o = n
v:
	cK = m.G1
	if cK == 0 {
		goto w
	}
x:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(c == 3) != 0 {
		goto y
	}
	p = o
z:
	di = m.G1
	if di == 0 {
		goto A
	}
B:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	q = p
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 5) != 0 {
		goto G
	}
	r = q
H:
	eo = m.G1
	if eo == 0 {
		goto I
	}
J:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(c == 6) != 0 {
		goto K
	}
	Y = r
L:
	es = m.G1
	if es == 0 {
		goto M
	}
N:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 7) != 0 {
		goto O
	}
b:
	m.StepsLeft = b
	return
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto j
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = e
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + aS
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = d
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + aS
	m.StepsLeft = b
	return
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c = a6
	goto l
m:
	t = 0
	a8 = m.G1
	if a8 == 2 {
		goto P
	}
	f = 16795807
	ab = t
	ac = t
Q:
	bg = m.G1
	if bg == 2 {
		goto R
	}
	ad = t
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
	v = ab
	w = ac
U:
	bq = m.G1
	ae = 0
	if base.B2i32(bq == ae)|base.B2i32(ad == ae) != 0 {
		goto V
	}
	ag = f
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		d = s
		e = 0
		goto a
	}
	l = ah
	goto n
P:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	f = bd
	ab = bf
	ac = be
	goto Q
Y:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	ah = 0
	goto c
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ad = bm
	goto S
T:
	m.StepsLeft = b - 1
	bo = Fn12614(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bp = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	v = bo
	w = bp
	goto U
V:
	af = 0
	m.StepsLeft = b - 1
	br = Fn9883(m, f, v, w, af)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto Y
	}
	ag = br
	goto W
X:
	ah = ag
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[6])) = l
	goto p
q:
	y = 0
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	g = 16872076
	ai = y
	aj = y
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	ak = y
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	A = ai
	B = aj
ae:
	bY = m.G1
	al = 0
	if base.B2i32(bY == al)|base.B2i32(ak == al) != 0 {
		goto af
	}
	an = g
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	cb = m.G1
	if cb == ap {
		d = l
		e = ap
		goto a
	}
	n = ao
	goto r
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = bL
	ai = bN
	aj = bM
	goto aa
ai:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = am
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	ao = 0
	goto d
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ak = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn12614(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bX = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	A = bW
	B = bX
	goto ae
af:
	am = 0
	m.StepsLeft = b - 1
	bZ = Fn9883(m, g, A, B, am)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ai
	}
	an = bZ
	goto ag
ah:
	ao = an
	goto d
s:
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	goto t
u:
	D = 0
	ce = m.G1
	if ce == 2 {
		goto aj
	}
	h = 16857919
	aq = D
	ar = D
ak:
	cm = m.G1
	if cm == 2 {
		goto al
	}
	as = D
am:
	ct = m.G1
	if ct == 0 {
		goto an
	}
	F = aq
	G = ar
ao:
	cw = m.G1
	at = 0
	if base.B2i32(cw == at)|base.B2i32(as == at) != 0 {
		goto ap
	}
	av = h
aq:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		d = n
		e = 2
		goto a
	}
	o = aw
	goto v
aj:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(E)))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h = cj
	aq = cl
	ar = ck
	goto ak
as:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = au
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aw = 0
	goto e
al:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	as = cs
	goto am
an:
	m.StepsLeft = b - 1
	cu = Fn12614(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	F = cu
	G = cv
	goto ao
ap:
	au = 0
	m.StepsLeft = b - 1
	cx = Fn9883(m, h, F, G, au)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto as
	}
	av = cx
	goto aq
ar:
	aw = av
	goto e
w:
	*(*int32)(unsafe.Add(a, _consts[8])) = o
	goto x
y:
	I = 0
	cM = m.G1
	if cM == 2 {
		goto at
	}
	i = 16787352
	ax = I
	ay = I
au:
	cU = m.G1
	if cU == 2 {
		goto av
	}
	az = I
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
	K = ax
	L = ay
ay:
	c4 = m.G1
	aA = 0
	if base.B2i32(c4 == aA)|base.B2i32(az == aA) != 0 {
		goto az
	}
	aC = i
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dh = m.G1
	if dh == 1 {
		d = o
		e = 3
		goto a
	}
	p = aD
	goto z
at:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i = cR
	ax = cT
	ay = cS
	goto au
aC:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aB
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	aD = 0
	goto f
av:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	az = c0
	goto aw
ax:
	m.StepsLeft = b - 1
	c2 = Fn12614(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	K = c2
	L = c3
	goto ay
az:
	aB = 0
	m.StepsLeft = b - 1
	c5 = Fn9883(m, i, K, L, aB)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aC
	}
	aC = c5
	goto aA
aB:
	aD = aC
	goto f
A:
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	goto B
C:
	O = 0
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	j = 16787349
	aE = O
	aF = O
aE:
	ds = m.G1
	if ds == 2 {
		goto aF
	}
	aG = O
aG:
	dz = m.G1
	if dz == 0 {
		goto aH
	}
	Q = aE
	R = aF
aI:
	dC = m.G1
	aH = 0
	if base.B2i32(dC == aH)|base.B2i32(aG == aH) != 0 {
		goto aJ
	}
	aJ = j
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dP = m.G1
	if dP == 1 {
		d = p
		e = 4
		goto a
	}
	q = aK
	goto D
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	dq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j = dp
	aE = dr
	aF = dq
	goto aE
aM:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aI
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	aK = 0
	goto g
aF:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aG = dy
	goto aG
aH:
	m.StepsLeft = b - 1
	dA = Fn12614(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dB = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	Q = dA
	R = dB
	goto aI
aJ:
	aI = 0
	m.StepsLeft = b - 1
	dD = Fn9883(m, j, Q, R, aI)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aM
	}
	aJ = dD
	goto aK
aL:
	aK = aJ
	goto g
E:
	*(*int32)(unsafe.Add(a, _consts[10])) = q
	goto F
G:
	T = 0
	dS = m.G1
	if dS == 2 {
		goto aN
	}
	k = 16857051
	aL = T
	aM = T
aO:
	d0 = m.G1
	if d0 == 2 {
		goto aP
	}
	aN = T
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	V = aL
	W = aM
aS:
	ea = m.G1
	aO = 0
	if base.B2i32(ea == aO)|base.B2i32(aN == aO) != 0 {
		goto aT
	}
	aQ = k
aU:
	ed = m.G1
	if ed == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	en = m.G1
	if en == 1 {
		d = q
		e = 5
		goto a
	}
	r = aR
	goto H
aN:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(U)))
	dY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	k = dX
	aL = dZ
	aM = dY
	goto aO
aW:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aP
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	aR = 0
	goto h
aP:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aN = d6
	goto aQ
aR:
	m.StepsLeft = b - 1
	d8 = Fn12614(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d9 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	V = d8
	W = d9
	goto aS
aT:
	aP = 0
	m.StepsLeft = b - 1
	eb = Fn9883(m, k, V, W, aP)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aW
	}
	aQ = eb
	goto aU
aV:
	aR = aQ
	goto h
I:
	*(*int32)(unsafe.Add(a, _consts[11])) = r
	goto J
K:
	m.StepsLeft = b - 1
	eq = Fn9884(m, 16910988, 8)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		d = r
		e = 6
		goto a
	}
	Y = eq
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[12])) = Y
	goto N
O:
	m.StepsLeft = b - 1
	Fn708(m)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		d = Y
		e = 7
		goto a
	}
	goto b
	goto b
}
func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aj, ak, al, am, an, i, ao, ap, aq, ar, as, s, d, e, K int32
	var L, at, au, av, aw, ax, ay, az, f, aA, aB, N, c, t, aC, aD int32
	var u, aE, O, P, aF, aG, j, aH, aI, g, aJ, C, aK, aL, aM, aN int32
	var aO, Q, aP, aQ, v, R, aR, aS, aT, aU, aV, aW, aX, S, aY, T int32
	var h, U, aZ, a0, a1, V, a2, a3, W, a4, a5, a6, a7, a8, a9, ba int32
	var bb, X, bc, bd, be, Y, bf, bg, bh, bi, k, bj, w, x, bk, Z int32
	var bl, bm, bn, bo, bp, y, bq, br, bs, bt, D, E, F, aa, bu, bv int32
	var bw, bx, by, bz, bA, ab, bB, bC, ac, G, H, ad, bD, bE, bF, ae int32
	var bG, I, bH, af, ag, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, z, bR int32
	var bS, bT, bU, bV, bW, bX, bY, A, J, bZ, ah, b0, b1, ai, b2, l int32
	var n, o, p, q, b3, b4, b5, b6, b7, b8, r, b9, ca, cb int32
	_ = bI
	B = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	s = l0
	d = l1
	e = l2
	K = B
	L = B
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	f = B
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	c = K
	t = L
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	u = s
m:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(f == O) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	j = u
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	g = t
s:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	k = e
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	w = j
	x = d
y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	A = w
	J = x
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ai = A
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	as = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = ao
	d = as
	e = ap
	K = aq
	L = ar
	goto g
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = q
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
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
	aB = m.G0
	N = aB - 16
	m.G0 = N
	c = N
	t = base.B2i32(0 < s)
	goto k
l:
	if t != 0 {
		j = s
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
	u = aD
	goto m
n:
	P = 0
	m.StepsLeft = b - 1
	Fn4979(m, u, 16846870, P)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		l = u
		n = d
		o = e
		p = t
		q = P
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	g = c + 12
	goto s
t:
	C = 0
	aK = m.G1
	if aK == 2 {
		goto G
	}
	v = g
	R = C
H:
	aR = m.G1
	if aR == 2 {
		goto I
	}
	S = C
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	h = R
	U = C
L:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
N:
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)|base.B2i32(S == V) != 0 {
		goto O
	}
	W = h
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
b:
	a5 = m.G1
	if a5 == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	bf = m.G1
	if bf == Y {
		l = j
		n = d
		o = e
		p = g
		q = Y
		goto a
	}
	goto u
G:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	v = aP
	R = aQ
	goto H
R:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	goto c
I:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	S = aX
	goto J
K:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	h = T
	U = base.B2i32(T == 0)
	goto L
M:
	if U != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a0&31 == 5 {
		goto b
	}
d:
	goto N
O:
	m.StepsLeft = b - 1
	a2 = Fn7561(m, h, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto R
	}
	W = a2
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	goto b
v:
	m.StepsLeft = b - 1
	bh = Fn7530(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = j
		n = d
		o = e
		p = g
		q = 2
		goto a
	}
	k = bh
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	w = j - 1
	x = d + 4
	goto y
z:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto S
	}
	D = k
	E = w
	F = x
	aa = Z
T:
	bu = m.G1
	if bu == 2 {
		goto U
	}
	ab = Z
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	I = aa
X:
	bH = m.G1
	af = 0
	if base.B2i32(bH == af)|base.B2i32(ab == af) != 0 {
		goto Y
	}
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
e:
	bU = m.G1
	if bU == 1 {
		l = w
		n = x
		o = k
		p = g
		q = 3
		goto a
	}
	goto A
S:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	br = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	D = bq
	E = br
	F = bs
	aa = bt
	goto T
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ag
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = D
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	goto e
U:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ab = bA
	goto V
W:
	bC = m.G0
	ac = 16
	G = bC - ac
	m.G0 = G
	m.StepsLeft = b - 1
	H = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	ad = H + 8
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	bE = Fn10719(m, bD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H+80))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(bF+ac)))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG | 2048
	I = G
	goto X
Y:
	ag = 0
	m.StepsLeft = b - 1
	bI = Fn10960(m, D, 3281, E, F, ag)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ab
	}
	goto Z
aa:
	m.G0 = I + 16
	goto e
B:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	A = bY
	J = bX
	goto C
D:
	ah = 1
	m.StepsLeft = b - 1
	b0 = Fn10772(m, J, A, ah, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == ah {
		l = A
		n = J
		o = k
		p = g
		q = 4
		goto a
	}
	ai = b0
	goto E
F:
	m.G0 = c + 16
	m.StepsLeft = b
	return ai
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	i := m.StepsLeft
	f := m.M
	var o, q, p, d, a, g, r, s, t, u, v, x, h, e, b, c int32
	var j, k, w, l, n int32
	o = *(*int32)(unsafe.Add(f, uint32(l0)))
	q = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto d
	}
	if l4-l3 < 2 {
		goto e
	}
	p = q
	d = o
	a = l3
f:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = p + 1
	g = int32(*(*uint8)(unsafe.Add(f, uint32(p))))
	if g == 223 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(f, uint32(g<<1)+uint32(_consts[14]))))
	if v&1024 == 0 {
		goto c
	}
	if d&540672 == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[15]))))
	e = x
	b = d | 262144
	c = a
a:
	*(*uint8)(unsafe.Add(f, uint32(c))) = uint8(e)
	if b&32768 != 0 {
		goto h
	}
	j = b
i:
	k = c + 1
	w = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(w) {
		l = j
		n = k
		goto b
	}
	if 1 < l4-k {
		p = w
		d = j
		a = k
		goto f
	}
	l = j
	n = k
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = l
	m.StepsLeft = i
	return n - l3
d:
	l = o
	n = l3
	goto b
e:
	l = o
	n = l3
	goto b
g:
	if d&8192 != 0 {
		goto j
	}
	if d&524288 == 0 {
		goto k
	}
	t = 115
	*(*uint8)(unsafe.Add(f, uint32(a))) = uint8(t)
	u = t
l:
	e = u
	b = d | 262144
	c = a + 1
	goto a
j:
	r = 83
	*(*uint8)(unsafe.Add(f, uint32(a))) = uint8(r)
	if d&32768 != 0 {
		goto m
	}
	s = r
n:
	u = s
	goto l
m:
	s = 115
	goto n
k:
	e = 223
	b = d
	c = a
	goto a
c:
	if v&64 == 0 {
		goto o
	}
	if d&8192 == 0 {
		goto p
	}
	h = d | 262144
	switch g - 162 {
	case 0, 3, 15, 17, 19, 28:
		goto q
	default:
	case 9:
		e = 166
		b = h
		c = a
		goto a
	case 22, 24, 26:
		goto r
	case 23:
		goto s
	case 29:
		goto t
	case 93:
		goto u
	}
	e = g - 32
	b = h
	c = a
	goto a
o:
	e = g
	b = d
	c = a
	goto a
p:
	e = g
	b = d
	c = a
	goto a
r:
	e = g - 16
	b = h
	c = a
	goto a
t:
	e = 187
	b = h
	c = a
	goto a
s:
	e = 183
	b = h
	c = a
	goto a
u:
	e = 175
	b = h
	c = a
	goto a
q:
	e = g - 1
	b = h
	c = a
	goto a
h:
	j = b ^ 57344
	goto i
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	i := m.StepsLeft
	f := m.M
	var o, q, p, d, a, g, r, s, t, u, v, x, h, e, b, c int32
	var j, k, w, l, n int32
	o = *(*int32)(unsafe.Add(f, uint32(l0)))
	q = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto d
	}
	if l4-l3 < 2 {
		goto e
	}
	p = q
	d = o
	a = l3
f:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = p + 1
	g = int32(*(*uint8)(unsafe.Add(f, uint32(p))))
	if g == 223 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(f, uint32(g<<1)+uint32(_consts[16]))))
	if v&1024 == 0 {
		goto c
	}
	if d&540672 == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[17]))))
	e = x
	b = d | 262144
	c = a
a:
	*(*uint8)(unsafe.Add(f, uint32(c))) = uint8(e)
	if b&32768 != 0 {
		goto h
	}
	j = b
i:
	k = c + 1
	w = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(w) {
		l = j
		n = k
		goto b
	}
	if 1 < l4-k {
		p = w
		d = j
		a = k
		goto f
	}
	l = j
	n = k
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = l
	m.StepsLeft = i
	return n - l3
d:
	l = o
	n = l3
	goto b
e:
	l = o
	n = l3
	goto b
g:
	if d&8192 != 0 {
		goto j
	}
	if d&524288 == 0 {
		goto k
	}
	t = 115
	*(*uint8)(unsafe.Add(f, uint32(a))) = uint8(t)
	u = t
l:
	e = u
	b = d | 262144
	c = a + 1
	goto a
j:
	r = 83
	*(*uint8)(unsafe.Add(f, uint32(a))) = uint8(r)
	if d&32768 != 0 {
		goto m
	}
	s = r
n:
	u = s
	goto l
m:
	s = 115
	goto n
k:
	e = 223
	b = d
	c = a
	goto a
c:
	if v&64 == 0 {
		goto o
	}
	if d&8192 == 0 {
		goto p
	}
	h = d | 262144
	switch g - 162 {
	case 0, 27:
		goto q
	default:
	case 6, 12:
		goto r
	case 17, 24, 29:
		goto s
	case 22:
		goto t
	case 23:
		e = 178
		b = h
		c = a
		goto a
	case 93:
		goto u
	}
	e = g - 32
	b = h
	c = a
	goto a
o:
	e = g
	b = d
	c = a
	goto a
p:
	e = g
	b = d
	c = a
	goto a
u:
	e = 190
	b = h
	c = a
	goto a
t:
	e = 180
	b = h
	c = a
	goto a
r:
	e = g - 2
	b = h
	c = a
	goto a
s:
	e = g - 16
	b = h
	c = a
	goto a
q:
	e = g - 1
	b = h
	c = a
	goto a
h:
	j = b ^ 57344
	goto i
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, J, K, L, N, O, h, P, Q, R, S, T, d, c, r, B int32
	var C, U, V, W, X, Y, Z, aa, f, ab, ac, D, e, ad, s, ae int32
	var E, af, ag, z, ah, i, ai, aj, t, ak, al, F, am, G, an, u int32
	var ao, ap, aq, H, ar, as, v, g, at, w, au, av, aw, j, ax, ay int32
	var az, x, aA, I, aB, A, aC, k, l, n, o, p, aD, aE, aF, aG int32
	var aH, aI, q, aJ, aK, aL int32
	_ = ay
	y = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	d = l0
	c = l1
	r = l2
	B = y
	C = y
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	f = y
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	e = C
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	s = B
j:
	ae = m.G1
	E = 0
	if base.B2i32(ae == E)|base.B2i32(f == E) != 0 {
		goto k
	}
	z = s
l:
	ah = m.G1
	if ah != 0 {
		goto m
	}
	i = base.B2i32(z == 0)
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	t = r
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	G = t
r:
	an = m.G1
	if an != 0 {
		goto s
	}
	u = e + 12
t:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	H = d
v:
	ar = m.G1
	if ar == 0 {
		goto w
	}
	v = H
	g = u
x:
	at = m.G1
	if at != 0 {
		goto y
	}
	w = g + 1
z:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	j = w
B:
	ax = m.G1
	if ax == 0 {
		goto C
	}
	x = c
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	A = x
b:
	aC = m.G1
	if aC == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = P
	c = T
	r = Q
	B = R
	C = S
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = e
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	f = aa
	goto f
g:
	ac = m.G0
	D = ac - 16
	m.G0 = D
	e = D
	goto h
i:
	if c != 0 {
		s = e + 12
		goto j
	}
	A = 0
	goto b
k:
	m.StepsLeft = b - 1
	af = Fn9322(m, d, c, s)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		k = d
		l = c
		n = r
		o = s
		p = 0
		goto a
	}
	z = af
	goto l
m:
	i = z
	goto n
o:
	if i != 0 {
		v = d
		g = r
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = aj + 1
	goto p
q:
	m.StepsLeft = b - 1
	al = Fn9325(m, d, c, t)
	a = m.M
	b = m.StepsLeft
	F = 1
	am = m.G1
	if am == F {
		k = d
		l = c
		n = t
		o = i
		p = F
		goto a
	}
	G = al
	goto r
s:
	u = G
	goto t
u:
	m.StepsLeft = b - 1
	ap = Fn9324(m, d, c, u)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		k = d
		l = c
		n = u
		o = i
		p = 2
		goto a
	}
	H = ap
	goto v
w:
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = as
	goto b
y:
	w = i
	goto z
A:
	m.StepsLeft = b - 1
	av = Fn5715(m, w)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = v
		l = c
		n = g
		o = w
		p = 3
		goto a
	}
	j = av
	goto B
C:
	m.StepsLeft = b - 1
	ay = Fn12617(m, j, c, g)
	a = m.M
	b = m.StepsLeft
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g+j))) = uint8(az)
	x = j
	goto D
E:
	I = 1
	m.StepsLeft = b - 1
	Fn9331(m, v, x, I)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == I {
		k = v
		l = x
		n = g
		o = j
		p = 4
		goto a
	}
	goto F
G:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, z, ab, ac, A, c, ad, ae, af, ag, ah, ai int32
	var aj, B, ak, al, am, o, C, an, d, ao, D, f, p, q, e, ap int32
	var aq, E, j, ar, as, r, at, F, k, au, av, aw, ax, ay, g, az int32
	var aA, aB, aC, aD, s, t, h, G, H, aE, aF, aG, aH, aI, aJ, aK int32
	var u, aL, aM, v, I, aN, w, J, l, aO, aP, n, aQ, K, L, aR int32
	var aS, x, aT, aU, aV, aW, y, aX, aY, N, aZ, O, a0, P, Q, R int32
	var a1, a2, a3, a4, a5, a6, i, a7, a8, a9, S, ba, T, U, bb, bc int32
	var bd, be, bf, bg, bh, V, bi, bj, bk int32
	W = m.G1
	if W == 2 {
		goto g
	}
	A = l0
	c = l1
h:
	ad = m.G1
	if ad == 2 {
		goto i
	}
	B = 0
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	q = A
	e = c
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	r = q
n:
	at = m.G1
	F = 0
	if base.B2i32(at == F)|base.B2i32(B == F) != 0 {
		goto o
	}
	T = e
p:
	U = T
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = ab
	c = ac
	goto h
s:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = e
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	m.StepsLeft = b
	return 0
i:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	B = aj
	goto j
k:
	if c == 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		d = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = am & -2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17254972 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if C != 0 {
		o = C
		goto t
	}
	d = c
a:
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao&31 == 26 {
		goto v
	}
	f = d + 4
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p&-3 == 0 {
		goto w
	}
	q = p & 3
	e = p
	goto l
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = an
	goto a
d:
	switch d {
	case 0:
		f = 20116836
		goto b
	default:
	case 2:
		goto x
	case 6:
		goto y
	}
	if d&1 != 0 {
		goto z
	}
	D = 20118364
A:
	f = D
	goto b
v:
	m.StepsLeft = b
	return 2
y:
	f = 20116832
	goto b
x:
	f = 20116828
	goto b
z:
	D = 20116764
	goto A
w:
	m.StepsLeft = b
	return 2
m:
	if q == 0 {
		goto B
	}
	switch e - 2 {
	case 0:
		j = 20116828
		goto c
	default:
	case 4:
		goto C
	}
	if e&1 != 0 {
		goto D
	}
	E = 20118364
E:
	j = E
c:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar != 0 {
		U = e
		goto q
	}
F:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	r = as
	goto n
B:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&31 == 28 {
		goto F
	}
	j = e + 4
	goto c
C:
	j = 20116832
	goto c
D:
	E = 20116764
	goto E
o:
	k = 0
	au = m.G1
	if au == 2 {
		goto G
	}
	s = r
	t = e
	h = 17254972
	G = k
	H = k
H:
	aE = m.G1
	if aE == 2 {
		goto I
	}
	u = k
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
	w = G
	J = k
	l = H
L:
	aO = m.G1
	if aO == 0 {
		goto M
	}
	n = s
N:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(u == K) != 0 {
		goto O
	}
P:
	aS = m.G1
	if aS == 0 {
		goto Q
	}
	x = n
R:
	aT = m.G1
	if aT == 0 {
		goto S
	}
	y = l
T:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(u == 1) != 0 {
		goto U
	}
	O = h
V:
	a0 = m.G1
	if a0 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G1
	if ba == 1 {
		goto s
	}
	T = S
	goto p
G:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = az
	t = aA
	h = aB
	G = aD
	H = aC
	goto H
f:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	S = 0
	goto e
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	u = aK
	goto J
K:
	aM = m.G0
	v = aM - 16
	m.G0 = v
	m.StepsLeft = b - 1
	I = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h+60))))
	w = v
	J = base.B2i32(aN&2 == 0)
	l = I
	goto L
M:
	if J != 0 {
		x = s
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aP
	goto N
O:
	L = 0
	m.StepsLeft = b - 1
	Fn4979(m, n, 16911161, L)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		P = n
		Q = l
		R = L
		goto f
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	y = aW
	goto T
U:
	m.StepsLeft = b - 1
	aY = Fn5550(m, y, x, 0, t, h, 24)
	a = m.M
	b = m.StepsLeft
	N = 1
	aZ = m.G1
	if aZ == N {
		P = x
		Q = y
		R = N
		goto f
	}
	O = aY
	goto V
W:
	m.G0 = w + 16
	S = O
	goto e
r:
	m.StepsLeft = b
	return U
}
func Fn1017(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a6, a7, a8, a9, ba, I, bb, bc, bd, ai, aj, ak, be, bf, bg int32
	var bh, bi, bj, bk, k, bl, bm, i, al, l, c, s, am, bn, bo, an int32
	var J, bp, bq, br, bs, bt, K, bu, bv, bw, n, ao, ap, bx, by, bz int32
	var bA, bB, bC, bD, aq, bE, ar, bF, t, u, bG, as, L, bH, bI, e int32
	var bJ, N, at, bK, au, av, bL, bM, bN, bO, bP, bQ, O, bR, bS, bT int32
	var aw, bU, ax, P, bV, ay, o, j, az, bW, bX, Q, bY, bZ, b0, b1 int32
	var b2, R, b3, b4, b5, p, aA, aB, b6, b7, b8, b9, ca, cb, cc, aC int32
	var cd, aD, ce, v, w, cf, aE, S, cg, ch, f, ci, T, aF, cj, aG int32
	var aH, ck, cl, cm, cn, co, cp, U, cq, cr, cs, aI, aJ, ct, aK, V int32
	var cu, aL, q, aM, cv, aN, cw, W, cx, cy, cz, cA, cB, X, cC, cD int32
	var cE, r, aO, aP, cF, cG, cH, cI, cJ, cK, cL, aQ, cM, aR, cN, x int32
	var y, cO, aS, Y, cP, cQ, g, cR, Z, aT, cS, aU, aV, cT, cU, cV int32
	var cW, cX, cY, aa, cZ, c0, c1, aW, c2, aX, ab, c3, z, c4, ac, c5 int32
	var c6, c7, c8, c9, A, da, db, dc, dd, h, B, aY, ad, de, df, dg int32
	var dh, di, dj, dk, ae, dl, dm, C, dn, aZ, do, dp, d, dq, af, dr int32
	var ds, a0, dt, du, a1, dv, a2, a3, a4, dw, dx, dy, dz, dA, dB, D int32
	var dC, dD, dE, ag, dF, a5, dG, E, F, G, dH, dI, dJ, dK, dL, dM int32
	var ah, dN, dO, dP int32
	H = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	ai = l0
	aj = H
	ak = H
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	k = H
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	l = ai
	c = aj
	s = ak
m:
	am = 1
	bn = m.G1
	if bn|s == 0 {
		P = l<<(uint(am)%32) | am
		goto n
	}
	bo = m.G1
	an = 0
	if base.B2i32(bo == an)|base.B2i32(k == an) != 0 {
		goto o
	}
	ax = l
p:
	P = ax
n:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	o = P
	j = s
r:
	az = 1
	bW = m.G1
	if bW|j == 0 {
		V = o<<(uint(az)%32) | az
		goto s
	}
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	aK = o
u:
	V = aK
s:
	cu = m.G1
	if cu != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = aL
	aM = base.B2i32(aL+1073741824 < 0)
w:
	cv = m.G1
	if aM|cv == 0 {
		goto x
	}
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	aX = q
z:
	ab = aX
A:
	c3 = m.G1
	if c3 == 0 {
		goto B
	}
	z = ab
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	a5 = z
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ai = bb
	aj = bd
	ak = bc
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = G
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = F
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto k
l:
	bm = m.G0
	i = bm - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 5
	al = *(*int32)(unsafe.Add(a, uint32(i)+28))
	l = al
	c = i
	s = base.B2i32(al+1073741824 < 0)
	goto m
o:
	J = 0
	bp = m.G1
	if bp == 2 {
		goto G
	}
	n = l
	ao = J
	ap = J
H:
	bx = m.G1
	if bx == 2 {
		goto I
	}
	aq = J
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	t = ao
	u = ap
L:
	bG = m.G1
	as = 0
	if base.B2i32(bG == as)|base.B2i32(aq == as) != 0 {
		goto M
	}
	e = t
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		E = l
		F = s
		G = 0
		goto a
	}
	ax = aw
	goto p
G:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+8))
	n = bu
	ao = bv
	ap = bw
	goto H
P:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = u
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	aw = 0
	goto d
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = bD
	goto J
K:
	ar = n >> 31
	bF = *(*int32)(unsafe.Add(a, _consts[20]))
	t = bF
	u = ar ^ n - ar
	goto L
M:
	L = 1
	m.StepsLeft = b - 1
	bH = Fn4117(m, t, L, L)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == L {
		goto P
	}
	e = bH
	goto N
O:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N&16384 != 0 {
		goto Q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = u
	au = N
	av = 1
R:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = av
	if n < 0 {
		goto S
	}
T:
	aw = e
	goto d
Q:
	at = N&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = at
	av = u
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = au & -8193
	goto T
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = ay
	j = base.B2i32(ay+1073741824 < 0)
	goto r
t:
	Q = 0
	bY = m.G1
	if bY == 2 {
		goto U
	}
	p = o
	aA = Q
	aB = Q
V:
	b6 = m.G1
	if b6 == 2 {
		goto W
	}
	aC = Q
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
	v = aA
	w = aB
Z:
	cf = m.G1
	aE = 0
	if base.B2i32(cf == aE)|base.B2i32(aC == aE) != 0 {
		goto aa
	}
	f = v
ab:
	ci = m.G1
	if ci == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	ct = m.G1
	if ct == aJ {
		E = o
		F = j
		G = aJ
		goto a
	}
	aK = aI
	goto u
U:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	p = b3
	aA = b4
	aB = b5
	goto V
ad:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aI = 0
	goto e
W:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aC = cc
	goto X
Y:
	aD = p >> 31
	ce = *(*int32)(unsafe.Add(a, _consts[20]))
	v = ce
	w = aD ^ p - aD
	goto Z
aa:
	S = 1
	m.StepsLeft = b - 1
	cg = Fn4117(m, v, S, S)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == S {
		goto ad
	}
	f = cg
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T&16384 != 0 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = w
	aG = T
	aH = 1
af:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aH
	if p < 0 {
		goto ag
	}
ah:
	aI = f
	goto e
ae:
	aF = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	aG = aF
	aH = w
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = aG & -8193
	goto ah
v:
	q = V
	aM = j
	goto w
x:
	aN = 1
	ab = q<<(uint(aN)%32) | aN
	goto A
y:
	W = 0
	cx = m.G1
	if cx == 2 {
		goto ai
	}
	r = q
	aO = W
	aP = W
aj:
	cF = m.G1
	if cF == 2 {
		goto ak
	}
	aQ = W
al:
	cM = m.G1
	if cM == 0 {
		goto am
	}
	x = aO
	y = aP
an:
	cO = m.G1
	aS = 0
	if base.B2i32(cO == aS)|base.B2i32(aQ == aS) != 0 {
		goto ao
	}
	g = x
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c2 = m.G1
	if c2 == 1 {
		E = q
		F = j
		G = 2
		goto a
	}
	aX = aW
	goto z
ai:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	cD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	r = cC
	aO = cD
	aP = cE
	goto aj
ar:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = y
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aW = 0
	goto f
ak:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aQ = cL
	goto al
am:
	aR = r >> 31
	cN = *(*int32)(unsafe.Add(a, _consts[20]))
	x = cN
	y = aR ^ r - aR
	goto an
ao:
	Y = 1
	m.StepsLeft = b - 1
	cP = Fn4117(m, x, Y, Y)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == Y {
		goto ar
	}
	g = cP
	goto ap
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z&16384 != 0 {
		goto as
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = y
	aU = Z
	aV = 1
at:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aV
	if r < 0 {
		goto au
	}
av:
	aW = g
	goto f
as:
	aT = Z&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	aU = aT
	aV = y
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(g))) = aU & -8193
	goto av
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	z = c + 8
	goto C
D:
	ac = 0
	c5 = m.G1
	if c5 == 2 {
		goto aw
	}
	h = 3
	B = z
	aY = ac
	ad = ac
ax:
	de = m.G1
	if de == 2 {
		goto ay
	}
	ae = ac
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	C = aY
aB:
	dn = m.G1
	aZ = 0
	if base.B2i32(dn == aZ)|base.B2i32(ae == aZ) != 0 {
		goto aC
	}
	d = C
aD:
	dq = m.G1
	if dq != 0 {
		goto aE
	}
	af = base.B2i32(h <= 0)
aF:
	dr = m.G1
	if dr == 0 {
		goto aG
	}
aH:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ae == 1) != 0 {
		goto aI
	}
aJ:
	du = m.G1
	if du == 0 {
		goto aK
	}
b:
	dv = m.G1
	if dv == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dF = m.G1
	if dF == 1 {
		E = z
		F = j
		G = 3
		goto a
	}
	a5 = ag
	goto E
aw:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	db = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = da
	B = dd
	aY = db
	ad = dc
	goto ax
g:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a4
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a3
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 16
	ag = 0
	goto c
ay:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	ae = dk
	goto az
aA:
	dm = *(*int32)(unsafe.Add(a, _consts[19]))
	C = dm
	goto aB
aC:
	m.StepsLeft = b - 1
	do = Fn3907(m, C, h)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		a2 = C
		a3 = ad
		a4 = 0
		goto g
	}
	d = do
	goto aD
aE:
	af = ad
	goto aF
aG:
	if af != 0 {
		goto b
	}
	if B == 0 {
		goto b
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3911(m, d, 0, h, B, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dt = m.G1
	if dt == a0 {
		a2 = d
		a3 = af
		a4 = a0
		goto g
	}
	goto aJ
aK:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1&-4161537 | h<<15
	ag = d
	goto c
aL:
	ag = d
	goto c
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return a5
}
func Fn1071(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, aK, b, e, S int32
	var T, U, V, aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, W, X, Y int32
	var d, g, r, n, aU, s, aV, aW, o, h, aX, Z, aa, aY, aZ, a0 int32
	var a1, a2, t, a3, a4, a5, a6, u, F, G, ab, a7, a8, a9, ba, bb int32
	var bc, bd, ac, be, bf, H, bg, ad, bh, bi, ae, bj, bk, bl, bm, bn int32
	var bo, bp, v, bq, br, bs, af, bt, p, bu, I, bv, bw, bx, by, bz int32
	var J, bA, bB, bC, i, ag, ah, bD, bE, bF, bG, bH, bI, bJ, ai, bK int32
	var bL, aj, q, K, bM, ak, al, bN, L, N, bO, am, bP, bQ, O, bR int32
	var bS, bT, bU, bV, bW, bX, bY, P, bZ, b0, b1, an, ao, b2, w, b3 int32
	var b4, x, b5, ap, b6, b7, Q, b8, y, aq, b9, ar, ca, cb, as, at int32
	var au, av, cc, aw, ax, ay, az, cd, ce, R, cf, cg, ch, z, A, B int32
	var C, D, E, ci, cj, ck, cl, cm, cn, j, co, cp, cq int32
	k = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	b = l0
	e = l1
	S = k
	T = k
	U = k
	V = k
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	l = k
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	d = S
	g = T
	r = U
	n = V
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	s = r
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	o = g
	h = s
n:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(l == Z) != 0 {
		goto o
	}
	p = d
p:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	w = o
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	x = e
t:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
	Q = p
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
x:
	as = x
	at = Q
	au = w
	av = h
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	aw = as
	ax = at
	ay = au
	az = av
A:
	cd = m.G1
	if cd == 0 {
		goto B
	}
	R = b
C:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	m.StepsLeft = c
	return
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aF
	e = aK
	S = aG
	T = aH
	U = aI
	V = aJ
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = E
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = n
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = c
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto h
i:
	aT = m.G0
	W = aT - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = X
	g = Y
	r = base.B2i32(uint32(Y) < uint32(X))
	n = W
	goto j
k:
	if r != 0 {
		aw = e
		ax = d
		ay = g
		az = r
		goto A
	}
	s = base.B2i32(uint32(g) <= uint32(d))
	goto l
m:
	if s != 0 {
		as = e
		at = d
		au = g
		av = s
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o = g - d
	h = aW
	goto n
o:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto G
	}
	u = d
	F = o
	G = h
	ab = aa
H:
	a7 = m.G1
	if a7 == 2 {
		goto I
	}
	ac = aa
J:
	be = m.G1
	if be == 0 {
		goto K
	}
	H = ab
L:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(ac == ad) != 0 {
		goto M
	}
	ae = u
N:
	bj = m.G1
	if bj == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		z = b
		A = e
		B = d
		C = o
		D = h
		E = 0
		goto a
	}
	p = af
	goto p
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = a3
	F = a4
	G = a5
	ab = a6
	goto H
P:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	af = 0
	goto b
I:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto J
K:
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	H = bf
	goto L
M:
	m.StepsLeft = c - 1
	bh = Fn9412(m, H, u, F, G)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto P
	}
	ae = bh
	goto N
O:
	af = ae
	goto b
q:
	I = 0
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	i = e
	ag = I
	ah = I
R:
	bD = m.G1
	if bD == 2 {
		goto S
	}
	ai = I
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	q = ag
	K = ah
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	L = i
	N = K
X:
	bO = m.G1
	am = 0
	if base.B2i32(bO == am)|base.B2i32(ai == am) != 0 {
		goto Y
	}
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	O = N
c:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	b2 = m.G1
	if b2 == ao {
		z = b
		A = e
		B = p
		C = o
		D = h
		E = ao
		goto a
	}
	w = an
	goto r
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i = bA
	ag = bC
	ah = bB
	goto R
ac:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = q
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	an = 0
	goto d
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ai = bJ
	goto T
U:
	bL = m.G0
	aj = bL - 16
	m.G0 = aj
	q = aj
	K = base.B2i32(360 < uint32(i))
	goto V
W:
	if K != 0 {
		goto ad
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[23]))))
	if ak != 0 {
		O = ak + 20089851
		goto c
	}
ad:
	al = 20090052
	if i < 128 {
		O = al
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	bN = *(*int32)(unsafe.Add(a, _consts[21]))
	L = bN
	N = al
	goto X
Y:
	m.StepsLeft = c - 1
	Fn4979(m, L, 16906561, q)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ac
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	m.G0 = q + 16
	an = bS
	goto d
s:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	x = b4
	goto t
u:
	ap = 1
	m.StepsLeft = c - 1
	b6 = Fn10772(m, x, w, ap, n)
	a = m.M
	c = m.StepsLeft
	b7 = m.G1
	if b7 == ap {
		z = b
		A = x
		B = p
		C = w
		D = h
		E = 2
		goto a
	}
	Q = b6
	goto v
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	b9 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = b9 - ar
	ca = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = ca - ar
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Q
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	goto x
z:
	m.G0 = n + 16
	m.StepsLeft = c
	return
B:
	ce = *(*int32)(unsafe.Add(a, _consts[21]))
	R = ce
	goto C
D:
	m.StepsLeft = c - 1
	Fn4979(m, R, 16853464, 0)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		z = R
		A = aw
		B = ax
		C = ay
		D = az
		E = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ak, al, am, an, ao, e, ap, aq, ar, as, at, y, K, L, N int32
	var O, au, av, aw, ax, ay, az, aA, z, aB, aC, P, aD, Q, o, p int32
	var q, f, R, aE, aF, aG, aH, aI, aJ, S, A, aK, aL, aM, aN, aO int32
	var T, aP, aQ, U, V, aR, aS, aT, aU, aV, aW, aX, W, aY, aZ, X int32
	var a0, r, g, a1, a2, Y, a3, a4, a5, a6, a7, a8, a9, ba, bb, Z int32
	var bc, bd, be, aa, bf, ab, s, bg, bh, B, bi, bj, bk, bl, bm, h int32
	var bn, bo, bp, bq, br, t, u, i, ac, C, bs, bt, bu, bv, bw, bx int32
	var by, v, bz, bA, D, j, bB, ad, bC, bD, w, bE, bF, bG, k, x int32
	var bH, ae, bI, bJ, af, bK, E, bL, F, bM, bN, ag, bO, bP, bQ, G int32
	var H, I, J, bR, bS, bT, bU, bV, bW, l, bX, bY, bZ, ah, b0, d int32
	var b1, ai, aj, b2, b3, b4, b5, b6, b7, n, b8, b9, ca int32
	_ = bO
	c = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	y = l0
	K = c
	L = c
	N = c
	O = c
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	z = c
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	o = K
	p = L
	q = N
	f = O
	R = c
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
n:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(z == S) != 0 {
		goto o
	}
	ab = q
p:
	s = ab
c:
	bg = m.G1
	if bg == 0 {
		goto q
	}
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(z == 1) != 0 {
		goto s
	}
t:
	d = p
a:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	y = ap
	K = at
	L = aq
	N = as
	O = ar
	goto h
d:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aj
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	m.StepsLeft = b
	return 0
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	z = aA
	goto j
k:
	aC = m.G0
	P = aC - 16
	m.G0 = P
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(uint32(aD)>>8) & 127
	o = Q
	p = 0
	q = 16923834
	f = P
	R = Q - 14
	goto l
m:
	switch R {
	case 0, 1, 25, 28, 32, 33:
		d = p
		goto a
	default:
	case 22, 23:
		goto v
	case 24:
		goto w
	case 26:
		goto x
	case 27:
		goto y
	case 99:
		s = q
		goto c
	case 100:
		goto z
	}
	goto n
z:
	s = 16919278
	goto c
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = aI
	goto a
x:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = aH
	goto a
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = aG
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = aF
	goto a
o:
	A = 0
	aK = m.G1
	if aK == 2 {
		goto A
	}
	U = A
	V = A
B:
	aR = m.G1
	if aR == 2 {
		goto C
	}
	W = A
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	r = U
	g = V
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
H:
	a2 = m.G1
	Y = 0
	if base.B2i32(a2 == Y)|base.B2i32(W == Y) != 0 {
		goto I
	}
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = m.G1
	if bf == 1 {
		ai = q
		aj = 0
		goto d
	}
	ab = aa
	goto p
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aQ
	V = aP
	goto B
N:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	aa = 0
	goto e
C:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto D
E:
	aZ = m.G0
	X = aZ - 16
	m.G0 = X
	m.StepsLeft = b - 1
	a0 = Fn7303(m, o)
	a = m.M
	b = m.StepsLeft
	r = a0
	g = X
	goto F
G:
	if r != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto H
I:
	m.StepsLeft = b - 1
	Fn5009(m, 16908138, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto N
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = g + 16
	aa = r
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	goto r
s:
	B = 0
	bi = m.G1
	if bi == 2 {
		goto O
	}
	t = y
	u = 16818372
	i = f
	ac = B
	C = B
P:
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	v = B
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	j = ac
T:
	bB = m.G1
	ad = 0
	if base.B2i32(bB == ad)|base.B2i32(v == ad) != 0 {
		goto U
	}
	w = u
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	k = i
	x = C
X:
	bH = m.G1
	if k != 0 {
		goto Y
	}
	ae = 1
Z:
	if ae != 0 {
		goto aa
	}
	F = k
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
ad:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(v == 2) != 0 {
		goto ae
	}
af:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
f:
	ah = 1
	b0 = m.G1
	if b0 == ah {
		ai = s
		aj = ah
		goto d
	}
	goto t
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = bn
	u = br
	i = bo
	ac = bp
	C = bq
	goto P
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	goto f
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	v = by
	goto R
S:
	bA = m.G0
	D = bA - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	j = D
	goto T
U:
	m.StepsLeft = b - 1
	bC = Fn9304(m, u, i)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		G = u
		H = i
		I = C
		J = 0
		goto b
	}
	w = bC
	goto V
W:
	m.StepsLeft = b - 1
	bF = Fn1287(m, t)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, _consts[24]))
	k = bG
	x = bF
	goto X
Y:
	ae = bH
	goto Z
aa:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(v == 1) != 0 {
		goto ah
	}
	E = k
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
ak:
	F = E
	goto ab
ah:
	m.StepsLeft = b - 1
	bJ = Fn9884(m, 16824343, 13)
	a = m.M
	b = m.StepsLeft
	af = 1
	bK = m.G1
	if bK == af {
		G = w
		H = k
		I = x
		J = af
		goto b
	}
	E = bJ
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[24])) = E
	goto ak
ac:
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	goto ad
ae:
	ag = 1
	m.StepsLeft = b - 1
	bO = Fn10772(m, x, F, ag, j)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ag {
		G = w
		H = F
		I = x
		J = 2
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1238(m, t)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 16
	goto f
u:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var t, B, C, D, E, F, c, G, H, I, J, K, L, N, O, P int32
	var f, o, h, p, g, i, j, k, q, Q, R, S, T, U, V, W int32
	var r, X, u, s, Y, Z, l, aa, ab, n, ac, ad, v, ae, b, af int32
	var w, ag, ah, x, y, z, ai, aj, ak, al, am, an, d, ao, ap, aq int32
	var A, ar, as, at, au, av, aw, ax, ay int64
	t = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	o = l1
	h = l2
	p = l3
	g = l4
	i = l5
	j = l6
	k = l7
	q = t
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	r = t
e:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(r == u) != 0 {
		goto f
	}
	l = q
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	n = h
i:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(r == 1) != 0 {
		goto j
	}
	b = n
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 36
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = G
	o = P
	h = H
	p = I
	g = J
	i = K
	j = L
	k = N
	q = O
	goto c
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 36
	m.StepsLeft = e
	return 0
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	r = W
	goto e
f:
	s = 0
	m.StepsLeft = e - 1
	Y = Fn1080(m, f, s, h, s, g)
	a = m.M
	e = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		x = h
		y = q
		z = s
		goto a
	}
	l = Y
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+204))
	n = ab
	goto i
j:
	m.StepsLeft = e - 1
	ad = Fn7305(m, n, 85, 84, 4)
	a = m.M
	e = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		x = n
		y = l
		z = v
		goto a
	}
	b = ad
	goto k
l:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = A
	*(*int64)(unsafe.Add(a, uint32(b+12))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 21760
	ar = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = b
	w = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = w + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag&32767 | ah<<15
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = at
	au = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = au
	av = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ay
	m.StepsLeft = e
	return b
}
func Fn1389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, r, s, H, I, e, k, t, f, u, g, v, J, w int32
	var x, y, K, z, h, l, A, n, L, B, C, i, o, D, E, N int32
	var p, F, O, P, Q, G int32
	var j int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + base.B2i32(4294967287 < uint32(d))
	r = 63
	s = int32(uint32(d)>>3) & r
	if s == r {
		H = 128
		*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(H)
		m.StepsLeft = b - 1
		Fn1386(m, l0, l0+28)
		a = m.M
		b = m.StepsLeft
		I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = I
		k = 1
		t = 0
	} else {
		e = q
		k = 0
		t = s
	}
	f = l0 + 28
	u = k ^ 1
	if u != 0 {
		base.MemoryCopy(m, t+f, k+16777230, u)
	} else {
	}
	if e&504 == 448 {
		n = e
	} else {
		g = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			v = g + 8
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
			J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J + base.B2i32(4294967287 < uint32(g))
			w = 63
			x = int32(uint32(g)>>3) & w
			if x == w {
				y = 0
				*(*uint8)(unsafe.Add(a, uint32(l0)+91)) = uint8(y)
				m.StepsLeft = b - 1
				Fn1386(m, l0, f)
				a = m.M
				b = m.StepsLeft
				K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				z = y
				h = K
				l = 1
			} else {
				z = x
				h = v
				l = 0
			}
			A = l ^ 1
			if A != 0 {
				base.MemoryCopy(m, z+f, l+17349992, A)
			} else {
			}
			if h&504 != 448 {
				g = h
				continue
			}
			break
			break
		}
		n = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n - -64
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L + base.B2i32(4294967231 < uint32(n))
	B = 8
	j = base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_extend_i32_u(int32(uint32(c)>>(uint(B)%32))&65280) | (base.I64_extend_i32_u(c<<(uint(B)%32)&16711680) | (base.I64_extend_i32_u(c<<24) | (j<<56 | j&65280<<40 | (j&16711680<<24 | j&4278190080<<8)))) | base.I64_extend_i32_u(int32(uint32(c)>>24))
	m.StepsLeft = b - 1
	Fn1386(m, l0, f)
	a = m.M
	b = m.StepsLeft
	if l1 != 0 {
		C = 0
		i = C
		o = C
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = l1 + i
			E = l0 + i&-4
			N = *(*int32)(unsafe.Add(a, uint32(E)))
			p = 16
			F = o & p
			O = int32(uint32(N) >> (uint(F^24) % 32))
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(O)
			P = *(*int32)(unsafe.Add(a, uint32(E)))
			Q = int32(uint32(P) >> (uint(F^p) % 32))
			*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(Q)
			G = i + 2
			if G != 20 {
				i = G
				o = o + p
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 1
}
func Fn1428(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aF, aG, aH, aI, aJ, z, aK, aL, aM, aN, c, Z, A, d, aO int32
	var aP, aQ, aR, aS, aT, aU, g, aV, j, aW, O, P, k, l, aX, aa int32
	var Q, aY, ab, aZ, a0, B, a1, a2, a3, a4, a5, C, a6, a7, a8, a9 int32
	var e, h, n, ac, ba, bb, bc, bd, be, bf, bg, R, bh, i, bi, bj int32
	var ad, ae, af, D, E, bk, S, ag, bl, ah, bm, bn, bo, ai, bp, aj int32
	var F, G, bq, br, T, bs, ak, bt, bu, al, am, an, ao, bv, bw, bx int32
	var by, bz, bA, H, bB, bC, bD, ap, aq, bE, f, bF, ar, bG, I, J int32
	var bH, bI, bJ, U, K, bK, bL, bM, bN, bO, bP, as, bQ, bR, o, p int32
	var bS, bT, bU, bV, bW, bX, bY, V, bZ, at, b0, au, av, b1, b2, aw int32
	var b3, W, b4, b5, X, b6, b7, ax, b8, b9, ay, az, aA, ca, cb, cc int32
	var cd, ce, cf, aB, cg, ch, ci, cj, L, ck, q, r, s, cl, cm, cn int32
	var aC, aD, aE, co, cp, Y, cq, cr, cs, t, u, v, w, x, ct, cu int32
	var cv, cw, cx, cy, N, cz, cA, cB int32
	_ = b7
	y = 0
	aF = m.G1
	if aF == 2 {
		goto i
	}
	c = l0
	Z = y
	A = y
	d = y
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	g = y
l:
	aV = m.G1
	if aV != 0 {
		goto m
	}
	j = base.B2i32(c == 0)
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	k = j
	l = A
p:
	aX = m.G1
	if k != 0 {
		goto q
	}
	aa = 1
r:
	Q = 0
	aY = m.G1
	if base.B2i32(aY == Q)|base.B2i32(g == Q) != 0 {
		goto s
	}
	ab = Q
t:
	if ab != 0 {
		goto u
	}
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	f = k
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	I = l
	J = d
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	K = f
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	L = K
b:
	ck = m.G1
	if ck == 0 {
		goto E
	}
	q = L
	r = I
	s = J
c:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	aC = q
	aD = r
	aE = s
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	Y = c
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	cs = m.G1
	if cs == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = aK
	Z = aN
	A = aL
	d = aM
	goto j
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = x
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto l
m:
	j = Z
	goto n
o:
	if j != 0 {
		q = j
		r = A
		s = d
		goto c
	}
	if c&3 != 0 {
		q = j
		r = A
		s = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = O & 2048
	if P != 0 {
		q = O
		r = P
		s = d
		goto c
	}
	k = base.B2i32(O&16415 != 16389)
	l = P
	goto p
q:
	aa = aX
	goto r
s:
	ab = aa
	goto t
u:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		t = c
		u = k
		v = l
		w = d
		x = 0
		goto a
	}
	goto v
w:
	B = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	e = c
	h = 17354172
	n = B
	ac = B
P:
	ba = m.G1
	if ba == 2 {
		goto Q
	}
	R = B
R:
	bh = m.G1
	if bh != 0 {
		goto S
	}
	i = base.B2i32(e == 0)
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	af = B
	D = n
	E = i
V:
	bk = m.G1
	if bk == 0 {
		goto W
	}
X:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(R == ah) != 0 {
		goto Y
	}
Z:
	bn = m.G1
	if bn == 0 {
		goto aa
	}
ab:
	bo = m.G1
	if bo == 0 {
		goto ac
	}
	F = D
	G = E
d:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	T = h
ae:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(R == 1) != 0 {
		goto af
	}
ag:
	bu = m.G1
	if bu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bE = m.G1
	if bE == aq {
		t = c
		u = k
		v = l
		w = d
		x = aq
		goto a
	}
	f = ap
	goto x
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e = a6
	h = a7
	n = a9
	ac = a8
	goto P
g:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = am
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	ap = 0
	goto f
Q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	R = bg
	goto R
S:
	i = ac
	goto T
U:
	if i != 0 {
		F = n
		G = i
		goto d
	}
	if e&3 != 0 {
		F = n
		G = i
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj&31 != 12 {
		F = n
		G = i
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ae = ad & -2
	af = ae
	D = ad
	E = ae
	goto V
W:
	S = af
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == S {
		goto ab
	}
	ag = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ag != 0 {
		S = ag
		goto ai
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5019(m, E, h)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		al = h
		am = D
		an = E
		ao = 0
		goto g
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ai = e + 20
	if D&1 != 0 {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bp
ak:
	ap = aj
	goto f
aj:
	aj = ai
	goto ak
ad:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	T = br
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5020(m, e, T)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		al = T
		am = F
		an = G
		ao = ak
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if f == 0 {
		aC = f
		aD = l
		aE = d
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = ar
	J = base.B2i32(bG&2 == 0)
	goto z
A:
	if J != 0 {
		L = f
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	if bJ&2 == 0 {
		L = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if U == 2 {
		L = U
		goto b
	}
	K = U
	goto B
C:
	bL = m.G1
	if bL == 2 {
		goto al
	}
	o = K
	p = I
am:
	bS = m.G1
	if bS == 2 {
		goto an
	}
	V = 0
ao:
	bZ = m.G1
	if p != 0 {
		goto ap
	}
	at = 1
aq:
	if at != 0 {
		goto ar
	}
	W = o
as:
	b4 = m.G1
	if b4 == 0 {
		goto at
	}
	X = p
au:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(V == 1) != 0 {
		goto av
	}
aw:
	b9 = m.G1
	if b9 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		t = c
		u = K
		v = I
		w = J
		x = 2
		goto a
	}
	goto D
al:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, uint32(as)+4))
	o = bQ
	p = bR
	goto am
h:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	goto e
an:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	V = bY
	goto ao
ap:
	at = bZ
	goto aq
ar:
	b0 = m.G1
	au = 0
	if base.B2i32(b0 == au)|base.B2i32(V == au) != 0 {
		goto ax
	}
	aw = o
ay:
	b3 = m.G1
	if b3 == 0 {
		goto e
	}
	W = aw
	goto as
ax:
	av = 0
	m.StepsLeft = b - 1
	b1 = Fn4536(m, o, av)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ay = o
		az = p
		aA = av
		goto h
	}
	aw = b1
	goto ay
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(p+68)))
	X = b5 & 16777215
	goto au
av:
	m.StepsLeft = b - 1
	b7 = Fn4536(m, W, X)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b8 = m.G1
	if b8 == ax {
		ay = W
		az = X
		aA = ax
		goto h
	}
	goto aw
E:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		t = c
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cp = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = cp
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		t = Y
		u = aC
		v = aD
		w = aE
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a9, ba, bb, bc, bd, n, be, bf, bg, bh, bi, x, U, V, e int32
	var y, bj, bk, bl, bm, bn, bo, bp, f, bq, ap, z, br, bs, bt, bu int32
	var bv, A, bw, bx, by, bz, c, g, o, aq, bA, bB, bC, bD, bE, bF int32
	var bG, W, bH, h, bI, bJ, ar, as, at, B, C, bK, X, au, bL, av int32
	var bM, bN, bO, aw, bP, ax, D, E, bQ, bR, Y, bS, ay, bT, bU, az int32
	var aA, aB, aC, bV, bW, bX, bY, bZ, b0, F, b1, b2, b3, aD, b4, d int32
	var b5, aE, i, G, b6, b7, aF, aG, j, k, aH, aI, b8, H, b9, ca int32
	var cb, cc, cd, I, ce, cf, cg, ch, J, Z, aJ, aK, ci, cj, ck, cl int32
	var cm, cn, co, aL, cp, cq, cr, aa, ab, cs, aM, ct, cu, aN, cv, cw int32
	var cx, cy, cz, cA, cB, K, cC, cD, cE, aO, aP, cF, ac, cG, L, cH int32
	var ad, cI, cJ, aQ, N, O, ae, cK, af, cL, cM, cN, cO, cP, P, cQ int32
	var cR, cS, cT, Q, ag, aR, aS, cU, cV, cW, cX, cY, cZ, c0, aT, c1 int32
	var c2, c3, ah, ai, c4, aU, c5, c6, aV, c7, c8, c9, da, db, dc, dd int32
	var R, de, df, dg, aW, dh, aX, p, aj, ak, di, dj, S, dk, dl, dm int32
	var dn, do, dp, aY, dq, dr, al, T, ds, dt, du, dv, dw, dx, dy, am int32
	var dz, aZ, dA, dB, an, dC, dD, a0, dE, a1, a2, dF, dG, dH, dI, dJ int32
	var dK, a3, dL, dM, dN, dO, dP, a4, a5, a6, a7, a8, dQ, dR, ao, dS int32
	var dT, dU, q, r, s, t, u, v, dV, dW, dX, dY, dZ, d0, w, d1 int32
	var d2, d3 int32
	_ = dD
	l = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	x = l0
	U = l
	V = l
	e = l
	y = l
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	f = l
l:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(f == ap) != 0 {
		goto m
	}
	d = x
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	i = U
	G = V
p:
	b6 = m.G1
	b7 = m.G1
	if b7 != 0 {
		goto q
	}
	if G != 0 {
		a4 = d
		a5 = i
		a6 = G
		a7 = e
		a8 = y
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aF
	k = aG
	aH = base.B2i32(aF < aG)
s:
	if aH != 0 {
		goto t
	}
	aI = 1
u:
	if aI != 0 {
		goto v
	}
	L = i
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	N = L
	O = j
	ae = e
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	aX = N
A:
	p = aX
	aj = O
	ak = ae
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	S = d
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	a4 = S
	a5 = p
	a6 = aj
	a7 = ak
	a8 = k
r:
	dQ = m.G1
	if dQ == 0 {
		goto H
	}
	ao = a4
I:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = be
	U = bi
	V = bf
	e = bg
	y = bh
	goto j
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = v
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto l
m:
	z = 0
	br = m.G1
	if br == 2 {
		goto M
	}
	c = x
	g = 17354236
	o = z
	aq = z
N:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	W = z
P:
	bH = m.G1
	if bH != 0 {
		goto Q
	}
	h = base.B2i32(c == 0)
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	at = z
	B = o
	C = h
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
V:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(W == av) != 0 {
		goto W
	}
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	D = B
	E = C
b:
	bQ = m.G1
	if bQ == 0 {
		goto ab
	}
	Y = g
ac:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(W == 1) != 0 {
		goto ad
	}
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		q = x
		r = U
		s = V
		t = e
		u = y
		v = 0
		goto a
	}
	d = aD
	goto n
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = bw
	g = bx
	o = bz
	aq = by
	goto N
d:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aC
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aD = 0
	goto c
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	W = bG
	goto P
Q:
	h = aq
	goto R
S:
	if h != 0 {
		D = o
		E = h
		goto b
	}
	if c&3 != 0 {
		D = o
		E = h
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ&31 != 12 {
		D = o
		E = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	at = as
	B = ar
	C = as
	goto T
U:
	X = at
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == X {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if au != 0 {
		X = au
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5019(m, C, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		az = g
		aA = B
		aB = C
		aC = 0
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aw = c + 20
	if B&1 != 0 {
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bP
ai:
	aD = ax
	goto c
ah:
	ax = aw
	goto ai
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = bR
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5020(m, c, Y)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bT = m.G1
	if bT == ay {
		az = Y
		aA = D
		aB = E
		aC = ay
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aE
	G = base.B2i32(aE == 2)
	goto p
q:
	j = G
	k = y
	aH = e
	goto s
t:
	aI = b6
	goto u
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 1) != 0 {
		goto aj
	}
	ac = i
ak:
	cG = m.G1
	if cG == 0 {
		p = ac
		aj = j
		ak = e
		goto B
	}
	L = ac
	goto w
aj:
	H = 0
	b9 = m.G1
	if b9 == 2 {
		goto al
	}
	J = 17014971
	Z = H
	aJ = H
	aK = H
am:
	ci = m.G1
	if ci == 2 {
		goto an
	}
	aL = H
ao:
	cp = m.G1
	if cp == 0 {
		goto ap
	}
	aa = aJ
	ab = aK
aq:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(aL == aM) != 0 {
		goto ar
	}
	aN = J
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = 1
	cF = m.G1
	if cF == aP {
		q = d
		r = i
		s = j
		t = e
		u = k
		v = aP
		goto a
	}
	ac = aO
	goto ak
al:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	cf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = ce
	Z = cf
	aJ = ch
	aK = cg
	goto am
au:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aa
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aO = 0
	goto e
an:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aL = co
	goto ao
ap:
	cq = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	cr = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aa = cq
	ab = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	ct = Fn9412(m, aa, J, Z, ab)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto au
	}
	aN = ct
	goto as
at:
	aO = aN
	goto e
x:
	ad = L + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if cI&32 != 0 {
		goto av
	}
	aQ = ad
aw:
	N = aQ + j
	O = k - j
	ae = ad
	goto y
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	aQ = cJ
	goto aw
z:
	af = 0
	cL = m.G1
	if cL == 2 {
		goto ax
	}
	Q = N
	ag = O
	aR = af
	aS = af
ay:
	cU = m.G1
	if cU == 2 {
		goto az
	}
	aT = af
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	ah = aR
	ai = aS
aC:
	c4 = m.G1
	aU = 0
	if base.B2i32(c4 == aU)|base.B2i32(aT == aU) != 0 {
		goto aD
	}
	aV = Q
aE:
	c7 = m.G1
	if c7 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dh = m.G1
	if dh == 1 {
		q = d
		r = N
		s = O
		t = ae
		u = k
		v = 2
		goto a
	}
	aX = aW
	goto A
ax:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cQ
	ag = cR
	aR = cT
	aS = cS
	goto ay
aG:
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
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ah
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	aW = 0
	goto f
az:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aT = c0
	goto aA
aB:
	c2 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	c3 = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	ah = c2
	ai = c3
	goto aC
aD:
	m.StepsLeft = b - 1
	c5 = Fn9412(m, ah, Q, ag, ai)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aG
	}
	aV = c5
	goto aE
aF:
	aW = aV
	goto f
C:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = dj
	goto D
E:
	dl = m.G1
	if dl == 2 {
		goto aH
	}
	al = p
	T = S
aI:
	ds = m.G1
	if ds == 2 {
		goto aJ
	}
	am = 0
aK:
	dz = m.G1
	aZ = 0
	if base.B2i32(dz == aZ)|base.B2i32(am == aZ) != 0 {
		goto aL
	}
	an = T
aM:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(am == 1) != 0 {
		goto aN
	}
g:
	dO = m.G1
	if dO == 1 {
		q = S
		r = p
		s = aj
		t = ak
		u = k
		v = 3
		goto a
	}
	goto F
aH:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aY)))
	dr = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	al = dq
	T = dr
	goto aI
h:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = a2
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = al
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	goto g
aJ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	am = dy
	goto aK
aL:
	m.StepsLeft = b - 1
	dA = Fn4504(m, T)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		a1 = T
		a2 = 0
		goto h
	}
	an = dA
	goto aM
aN:
	m.StepsLeft = b - 1
	dD = Fn4536(m, al, an)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dE = m.G1
	if dE == a0 {
		a1 = an
		a2 = a0
		goto h
	}
	goto g
G:
	m.StepsLeft = b
	return p
H:
	dR = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = dR
	goto I
J:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 16797943, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		q = ao
		r = a5
		s = a6
		t = a7
		u = a8
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	i := m.StepsLeft
	f := m.M
	var o, q, a, p, b, c, r, s, t, u, v, w, x, D, y, z int32
	var h, A, B, g, d, e, j, k, C, l, n int32
	o = *(*int32)(unsafe.Add(f, uint32(l0)))
	q = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto f
	}
	if l4-l3 < 2 {
		goto g
	}
	a = o
	p = q
	b = l3
h:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = p + 1
	c = int32(*(*uint8)(unsafe.Add(f, uint32(p))))
	if c == 223 {
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(f, uint32(c<<1)+uint32(_consts[27]))))
	if v&1024 == 0 {
		goto d
	}
	if a&540672 == 0 {
		goto d
	}
	w = a | 262144
	if c == 73 {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(f, uint32(c)+uint32(_consts[28]))))
	g = D
	d = w
	e = b
a:
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(g)
	if d&32768 != 0 {
		goto k
	}
	j = d
l:
	k = e + 1
	C = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(C) {
		l = j
		n = k
		goto c
	}
	if 1 < l4-k {
		a = j
		p = C
		b = k
		goto h
	}
	l = j
	n = k
c:
	*(*int32)(unsafe.Add(f, uint32(l0))) = l
	m.StepsLeft = i
	return n - l3
f:
	l = o
	n = l3
	goto c
g:
	l = o
	n = l3
	goto c
i:
	if a&8192 != 0 {
		goto m
	}
	if a&524288 == 0 {
		goto n
	}
	t = 115
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(t)
	u = t
o:
	g = u
	d = a | 262144
	e = b + 1
	goto a
m:
	r = 83
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(r)
	if a&32768 != 0 {
		goto p
	}
	s = r
q:
	u = s
	goto o
p:
	s = 115
	goto q
n:
	g = 223
	d = a
	e = b
	goto a
d:
	y = c - 170
	if int32(1)<<(uint(y)%32)&67585 != 0 {
		goto r
	}
	z = 0
s:
	if z != 0 {
		goto b
	}
	if c == 131 {
		goto b
	}
	if v&64 == 0 {
		goto b
	}
	if a&8192 == 0 {
		goto b
	}
	h = a | 262144
	A = c - 154
	if uint32(A) <= 4 {
		goto t
	}
u:
	switch c - 253 {
	case 0:
		g = 73
		d = h
		e = b
		goto a
	case 1:
		goto e
	case 2:
		goto v
	default:
	}
	if c != 105 {
		goto e
	}
	if a&1048576 != 0 {
		goto w
	}
	B = 73
x:
	g = B
	d = h
	e = b
	goto a
j:
	if a&1048576 != 0 {
		goto y
	}
	x = 105
z:
	g = x
	d = w
	e = b
	goto a
y:
	x = -3
	goto z
t:
	if int32(1)<<(uint(A)%32)&21 == 0 {
		goto u
	}
	g = c - 16
	d = h
	e = b
	goto a
b:
	g = c
	d = a
	e = b
	goto a
r:
	z = base.B2i32(uint32(y) <= 16)
	goto s
v:
	g = 159
	d = h
	e = b
	goto a
e:
	g = c - 32
	d = h
	e = b
	goto a
w:
	B = -35
	goto x
k:
	j = d ^ 57344
	goto l
}
func Fn1832(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, av, aw, ax, ay, az, u, aA, aB, aC, l, O, P, aD, aE, aF int32
	var aG, aH, aI, aJ, h, aK, aL, Q, c, v, R, n, aM, aN, S, aO int32
	var T, U, aP, V, w, W, aQ, aR, aS, X, Y, d, i, e, aT, Z int32
	var aU, aa, x, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, y int32
	var z, A, o, ab, ac, a6, a7, a8, a9, ba, bb, bc, ad, bd, be, B int32
	var ae, C, D, bf, af, bg, bh, ag, bi, bj, bk, bl, bm, bn, bo, g int32
	var bp, bq, br, ah, bs, ai, bt, E, F, bu, bv, aj, bw, G, bx, ak int32
	var H, by, bz, p, bA, bB, bC, al, I, bD, J, bE, bF, bG, bH, bI int32
	var am, bJ, bK, j, an, bL, bM, bN, bO, bP, bQ, bR, K, bS, bT, ao int32
	var k, ap, bU, bV, aq, bW, bX, bY, bZ, L, b0, ar, b1, b2, as, at int32
	var b3, b4, b5, b6, b7, b8, au, b9, ca, cb, cc, cd, q, r, s, ce int32
	var cf, cg, ch, ci, cj, N, ck, cl, cm int32
	t = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	l = l0
	O = t
	P = t
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	h = t
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	d = l
	i = O
	e = P
i:
	aT = m.G1
	if i != 0 {
		goto j
	}
	Z = 1
k:
	if Z != 0 {
		goto l
	}
	ak = d
	H = i
m:
	by = m.G1
	if by == 0 {
		goto n
	}
	p = ak
o:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	al = p
	I = H
s:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(h == 3) != 0 {
		goto t
	}
u:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = aA
	O = aC
	P = aB
	goto e
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = s
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = e
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	m.StepsLeft = b
	return 0
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h = aJ
	goto g
h:
	aL = m.G0
	Q = 32
	c = aL - Q
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = v + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if aM&Q != 0 {
		goto w
	}
	S = R
x:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if U&16 == T {
		goto y
	}
	X = U
	Y = T
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	d = n
	i = X & 64
	e = c
	goto i
w:
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aN
	goto x
y:
	aP = m.G0
	V = 16
	w = aP - V
	m.G0 = w
	m.StepsLeft = b - 1
	W = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	aR = Fn10719(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + V
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	X = aS
	Y = base.B2i32(base.B2i32(aR != 0) != 0)
	goto z
j:
	Z = aT
	goto k
l:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(h == aa) != 0 {
		goto A
	}
	ai = i
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	F = ai
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	G = d
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	ak = G
	H = F
	goto m
A:
	x = 0
	aV = m.G1
	if aV == 2 {
		goto H
	}
	y = 1143
	z = e
	A = 1144
	o = e
	ab = x
	ac = x
I:
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	ad = x
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	C = ab
	D = ac
M:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(ad == af) != 0 {
		goto N
	}
	ag = o
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		q = d
		r = i
		s = 0
		goto a
	}
	ai = ah
	goto B
H:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = a0
	z = a1
	A = a2
	o = a3
	ab = a5
	ac = a4
	goto I
Q:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	ah = 0
	goto b
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ad = bc
	goto K
L:
	be = m.G0
	B = be - 16
	m.G0 = B
	m.StepsLeft = b - 1
	ae = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae
	C = ae
	D = B
	goto M
N:
	m.StepsLeft = b - 1
	bg = Fn5193(m, C, y, z, A, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto Q
	}
	ag = bg
	goto O
P:
	m.G0 = D + 16
	ah = ag
	goto b
C:
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E != 0 {
		al = d
		I = E
		goto s
	}
	F = E
	goto D
E:
	m.StepsLeft = b - 1
	bv = Fn1829(m, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		q = d
		r = F
		s = aj
		goto a
	}
	G = bv
	goto F
G:
	m.G0 = e + 32
	m.StepsLeft = b
	return G
n:
	bz = *(*int32)(unsafe.Add(a, _consts[29]))
	p = bz
	goto o
p:
	m.StepsLeft = b - 1
	Fn4979(m, p, 16802885, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		q = p
		r = H
		s = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = 0
	bE = m.G1
	if bE == 2 {
		goto R
	}
	j = I
	an = J
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	K = J
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
	k = an
	ap = J
W:
	bU = m.G1
	if bU == 0 {
		goto X
	}
Y:
	bV = m.G1
	aq = 0
	if base.B2i32(bV == aq)|base.B2i32(K == aq) != 0 {
		goto Z
	}
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	L = k
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(K == 1) != 0 {
		goto af
	}
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
ai:
	cc = m.G1
	if cc == 1 {
		q = al
		r = I
		s = 3
		goto a
	}
	goto u
R:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	bK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	j = bJ
	an = bK
	goto S
c:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = at
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	goto ai
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	K = bR
	goto U
V:
	bT = m.G0
	ao = bT - 16
	m.G0 = ao
	k = ao
	ap = base.B2i32(4294967287 < uint32(j-9))
	goto W
X:
	if ap != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5009(m, 16906436, k)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		as = k
		at = 0
		goto c
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	bZ = Fn5160(m)
	a = m.M
	b = m.StepsLeft
	L = bZ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5185(m, L, j)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b1 = m.G1
	if b1 == ar {
		as = L
		at = ar
		goto c
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1966(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ak, al, am, an, ao, p, ap, aq, ar, as, c, f, g, P, at int32
	var au, av, aw, ax, ay, az, h, aA, e, aB, aC, Q, R, i, B, d int32
	var aD, q, C, D, aE, S, aF, aG, T, aH, aI, U, E, F, V, r int32
	var j, W, X, aJ, Y, aK, aL, aM, aN, aO, G, aP, aQ, aR, s, H int32
	var Z, aS, aT, aU, aV, aW, aX, aY, I, aZ, a0, t, a1, aa, a2, a3 int32
	var u, a4, a5, J, a6, a7, ab, a8, a9, ac, ad, ae, ba, bb, bc, bd int32
	var be, bf, K, bg, bh, bi, af, ag, bj, L, bk, N, bl, k, l, n int32
	var bm, bn, bo, ah, ai, aj, bp, bq, O, br, bs, bt, v, w, x, y int32
	var z, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	_ = a7
	o = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	f = o
	g = o
	P = o
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	h = o
h:
	aA = m.G1
	if aA != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	i = f
	B = g
	d = e
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	D = B
n:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(h == S) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	T = D
r:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto s
	}
	U = c + 20
	if i&1 == 0 {
		goto t
	}
	F = U
u:
	V = *(*int32)(unsafe.Add(a, uint32(F)+88))
	r = V
	j = F
	W = V & -3
v:
	if W != 0 {
		goto w
	}
	X = 1
x:
	if X != 0 {
		goto y
	}
	N = r
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	k = N
	l = j
	n = d
b:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	ah = k
	ai = l
	aj = n
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	O = c
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	bt = m.G1
	if bt == 0 {
		goto J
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
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = ap
	f = as
	g = aq
	P = ar
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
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
	h = az
	goto h
i:
	e = P
	goto j
k:
	if e != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	if c&3 != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = f
		l = g
		n = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	i = Q
	B = R
	d = R
	goto l
m:
	q = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 19316564 {
		T = q
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto K
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, d, 19316564)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = D
		y = d
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = i
	j = T
	W = d
	goto v
t:
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	if E == 0 {
		ah = i
		ai = E
		aj = d
		goto E
	}
	F = E
	goto u
w:
	X = aH
	goto x
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	L = r
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	N = L
	goto z
L:
	Y = 0
	aK = m.G1
	if aK == 2 {
		goto P
	}
	s = j
	H = c
	Z = Y
Q:
	aS = m.G1
	if aS == 2 {
		goto R
	}
	I = Y
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	t = Z
U:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(I == aa) != 0 {
		goto V
	}
	u = s
W:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	J = t
Y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	a9 = m.G1
	if a9 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bj = m.G1
	if bj == ag {
		v = c
		w = r
		x = j
		y = d
		z = ag
		goto a
	}
	L = af
	goto M
P:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = aP
	H = aR
	Z = aQ
	goto Q
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	af = 0
	goto c
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto S
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	t = a0
	goto U
V:
	m.StepsLeft = b - 1
	a2 = Fn5549(m, t, s, 19316436)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = s
		ad = t
		ae = 0
		goto d
	}
	u = a2
	goto W
X:
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	J = a5
	goto Y
Z:
	m.StepsLeft = b - 1
	a7 = Fn10599(m, u, J, H)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a8 = m.G1
	if a8 == ab {
		ac = u
		ad = J
		ae = ab
		goto d
	}
	goto aa
ab:
	af = u
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = L
	goto O
A:
	m.StepsLeft = b
	return N
B:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16829034)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bq = *(*int32)(unsafe.Add(a, _consts[13]))
	O = bq
	goto G
H:
	m.StepsLeft = b - 1
	Fn4979(m, O, 16798008, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		v = O
		w = ah
		x = ai
		y = aj
		z = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2014(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, c, A, B, C int32
	var D, ag, ah, ai, aj, ak, al, am, t, an, n, o, d, u, E, ao int32
	var F, v, ap, h, p, i, e, aq, w, x, j, ar, G, as, at, au int32
	var av, aw, H, ax, ay, q, r, az, aA, aB, aC, aD, aE, aF, aG, I int32
	var aH, aI, J, aJ, aK, aL, aM, aN, aO, aP, K, aQ, aR, aS, L, aT int32
	var k, aU, N, O, P, s, aV, Q, y, aW, aX, R, aY, z, aZ, S int32
	var T, U, V, a0, a1, a2, a3, a4, a5, l, a6, a7, a8 int32
	var a9, ba, bb int64
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	A = f
	B = f
	C = f
	D = f
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	t = f
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = A
	p = B
	i = C
	e = D
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	x = h
	j = p
j:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(t == G) != 0 {
		goto k
	}
	k = x
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	N = i
n:
	O = k
	P = j
	s = N
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	y = O
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	z = y
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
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
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ab
	A = af
	B = ac
	C = ad
	D = ae
	goto d
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = V
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	t = am
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != o {
		goto u
	}
	v = n
v:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = v
	p = base.B2i32(ap != v)
	i = o
	e = n
	goto h
u:
	d = n
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 0 {
		goto x
	}
	F = d + 8
	if o != F {
		d = F
		goto w
	}
	v = o
	goto v
x:
	E = base.I32_ctz(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotl(int32(-2), E) & u
	ao = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	m.StepsLeft = b
	return ao + E<<12
i:
	if p != 0 {
		O = h
		P = p
		s = i
		goto o
	}
	if h == e {
		goto y
	}
	w = int32(uint32(h-e) >> 2)
z:
	x = w
	j = w << 3
	goto j
y:
	w = 8
	goto z
k:
	as = m.G1
	if as == 2 {
		goto A
	}
	q = e
	r = j
B:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto C
	}
	I = 0
D:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto E
	}
	J = q
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		S = x
		T = j
		U = i
		V = 0
		goto a
	}
	k = L
	goto l
A:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)+4))
	q = ax
	r = ay
	goto B
H:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	L = 0
	goto b
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto D
E:
	m.StepsLeft = b - 1
	aH = Fn5735(m, q, r, r)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto H
	}
	J = aH
	goto F
G:
	L = J
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k + j
	N = i - e + k
	goto n
p:
	Q = s + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	bb = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(s))) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967294
	y = Q
	goto q
r:
	m.StepsLeft = b - 1
	aX = Fn5715(m, 131072)
	a = m.M
	b = m.StepsLeft
	R = 1
	aY = m.G1
	if aY == R {
		S = y
		T = P
		U = s
		V = R
		goto a
	}
	z = aX
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	m.StepsLeft = b
	return z
}
func Fn2042(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ak, al, am, an, ao, p, ap, aq, ar, as, c, f, g, P, at int32
	var au, av, aw, ax, ay, az, h, aA, e, aB, aC, Q, R, i, B, d int32
	var aD, q, C, D, aE, S, aF, aG, T, aH, aI, U, E, F, V, r int32
	var j, W, X, aJ, Y, aK, aL, aM, aN, aO, G, aP, aQ, aR, s, H int32
	var Z, aS, aT, aU, aV, aW, aX, aY, I, aZ, a0, t, a1, aa, a2, a3 int32
	var u, a4, a5, J, a6, a7, ab, a8, a9, ac, ad, ae, ba, bb, bc, bd int32
	var be, bf, K, bg, bh, bi, af, ag, bj, L, bk, N, bl, k, l, n int32
	var bm, bn, bo, ah, ai, aj, bp, bq, O, br, bs, bt, v, w, x, y int32
	var z, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	_ = a7
	o = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	c = l0
	f = o
	g = o
	P = o
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	h = o
h:
	aA = m.G1
	if aA != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	i = f
	B = g
	d = e
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	D = B
n:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(h == S) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	T = D
r:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto s
	}
	U = c + 20
	if i&1 == 0 {
		goto t
	}
	F = U
u:
	V = *(*int32)(unsafe.Add(a, uint32(F)+368))
	r = V
	j = F
	W = V & -3
v:
	if W != 0 {
		goto w
	}
	X = 1
x:
	if X != 0 {
		goto y
	}
	N = r
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	k = N
	l = j
	n = d
b:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	ah = k
	ai = l
	aj = n
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	O = c
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	bt = m.G1
	if bt == 0 {
		goto J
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
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = ap
	f = as
	g = aq
	P = ar
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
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
	h = az
	goto h
i:
	e = P
	goto j
k:
	if e != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	if c&3 != 0 {
		k = f
		l = g
		n = e
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = f
		l = g
		n = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	i = Q
	B = R
	d = R
	goto l
m:
	q = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 19316692 {
		T = q
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto K
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, d, 19316692)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = D
		y = d
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = i
	j = T
	W = d
	goto v
t:
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	if E == 0 {
		ah = i
		ai = E
		aj = d
		goto E
	}
	F = E
	goto u
w:
	X = aH
	goto x
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	L = r
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	N = L
	goto z
L:
	Y = 0
	aK = m.G1
	if aK == 2 {
		goto P
	}
	s = j
	H = c
	Z = Y
Q:
	aS = m.G1
	if aS == 2 {
		goto R
	}
	I = Y
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	t = Z
U:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(I == aa) != 0 {
		goto V
	}
	u = s
W:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	J = t
Y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	a9 = m.G1
	if a9 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bj = m.G1
	if bj == ag {
		v = c
		w = r
		x = j
		y = d
		z = ag
		goto a
	}
	L = af
	goto M
P:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = aP
	H = aR
	Z = aQ
	goto Q
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ad
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	af = 0
	goto c
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto S
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	t = a0
	goto U
V:
	m.StepsLeft = b - 1
	a2 = Fn5549(m, t, s, 19316436)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ac = s
		ad = t
		ae = 0
		goto d
	}
	u = a2
	goto W
X:
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	J = a5
	goto Y
Z:
	m.StepsLeft = b - 1
	a7 = Fn10599(m, u, J, H)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a8 = m.G1
	if a8 == ab {
		ac = u
		ad = J
		ae = ab
		goto d
	}
	goto aa
ab:
	af = u
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(j)+368)) = L
	goto O
A:
	m.StepsLeft = b
	return N
B:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16828975)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bq = *(*int32)(unsafe.Add(a, _consts[13]))
	O = bq
	goto G
H:
	m.StepsLeft = b - 1
	Fn4979(m, O, 16797978, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		v = O
		w = ah
		x = ai
		y = aj
		z = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2084(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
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
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19316820 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5019(m, h, 19316820)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn4117(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn5020(m, i, 16833094)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16840189
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn9438(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn10504(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn4979(m, N, 16833067, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2085(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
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
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19316820 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5019(m, h, 19316820)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn4117(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn5020(m, i, 16833094)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16840189
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn9438(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn10504(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn4979(m, N, 16833067, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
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
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19316884 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5019(m, h, 19316884)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn4117(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn5020(m, i, 16874817)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16840189
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn9438(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn10504(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn4979(m, N, 16874705, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2110(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, at, au, av, aw, ax, B, ay, az, aA, c, n, T, aB, aC, aD int32
	var aE, aF, aG, aH, d, aI, g, aJ, aK, U, V, W, e, f, aL, C int32
	var X, aM, Y, aN, aO, aP, Z, aQ, aa, D, s, aR, aS, ab, aT, t int32
	var aU, u, aV, aW, aX, aY, aZ, v, a0, a1, a2, a3, w, E, F, G int32
	var a4, a5, a6, a7, a8, a9, ba, H, bb, bc, x, bd, ac, ad, be, bf int32
	var o, bg, bh, bi, bj, I, J, K, bk, bl, ae, bm, af, bn, ag, ah int32
	var ai, aj, ak, bo, bp, bq, br, bs, bt, y, bu, bv, bw, al, bx, L int32
	var by, h, p, q, bz, bA, bB, N, O, P, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, z, bK, bL, bM, bN, bO, bP, bQ, Q, bR, am, bS, bT, A int32
	var bU, bV, an, bW, ao, bX, ap, aq, bY, bZ, b0, b1, b2, ar, b3, b4 int32
	var b5, b6, b7, as, b8, R, b9, ca, cb, i, j, k, l, cc, cd, ce int32
	var cf, cg, ch, S, ci, cj, ck int32
	r = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	c = l0
	n = r
	T = r
h:
	aB = m.G1
	if aB == 2 {
		goto i
	}
	d = r
j:
	aI = m.G1
	if aI != 0 {
		goto k
	}
	g = base.B2i32(c == 0)
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	W = r
	e = n
	f = g
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
p:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(d == Y) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	s = c
v:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	t = s
x:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	L = t
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	h = L
	p = e
	q = f
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	N = h
	O = p
	P = q
E:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	R = N
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	az = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = ay
	n = aA
	T = az
	goto h
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = l
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	m.StepsLeft = b
	return 0
i:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	d = aH
	goto j
k:
	g = T
	goto l
m:
	if g != 0 {
		h = c
		p = n
		q = g
		goto b
	}
	if c&3 != 0 {
		h = c
		p = n
		q = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		h = c
		p = n
		q = g
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = U & -2
	W = V
	e = U
	f = V
	goto n
o:
	C = W
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 19316884 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if X != 0 {
		C = X
		goto K
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn5019(m, f, 19316884)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = c
		j = e
		k = f
		l = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Z = c + 20
	if e&1 != 0 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aQ
M:
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	if D == 0 {
		N = D
		O = e
		P = f
		goto E
	}
	s = D
	goto v
L:
	aa = Z
	goto M
w:
	m.StepsLeft = b - 1
	aS = Fn2265(m, s)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		i = s
		j = e
		k = f
		l = ab
		goto a
	}
	t = aS
	goto x
y:
	u = 0
	aV = m.G1
	if aV == 2 {
		goto N
	}
	w = t
	E = u
	F = u
	G = u
O:
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	H = u
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	x = w
S:
	bd = m.G1
	ac = 0
	if base.B2i32(bd == ac)|base.B2i32(H == ac) != 0 {
		goto T
	}
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	o = x
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	I = E
	J = F
	K = G
Y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(H == 1) != 0 {
		goto Z
	}
	af = o
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		i = t
		j = e
		k = f
		l = 2
		goto a
	}
	L = al
	goto z
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a0
	E = a3
	F = a1
	G = a2
	goto O
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ah
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	al = 0
	goto c
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	H = ba
	goto Q
R:
	if w != 0 {
		o = w
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	x = bc
	goto S
T:
	ad = 0
	m.StepsLeft = b - 1
	Fn4979(m, x, 16846331, ad)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		ag = x
		ah = E
		ai = F
		aj = G
		ak = ad
		goto d
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	bi = Fn12614(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	I = bi
	J = bj
	K = bh
	goto Y
Z:
	m.StepsLeft = b - 1
	bl = Fn9412(m, K, o, I, J)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		ag = o
		ah = I
		ai = J
		aj = K
		ak = ae
		goto d
	}
	af = bl
	goto aa
ab:
	al = af
	goto c
A:
	m.StepsLeft = b
	return L
B:
	m.StepsLeft = b - 1
	Fn5020(m, h, 16874817)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		i = h
		j = p
		k = q
		l = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bD = m.G1
	if bD == 2 {
		goto ac
	}
	z = 16840189
ad:
	bK = m.G1
	if bK == 2 {
		goto ae
	}
	Q = 0
af:
	bR = m.G1
	am = 0
	if base.B2i32(bR == am)|base.B2i32(Q == am) != 0 {
		goto ag
	}
	A = z
ah:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
	ao = A
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		i = N
		j = O
		k = P
		l = 4
		goto a
	}
	R = as
	goto G
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	z = bJ
	goto ad
f:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aq
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + ar
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ap
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + ar
	as = 0
	goto e
ae:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	Q = bQ
	goto af
ag:
	m.StepsLeft = b - 1
	bS = Fn9438(m, z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ap = z
		aq = 0
		goto f
	}
	A = bS
	goto ah
ai:
	m.StepsLeft = b - 1
	bV = Fn10504(m, A)
	a = m.M
	b = m.StepsLeft
	an = 1
	bW = m.G1
	if bW == an {
		ap = A
		aq = an
		goto f
	}
	ao = bV
	goto aj
ak:
	as = ao
	goto e
H:
	m.StepsLeft = b - 1
	Fn4979(m, R, 16874705, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		i = R
		j = O
		k = P
		l = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2113(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, y, au, av, aw, c, j, P, ax, ay, az int32
	var aA, aB, aC, aD, e, aE, f, aF, aG, Q, R, S, g, h, aH, z int32
	var T, aI, U, aJ, aK, aL, V, aM, W, A, B, X, t, aN, C, aO int32
	var aP, aQ, aR, aS, D, aT, aU, aV, k, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, aa, a3, ab, a4, u, v, a5, ac, E, a6, a7, d, a8, F int32
	var ad, a9, ae, af, ba, bb, bc, bd, be, bf, G, bg, bh, bi, ag, ah int32
	var bj, H, bk, i, l, n, bl, bm, bn, I, J, K, bo, bp, bq, br int32
	var bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, bC, L, bD, ai, bE int32
	var bF, x, bG, bH, aj, bI, ak, bJ, al, am, bK, bL, bM, bN, bO, an int32
	var bP, bQ, bR, bS, bT, ao, bU, N, bV, bW, bX, o, p, q, r, bY int32
	var bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	j = s
	P = s
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	e = s
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	S = s
	g = j
	h = f
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
o:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto p
	}
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	t = c
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	H = t
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	i = H
	l = g
	n = h
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	I = i
	J = l
	K = n
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	N = I
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	bX = m.G1
	if bX == 0 {
		goto G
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
	y = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = au
	j = aw
	P = av
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = r
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = o
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = p
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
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
	e = aD
	goto i
j:
	f = P
	goto k
l:
	if f != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		i = c
		l = j
		n = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = Q & -2
	S = R
	g = Q
	h = R
	goto m
n:
	z = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19316884 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if T != 0 {
		z = T
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn5019(m, h, 19316884)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = c
		p = g
		q = h
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = c + 20
	if g&1 != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aM
J:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	if A == 0 {
		I = A
		J = g
		K = h
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if 0 <= B+1073741824 {
		goto K
	}
	t = B
	goto u
I:
	W = V
	goto J
K:
	X = 1
	m.StepsLeft = b
	return B<<(uint(X)%32) | X
v:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto L
	}
	k = t
	Y = C
	Z = C
M:
	aW = m.G1
	if aW == 2 {
		goto N
	}
	aa = C
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	u = Y
	v = Z
Q:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	d = u
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bj = m.G1
	if bj == ah {
		o = t
		p = g
		q = h
		r = ah
		goto a
	}
	H = ag
	goto w
L:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	k = aT
	Y = aU
	Z = aV
	goto M
U:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	ag = 0
	goto c
N:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = a2
	goto O
P:
	ab = k >> 31
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	u = a4
	v = ab ^ k - ab
	goto Q
R:
	E = 1
	m.StepsLeft = b - 1
	a6 = Fn4117(m, u, E, E)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == E {
		goto U
	}
	d = a6
	goto S
T:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = v
	ae = F
	af = 1
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = af
	if k < 0 {
		goto X
	}
Y:
	ag = d
	goto c
V:
	ad = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	ae = ad
	af = v
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae & -8193
	goto Y
x:
	m.StepsLeft = b
	return H
y:
	m.StepsLeft = b - 1
	Fn5020(m, i, 16874817)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = l
		q = n
		r = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bp = m.G1
	if bp == 2 {
		goto Z
	}
	w = 16840189
aa:
	bw = m.G1
	if bw == 2 {
		goto ab
	}
	L = 0
ac:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(L == ai) != 0 {
		goto ad
	}
	x = w
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	ak = x
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		o = I
		p = J
		q = K
		r = 3
		goto a
	}
	N = ao
	goto D
Z:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	w = bv
	goto aa
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = am
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + an
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = al
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + an
	ao = 0
	goto d
ab:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	L = bC
	goto ac
ad:
	m.StepsLeft = b - 1
	bE = Fn9438(m, w)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		al = w
		am = 0
		goto e
	}
	x = bE
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn10504(m, x)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bI = m.G1
	if bI == aj {
		al = x
		am = aj
		goto e
	}
	ak = bH
	goto ag
ah:
	ao = ak
	goto d
E:
	m.StepsLeft = b - 1
	Fn4979(m, N, 16874705, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = N
		p = J
		q = K
		r = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2326(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, e int32
	var w, x, y, z, A, B, C, al, am, an, ao, ap, aq, ar, D, as int32
	var E, p, F, at, q, G, H, I, J, i, g, h, K, L, j, au int32
	var av, r, N, O, P, s, k, l, n, t, aw, Q, R, u, ax, S int32
	var ay, az, aA, T, U, o, aB, V, v, aC, W, aD, X, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, f, aM, aN, aO int32
	var aP int64
	c = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	e = l0
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
c:
	al = m.G1
	if al == 2 {
		goto d
	}
	D = c
e:
	as = m.G1
	if as == 0 {
		goto f
	}
	p = x
	F = C
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	G = p
	H = y
	I = z
i:
	J = w
	i = G
	g = H
	h = I
	K = A
	L = B
	j = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if au == 0 {
		goto k
	}
	k = J
	l = h
	n = K
	t = L
l:
	aw = m.G1
	if aw|t == 0 {
		goto m
	}
	u = t
n:
	ax = m.G1
	S = 0
	if base.B2i32(ax == S)|base.B2i32(D == S) != 0 {
		goto o
	}
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	T = j
r:
	U = u
	o = T
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
u:
	W = l
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 32
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = ad
	w = ak
	x = ae
	y = af
	z = ag
	A = ah
	B = ai
	C = aj
	goto c
x:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 32
	m.StepsLeft = b
	return 0
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	D = ar
	goto e
f:
	E = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	p = base.B2i32(0 < E)
	F = E
	goto g
h:
	if p != 0 {
		q = 0
		G = q
		H = q
		I = q
		goto i
	}
	W = 0
	goto v
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)+100))
	r = av + i
	N = r + 16
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if O&4 == 0 {
		s = h
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(r)))
	if 1 < uint64(aP) {
		s = h
		goto a
	}
	if 30 < uint32(g) {
		goto y
	}
	P = int32(1) << (uint(g) % 32)
z:
	s = h | P
a:
	k = N
	l = s
	n = r
	t = O & 36864
	goto l
y:
	P = -2147483648
	goto z
m:
	Q = *(*int32)(unsafe.Add(a, uint32(n+24)))
	R = base.B2i32(Q == 0)
	if Q == 0 {
		U = R
		o = j
		goto s
	}
	u = R
	goto n
o:
	m.StepsLeft = b - 1
	Fn2327(m, n)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto x
	}
	goto p
q:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = aA
	goto r
t:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(V)
	v = g + V
	aC = base.B2i32(v < base.I32_extend16_s(o))
	if v < base.I32_extend16_s(o) {
		J = k
		i = i + 40
		g = v
		h = l
		K = aC
		L = U
		j = o
		goto j
	}
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(e)+220))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if aE&(W^X)^X != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return 0
A:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+152)) = uint8(aF)
	goto B
}
func Fn2328(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, b, z, A, r int32
	var i, ag, ah, ai, aj, ak, al, am, s, an, B, d, j, ao, ap, e int32
	var k, aq, t, ar, C, D, E, l, n, as, F, G, at, au, u, av int32
	var H, aw, ax, ay, az, I, aA, J, K, o, p, v, w, aB, aC, aD int32
	var q, L, N, x, aE, O, aF, aG, aH, y, aI, aJ, P, Q, aK, R int32
	var S, T, U, V, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT int32
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	b = l0
	z = f
	A = f
	r = f
	i = f
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	s = f
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	d = z
	j = A
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	e = j
	k = r
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	l = k
	n = i
l:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(s == F) != 0 {
		goto m
	}
	u = d
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	J = u
	K = e
p:
	o = J
	p = K
	v = l
	w = n
a:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	q = o
	L = p
	N = v
	x = w
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	P = x
v:
	Q = P
w:
	aK = m.G1
	if aK == 0 {
		goto x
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
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ab
	z = af
	A = ac
	r = ad
	i = ae
	goto d
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = V
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = U
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = c
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	s = am
	goto f
g:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = B
	j = base.B2i32(B&18 == 0)
	goto h
i:
	if j != 0 {
		q = d
		L = j
		N = r
		x = i
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ap
	k = base.B2i32(d&1024 == 0)
	goto j
k:
	if k != 0 {
		o = d
		p = e
		v = k
		w = i
		goto a
	}
	t = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ar + e
	if C <= t {
		goto y
	}
	E = C
z:
	l = E
	n = t
	goto l
y:
	D = 1
	if d&16 == 0 {
		o = d
		p = e
		v = D
		w = t
		goto a
	}
	E = D
	goto z
m:
	G = 1
	m.StepsLeft = c - 1
	at = Fn2255(m, b, l, G)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == G {
		R = d
		S = e
		T = l
		U = n
		V = 0
		goto b
	}
	u = at
	goto n
o:
	if u != 0 {
		Q = n
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto A
	}
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = ay + az
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	J = aA & -1537
	K = I
	goto p
A:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, aw+ax, int32(0), H)
	goto B
q:
	aC = o | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aC)
	if p != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.StepsLeft = c
		return aD
	}
	m.StepsLeft = c
	return 0
s:
	O = 514
	if q&O != O {
		goto C
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aF == 1 {
		aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.StepsLeft = c
		return aG
	}
C:
	if q&1 == 0 {
		goto t
	}
	m.StepsLeft = c
	return 0
u:
	y = 1
	m.StepsLeft = c - 1
	aI = Fn2203(m, b, y)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == y {
		R = q
		S = L
		T = N
		U = x
		V = y
		goto b
	}
	P = aI
	goto v
x:
	m.StepsLeft = c
	return Q
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, d, A, B int32
	var C, Q, R, aE, aF, aG, aH, aI, aJ, aK, k, aL, S, l, n, aM int32
	var T, aN, U, aO, aP, o, aQ, aR, V, D, aS, aT, W, E, p, aU int32
	var q, g, aV, X, Y, aW, Z, r, s, aX, aa, aY, aZ, a0, a1, a2 int32
	var t, a3, a4, a5, a6, ab, h, F, ac, a7, a8, a9, ba, bb, bc, bd int32
	var u, c, ad, be, v, bf, ae, bg, bh, i, bi, bj, af, bk, G, bl int32
	var ag, bm, bn, j, bo, ah, bp, ai, bq, br, bs, bt, aj, bu, bv, bw int32
	var H, bx, by, w, bz, ak, bA, I, J, bB, bC, bD, bE, bF, bG, x int32
	var bH, bI, bJ, y, al, bK, am, bL, bM, an, K, ao, bN, ap, L, bO int32
	var aq, bP, bQ, ar, as, bR, N, O, P, bS, bT, bU, bV, bW, bX, f int32
	var bY, bZ, b0 int32
	z = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	A = l1
	B = l2
	C = l3
	Q = z
	R = z
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	k = z
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	l = Q
	n = R
k:
	aM = m.G1
	if n != 0 {
		goto l
	}
	T = 1
m:
	if T != 0 {
		goto n
	}
	D = l
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	E = D
	p = n
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	r = E
	s = p
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	am = r
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	an = am
w:
	K = an
	ao = s
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	L = K
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ar = L
B:
	as = ar
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ay
	A = aD
	B = az
	C = aA
	Q = aB
	R = aC
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = P
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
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
	k = aK
	goto i
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = S
	n = base.B2i32(uint32(S) < 3)
	goto k
l:
	T = aM
	goto m
n:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(k == U) != 0 {
		goto E
	}
	o = l
F:
	aQ = m.G1
	if aQ != 0 {
		goto G
	}
	if o != 0 {
		as = o
		goto C
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = aR
H:
	D = V
	goto o
E:
	m.StepsLeft = b - 1
	aO = Fn2439(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		N = l
		O = n
		P = 0
		goto b
	}
	o = aO
	goto F
G:
	V = o
	goto H
p:
	if D&255 == 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
		W = *(*int32)(unsafe.Add(a, uint32(aT)+8))
		E = W
		p = base.B2i32(W == 0)
		goto q
	}
	m.StepsLeft = b
	return 4
r:
	if p == 0 {
		goto I
	}
	Y = p
J:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Z = aW & -33
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(Z)
	K = Z
	ao = Y
	goto x
e:
	r = g
	s = q
	goto s
I:
	q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	g = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != g {
		goto L
	}
M:
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if X != 0 {
		g = X
		goto K
	}
	Y = q
	goto J
L:
	if q == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if aV == q {
		goto e
	}
	goto M
t:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto N
	}
	ab = r
	h = s
	F = d
	ac = aa
O:
	a7 = m.G1
	if a7 == 2 {
		goto P
	}
	u = aa
Q:
	c = ab
	ad = ac
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = m.G1
	if be != 0 {
		goto S
	}
	v = base.B2i32(c == F)
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	i = v
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
	G = i
X:
	bl = m.G1
	ag = 0
	if base.B2i32(bl == ag)|base.B2i32(u == ag) != 0 {
		goto Y
	}
	j = G
Z:
	bo = m.G1
	if j != 0 {
		goto aa
	}
	ah = 1
ab:
	if ah != 0 {
		goto ac
	}
ad:
	bu = m.G1
	if bu == 0 {
		goto ae
	}
	H = j
af:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(u == 2) != 0 {
		goto ag
	}
ah:
	w = H
c:
	bz = m.G1
	if bz == 0 {
		goto ai
	}
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = 1
	bK = m.G1
	if bK == al {
		N = r
		O = s
		P = al
		goto b
	}
	am = y
	goto u
N:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = a3
	h = a6
	F = a4
	ac = a5
	goto O
d:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = J
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	y = 0
	goto a
P:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	u = bd
	goto Q
S:
	v = ad
	goto T
U:
	if v != 0 {
		w = v
		goto c
	}
	if h != 0 {
		goto al
	}
am:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = bh
	goto V
al:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bg = base.B2i32(ae != h)
	if ae != h {
		w = bg
		goto c
	}
	goto am
W:
	switch i {
	case 0, 2:
	default:
		H = i
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj&64 != 0 {
		goto an
	}
	af = base.B2i32(i != 2)
	if af == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
ap:
	G = af
	goto X
an:
	y = 2835
	goto a
ao:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bk)
	goto ap
Y:
	m.StepsLeft = b - 1
	bm = Fn2631(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		I = G
		J = 0
		goto d
	}
	j = bm
	goto Z
aa:
	ah = bo
	goto ab
ac:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(u == 1) != 0 {
		goto aq
	}
ar:
	br = m.G1
	if br == 0 {
		goto as
	}
	goto ad
aq:
	m.StepsLeft = b - 1
	Fn2632(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bq = m.G1
	if bq == ai {
		I = j
		J = ai
		goto d
	}
	goto ar
as:
	bs = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aj = bt & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aj)
	w = aj
	goto c
ae:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bw = bv & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bw)
	y = j
	goto a
ag:
	m.StepsLeft = b - 1
	Fn2632(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		I = H
		J = 2
		goto d
	}
	goto ah
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak != 0 {
		c = ak
		ad = w
		goto R
	}
	goto aj
ak:
	y = 0
	goto a
v:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	an = bM
	goto w
y:
	ap = K & 1
	if ap != 0 {
		L = ap
		goto z
	}
	m.StepsLeft = b
	return 8
A:
	aq = 1
	m.StepsLeft = b - 1
	bP = Fn2436(m, d, A, B, C, aq)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aq {
		N = L
		O = ao
		P = 2
		goto b
	}
	ar = bP
	goto B
D:
	m.StepsLeft = b
	return as
}
func Fn2550(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, K, L, N, O, r, P, Q, R, c, x, y, S, T, U int32
	var V, W, X, Y, e, Z, aa, ab, h, f, ac, ad, g, ae, z, af int32
	var ag, s, ah, t, A, ai, u, aj, B, C, D, d, ak, i, al, am int32
	var j, an, ao, k, ap, aq, E, ar, v, as, at, au, av, aw, F, G int32
	var H, ax, ay, l, az, aA, I, aB, aC, aD, n, o, p, aE, aF, aG int32
	var aH, aI, aJ, w, aK, aL, aM int32
	_, _ = at, av
	q = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	x = q
	y = q
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	e = q
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	h = x
	f = y
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	g = h
j:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(e == z) != 0 {
		goto k
	}
	s = f
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	B = g
	C = s
n:
	D = B
	d = C
o:
	ak = m.G1
	if ak != 0 {
		goto p
	}
	i = base.B2i32(d == 0)
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	j = i
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	k = j
u:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	v = k
w:
	as = m.G1
	if as == 0 {
		goto x
	}
	G = v
y:
	H = G
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	l = H
B:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	I = l
E:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	aD = m.G1
	if aD == 0 {
		goto H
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
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = P
	x = R
	y = Q
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = p
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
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
	e = Y
	goto f
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = base.B2i32(ab == 0)
	f = aa
	goto h
i:
	if h != 0 {
		D = h
		d = f
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, _consts[32]))
	g = ad
	goto j
k:
	m.StepsLeft = b - 1
	af = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		n = g
		o = f
		p = 0
		goto a
	}
	s = af
	goto l
m:
	if s < 0 {
		goto I
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ai)
	u = g
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = u
	C = aj
	goto n
I:
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	A = base.B2i32(t == 44)
	if t == 44 {
		u = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	u = A
	goto b
p:
	i = D
	goto q
r:
	if i != 0 {
		I = i
		goto E
	}
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	j = base.B2i32(am == 0)
	goto s
t:
	if j != 0 {
		H = j
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
	k = ao
	goto u
v:
	m.StepsLeft = b - 1
	aq = m.T0[k].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	ar = m.G1
	if ar == E {
		n = k
		o = d
		p = E
		goto a
	}
	v = aq
	goto w
x:
	at = 20091080
	au = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = au - v
	av = 20091116
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	F = aw - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = F
	G = F
	goto y
A:
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	l = ay
	goto B
C:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		n = l
		o = d
		p = 2
		goto a
	}
	goto D
F:
	m.StepsLeft = b - 1
	Fn2530(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		n = I
		o = d
		p = 3
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return 0
}
func Fn2573(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, F, c, a, G, H, I, J, K, L, N, O, x, d, y, z int32
	var A, B, e, P, Q, R, C, D, E int32
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	g = f & 255
	if 0 <= f {
		c = g
		a = l1
	} else {
		h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
		i = g<<7&16256 | h&127
		if 0 <= h {
			c = i
			a = l1 + 1
		} else {
			j = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
			k = j&127 | i<<7
			if 0 <= j {
				c = k
				a = l1 + 2
			} else {
				l = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
				n = l&127 | k<<7
				if 0 <= l {
					c = n
					a = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+4)))
					p = o&127 | n<<7
					if 0 <= o {
						c = p
						a = l1 + 4
					} else {
						q = int32(*(*int8)(unsafe.Add(b, uint32(l1)+5)))
						r = q&127 | p<<7
						if 0 <= q {
							c = r
							a = l1 + 5
						} else {
							s = int32(*(*int8)(unsafe.Add(b, uint32(l1)+6)))
							t = s&127 | r<<7
							if 0 <= s {
								c = t
								a = l1 + 6
							} else {
								u = int32(*(*int8)(unsafe.Add(b, uint32(l1)+7)))
								v = 7
								w = u&127 | t<<(uint(v)%32)
								if 0 <= u {
									c = w
									a = l1 + v
								} else {
									F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
									c = F&127 | w<<7
									a = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if 0 <= G {
		d = a + 2
	} else {
		H = int32(*(*int8)(unsafe.Add(b, uint32(a)+2)))
		if 0 <= H {
			d = a + 3
		} else {
			I = int32(*(*int8)(unsafe.Add(b, uint32(a)+3)))
			if 0 <= I {
				d = a + 4
			} else {
				J = int32(*(*int8)(unsafe.Add(b, uint32(a)+4)))
				if 0 <= J {
					d = a + 5
				} else {
					K = int32(*(*int8)(unsafe.Add(b, uint32(a)+5)))
					if 0 <= K {
						d = a + 6
					} else {
						L = int32(*(*int8)(unsafe.Add(b, uint32(a)+6)))
						if 0 <= L {
							d = a + 7
						} else {
							N = int32(*(*int8)(unsafe.Add(b, uint32(a)+7)))
							if 0 <= N {
								d = a + 8
							} else {
								O = int32(*(*int8)(unsafe.Add(b, uint32(a)+8)))
								if O < 0 {
									x = 10
								} else {
									x = 9
								}
								d = a + x
							}
						}
					}
				}
			}
		}
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if uint32(c) <= uint32(y) {
		z = 4
		A = c - l1 + d
		if uint32(A) <= uint32(z) {
			B = z
		} else {
			B = A
		}
		E = B
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
		P = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(b, uint32(P)+40))
		R = base.I32_rem_u_s(c-e, Q-4)
		C = e + R
		if uint32(y) < uint32(C) {
			D = e
		} else {
			D = C
		}
		E = d - l1 + D + 4
	}
	return E & 65535
}
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ao, ap, aq, ar, as, f, at, au, av, aw, ax, e, o, p, R int32
	var S, ay, az, aA, aB, aC, aD, aE, q, aF, T, g, F, aG, aH, U int32
	var aI, r, d, aJ, s, V, t, G, aK, W, u, aL, aM, aN, aO, aP int32
	var v, aQ, aR, aS, aT, X, h, H, Y, aU, aV, aW, aX, aY, aZ, a0 int32
	var w, c, Z, a1, x, a2, aa, a3, a4, i, a5, a6, ab, a7, I, a8 int32
	var ac, a9, ba, j, bb, ad, bc, ae, bd, be, bf, bg, af, bh, bi, bj int32
	var J, bk, bl, y, bm, ag, bn, K, L, bo, bp, bq, br, bs, bt, z int32
	var bu, bv, bw, A, bx, B, by, ah, N, C, bz, bA, D, bB, bC, ai int32
	var bD, k, bE, bF, bG, bH, bI, aj, bJ, bK, bL, ak, al, am, bM, bN int32
	var an, l, bO, O, P, Q, bP, bQ, bR, bS, bT, bU, n, bV, bW, bX int32
	E = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	e = l0
	o = l1
	p = l2
	R = E
	S = E
i:
	ay = m.G1
	if ay == 2 {
		goto j
	}
	q = E
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	g = R
	F = S
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	r = e
	d = F
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	t = r
	G = g
q:
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(q == W) != 0 {
		goto r
	}
	B = G
s:
	by = m.G1
	if B != 0 {
		goto t
	}
	ah = 1
u:
	if ah == 0 {
		l = B
		goto a
	}
	N = t
	C = B
f:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	D = N
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	k = C
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	aj = k
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
E:
	l = aj
a:
	bO = m.G1
	if bO == 0 {
		goto F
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
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = at
	o = au
	p = av
	R = ax
	S = aw
	goto i
c:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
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
	q = aE
	goto k
l:
	T = 0
	g = T
	F = base.B2i32(e == T)
	goto m
n:
	if F != 0 {
		l = g
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH != 2 {
		l = g
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aI
	r = base.B2i32(o != 2)
	d = U
	goto o
p:
	if r != 0 {
		N = r
		C = g
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = base.B2i32(s == 0)
	if s == 0 {
		N = s
		C = V
		goto f
	}
	t = s
	G = V
	goto q
r:
	u = 0
	aL = m.G1
	if aL == 2 {
		goto G
	}
	X = t
	h = u
	H = u
	Y = u
H:
	aU = m.G1
	if aU == 2 {
		goto I
	}
	w = u
J:
	c = X
	Z = Y
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if a1 != 0 {
		goto L
	}
	x = base.B2i32(c == H)
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	i = x
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	I = i
Q:
	a8 = m.G1
	ac = 0
	if base.B2i32(a8 == ac)|base.B2i32(w == ac) != 0 {
		goto R
	}
	j = I
S:
	bb = m.G1
	if j != 0 {
		goto T
	}
	ad = 1
U:
	if ad != 0 {
		goto V
	}
W:
	bh = m.G1
	if bh == 0 {
		goto X
	}
	J = j
Y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(w == 2) != 0 {
		goto Z
	}
aa:
	y = J
d:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
ac:
	bn = m.G1
	if bn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bx = m.G1
	if bx == 1 {
		O = t
		P = G
		Q = 0
		goto c
	}
	B = A
	goto s
G:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = aQ
	h = aT
	H = aR
	Y = aS
	goto H
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	A = 0
	goto b
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	w = a0
	goto J
L:
	x = Z
	goto M
N:
	if x != 0 {
		y = x
		goto d
	}
	if h != 0 {
		goto ae
	}
af:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = a4
	goto O
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a3 = base.B2i32(aa != h)
	if aa != h {
		y = a3
		goto d
	}
	goto af
P:
	switch i {
	case 0, 2:
	default:
		J = i
		goto Y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a6&64 != 0 {
		goto ag
	}
	ab = base.B2i32(i != 2)
	if ab == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
ai:
	I = ab
	goto Q
ag:
	A = 2835
	goto b
ah:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a7)
	goto ai
R:
	m.StepsLeft = b - 1
	a9 = Fn2631(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		K = I
		L = 0
		goto e
	}
	j = a9
	goto S
T:
	ad = bb
	goto U
V:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(w == 1) != 0 {
		goto aj
	}
ak:
	be = m.G1
	if be == 0 {
		goto al
	}
	goto W
aj:
	m.StepsLeft = b - 1
	Fn2632(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bd = m.G1
	if bd == ae {
		K = j
		L = ae
		goto e
	}
	goto ak
al:
	bf = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = bg & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(af)
	y = af
	goto d
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bj = bi & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bj)
	A = j
	goto b
Z:
	m.StepsLeft = b - 1
	Fn2632(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		K = J
		L = 2
		goto e
	}
	goto aa
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ag != 0 {
		c = ag
		Z = y
		goto K
	}
	goto ac
ad:
	A = 0
	goto b
t:
	ah = by
	goto u
v:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bA
	goto w
x:
	m.StepsLeft = b - 1
	bC = Fn2606(m, D, o, p)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bD = m.G1
	if bD == ai {
		O = D
		P = C
		Q = ai
		goto c
	}
	k = bC
	goto y
z:
	if k != 0 {
		l = k
		goto a
	}
	if 0 <= p {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bF&16 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
g:
	goto A
B:
	m.StepsLeft = b - 1
	bH = Fn2281(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		O = D
		P = k
		Q = 2
		goto c
	}
	aj = bH
	goto C
D:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(bL)+28))
	al = 16711935
	am = base.I32_rotr(ak&al, int32(8)) | base.I32_rotr(ak, int32(24))&al
	if am != 0 {
		goto am
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	an = bN
an:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = an
	goto E
am:
	an = am
	goto an
F:
	m.StepsLeft = b
	return l
}
func Fn2687(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, C, D, E, F, G, g, H, I, J, K, d, v, h, w, L int32
	var N, O, P, Q, R, S, i, T, U, V, n, e, W, x, y, o int32
	var X, z, Y, p, Z, aa, A, ab, b, ac, q, ad, ae, af, ag, ah int32
	var ai, j, aj, ak, al, B, r, am, k, an, ao, ap, s, t, u, aq int32
	var ar, as, at, au, av, l, aw, ax, ay int32
	f = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	d = l0
	v = f
	h = f
	w = f
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = f
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	n = v
	e = w
i:
	W = m.G1
	if W|n == 0 {
		goto j
	}
	o = n
k:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(i == z) != 0 {
		goto l
	}
m:
	p = o
n:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	b = p
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	q = h
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	j = q
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	B = j
v:
	r = B
b:
	am = m.G1
	if am == 0 {
		goto w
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
	d = H
	v = K
	h = I
	w = J
	goto e
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = c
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
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	n = V & 144
	e = U
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = base.B2i32(x == 0)
	if x == 0 {
		p = y
		goto n
	}
	o = y
	goto k
l:
	m.StepsLeft = c - 1
	Fn2327(m, d)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		s = o
		t = h
		u = 0
		goto a
	}
	goto m
o:
	m.StepsLeft = c - 1
	aa = Fn2210(m, e, 32)
	a = m.M
	c = m.StepsLeft
	A = 1
	ab = m.G1
	if ab == A {
		s = p
		t = h
		u = A
		goto a
	}
	b = aa
	goto p
q:
	if b != 0 {
		q = base.B2i32(e == 0)
		goto r
	}
	m.StepsLeft = c
	return 7
s:
	if q != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+384))
	if uint32(ae) <= uint32(b) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(af) <= uint32(b) {
		r = 128
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(b) < uint32(ag)) {
		ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
		r = ah
		goto b
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	j = ai
	goto t
u:
	m.StepsLeft = c - 1
	ak = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		s = b
		t = j
		u = 2
		goto a
	}
	B = ak
	goto v
w:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1401
	ao = 4112
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	ap = int32(uint32(r+1048544) >> 4)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(ap)
	m.StepsLeft = c
	return k
}
func Fn2839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, A, B, C, D, n, E, F, G, c, o, p, H, I, J int32
	var K, L, N, O, e, P, t, Q, R, u, d, f, S, T, U, V int32
	var W, X, Y, Z, v, aa, ab, ac, ad, g, ae, af, h, ag, ah, ai int32
	var q, aj, ak, al, am, an, w, x, y, ao, ap, r, aq, ar, as, i int32
	var j, k, at, au, av, aw, ax, ay, s, az, aA, aB int32
	_, _ = ak, am
	l = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	o = l
	p = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	e = l
f:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(e == t) != 0 {
		goto g
	}
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	d = o
	f = p
j:
	S = m.G1
	if S == 0 {
		goto k
	}
l:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
b:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	g = d
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	h = g
s:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	q = h
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	x = q
w:
	y = x
x:
	ao = m.G1
	if ao == 0 {
		goto y
	}
	r = y
z:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	as = m.G1
	if as == 0 {
		goto C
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
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = E
	o = G
	p = F
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	e = O
	goto f
g:
	m.StepsLeft = b - 1
	Fn2840(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		i = o
		j = p
		k = 0
		goto a
	}
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = u
	f = base.B2i32(u == 0)
	goto j
k:
	if f != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(T) <= uint32(c) {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(U) <= uint32(c) {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(W)) {
		X = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = X
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return 0
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if Y == 0 {
		goto b
	}
	goto l
E:
	V = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn2185(m, d, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	aa = m.G1
	if aa == v {
		i = d
		j = f
		k = v
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	g = base.B2i32(ad == 0)
	goto q
r:
	if g != 0 {
		y = g
		goto x
	}
	af = *(*int32)(unsafe.Add(a, _consts[35]))
	h = af
	goto s
t:
	m.StepsLeft = b - 1
	ah = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = h
		j = f
		k = 2
		goto a
	}
	q = ah
	goto u
v:
	ak = 20091080
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = al - q
	am = 20091116
	an = *(*int32)(unsafe.Add(a, _consts[37]))
	w = an - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = w
	x = w
	goto w
y:
	ap = *(*int32)(unsafe.Add(a, _consts[38]))
	r = ap
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		i = r
		j = f
		k = 3
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return 0
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, i, c, q int32
	var r, f, Q, am, an, ao, ap, aq, ar, as, s, at, t, au, R, S int32
	var j, k, u, av, T, aw, v, g, ax, U, ay, az, d, aA, aB, V int32
	var aC, W, X, A, B, w, C, aD, l, n, o, Y, D, aE, x, aF int32
	var aG, y, aH, Z, aI, aa, aJ, aK, E, aL, aM, aN, F, G, H, I int32
	var J, K, aO, aP, aQ, aR, aS, aT, h, aU, aV, aW int32
	var aX, z, p, L, N, O int64
	P = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	i = l0
	c = l1
	q = l2
	r = l3
	f = l4
	Q = P
	z = 0
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = P
g:
	at = m.G1
	if at != 0 {
		goto h
	}
	t = base.B2i32(c == 0)
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	j = q
	k = r
	u = t
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	v = i
	g = f
	p = z
m:
	ax = m.G1
	U = 0
	if base.B2i32(ax == U)|base.B2i32(s == U) != 0 {
		goto n
	}
	d = j
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	W = v
	X = k
q:
	A = W
	B = d
	w = X
	C = g
	L = p
c:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	l = A
	n = B
	o = w
	Y = C
	D = u
	N = L
s:
	aE = m.G1
	if aE != 0 {
		goto t
	}
	x = base.B2i32(n == 0)
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	y = x
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
y:
	aa = y
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	E = l
B:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
a:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int64)(unsafe.Add(a, uint32(e)+24))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = ag
	c = al
	q = ah
	r = ai
	f = aj
	Q = ak
	z = aX
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = K
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = O
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 32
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
	t = Q
	goto i
j:
	if t != 0 {
		l = i
		n = q
		o = r
		Y = f
		D = t
		N = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if f == 0 {
		goto a
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	j = base.B2i32(S == R)
	k = R
	u = S
	goto k
l:
	if j != 0 {
		A = i
		B = j
		w = k
		C = f
		L = z
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	v = aw
	g = T
	p = base.I64_extend_i32_u(T) + 1
	goto m
n:
	m.StepsLeft = b - 1
	ay = Fn2210(m, v, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		F = v
		G = j
		H = k
		I = g
		J = u
		O = p
		K = 0
		goto b
	}
	d = ay
	goto o
p:
	aB = base.B2i32(d == 0)
	if d == 0 {
		A = aB
		B = d
		w = k
		C = g
		L = p
		goto c
	}
	if g != 0 {
		goto E
	}
F:
	V = d + g
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aC)
	W = V
	X = d
	goto q
E:
	base.MemoryCopy(m, d, u, g)
	goto F
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	m.StepsLeft = b
	return c
t:
	x = Y
	goto u
v:
	if x != 0 {
		aa = x
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	y = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn2431(m, y, n)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aI = m.G1
	if aI == Z {
		F = l
		G = n
		H = o
		I = y
		J = D
		O = N
		K = Z
		goto b
	}
	goto y
A:
	if o == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	E = aK
	goto B
C:
	m.StepsLeft = b - 1
	Fn2431(m, E, o)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		F = E
		G = n
		H = o
		I = aa
		J = D
		O = N
		K = 2
		goto b
	}
	goto a
D:
	m.StepsLeft = b
	return c
}
func Fn3028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, e, Z, aa, ab, ac, ad, c, f, w, p int32
	var j, ae, af, ag, ah, ai, aj, ak, q, al, am, k, an, x, ao, y int32
	var z, r, ap, A, aq, ar, B, d, as, s, at, au, t, C, D, E int32
	var av, F, G, u, l, H, aw, ax, ay, I, az, n, o, J, K, aA int32
	var aB, L, aC, N, aD, v, aE, aF, g, O, P, Q, R, S, T, aG int32
	var aH, aI, aJ, aK, aL, h, aM, aN, aO int32
	i = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	f = l1
	w = i
	p = i
	j = i
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	q = i
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	k = w
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	r = k
j:
	ap = m.G1
	A = 0
	if base.B2i32(ap == A)|base.B2i32(q == A) != 0 {
		goto k
	}
	B = r
l:
	d = B
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	u = c
	l = p
	H = j
o:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto p
	}
	if u != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = *(*int32)(unsafe.Add(a, uint32(d)+108))
	az = *(*int32)(unsafe.Add(a, uint32(d)+112))
	n = I
	o = ay
	J = base.B2i32(I < az)
q:
	if J != 0 {
		goto r
	}
	K = 1
s:
	if K != 0 {
		goto t
	}
	v = n
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
c:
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
	c = Z
	f = ad
	w = aa
	p = ab
	j = ac
	goto d
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = T
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	q = ak
	goto f
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = am
	goto h
i:
	if k != 0 {
		d = k
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if x == 0 {
		goto w
	}
	z = x
x:
	r = z
	goto j
w:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	y = ao | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(y)
	z = y
	goto x
k:
	m.StepsLeft = b - 1
	aq = Fn2410(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		P = c
		Q = r
		R = p
		S = j
		T = 0
		goto b
	}
	B = aq
	goto l
n:
	s = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if s == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	t = au + 12
	C = -1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	av = base.B2i32(s != E)
	if s != E {
		t = t + 16
		C = D
		goto z
	}
	F = D
	G = av
A:
	u = base.B2i32(d == 0)
	l = F
	H = G
	goto o
y:
	F = -32768
	G = j
	goto A
p:
	n = u
	o = H
	J = f
	goto q
r:
	K = aw
	goto s
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
	N = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	v = N
	goto u
B:
	m.StepsLeft = b - 1
	aB = Fn2425(m, d, 148, o, l, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	aC = m.G1
	if aC == L {
		P = n
		Q = d
		R = l
		S = o
		T = L
		goto b
	}
	N = aB
	goto C
D:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	g = aF + v*20
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = 148
	goto a
}
func Fn3154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, H, g, I, J, K, L, c, l, d, q, N int32
	var O, P, Q, R, S, T, r, U, V, e, W, X, Y, Z, aa, s int32
	var ab, ac, t, h, ad, u, ae, v, w, af, i, ag, x, j, ah, ai int32
	var n, aj, f, y, ak, z, al, am, A, o, an, B, C, ao, ap, aq int32
	var ar, as, at, k, au, av, aw int32
	p = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	l = l1
	d = l2
	q = p
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	r = p
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	e = q
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	aa = m.G1
	s = 0
	if base.B2i32(aa == s)|base.B2i32(r == s) != 0 {
		goto k
	}
	t = e
l:
	h = t
m:
	ad = m.G1
	if ad == 0 {
		goto n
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
	l = J
	d = K
	q = L
	goto d
o:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 16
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
	r = T
	goto f
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = V
	goto h
i:
	if e != 0 {
		h = e
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if X == 0 {
		goto p
	}
q:
	goto j
p:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	Z = Y | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(Z)
	goto q
k:
	m.StepsLeft = b - 1
	ab = Fn2410(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto o
	}
	t = ab
	goto l
n:
	u = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if ae != 1 {
		j = 0
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if w == v {
		j = v
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == ag {
		j = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x != 0 {
		i = x
		goto r
	}
	j = 0
b:
	if 2 <= u {
		goto s
	}
t:
	m.StepsLeft = b
	return 0
s:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+83)))
	n = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto v
	}
	f = 20091496
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 177 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if j != am {
		goto a
	}
	m.StepsLeft = b
	return 1
v:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+104))
	f = aj + n*20
	goto w
a:
	C = n + 1
	if u != C {
		n = C
		goto u
	}
	goto t
y:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto a
	}
	o = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if an != z {
		goto A
	}
	m.StepsLeft = b
	return 1
x:
	if y != 113 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ak != l {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z != al {
		goto y
	}
	m.StepsLeft = b
	return 1
A:
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B != 0 {
		o = B
		goto z
	}
	goto a
	goto a
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, J, K, L, N, O, h, P, Q, R, j, b, d, S, T, U int32
	var V, W, X, Y, k, Z, aa, ab, r, f, s, t, ac, u, ad, ae int32
	var l, af, n, ag, ah, v, ai, w, e, aj, x, ak, y, al, z, o int32
	var am, A, an, B, C, p, ao, D, ap, E, F, aq, ar, as, G, H int32
	var at, au, av, aw, ax, ay, i, az, aA, aB int32
	var aC, I, g int64
	q = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	j = l0
	b = l1
	d = l2
	I = 0
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	k = q
e:
	Z = m.G1
	aa = m.G1
	if aa != 0 {
		goto f
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if d <= ab {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = r
	g = base.I64_extend_i32_u(d) * 9
	s = base.B2i32(r == 0)
h:
	if s != 0 {
		goto i
	}
	t = 1
j:
	if t != 0 {
		goto k
	}
	n = f
l:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	w = n
n:
	e = w
o:
	aj = m.G1
	if aj == 0 {
		goto p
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
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = P
	b = R
	d = Q
	I = aC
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
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	m.StepsLeft = c
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	k = Y
	goto e
f:
	f = j
	g = I
	s = q
	goto h
g:
	m.StepsLeft = c
	return 0
i:
	t = Z
	goto j
k:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(k == u) != 0 {
		goto q
	}
	l = f
r:
	af = m.G1
	if af == 0 {
		e = l
		goto o
	}
	n = l
	goto l
q:
	m.StepsLeft = c - 1
	ad = Fn2210(m, f, g)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		G = f
		H = 0
		goto a
	}
	l = ad
	goto r
m:
	m.StepsLeft = c - 1
	ah = Fn2194(m, g)
	a = m.M
	c = m.StepsLeft
	v = 1
	ai = m.G1
	if ai == v {
		G = n
		H = v
		goto a
	}
	w = ah
	goto n
p:
	if e == 0 {
		goto s
	}
	x = base.I32_wrap_i64(g)
	if x != 0 {
		goto t
	}
u:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	y = ak << 2
	if y != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	z = 2
	o = d<<(uint(z)%32) + e
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	A = am<<1 + z
	if A != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	B = 1
	C = d << (uint(B) % 32)
	p = C + o
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	D = ao << (uint(B) % 32)
	if D != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	E = p + C
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if F != 0 {
		goto B
	}
C:
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+55)))
	as = ar | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+55)) = uint16(as)
	m.StepsLeft = c
	return 0
s:
	m.StepsLeft = c
	return 7
t:
	base.MemoryFill(m, e, int32(0), x)
	goto u
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, e, al, y)
	goto w
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, o, an, A)
	goto y
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, p, ap, D)
	goto A
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, E, aq, F)
	goto C
}
func Fn3551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, aw, ax, ay, az, aA, g, aB, aC, aD, aE, aF, e, U, A, V int32
	var B, aG, aH, aI, aJ, aK, aL, aM, n, aN, W, aO, o, p, aP, X int32
	var aQ, Y, C, aR, aS, aT, aU, aV, q, aW, aX, aY, aZ, r, f, Z int32
	var aa, a0, a1, a2, a3, a4, a5, a6, D, a7, a8, s, c, a9, ba, t int32
	var bb, ab, bc, ac, bd, be, bf, bg, bh, ad, E, bi, bj, k, bk, ae int32
	var bl, bm, af, bn, ag, bo, bp, ah, bq, ai, aj, F, br, bs, bt, bu int32
	var ak, al, am, bv, bw, bx, by, bz, bA, u, bB, bC, bD, v, bE, G int32
	var bF, H, bG, bH, an, b, bI, I, bJ, bK, l, bL, bM, bN, bO, ao int32
	var ap, bP, aq, bQ, bR, bS, bT, bU, J, bV, bW, bX, h, K, L, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, ar, as, b6, b7, at, b8, b9, ca, cb int32
	var cc, cd, ce, cf, N, cg, ch, ci, au, cj, ck, cl, cm, cn, co, O int32
	var cp, cq, P, Q, R, S, cr, cs, ct, cu, cv, cw, i, cx, cy, cz int32
	var cA, w, x, cB, j, av, y, T int64
	z = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	e = l0
	U = l1
	A = l2
	V = z
	w = 0
	B = z
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	n = z
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	o = U
	p = V
m:
	aP = m.G1
	if p != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	H = o
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	an = H
s:
	b = an
t:
	bI = m.G1
	if bI != 0 {
		goto u
	}
	I = base.B2i32(b == 0)
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	l = I
x:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto y
	}
	if l == 0 {
		goto z
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(x) < 2 {
		y = x
		goto b
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = x
	ao = base.B2i32(uint64(x) < uint64(cB))
A:
	if ao != 0 {
		goto B
	}
	ap = 1
C:
	if ap != 0 {
		goto D
	}
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
G:
	y = j
b:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	O = e
I:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
c:
	m.StepsLeft = d
	return
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aB
	U = aF
	A = aC
	V = aD
	w = cA
	B = aE
	goto i
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = S
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 28
	m.StepsLeft = d
	return
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = aM
	goto k
l:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(W)+16)))
	o = W
	p = base.B2i32(aO < 0)
	goto m
n:
	X = aP
	goto o
p:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(n == Y) != 0 {
		goto K
	}
	G = o
L:
	bF = m.G1
	if bF == 0 {
		b = G
		goto t
	}
	H = G
	goto q
K:
	C = 0
	aR = m.G1
	if aR == 2 {
		goto M
	}
	r = e
	f = 128
	Z = C
	aa = C
N:
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	D = C
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	s = Z
	c = aa
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	t = r
T:
	bb = m.G1
	if t != 0 {
		goto U
	}
	ab = 1
V:
	if ab != 0 {
		goto W
	}
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
e:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	E = t
aa:
	bi = m.G1
	if bi == 0 {
		goto ab
	}
	k = s
ac:
	bk = m.G1
	if k != 0 {
		goto ad
	}
	ae = 1
ae:
	if ae != 0 {
		goto af
	}
	ah = k
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	aj = ah
ai:
	F = aj
aj:
	br = m.G1
	if br == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bE = m.G1
	if bE == 1 {
		P = e
		Q = o
		R = p
		T = w
		S = 0
		goto d
	}
	G = v
	goto L
M:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aW
	f = aX
	Z = aZ
	aa = aY
	goto N
f:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = am
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = al
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	v = 0
	goto a
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = a6
	goto P
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(0 < f)
	c = a8
	goto R
S:
	if s != 0 {
		E = r
		goto aa
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	t = base.B2i32(ba&144 == 0)
	goto T
U:
	ab = bb
	goto V
W:
	bc = m.G1
	ac = 0
	if base.B2i32(bc == ac)|base.B2i32(D == ac) != 0 {
		goto al
	}
am:
	be = m.G1
	if be == 0 {
		goto e
	}
	goto X
al:
	m.StepsLeft = d - 1
	Fn2259(m, c)
	a = m.M
	d = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ak = t
		al = s
		am = 0
		goto f
	}
	goto am
Y:
	bg = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bg)
	goto e
Z:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	v = ad
	goto a
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = base.B2i32(f <= bj)
	goto ac
ad:
	ae = bk
	goto ae
af:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(D == 1) != 0 {
		goto an
	}
	ag = k
ao:
	bo = m.G1
	if bo == 0 {
		goto ap
	}
	ah = ag
	goto ag
an:
	m.StepsLeft = d - 1
	bm = Fn2255(m, c, f, 0)
	a = m.M
	d = m.StepsLeft
	af = 1
	bn = m.G1
	if bn == af {
		ak = E
		al = k
		am = af
		goto f
	}
	ag = bm
	goto ao
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = bp
	goto aj
ah:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = ai
	goto ai
ak:
	bs = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if F == 0 {
		goto aq
	}
	if f != 0 {
		goto ar
	}
as:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = bu
	goto a
aq:
	v = 0
	goto a
ar:
	base.MemoryFill(m, F, int32(0), f)
	goto as
r:
	bH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	an = bH
	goto s
u:
	I = p
	goto v
w:
	if I != 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = bK
	goto x
y:
	j = w
	ao = B
	goto A
z:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	bO = 23296
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(bO)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	y = w
	goto b
B:
	ap = bL
	goto C
D:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(n == 1) != 0 {
		goto at
	}
au:
	ck = m.G1
	if ck == 0 {
		y = j
		goto b
	}
	goto E
at:
	aq = 0
	bQ = m.G1
	if bQ == 2 {
		goto av
	}
	h = b
	K = 44
	L = aq
aw:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ax
	}
	ar = aq
ay:
	if base.B2i32(bY == 0)|base.B2i32(ar == 0) != 0 {
		goto az
	}
	at = L
aA:
	b8 = m.G1
	if b8|at == 0 {
		goto aB
	}
g:
	au = 1
	cj = m.G1
	if cj == au {
		P = e
		Q = b
		R = l
		T = j
		S = au
		goto d
	}
	goto au
av:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	bW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h = bV
	K = bW
	L = bX
	goto aw
aC:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto g
ax:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ar = b5
	goto ay
az:
	as = 1
	m.StepsLeft = d - 1
	b6 = Fn2874(m, h, as)
	a = m.M
	d = m.StepsLeft
	b7 = m.G1
	if b7 == as {
		goto aC
	}
	at = b6
	goto aA
aB:
	av = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = av + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*uint8)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(av)))) = uint8(K)
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j + 1
	cm = 44
	*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)+l))) = uint8(cm)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	O = co
	goto I
J:
	m.StepsLeft = d - 1
	Fn3536(m, b, O)
	a = m.M
	d = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		P = O
		Q = b
		R = l
		T = y
		S = 2
		goto d
	}
	goto c
	goto c
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, k, f, l, b, n, c, o, g, p, q, h, d, r int32
	var s, t, u, v, w, y, x int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= e {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e) & 255
		return 1
	}
	i = 255
	j = e & i
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	f = k & i
	if 0 <= k {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(j<<7&16256 | f)
		return 2
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	b = (l&127 | j<<14) & 2080895
	if 0 <= l {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(b | f<<7&16256)
		return 3
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	c = (f<<14 | n&127) & 2080895
	if 0 <= n {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(c | b<<7)
		return 4
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = o | b<<14
	p = base.I32_extend8_s(o)
	if 0 <= p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g|c<<7) | base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
		return 5
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	h = q&255 | c<<14
	d = c | b<<7
	if 0 <= q {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h|g<<7&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
		return 6
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	s = r&255 | g<<14
	if 0 <= r {
		t = 7
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(s&-266354561|h<<(uint(t)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
		return t
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
	v = u&255 | h<<14
	w = s & 2080895
	if 0 <= u {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v&-266354561|w<<7) | base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
		return 8
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v<<8&532709120|(y|w<<(uint(x)%32))) | base.I64_extend_i32_u(int32(uint32(p)>>3)&x|d<<4)<<32
	return 9
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, b, e, A int32
	var B, C, p, ah, ai, aj, ak, al, am, an, q, ao, r, D, E, f int32
	var s, k, ap, aq, ar, F, t, u, v, as, G, H, at, au, I, av int32
	var aw, J, g, h, w, ax, ay, az, x, l, aA, K, aB, aC, aD, aE int32
	var aF, aG, aH, L, aI, aJ, n, o, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var N, aS, aT, O, aU, aV, aW, aX, aY, aZ, a0, a1, P, a2, a3, a4 int32
	var y, Q, a5, R, z, a6, S, T, U, V, a7, a8, a9, ba, bb, bc int32
	var i, bd, be, bf int32
	j = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	b = l0
	e = l1
	A = j
	B = j
	C = j
	p = j
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	q = j
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	f = A
	s = B
	k = C
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	u = s
	v = p
l:
	as = m.G1
	G = 0
	if base.B2i32(as == G)|base.B2i32(q == G) != 0 {
		goto m
	}
	I = u
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	J = f
p:
	g = J
	h = I
	w = v
b:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	x = g
	l = w
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	R = k
v:
	z = R
c:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ab
	e = ag
	A = ac
	B = ad
	C = ae
	p = af
	goto f
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = U
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	m.StepsLeft = c
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
	goto h
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(r))%64)&1125899907104772 != 0 {
		E = 514
		f = r
		s = base.B2i32(r&E != E)
		k = 0
		goto j
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	m.StepsLeft = c
	return D
k:
	if s != 0 {
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aq == 1 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = f
		h = ar
		w = p
		goto b
	}
x:
	F = 0
	t = f & 1
	if t != 0 {
		g = f
		h = F
		w = t
		goto b
	}
	u = F
	v = t
	goto l
m:
	H = 1
	m.StepsLeft = c - 1
	at = Fn2203(m, b, H)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == H {
		S = f
		T = u
		U = v
		V = 0
		goto d
	}
	I = at
	goto n
o:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	J = aw
	goto p
q:
	if g&2 == 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if ay == 1 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(e))) = az
		m.StepsLeft = c
		return h
	}
y:
	x = base.B2i32(g&16 == 0)
	l = g
	goto r
s:
	if x == 0 {
		goto z
	}
	if l&1 != 0 {
		z = k
		goto c
	}
	goto t
z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l&1024 == 0 {
		z = K
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + aB
	m.StepsLeft = c
	return h
u:
	aD = m.G1
	if aD == 2 {
		goto A
	}
	n = b
	o = 1
B:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto C
	}
	N = 0
D:
	if base.B2i32(aK == 0)|base.B2i32(N == 0) != 0 {
		goto E
	}
	O = o
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = 1
	a5 = m.G1
	if a5 == Q {
		S = x
		T = h
		U = l
		V = Q
		goto d
	}
	R = y
	goto v
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aI
	o = aJ
	goto B
H:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	y = 0
	goto a
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	N = aR
	goto D
E:
	m.StepsLeft = c - 1
	aS = Fn2203(m, n, o)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto H
	}
	O = aS
	goto F
G:
	if O != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
		y = aV
		goto a
	}
	y = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	m.StepsLeft = c
	return h
}
func Fn3963(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, l, J, K, L, c, s, t, N, O, P int32
	var Q, R, S, T, f, U, V, u, n, W, v, g, h, d, w, X int32
	var Y, x, y, o, Z, z, aa, ab, A, ac, ad, ae, af, i, B, j int32
	var k, ag, p, C, ah, D, ai, aj, ak, q, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	e = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	s = e
	t = e
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	f = e
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	g = e
	h = s
	d = t
	w = e
h:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto i
	}
	if w != 0 {
		goto b
	}
	if g&2048|c&3 != 0 {
		goto b
	}
	x = base.B2i32(g&16415 != 16389)
j:
	if x != 0 {
		goto k
	}
	y = 1
l:
	o = 0
	Z = m.G1
	if base.B2i32(Z == o)|base.B2i32(f == o) != 0 {
		goto m
	}
	z = o
n:
	if z != 0 {
		goto o
	}
p:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
b:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	ak = m.G1
	if ak == 0 {
		goto v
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
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = J
	s = K
	t = L
	goto d
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = q
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	f = T
	goto f
g:
	V = m.G0
	u = V - 16
	m.G0 = u
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&8192 != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	v = W
x:
	g = n
	h = v
	d = u
	w = base.B2i32(c == 0)
	goto h
w:
	v = int32(uint32(n)>>15) & 127
	goto x
i:
	x = g
	goto j
k:
	y = X
	goto l
m:
	z = y
	goto n
o:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		q = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn3900(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	ac = m.G1
	if ac == A {
		q = A
		goto a
	}
	goto r
s:
	if 2 <= h {
		goto y
	}
z:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ae&32 != 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = af
B:
	B = h<<2 + i
	if uint32(i) < uint32(B-4) {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	goto z
A:
	i = c + 12
	goto B
C:
	j = i
	k = B - 8
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	p = 4
	C = k + p
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	D = j + p
	if uint32(D) < uint32(k) {
		j = D
		k = k - p
		goto E
	}
	goto D
t:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		q = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4030(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, B, aA, aB, aC, j, W, X, aD, aE, aF int32
	var aG, aH, aI, aJ, d, aK, aL, C, Y, aM, D, Z, aN, aO, r, e int32
	var aP, aQ, E, aa, aR, ab, aS, aT, s, aU, ac, k, aV, ad, t, aW int32
	var aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6, u, F, G, H, I int32
	var ae, a7, a8, a9, ba, bb, bc, bd, af, be, bf, J, bg, ag, bh, bi int32
	var ah, bj, bk, bl, bm, bn, bo, bp, g, bq, br, bs, ai, bt, K, bu int32
	var c, v, bv, L, l, bw, aj, bx, ak, by, bz, bA, bB, al, w, x int32
	var bC, N, bD, bE, bF, bG, bH, h, bI, bJ, bK, bL, bM, bN, O, P int32
	var Q, y, am, an, bO, bP, bQ, bR, bS, bT, bU, ao, bV, bW, R, ap int32
	var S, T, bX, aq, bY, bZ, ar, b0, b1, b2, b3, b4, b5, b6, i, b7 int32
	var b8, b9, as, ca, at, U, au, cb, n, z, cc, cd, ce, o, p, q int32
	var cf, cg, ch, ci, cj, ck, V, cl, cm, cn int32
	A = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	j = l0
	W = A
	X = A
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	d = A
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	r = W
	e = X
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	k = r
l:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(d == ad) != 0 {
		goto m
	}
	K = j
n:
	bu = m.G1
	if bu == 0 {
		U = K
		au = k
		goto o
	}
	c = K
	v = k
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	l = v
r:
	bw = m.G1
	if l != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	w = c
	x = l
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	at = w
B:
	U = at
	au = x
o:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	n = U
	z = au
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = aA
	W = aC
	X = aB
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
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
	C = 16
	Y = aL - C
	m.G0 = Y
	aM = m.G0
	D = aM - C
	m.G0 = D
	m.StepsLeft = b - 1
	Z = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	aN = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aO = Fn10719(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + C
	r = base.B2i32(aO != 0)
	e = Y
	goto j
k:
	if r != 0 {
		c = j
		v = r
		goto p
	}
	aQ = m.G0
	E = aQ - 16
	m.G0 = E
	m.StepsLeft = b - 1
	aa = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	aR = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn10743(m, aR)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto G
	}
	s = 0
H:
	m.G0 = E + 16
	if s&1 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aU = Fn9892(m, s)
	a = m.M
	b = m.StepsLeft
	ac = aU
J:
	k = ac
	goto l
G:
	aS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	s = aT
	goto H
I:
	ac = s<<8 | 14
	goto J
m:
	t = 0
	aW = m.G1
	if aW == 2 {
		goto K
	}
	u = j
	F = k
	G = t
	H = t
	I = 1863
	ae = t
L:
	a7 = m.G1
	if a7 == 2 {
		goto M
	}
	af = t
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	J = ae
P:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(af == ag) != 0 {
		goto Q
	}
	ah = u
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		o = j
		p = k
		q = 0
		goto a
	}
	K = ai
	goto n
K:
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
	u = a1
	F = a2
	G = a3
	H = a4
	I = a5
	ae = a6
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
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	ai = 0
	goto c
M:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = bd
	goto N
O:
	m.StepsLeft = b - 1
	bf = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	J = bf
	goto P
Q:
	m.StepsLeft = b - 1
	bh = Fn4813(m, u, F, G, H, I, J)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	ah = bh
	goto R
S:
	ai = ah
	goto c
q:
	if c == 0 {
		n = c
		z = v
		goto b
	}
	if c&3 != 0 {
		n = c
		z = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		n = c
		z = L
		goto b
	}
	l = base.B2i32(L&16415 != 16389)
	goto r
s:
	aj = bw
	goto t
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
V:
	goto v
U:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	ak = 1
	by = m.G1
	if by == ak {
		o = c
		p = l
		q = ak
		goto a
	}
	goto V
w:
	m.StepsLeft = b - 1
	Fn3900(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = c
		p = l
		q = 2
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	al = e + 4
	w = al
	x = al
	goto z
A:
	N = 0
	bD = m.G1
	if bD == 2 {
		goto W
	}
	O = 1972
	P = w
	Q = 1973
	y = x
	am = N
	an = N
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	ao = N
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	S = am
	T = an
ab:
	bX = m.G1
	aq = 0
	if base.B2i32(bX == aq)|base.B2i32(ao == aq) != 0 {
		goto ac
	}
	ar = y
ad:
	b0 = m.G1
	if b0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		o = w
		p = x
		q = 3
		goto a
	}
	at = as
	goto B
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = bI
	P = bJ
	Q = bK
	y = bL
	am = bN
	an = bM
	goto X
af:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	as = 0
	goto d
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ao = bU
	goto Z
aa:
	bW = m.G0
	R = bW - 16
	m.G0 = R
	m.StepsLeft = b - 1
	ap = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ap
	S = ap
	T = R
	goto ab
ac:
	m.StepsLeft = b - 1
	bY = Fn5193(m, S, O, P, Q, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto af
	}
	ar = bY
	goto ad
ae:
	m.G0 = T + 16
	as = ar
	goto d
C:
	m.G0 = e + 16
	m.StepsLeft = b
	return U
D:
	m.StepsLeft = b - 1
	Fn5120(m, n)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = n
		p = z
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, N, O, P, Q, g, R, S, T, U, V, A, d, j, B int32
	var v, W, X, Y, Z, aa, ab, ac, h, ad, C, ae, D, af, k, e int32
	var ag, E, ah, ai, c, aj, F, ak, al, G, l, w, am, H, an, ao int32
	var I, n, o, ap, J, x, aq, ar, as, y, at, f, z, au, av, aw int32
	var ax, K, ay, p, q, r, s, t, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	u = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	A = l0
	d = l1
	j = l2
	B = u
	v = u
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	h = u
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	k = A
	e = B
g:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(h == E) != 0 {
		goto h
	}
	c = k
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	l = d
	w = v
k:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	n = l
	o = w
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	x = e
q:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	y = c
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	f = y
	z = x
u:
	au = m.G1
	if au == 0 {
		goto v
	}
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
	K = f
y:
	ay = m.G1
	if ay == 0 {
		goto z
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
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = R
	d = V
	j = S
	B = T
	v = U
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	h = ac
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = ae
B:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	k = af
	e = D
	goto g
A:
	D = int32(uint32(C)>>15) & 127
	goto B
h:
	m.StepsLeft = b - 1
	ah = Fn3907(m, k, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = k
		q = d
		r = e
		s = v
		t = 0
		goto a
	}
	c = ah
	goto i
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ak = base.B2i32(F&32 == 0)
	if F&32 == 0 {
		goto C
	}
	G = d + 12
D:
	l = G
	w = ak
	goto k
C:
	al = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = al
	goto D
l:
	m.StepsLeft = b - 1
	Fn3911(m, c, 0, e, l, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	an = m.G1
	if an == H {
		p = c
		q = l
		r = e
		s = w
		t = H
		goto a
	}
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I
	o = base.B2i32(I&8192 == 0)
	goto o
p:
	if o != 0 {
		f = c
		z = e
		goto u
	}
	J = e << 15
	*(*int32)(unsafe.Add(a, uint32(c))) = J | n&-4161537
	x = J
	goto q
r:
	m.StepsLeft = b - 1
	ar = Fn4097(m, c, c, j)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = c
		q = n
		r = x
		s = o
		t = 2
		goto a
	}
	y = ar
	goto s
t:
	m.StepsLeft = b
	return y
v:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = z
	goto w
x:
	m.StepsLeft = b - 1
	aw = Fn4097(m, f, f, j)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = f
		q = n
		r = z
		s = o
		t = 3
		goto a
	}
	K = aw
	goto y
z:
	m.StepsLeft = b
	return K
}
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, O, P, Q, R, S, b, T, U, V, W, X, Y, Z, aa, ab int32
	var g, j, k, l, n, o, C, p, q, ac, ad, ae, af, ag, ah, ai int32
	var r, aj, ak, s, e, al, D, am, an, t, ao, E, F, f, G, u int32
	var v, w, ap, aq, x, y, z, i, A, B, ar, as, H, at, I, au int32
	var J, K, L, N, av, aw, ax, ay, az, aA, c, aB, aC, aD int32
	h = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	C = h
	p = h
	q = h
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	r = h
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	e = C
h:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(r == D) != 0 {
		goto i
	}
	t = g
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	i = t
	A = p
	B = q
l:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(r == 1) != 0 {
		goto m
	}
	I = i
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 36
	S = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = T
	j = ab
	k = U
	l = V
	n = W
	o = X
	C = Y
	p = Z
	q = aa
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 36
	m.StepsLeft = d
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = ai
	goto f
g:
	ak = m.G0
	s = ak - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	e = s
	goto h
i:
	m.StepsLeft = d - 1
	am = Fn7566(m, g)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == 1 {
		J = g
		K = p
		L = q
		N = 0
		goto a
	}
	t = am
	goto j
k:
	E = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	F = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f&F != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v&8192 != 0 {
		goto q
	}
	w = -1
r:
	if v&16384 == 0 {
		goto s
	}
	x = int32(uint32(v)>>15) & 511
	y = w
	z = f + 12
b:
	i = z
	A = x
	B = y
	goto l
p:
	G = 1
	u = f >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f>>(uint(G)%32) ^ u - u
	x = F
	y = u | G
	z = e + 8
	goto b
q:
	w = 1
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	x = ap
	y = w
	z = aq
	goto b
m:
	m.StepsLeft = d - 1
	as = Fn4141(m, B, i, A, j, k, l, n, o)
	a = m.M
	d = m.StepsLeft
	H = 1
	at = m.G1
	if at == H {
		J = i
		K = A
		L = B
		N = H
		goto a
	}
	I = as
	goto n
o:
	m.G0 = e + 16
	m.StepsLeft = d
	return I
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ba, bb, bc, bd, be, u, bf, bg, bh, bi, bj, e, k, al, O int32
	var B, bk, bl, bm, bn, bo, bp, bq, f, br, bs, C, bt, am, P, bu int32
	var bv, c, bw, g, bx, D, by, bz, bA, bB, bC, Q, bD, bE, bF, h int32
	var R, S, bG, bH, bI, bJ, bK, bL, bM, T, bN, an, bO, bP, i, bQ int32
	var U, bR, V, ao, ap, aq, ar, as, at, au, av, E, aw, bS, W, bT int32
	var bU, ax, bV, bW, ay, az, aA, aB, bX, bY, bZ, b0, b1, b2, X, b3 int32
	var b4, b5, aC, aD, b6, l, b7, b8, aE, b9, ca, v, cb, aF, aG, aH int32
	var Y, cc, Z, cd, ce, cf, cg, ch, aa, ci, cj, ck, w, aI, aJ, cl int32
	var cm, cn, co, cp, cq, cr, aK, cs, ct, cu, ab, ac, cv, aL, aM, cw int32
	var cx, aN, cy, cz, cA, cB, cC, cD, cE, ad, cF, cG, cH, aO, cI, F int32
	var cJ, aP, aQ, G, cK, aR, cL, cM, cN, cO, cP, H, cQ, cR, cS, cT int32
	var I, j, J, aS, cU, cV, cW, cX, cY, cZ, c0, ae, c1, c2, aT, x int32
	var c3, aU, c4, c5, c6, c7, af, c8, c9, aV, ag, da, ah, db, dc, dd int32
	var aW, aX, aY, de, df, dg, dh, di, dj, K, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, aZ, dw, dx, n, a0, dy, y, a1, L, a2 int32
	var a3, a4, dz, dA, d, N, dB, dC, a5, dD, ai, aj, dE, ak, a6, dF int32
	var a7, a8, dG, dH, dI, dJ, dK, dL, dM, dN, dO, o, p, q, r, s int32
	var t, dP, dQ, dR, dS, dT, dU, z, dV, dW, dX int32
	var a9 int64
	_ = db
	A = 0
	ba = m.G1
	if ba == 2 {
		goto l
	}
	e = l0
	k = l1
	al = A
	O = A
	B = A
m:
	bk = m.G1
	if bk == 2 {
		goto n
	}
	f = A
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	C = al
q:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(f == am) != 0 {
		goto r
	}
	c = C
s:
	bw = m.G1
	if bw != 0 {
		goto t
	}
	g = c + 32
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	l = B
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	v = k
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	Y = v
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	F = Y
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	G = e
G:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	dO = m.G1
	if dO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bf
	k = bj
	al = bg
	O = bh
	B = bi
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	m.StepsLeft = b
	return 0
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	f = bq
	goto o
p:
	bs = *(*int32)(unsafe.Add(a, _consts[39]))
	C = bs
	goto q
r:
	P = 0
	m.StepsLeft = b - 1
	bu = Fn4311(m, 2, C, P, P)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		o = e
		p = k
		q = C
		r = O
		s = B
		t = P
		goto a
	}
	c = bu
	goto s
t:
	g = O
	goto u
v:
	D = 0
	by = m.G1
	if by == 2 {
		goto M
	}
	h = D
	R = D
	S = D
N:
	bG = m.G1
	if bG == 2 {
		goto O
	}
	T = D
P:
	bN = m.G1
	an = 0
	if base.B2i32(bN == an)|base.B2i32(T == an) != 0 {
		goto Q
	}
	i = S
R:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
	U = R
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	E = h
	aw = U
V:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(T == 1) != 0 {
		goto W
	}
	ax = E
X:
	bV = m.G1
	if bV == 0 {
		goto Y
	}
c:
	bW = m.G1
	if bW == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	b6 = m.G1
	if b6 == aD {
		o = e
		p = k
		q = c
		r = g
		s = B
		t = aD
		goto a
	}
	l = aC
	goto w
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = bD
	R = bF
	S = bE
	goto N
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aB
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ay
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aA
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	aC = 0
	goto d
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	T = bM
	goto P
Q:
	m.StepsLeft = b - 1
	bO = Fn5715(m, 16)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ay = h
		az = R
		aA = S
		aB = 0
		goto e
	}
	i = bO
	goto R
S:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(i))) = a9
	U = base.B2i32(h <= 0)
	goto T
U:
	if U != 0 {
		goto c
	}
	V = 2
	ao = 3
	ap = int32(uint32(h) >> (uint(ao) % 32))
	aq = ap | int32(uint32(int32(uint32(h)>>(uint(V)%32))|h|ap)>>(uint(V)%32))
	ar = 4
	as = aq | int32(uint32(aq)>>(uint(ar)%32))
	at = as | int32(uint32(as)>>8)
	au = int32(uint32(at) >> 16)
	av = (at|au)<<(uint(V)%32) + ar
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	E = av << (uint(ao) % 32)
	aw = au
	goto V
W:
	W = 1
	m.StepsLeft = b - 1
	bT = Fn5554(m, W, E)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == W {
		ay = E
		az = aw
		aA = i
		aB = W
		goto e
	}
	ax = bT
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	goto c
Z:
	aC = i
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto y
z:
	aE = 1
	m.StepsLeft = b - 1
	b9 = Fn4309(m, c, k, aE)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aE {
		o = e
		p = k
		q = c
		r = g
		s = l
		t = 2
		goto a
	}
	v = b9
	goto A
B:
	switch v {
	case 0, 10:
		aH = v
		goto aa
	default:
	}
	aF = 68
	aG = *(*int32)(unsafe.Add(a, uint32(v+aF)))
	*(*int32)(unsafe.Add(a, uint32(c+aF))) = aG
	aH = aG
aa:
	Y = aH
	goto C
D:
	Z = 0
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	w = e
	aI = Z
	aJ = Z
ac:
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	aK = Z
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	ab = aI
	ac = aJ
ag:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aK == aL) != 0 {
		goto ah
	}
	aN = w
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		o = e
		p = Y
		q = c
		r = g
		s = l
		t = 3
		goto a
	}
	F = aO
	goto E
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	w = ci
	aI = ck
	aJ = cj
	goto ac
ak:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aM
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	aO = 0
	goto f
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aK = cr
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn12614(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ab = ct
	ac = cu
	goto ag
ah:
	aM = 0
	m.StepsLeft = b - 1
	cw = Fn9883(m, w, ab, ac, aM)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ak
	}
	aN = cw
	goto ai
aj:
	aO = aN
	goto f
F:
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	if aP != 0 {
		goto al
	}
	aQ = c
am:
	G = aQ
	goto G
al:
	aQ = aP
	goto am
H:
	aR = 0
	cL = m.G1
	if cL == 2 {
		goto an
	}
	I = G
	j = F
	J = c
	aS = aR
ao:
	cU = m.G1
	if cU == 2 {
		goto ap
	}
	ae = aR
aq:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	x = aS
as:
	c3 = m.G1
	aU = 0
	if base.B2i32(c3 == aU)|base.B2i32(ae == aU) != 0 {
		goto at
	}
au:
	c5 = m.G1
	if c5 == 0 {
		goto av
	}
	af = J
aw:
	c8 = m.G1
	if c8 == 0 {
		goto ax
	}
	ag = j
ay:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ae == 1) != 0 {
		goto az
	}
g:
	dd = m.G1
	if dd == 0 {
		goto aA
	}
h:
	dn = m.G1
	if dn == 1 {
		o = G
		p = F
		q = c
		r = g
		s = l
		t = 4
		goto a
	}
	goto I
an:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	cR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cQ
	j = cR
	J = cS
	aS = cT
	goto ao
i:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aY
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = x
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	goto h
ap:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ae = c0
	goto aq
ar:
	c2 = m.G0
	aT = c2 - 16
	m.G0 = aT
	x = aT
	goto as
at:
	m.StepsLeft = b - 1
	Fn10632(m, I, j, J)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aW = j
		aX = J
		aY = 0
		goto i
	}
	goto au
av:
	c6 = *(*int32)(unsafe.Add(a, _consts[41]))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+200))))
	af = base.B2i32(c7&1 == 0)
	goto aw
ax:
	if af != 0 {
		goto g
	}
	if j&1 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	c9 = Fn9892(m, j)
	a = m.M
	b = m.StepsLeft
	aV = c9
aC:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	ag = x + 12
	goto ay
aB:
	aV = j<<8 | 14
	goto aC
az:
	ah = 1
	m.StepsLeft = b - 1
	db = Fn10856(m, I, 2929, ah, ag)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == ah {
		aW = ag
		aX = af
		aY = ah
		goto i
	}
	goto g
aA:
	m.G0 = x + 16
	goto h
J:
	dp = m.G1
	if dp == 2 {
		goto aD
	}
	aZ = 0
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
aG:
	dF = m.G1
	a7 = 0
	if base.B2i32(dF == a7)|base.B2i32(aZ == a7) != 0 {
		goto aH
	}
aI:
	dH = m.G1
	if dH == 0 {
		goto aJ
	}
j:
	dN = m.G1
	if dN == 1 {
		o = G
		p = F
		q = c
		r = g
		s = l
		t = 5
		goto a
	}
	goto K
aK:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = a8
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	goto j
aD:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aZ = dv
	goto aE
aF:
	dx = m.G0
	n = dx - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&30 != 2 {
		goto k
	}
	if a0&4096 != 0 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	y = dy
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = y | 4096
	if a1 == y {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == L {
		goto aM
	}
	a2 = L
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if y != L {
		y = L
		goto aL
	}
k:
	a3 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a3 == 0 {
		goto aO
	}
	d = a3
aP:
	N = *(*int32)(unsafe.Add(a, uint32(d+132)))
	dB = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if N != dB {
		goto aQ
	}
	a5 = d + 128
	dD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if N != 0 {
		goto aR
	}
	ai = 64
aS:
	m.StepsLeft = b - 1
	aj = Fn12633(m, dD, ai<<2)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d+136))) = ai
	*(*int32)(unsafe.Add(a, uint32(a5))) = aj
	dE = *(*int32)(unsafe.Add(a, uint32(d+132)))
	ak = dE
	a6 = aj
aT:
	*(*int32)(unsafe.Add(a, uint32(d+132))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(a6+ak<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
b:
	m.G0 = n + 16
	goto j
aM:
	a2 = a1
	goto aN
aO:
	a4 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a4
	dz = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+12)))
	d = dA
	goto aP
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(d+128)))
	ak = N
	a6 = dC
	goto aT
aR:
	ai = N << 1
	goto aS
aH:
	a8 = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16778800, a8)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aK
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return c
}
func Fn4433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aX, aY, aZ, a0, a1, am, a2, a3, c, an, a4, a5, a6, a7, a8 int32
	var a9, ba, i, bb, O, bc, bd, ao, ap, aq, P, be, ar, as, bf, bg int32
	var bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, Q, bt, at int32
	var bu, au, R, S, bv, T, bw, av, bx, by, v, bz, U, bA, aw, j int32
	var bB, bC, ax, bD, ay, bE, az, aA, bF, bG, bH, bI, bJ, aB, bK, bL int32
	var bM, bN, bO, k, bP, V, bQ, f, aC, bR, bS, l, bT, bU, bV, aD int32
	var bW, W, bX, w, bY, aE, bZ, b0, b1, b2, b3, b4, b5, e, b6, b7 int32
	var b8, b9, ca, cb, cc, X, cd, aF, ce, aG, Y, Z, cf, aa, cg, aH int32
	var ch, ci, x, cj, ab, ck, aI, n, cl, cm, aJ, cn, aK, co, aL, aM int32
	var cp, cq, cr, cs, ct, aN, cu, cv, cw, cx, cy, o, cz, ac, cA, y int32
	var cB, cC, cD, z, A, cE, cF, cG, cH, cI, cJ, B, cK, cL, q, ad int32
	var cM, cN, cO, cP, cQ, cR, cS, r, cT, aO, cU, cV, aP, cW, cX, C int32
	var cY, aQ, cZ, ae, c0, c1, c2, af, c3, D, c4, c5, c6, c7, aR, c8 int32
	var E, F, c9, da, db, dc, dd, de, G, df, dg, dh, ag, di, ah, dj int32
	var p, H, dk, dl, ai, dm, aS, dn, do, aT, dp, s, t, u, dq, dr int32
	var ds, dt, du, dv, aU, dw, dx, dy int32
	var dz, dA, aV, dB, dC, I, aj, dD, g, dE, h, aW, J, K, dF, ak float64
	var L, N float64
	al = 0
	aX = m.G1
	if aX == 2 {
		goto n
	}
	c = l0
	an = al
o:
	a4 = m.G1
	if a4 == 2 {
		goto p
	}
	i = al
q:
	bb = m.G1
	if bb != 0 {
		goto r
	}
	O = c & 1
s:
	bc = m.G1
	if O|bc == 0 {
		goto t
	}
	P = O
u:
	be = m.G1
	ar = 0
	if base.B2i32(be == ar)|base.B2i32(i == ar) != 0 {
		goto v
	}
	V = c
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	f = V
	aC = P
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	l = aC
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	W = f
E:
	bX = m.G1
	if bX == 0 {
		goto F
	}
	w = W
G:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	ac = w
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	y = ac
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	z = y
	A = l
M:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ah = z
O:
	dj = m.G1
	if dj == 0 {
		goto P
	}
	p = ah
	H = A
g:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	ai = H
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
	aT = p
T:
	dp = m.G1
	if dp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c = a2
	an = a3
	goto o
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = u
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = s
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = t
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	m.StepsLeft = b
	return 0
p:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto q
r:
	O = an
	goto s
t:
	bd = base.B2i32(c == 0)
	if c == 0 {
		p = c
		H = bd
		goto g
	}
	ao = c & 2
	if ao != 0 {
		p = c
		H = ao
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		f = c
		aC = aq
		goto y
	}
	P = aq
	goto u
v:
	as = 0
	bf = m.G1
	if bf == 2 {
		goto V
	}
	d = c
W:
	bm = m.G1
	if bm == 2 {
		goto X
	}
	Q = as
Y:
	bt = m.G1
	if bt != 0 {
		goto Z
	}
	at = d & 1
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
ac:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(Q == av) != 0 {
		goto ad
	}
	v = d
ae:
	bz = m.G1
	if bz == 0 {
		goto af
	}
	U = v
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	j = U
d:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(Q == 1) != 0 {
		goto ai
	}
	ay = j
aj:
	bE = m.G1
	if bE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bP = m.G1
	if bP == 1 {
		s = c
		t = P
		u = 0
		goto c
	}
	V = k
	goto w
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = bl
	goto W
k:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + aB
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = az
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aB
	k = 0
	goto a
X:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Q = bs
	goto Y
Z:
	at = as
	goto aa
ab:
	if at == 0 {
		goto al
	}
	R = int32(uint32(d) >> 31)
am:
	if R != 0 {
		j = R
		goto d
	}
	k = 1
	goto a
h:
	goto ac
an:
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if S&1 != 0 {
		goto ao
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	T = base.B2i32(bv&32 == 0)
ap:
	if T != 0 {
		j = T
		goto d
	}
	k = 1
	goto a
aq:
	R = base.B2i32(au&8192 == 0)
	goto am
al:
	if d == 0 {
		goto h
	}
	if d&2 != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	switch au&31 - 4 {
	case 0:
		U = d
		goto ag
	default:
		goto h
	case 6:
		goto aq
	case 11:
		goto an
	}
ao:
	T = int32(uint32(S) >> 31)
	goto ap
ad:
	m.StepsLeft = b - 1
	bx = Fn7323(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		az = d
		aA = 0
		goto k
	}
	v = bx
	goto ae
af:
	if v != 0 {
		j = v
		goto d
	}
	k = 1
	goto a
ah:
	dz = *(*float64)(unsafe.Add(a, uint32(U+12)))
	aw = base.F64_lt(dz, float64(0))
	if aw != 0 {
		j = aw
		goto d
	}
	k = 1
	goto a
ai:
	m.StepsLeft = b - 1
	bC = Fn7330(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	ax = 1
	bD = m.G1
	if bD == ax {
		az = j
		aA = ax
		goto k
	}
	ay = bC
	goto aj
ak:
	k = ay
	goto a
x:
	m.StepsLeft = b
	return V
z:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	l = bS&31 - 4
	goto A
B:
	switch l {
	case 0:
	default:
		p = f
		H = l
		goto g
	case 10:
		y = f
		goto K
	case 11:
		w = f
		goto G
	}
	goto C
D:
	m.StepsLeft = b - 1
	bV = Fn4441(m, f)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bW = m.G1
	if bW == aD {
		s = f
		t = l
		u = aD
		goto c
	}
	W = bV
	goto E
F:
	m.StepsLeft = b
	return W
H:
	aE = 0
	bZ = m.G1
	if bZ == 2 {
		goto ar
	}
	e = w
as:
	b6 = m.G1
	if b6 == 2 {
		goto at
	}
	X = aE
au:
	cd = m.G1
	if cd != 0 {
		goto av
	}
	aF = e & 1
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
ay:
	cg = m.G1
	aH = 0
	if base.B2i32(cg == aH)|base.B2i32(X == aH) != 0 {
		goto az
	}
	x = e
aA:
	cj = m.G1
	if cj == 0 {
		goto aB
	}
	ab = x
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	n = ab
e:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(X == 1) != 0 {
		goto aE
	}
	aK = n
aF:
	co = m.G1
	if co == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		s = w
		t = l
		u = 2
		goto c
	}
	ac = o
	goto I
ar:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto as
l:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aM
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aN
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aL
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aN
	o = 0
	goto b
at:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = cc
	goto au
av:
	aF = aE
	goto aw
ax:
	if aF == 0 {
		goto aH
	}
	Y = int32(uint32(e) >> 31)
aI:
	if Y != 0 {
		n = Y
		goto e
	}
	o = 1
	goto b
i:
	goto ay
aJ:
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Z&1 != 0 {
		goto aK
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	aa = base.B2i32(cf&32 == 0)
aL:
	if aa != 0 {
		n = aa
		goto e
	}
	o = 1
	goto b
aM:
	Y = base.B2i32(aG&8192 == 0)
	goto aI
aH:
	if e == 0 {
		goto i
	}
	if e&2 != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aG&31 - 4 {
	case 0:
		ab = e
		goto aC
	default:
		goto i
	case 6:
		goto aM
	case 11:
		goto aJ
	}
aK:
	aa = int32(uint32(Z) >> 31)
	goto aL
az:
	m.StepsLeft = b - 1
	ch = Fn7323(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aL = e
		aM = 0
		goto l
	}
	x = ch
	goto aA
aB:
	if x != 0 {
		n = x
		goto e
	}
	o = 1
	goto b
aD:
	dA = *(*float64)(unsafe.Add(a, uint32(ab+12)))
	aI = base.F64_lt(dA, float64(0))
	if aI != 0 {
		n = aI
		goto e
	}
	o = 1
	goto b
aE:
	m.StepsLeft = b - 1
	cm = Fn7330(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cn = m.G1
	if cn == aJ {
		aL = n
		aM = aJ
		goto l
	}
	aK = cm
	goto aF
aG:
	o = aK
	goto b
J:
	m.StepsLeft = b
	return ac
L:
	cC = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = cD
	A = cC
	goto M
N:
	aV = float64(0)
	cF = m.G1
	if cF == 2 {
		goto aN
	}
	q = A
	ad = z
	I = aV
	aj = aV
aO:
	cM = m.G1
	if cM == 2 {
		goto aP
	}
	r = 0
aQ:
	cT = m.G1
	aO = 0
	if base.B2i32(cT == aO)|base.B2i32(r == aO) != 0 {
		goto aR
	}
	g = aj
aS:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 1) != 0 {
		goto aT
	}
	h = I
aU:
	cX = m.G1
	if cX != 0 {
		goto aV
	}
	C = base.F64_ne(g, float64(0))
aW:
	cY = m.G1
	if cY == 0 {
		goto aX
	}
	ae = C
	J = h
aY:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto aZ
	}
	af = ae
a0:
	c3 = m.G1
	if c3 == 0 {
		goto a1
	}
	D = af
	K = J
m:
	c4 = m.G1
	if c4 == 0 {
		goto a2
	}
	ak = K
a3:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(r == 3) != 0 {
		goto a4
	}
	aR = D
a5:
	c8 = m.G1
	if c8 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	di = m.G1
	if di == 1 {
		s = z
		t = A
		u = 3
		goto c
	}
	ah = ag
	goto O
aN:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	dB = *(*float64)(unsafe.Add(a, uint32(B)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(B)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	q = cK
	ad = cL
	I = dB
	aj = dC
	goto aO
f:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = F
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = N
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 24
	ag = 0
	goto j
aP:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	r = cS
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn7586(m, ad)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		E = q
		L = I
		N = aj
		F = 0
		goto f
	}
	g = dD
	goto aS
aT:
	m.StepsLeft = b - 1
	dE = Fn7586(m, q)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cW = m.G1
	if cW == aP {
		E = q
		L = I
		N = g
		F = aP
		goto f
	}
	h = dE
	goto aU
aV:
	C = q
	goto aW
aX:
	if C != 0 {
		D = C
		K = h
		goto m
	}
	aQ = base.F64_ne(h, float64(0))
	if aQ != 0 {
		D = aQ
		K = h
		goto m
	}
	cZ = base.B2i32(base.I64_reinterpret_f64(g) < 0)
	if base.I64_reinterpret_f64(g) < 0 {
		goto a7
	}
	aW = h
a8:
	ae = cZ
	J = aW
	goto aY
a7:
	aW = base.F64_copysign(float64(3.141592653589793), h)
	goto a8
aZ:
	m.StepsLeft = b - 1
	c1 = Fn7482(m, J)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		E = ae
		L = J
		N = g
		F = 2
		goto f
	}
	af = c1
	goto a0
a1:
	ag = af
	goto j
a2:
	m.StepsLeft = b - 1
	dF = Fn12507(m, K, g)
	a = m.M
	b = m.StepsLeft
	ak = dF
	goto a3
a4:
	m.StepsLeft = b - 1
	c6 = Fn7482(m, ak)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		E = D
		L = ak
		N = g
		F = 3
		goto f
	}
	aR = c6
	goto a5
a6:
	ag = aR
	goto j
P:
	m.StepsLeft = b
	return ah
Q:
	dl = *(*int32)(unsafe.Add(a, _consts[44]))
	ai = dl
	goto R
S:
	aS = 0
	m.StepsLeft = b - 1
	dn = Fn10772(m, p, ai, aS, aS)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		s = p
		t = ai
		u = 4
		goto c
	}
	aT = dn
	goto T
U:
	m.StepsLeft = b
	return aT
}
func Fn4461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, bP, bQ, bR, bS, bT, aL, bU, bV, c, aM, bW, bX, bY, bZ, b0 int32
	var b1, b2, f, b3, A, b4, b5, aN, b6, o, aO, V, b7, aP, W, b8 int32
	var b9, ca, cb, cc, X, cd, ce, cf, p, aQ, Y, cg, ch, ci, cj, ck int32
	var cl, cm, Z, cn, B, co, aR, aa, aS, aT, ab, ac, cp, aU, cq, cr int32
	var ad, cs, q, aV, ct, r, ae, cu, cv, cw, cx, aW, cy, aX, C, cz int32
	var aY, aZ, a0, a1, cA, cB, cC, cD, cE, cF, af, cG, cH, cI, D, cJ int32
	var ag, cK, ah, cL, ai, cM, cN, cO, cP, cQ, E, cR, cS, cT, aj, a2 int32
	var a3, cU, cV, cW, cX, cY, cZ, c0, ak, c1, c2, al, a4, c3, F, G int32
	var am, c4, a5, c5, c6, g, c7, an, c8, c9, da, a6, db, dc, a7, a8 int32
	var a9, dd, de, df, dg, dh, di, H, dj, dk, dl, ba, bb, dm, ao, dn int32
	var ap, do, aq, dp, dq, dr, ds, dt, ar, du, dv, dw, d, bc, bd, dx int32
	var dy, dz, dA, dB, dC, dD, as, dE, be, i, at, dF, dG, dH, bf, bg int32
	var au, dI, bh, dJ, dK, av, dL, bi, w, dM, dN, I, aw, dO, dP, bj int32
	var dQ, bk, ax, dR, bl, bm, bn, bo, dS, dT, dU, dV, dW, dX, ay, dY int32
	var dZ, d0, bp, d1, az, d2, aA, d3, d4, d5, aB, d6, J, d7, d8, K int32
	var d9, bq, ea, eb, br, j, ec, bs, ed, ee, ef, eg, eh, bt, ei, ej int32
	var e, bu, ek, el, em, en, eo, ep, eq, s, er, aC, es, et, bv, bw int32
	var bx, aD, eu, by, ev, ew, aE, ex, h, bz, ey, ez, t, eA, eB, eC int32
	var bA, eD, aF, eE, L, eF, eG, eH, aG, eI, N, eJ, eK, eL, O, P int32
	var eM, eN, eO, aH, eP, u, Q, eQ, eR, aI, eS, bB, eT, eU, bC, eV int32
	var x, y, z, eW, eX, eY, eZ, e0, e1, bD, e2, e3, e4, v, e5, R int32
	var e6, bE, e7, e8, e9, fa, fb, bF, fc, fd, S, bG, fe, ff, fg, fh int32
	var fi, fj, fk, bH, fl, fm, T, U, fn, bI, fo, fp, bJ, fq, fr, fs int32
	var ft, fu, fv, fw, bK, fx, fy, fz, bL, fA, bM, fB, k, l, n, fC int32
	var fD, fE, fF, fG, fH, bN, fI, fJ, fK int32
	var fL, bO, fM, aJ float64
	aK = 0
	bP = m.G1
	if bP == 2 {
		goto s
	}
	c = l0
	aM = aK
t:
	bW = m.G1
	if bW == 2 {
		goto u
	}
	f = aK
v:
	b3 = m.G1
	if b3 != 0 {
		goto w
	}
	A = c & 1
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	V = A
z:
	b7 = m.G1
	aP = 0
	if base.B2i32(b7 == aP)|base.B2i32(f == aP) != 0 {
		goto A
	}
	ag = V
B:
	cK = m.G1
	if cK == 0 {
		j = ag
		goto d
	}
	ah = ag
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	ao = ah
E:
	dn = m.G1
	if dn == 0 {
		j = ao
		goto d
	}
	ap = ao
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	az = ap
H:
	d2 = m.G1
	if d2 == 0 {
		j = az
		goto d
	}
	aA = az
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	aB = aA
K:
	d6 = m.G1
	if d6 == 0 {
		j = aB
		goto d
	}
	J = aB
h:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	K = J
M:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	br = K
O:
	j = br
d:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	R = c
Q:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
	bM = R
S:
	fB = m.G1
	if fB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	c = bU
	aM = bV
	goto t
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = n
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = k
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = l
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	m.StepsLeft = b
	return 0
u:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto v
w:
	A = aM
	goto x
y:
	if A != 0 {
		aO = A
		goto U
	}
	b5 = base.B2i32(c == 0)
	if c == 0 {
		J = b5
		goto h
	}
	aN = c & 2
	if aN != 0 {
		J = aN
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	o = b6&31 - 4
	switch o {
	case 0:
		ah = o
		goto C
	default:
		J = o
		goto h
	case 6:
		aO = o
	case 10:
		aA = o
		goto I
	case 11:
		ap = o
		goto F
	}
U:
	V = aO
	goto z
A:
	W = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	p = c
	aQ = W
	Y = W
W:
	cg = m.G1
	if cg == 2 {
		goto X
	}
	Z = W
Y:
	cn = m.G1
	if cn != 0 {
		goto Z
	}
	B = base.B2i32(p&1 == 0)
aa:
	co = m.G1
	if co == 0 {
		goto ab
	}
	ab = p
	ac = B
ac:
	cp = m.G1
	aU = 0
	if base.B2i32(cp == aU)|base.B2i32(Z == aU) != 0 {
		goto ad
	}
	ad = ab
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	q = ad
	aV = ac
ag:
	ct = m.G1
	if ct == 0 {
		goto ah
	}
	r = aV
	ae = Y
ai:
	cu = m.G1
	if cu == 0 {
		goto aj
	}
ak:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(Z == 1) != 0 {
		goto al
	}
	aX = r
am:
	C = aX
i:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		k = c
		l = V
		n = 0
		goto a
	}
	ag = D
	goto B
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	ce = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	p = cd
	aQ = cf
	Y = ce
	goto W
k:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a1
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aY
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	D = 0
	goto e
X:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	Z = cm
	goto Y
Z:
	B = aQ
	goto aa
ab:
	if B != 0 {
		q = p
		aV = B
		goto ag
	}
	aR = p >> 31
	aa = p>>1 ^ aR - aR
	aS = base.B2i32(1073741823 < uint32(aa))
	if aS != 0 {
		ab = aa
		ac = aS
		goto ac
	}
	aT = 1
	D = aa<<(uint(aT)%32) | aT
	goto e
ad:
	m.StepsLeft = b - 1
	cq = Fn4138(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aY = ab
		aZ = ac
		a0 = Y
		a1 = 0
		goto k
	}
	ad = cq
	goto ae
af:
	D = ad
	goto e
ah:
	r = 2
	ae = base.B2i32(q == 0)
	goto ai
aj:
	if ae != 0 {
		C = r
		goto i
	}
	if q&2 != 0 {
		C = r
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if cv&31 != 10 {
		C = r
		goto i
	}
	goto ak
al:
	m.StepsLeft = b - 1
	cx = Fn4223(m, q)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cy = m.G1
	if cy == aW {
		aY = q
		aZ = r
		a0 = ae
		a1 = aW
		goto k
	}
	aX = cx
	goto am
an:
	D = C
	goto e
D:
	ai = 0
	cM = m.G1
	if cM == 2 {
		goto ao
	}
	aj = c
	a2 = ai
	a3 = ai
	bO = float64(0)
ap:
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	ak = ai
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	F = aj
	G = a2
	am = a3
	aJ = bO
at:
	c4 = m.G1
	a5 = 0
	if base.B2i32(c4 == a5)|base.B2i32(ak == a5) != 0 {
		goto au
	}
	g = F
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	an = G
ax:
	c8 = m.G1
	if c8 == 0 {
		goto ay
	}
az:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ak == 1) != 0 {
		goto aA
	}
f:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bb = 1
	dm = m.G1
	if dm == bb {
		k = c
		l = ah
		n = bb
		goto a
	}
	ao = ba
	goto E
ao:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = *(*float64)(unsafe.Add(a, uint32(E)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aj = cR
	a2 = cS
	a3 = cT
	bO = fL
	goto ap
m:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a9
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = am
	*(*float64)(unsafe.Add(a, uint32(H)+12)) = aJ
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	ba = 0
	goto l
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ak = c0
	goto ar
as:
	c2 = m.G0
	al = c2 - 16
	m.G0 = al
	fM = *(*float64)(unsafe.Add(a, uint32(aj+12)))
	m.StepsLeft = b - 1
	a4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a4
	c3 = *(*int32)(unsafe.Add(a, _consts[45]))
	F = a4
	G = c3
	am = al
	aJ = fM
	goto at
au:
	m.StepsLeft = b - 1
	c5 = Fn5541(m, F, G, 4, 20)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a7 = F
		a8 = G
		a9 = 0
		goto m
	}
	g = c5
	goto av
aw:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = base.F64_abs(aJ)
	an = base.B2i32(g == 0)
	goto ax
ay:
	if an != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c9&8 != 0 {
		goto f
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn10498(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	db = m.G1
	if db == a6 {
		a7 = g
		a8 = an
		a9 = a6
		goto m
	}
	goto f
aB:
	m.G0 = am + 16
	ba = g
	goto l
G:
	aq = 0
	dp = m.G1
	if dp == 2 {
		goto aC
	}
	d = c
	bc = aq
	bd = aq
aD:
	dx = m.G1
	if dx == 2 {
		goto aE
	}
	as = aq
aF:
	dE = m.G1
	if dE == 0 {
		goto aG
	}
	i = bc
	at = bd
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
	au = at
aJ:
	dI = m.G1
	bh = 0
	if base.B2i32(dI == bh)|base.B2i32(as == bh) != 0 {
		goto aK
	}
	av = au
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
	I = d
	aw = i
aN:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(as == 1) != 0 {
		goto aO
	}
	bk = I
aP:
	ax = bk
n:
	dR = m.G1
	if dR == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d1 = m.G1
	if d1 == 1 {
		k = c
		l = ap
		n = 2
		goto a
	}
	az = bp
	goto H
aC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 12
	dt = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(ar)))
	dv = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d = du
	bc = dw
	bd = dv
	goto aD
p:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bo
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bl
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bn
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bp = 0
	goto o
aE:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	as = dD
	goto aF
aG:
	be = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = be
	at = base.B2i32(be&1 == 0)
	goto aH
aI:
	if at == 0 {
		goto aR
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bf = dH & 32
	if bf != 0 {
		ax = d
		goto n
	}
	bg = bf
aS:
	au = bg
	goto aJ
aR:
	dG = base.B2i32(i < 0)
	if i < 0 {
		bg = dG
		goto aS
	}
	ax = d
	goto n
aK:
	m.StepsLeft = b - 1
	dJ = Fn7412(m, i)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bl = d
		bm = i
		bn = au
		bo = 0
		goto p
	}
	av = dJ
	goto aL
aM:
	if d == 0 {
		goto q
	}
	if d&3 != 0 {
		goto q
	}
	w = d + 4
g:
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	dN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = dN
	aw = dM
	goto aN
q:
	switch d {
	case 0:
		w = 20116836
		goto g
	default:
	case 2:
		goto aT
	case 6:
		goto aU
	}
	if d&1 != 0 {
		goto aV
	}
	bi = 20118364
aW:
	w = bi
	goto g
aU:
	w = 20116832
	goto g
aT:
	w = 20116828
	goto g
aV:
	bi = 20116764
	goto aW
aO:
	m.StepsLeft = b - 1
	dP = Fn8559(m, aw, av, I)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dQ = m.G1
	if dQ == bj {
		bl = I
		bm = aw
		bn = av
		bo = bj
		goto p
	}
	bk = dP
	goto aP
aQ:
	bp = ax
	goto o
J:
	m.StepsLeft = b - 1
	d4 = Fn4430(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = c
		l = aA
		n = 3
		goto a
	}
	aB = d4
	goto K
L:
	d8 = *(*int32)(unsafe.Add(a, _consts[46]))
	K = d8
	goto M
N:
	bq = 0
	m.StepsLeft = b - 1
	ea = Fn10772(m, c, K, bq, bq)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		k = c
		l = K
		n = 4
		goto a
	}
	br = ea
	goto O
P:
	bs = 0
	ed = m.G1
	if ed == 2 {
		goto aX
	}
	e = c
	bu = bs
aY:
	ek = m.G1
	if ek == 2 {
		goto aZ
	}
	s = bs
a0:
	er = m.G1
	if er != 0 {
		goto a1
	}
	aC = e & 1
a2:
	es = m.G1
	if aC|es == 0 {
		goto a3
	}
	aD = aC
a4:
	eu = m.G1
	by = 0
	if base.B2i32(eu == by)|base.B2i32(s == by) != 0 {
		goto a5
	}
	aE = e
a6:
	ex = m.G1
	if ex == 0 {
		goto a7
	}
	h = aE
	bz = aD
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	t = bz
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
bc:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(s == 1) != 0 {
		goto bd
	}
	aF = h
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
	L = aF
bg:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(s == 2) != 0 {
		goto bh
	}
	aG = L
bi:
	eI = m.G1
	if eI == 0 {
		goto bj
	}
	N = aG
bk:
	eJ = m.G1
	if eJ == 0 {
		goto bl
	}
	O = N
	P = t
bm:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(s == 3) != 0 {
		goto bn
	}
	aH = O
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	u = aH
	Q = P
j:
	eQ = m.G1
	if eQ == 0 {
		goto bq
	}
	aI = Q
br:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(s == 4) != 0 {
		goto bs
	}
	bC = u
bt:
	eV = m.G1
	if eV == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e5 = m.G1
	if e5 == 1 {
		k = c
		l = j
		n = 5
		goto a
	}
	R = v
	goto Q
aX:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	ej = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	e = ei
	bu = ej
	goto aY
c:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = z
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = x
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = y
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 8
	v = 0
	goto b
aZ:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	s = eq
	goto a0
a1:
	aC = bu
	goto a2
a3:
	et = base.B2i32(e == 0)
	if e == 0 {
		u = e
		Q = et
		goto j
	}
	bv = e & 2
	if bv != 0 {
		u = e
		Q = bv
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = base.B2i32(bw&31 != 10)
	if bw&31 != 10 {
		h = e
		bz = bx
		goto a8
	}
	aD = bx
	goto a4
a5:
	m.StepsLeft = b - 1
	ev = Fn4440(m, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		x = e
		y = aD
		z = 0
		goto c
	}
	aE = ev
	goto a6
a7:
	v = aE
	goto b
a9:
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ez&31 - 4
	goto ba
bb:
	switch t {
	case 0:
	default:
		u = h
		Q = t
		goto j
	case 10:
		N = h
		goto bk
	case 11:
		L = h
		goto bg
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	eC = Fn4441(m, h)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eD = m.G1
	if eD == bA {
		x = h
		y = t
		z = bA
		goto c
	}
	aF = eC
	goto be
bf:
	v = aF
	goto b
bh:
	m.StepsLeft = b - 1
	eG = Fn4440(m, L)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		x = L
		y = t
		z = 2
		goto c
	}
	aG = eG
	goto bi
bj:
	v = aG
	goto b
bl:
	eK = *(*int32)(unsafe.Add(a, uint32(N+16)))
	eL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	O = eL
	P = eK
	goto bm
bn:
	m.StepsLeft = b - 1
	eN = Fn7259(m, P, O)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		x = O
		y = P
		z = 3
		goto c
	}
	aH = eN
	goto bo
bp:
	v = aH
	goto b
bq:
	eR = *(*int32)(unsafe.Add(a, _consts[44]))
	aI = eR
	goto br
bs:
	bB = 0
	m.StepsLeft = b - 1
	eT = Fn10772(m, u, aI, bB, bB)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		x = u
		y = aI
		z = 4
		goto c
	}
	bC = eT
	goto bt
bu:
	v = bC
	goto b
R:
	bE = 0
	e7 = m.G1
	if e7 == 2 {
		goto bv
	}
	S = R
	bG = bE
bw:
	fe = m.G1
	if fe == 2 {
		goto bx
	}
	bH = bE
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
	U = bG
bA:
	fn = m.G1
	bI = 0
	if base.B2i32(fn == bI)|base.B2i32(bH == bI) != 0 {
		goto bB
	}
	bJ = S
bC:
	fq = m.G1
	if fq == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fA = m.G1
	if fA == 1 {
		k = R
		l = j
		n = 6
		goto a
	}
	bM = bL
	goto S
bv:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bF)))
	fd = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	S = fc
	bG = fd
	goto bw
bE:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = S
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = U
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 8
	bL = 0
	goto r
bx:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bH = fk
	goto by
bz:
	fm = m.G0
	T = fm - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = j
	U = T
	goto bA
bB:
	m.StepsLeft = b - 1
	fo = Fn3909(m, 2, U)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bE
	}
	bJ = fo
	goto bC
bD:
	m.G0 = U + 16
	bL = bJ
	goto r
T:
	m.StepsLeft = b
	return bM
}
func Fn4464(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, i, R, S, T, aY int32
	var aZ, a0, a1, a2, a3, a4, j, a5, U, V, W, f, e, H, a6, r int32
	var a7, a8, I, a9, X, J, ba, bb, bc, bd, be, Y, bf, bg, k, Z int32
	var bh, bi, bj, bk, bl, bm, bn, aa, bo, s, ab, bp, ac, bq, ad, br int32
	var bs, ae, bt, bu, af, ag, bv, bw, bx, by, bz, bA, bB, ah, bC, bD int32
	var bE, ai, bF, aj, c, bG, ak, d, l, bH, bI, g, bJ, bK, t, bL int32
	var bM, bN, bO, bP, bQ, al, bR, bS, u, v, bT, bU, bV, bW, bX, bY int32
	var bZ, K, b0, am, b1, b2, L, b3, b4, an, b5, ao, b6, ap, aq, b7 int32
	var b8, b9, ca, cb, cc, ar, cd, ce, cf, as, at, cg, N, ch, w, ci int32
	var O, cj, ck, cl, cm, cn, au, co, cp, n, av, cq, cr, cs, ct, cu int32
	var cv, cw, aw, cx, x, ax, cy, ay, cz, az, cA, cB, aA, cC, cD, aB int32
	var aC, cE, cF, cG, cH, cI, cJ, cK, aD, cL, cM, cN, aE, cO, aF, o int32
	var y, p, cP, cQ, cR, cS, cT, cU, aG, cV, cW, z, A, cX, cY, cZ int32
	var c0, c1, c2, c3, P, c4, aH, c5, c6, Q, c7, c8, aI, c9, aJ, da int32
	var aK, aL, db, dc, dd, de, df, dg, aM, dh, di, dj, aN, dk, aO, dl int32
	var B, C, D, E, F, dm, dn, do, dp, dq, dr, G, ds, dt, du int32
	var dv, dw int64
	h = 0
	aP = m.G1
	if aP == 2 {
		goto j
	}
	i = l0
	R = h
	S = h
	T = h
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	j = h
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	W = h
	f = R
	e = S
	H = T
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	I = H
q:
	a9 = m.G1
	X = 0
	if base.B2i32(a9 == X)|base.B2i32(j == X) != 0 {
		goto r
	}
	aj = I
s:
	c = aj
a:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	d = i
	l = f
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	g = l
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	t = d
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	N = t
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	w = N
C:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	aF = e
E:
	o = w
	y = g
	p = aF
c:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	aO = o
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = aU
	R = aV
	S = aX
	T = aW
	goto k
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = F
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	m.StepsLeft = b
	return 0
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto m
n:
	U = 3
	V = *(*int32)(unsafe.Add(a, uint32(i+12)))
	W = base.B2i32(V == 0)
	f = V
	e = U
	H = U
	goto o
p:
	if W != 0 {
		c = H
		goto a
	}
	r = 3
	if f&r != 0 {
		c = r
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	switch a7&31 - 4 {
	case 0:
	default:
		c = r
		goto a
	case 11:
		goto I
	}
	I = r
	goto q
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c = a8
	goto a
r:
	J = 0
	ba = m.G1
	if ba == 2 {
		goto J
	}
	k = f
	Z = J
K:
	bh = m.G1
	if bh == 2 {
		goto L
	}
	aa = J
M:
	bo = m.G1
	if bo != 0 {
		goto N
	}
	dv = *(*int64)(unsafe.Add(a, uint32(k+12)))
	s = 3
	ab = base.B2i32(9218868437227405311 < uint64(dv&9223372036854775807))
O:
	bp = m.G1
	ac = 0
	if ab&base.B2i32(bp == ac) == ac {
		goto P
	}
	ag = s
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		B = i
		C = f
		D = e
		E = I
		F = 0
		goto b
	}
	aj = ai
	goto s
J:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	bg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k = bf
	Z = bg
	goto K
S:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ai = 0
	goto d
L:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aa = bn
	goto M
N:
	s = Z
	ab = J
	goto O
P:
	bq = m.G1
	ad = 0
	if base.B2i32(bq == ad)|base.B2i32(aa == ad) != 0 {
		goto T
	}
	ae = k
U:
	bt = m.G1
	if bt != 0 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	af = bu
W:
	ag = af
	goto Q
T:
	m.StepsLeft = b - 1
	br = Fn8577(m, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	ae = br
	goto U
V:
	af = s
	goto W
R:
	ai = ag
	goto d
t:
	ak = *(*int32)(unsafe.Add(a, uint32(i+16)))
	d = ak
	l = base.B2i32(ak == 0)
	goto u
v:
	if l != 0 {
		o = d
		y = l
		p = e
		goto c
	}
	if d&3 != 0 {
		o = d
		y = l
		p = e
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	g = bI&31 - 4
	goto w
x:
	switch g {
	case 0:
		w = d
		goto C
	default:
		o = d
		y = g
		p = e
		goto c
	case 11:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	t = bK
	goto y
z:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	u = c
	v = t
Y:
	bT = m.G1
	if bT == 2 {
		goto Z
	}
	K = 0
aa:
	b0 = m.G1
	am = 0
	if base.B2i32(b0 == am)|base.B2i32(K == am) != 0 {
		goto ab
	}
	L = v
ac:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(K == 1) != 0 {
		goto ad
	}
	ao = u
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	cg = m.G1
	if cg == at {
		B = t
		C = g
		D = e
		E = c
		F = at
		goto b
	}
	N = as
	goto A
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	bS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u = bR
	v = bS
	goto Y
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aq
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	as = 0
	goto e
Z:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	K = bZ
	goto aa
ab:
	m.StepsLeft = b - 1
	b1 = Fn8591(m, v)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ap = v
		aq = 0
		goto f
	}
	L = b1
	goto ac
ad:
	m.StepsLeft = b - 1
	b4 = Fn8594(m, u, L)
	a = m.M
	b = m.StepsLeft
	an = 1
	b5 = m.G1
	if b5 == an {
		ap = L
		aq = an
		goto f
	}
	ao = b4
	goto ae
af:
	as = ao
	goto e
B:
	m.StepsLeft = b
	return N
D:
	O = 0
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	n = w
	av = O
ah:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	aw = O
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	dw = *(*int64)(unsafe.Add(a, uint32(n+12)))
	x = 3
	ax = base.B2i32(9218868437227405311 < uint64(dw&9223372036854775807))
al:
	cy = m.G1
	ay = 0
	if ax&base.B2i32(cy == ay) == ay {
		goto am
	}
	aC = x
an:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		B = w
		C = g
		D = e
		E = c
		F = 2
		goto b
	}
	aF = aE
	goto E
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	cp = *(*int32)(unsafe.Add(a, uint32(au)+4))
	n = co
	av = cp
	goto ah
ap:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = n
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aE = 0
	goto g
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aw = cw
	goto aj
ak:
	x = av
	ax = O
	goto al
am:
	cz = m.G1
	az = 0
	if base.B2i32(cz == az)|base.B2i32(aw == az) != 0 {
		goto aq
	}
	aA = n
ar:
	cC = m.G1
	if cC != 0 {
		goto as
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aB = cD
at:
	aC = aB
	goto an
aq:
	m.StepsLeft = b - 1
	cA = Fn8577(m, n)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ap
	}
	aA = cA
	goto ar
as:
	aB = x
	goto at
ao:
	aE = aC
	goto g
F:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	z = c
	A = p
av:
	cX = m.G1
	if cX == 2 {
		goto aw
	}
	P = 0
ax:
	c4 = m.G1
	aH = 0
	if base.B2i32(c4 == aH)|base.B2i32(P == aH) != 0 {
		goto ay
	}
	Q = A
az:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(P == 1) != 0 {
		goto aA
	}
	aJ = z
aB:
	da = m.G1
	if da == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		B = o
		C = y
		D = p
		E = c
		F = 3
		goto b
	}
	aO = aN
	goto G
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	cW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	z = cV
	A = cW
	goto av
i:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aL
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	aN = 0
	goto h
aw:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	P = c3
	goto ax
ay:
	m.StepsLeft = b - 1
	c5 = Fn8591(m, A)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aK = A
		aL = 0
		goto i
	}
	Q = c5
	goto az
aA:
	m.StepsLeft = b - 1
	c8 = Fn8594(m, z, Q)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c9 = m.G1
	if c9 == aI {
		aK = Q
		aL = aI
		goto i
	}
	aJ = c8
	goto aB
aC:
	aN = aJ
	goto h
H:
	m.StepsLeft = b
	return aO
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, c, t, j, au, bb int32
	var bc, bd, be, bf, bg, bh, e, bi, u, bj, bk, av, K, aw, bl, bm int32
	var v, bn, bo, L, ax, bp, ay, bq, br, w, bs, az, x, bt, aA, aB int32
	var bu, bv, bw, bx, by, f, bz, bA, bB, bC, bD, bE, y, N, O, P int32
	var Q, aC, bF, bG, bH, bI, bJ, bK, bL, aD, bM, bN, R, bO, aE, bP int32
	var bQ, aF, bR, bS, bT, bU, bV, bW, bX, g, bY, bZ, b0, aG, b1, S int32
	var b2, T, k, b3, z, b4, U, A, b5, V, aH, b6, b7, W, b8, B int32
	var b9, aI, X, ca, cb, cc, cd, ce, C, cf, cg, ch, ci, Y, Z, aa int32
	var ab, cj, ck, cl, cm, cn, co, cp, cq, aJ, aK, cr, cs, l, ct, cu int32
	var cv, cw, cx, cy, cz, D, cA, cB, cC, aL, cD, n, cE, E, cF, cG int32
	var cH, cI, cJ, h, cK, cL, cM, cN, cO, cP, ac, F, ad, G, ae, aM int32
	var cQ, cR, cS, cT, cU, cV, cW, af, cX, cY, d, ag, H, ah, o, cZ int32
	var aN, ai, c0, aO, aP, c1, c2, aj, c3, aQ, ak, al, c4, c5, aR, c6 int32
	var c7, aS, aT, aU, aV, c8, c9, da, db, dc, dd, i, de, df, dg, dh int32
	var di, dj, am, aW, dk, aX, dl, dm, dn, do, dp, an, dq, dr, ds, I int32
	var ao, ap, dt, du, dv, dw, dx, dy, dz, aq, dA, aY, dB, dC, ar, dD int32
	var aZ, dE, dF, a0, a1, dG, dH, dI, dJ, dK, dL, as, dM, dN, dO, dP int32
	var dQ, p, q, r, dR, dS, dT, dU, dV, dW, J, dX, dY, dZ int32
	_ = c5
	at = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	t = l1
	j = l2
	au = at
i:
	bb = m.G1
	if bb == 2 {
		goto j
	}
	e = at
k:
	bi = m.G1
	if bi != 0 {
		goto l
	}
	u = base.B2i32(2 <= uint32(c))
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	v = u
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	x = v
q:
	bt = m.G1
	aA = 0
	if base.B2i32(bt == aA)|base.B2i32(e == aA) != 0 {
		goto r
	}
	S = c
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	T = S
	k = x
u:
	b3 = m.G1
	if b3 != 0 {
		goto v
	}
	z = base.B2i32(T == 0)
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	A = z
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	W = A
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	B = W
b:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	n = B
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	am = n
	aW = k
H:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	dQ = m.G1
	if dQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = a7
	t = ba
	j = a8
	au = a9
	goto i
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = r
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = q
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	m.StepsLeft = b
	return 0
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto k
l:
	u = au
	goto m
n:
	if u != 0 {
		am = c
		aW = u
		goto H
	}
	bk = m.G0
	av = 16
	K = bk - av
	m.G0 = K
	m.StepsLeft = b - 1
	aw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aw
	bl = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	bm = Fn10719(m, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + av
	v = base.B2i32(bm != 0)
	goto o
p:
	if v != 0 {
		T = c
		k = v
		goto u
	}
	bo = m.G0
	L = bo - 16
	m.G0 = L
	m.StepsLeft = b - 1
	ax = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ax
	bp = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	ay = Fn10743(m, bp)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto L
	}
	w = 0
M:
	m.G0 = L + 16
	if w&1 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bs = Fn9892(m, w)
	a = m.M
	b = m.StepsLeft
	az = bs
O:
	x = az
	goto q
L:
	bq = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+32)))
	w = br
	goto M
N:
	az = w<<8 | 14
	goto O
r:
	aB = 0
	bu = m.G1
	if bu == 2 {
		goto P
	}
	y = j
	N = x
	O = c
	P = t
	Q = 2202
	aC = aB
Q:
	bF = m.G1
	if bF == 2 {
		goto R
	}
	aD = aB
S:
	bM = m.G1
	if bM == 0 {
		goto T
	}
	R = aC
U:
	bO = m.G1
	aE = 0
	if base.B2i32(bO == aE)|base.B2i32(aD == aE) != 0 {
		goto V
	}
	aF = y
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		p = c
		q = x
		r = 0
		goto a
	}
	S = aG
	goto s
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = bz
	N = bA
	O = bB
	P = bC
	Q = bD
	aC = bE
	goto Q
Y:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aG = 0
	goto c
R:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aD = bL
	goto S
T:
	m.StepsLeft = b - 1
	bN = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	R = bN
	goto U
V:
	m.StepsLeft = b - 1
	bP = Fn4813(m, y, N, O, P, Q, R)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto Y
	}
	aF = bP
	goto W
X:
	aG = aF
	goto c
t:
	m.StepsLeft = b
	return S
v:
	z = T
	goto w
x:
	if z != 0 {
		B = z
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U == 2 {
		B = U
		goto b
	}
	A = U
	goto y
z:
	V = 1
	aH = 0
	m.StepsLeft = b - 1
	b6 = Fn4595(m, j, A, V, aH, aH)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == V {
		p = A
		q = k
		r = V
		goto a
	}
	W = b6
	goto A
B:
	m.StepsLeft = b
	return W
C:
	aI = 2
	X = 0
	ca = m.G1
	if ca == aI {
		goto Z
	}
	Y = 10
	Z = aI
	aa = X
	ab = X
aa:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	aJ = X
ac:
	if base.B2i32(cj == 0)|base.B2i32(aJ == 0) != 0 {
		goto ad
	}
	l = ab
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		p = B
		q = k
		r = 2
		goto a
	}
	n = aL
	goto D
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Y = cf
	Z = cg
	aa = ch
	ab = ci
	goto aa
ag:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aK
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ab
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aL = 0
	goto d
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aJ = cq
	goto ac
ad:
	aK = 0
	m.StepsLeft = b - 1
	cr = Fn5542(m, aK, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ag
	}
	l = cr
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	aL = l
	goto d
E:
	E = 0
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	ac = j
	F = 3169
	ad = E
	G = 2242
	ae = n
	aM = E
ai:
	cQ = m.G1
	if cQ == 2 {
		goto aj
	}
	af = E
ak:
	cX = m.G1
	if cX == 0 {
		goto al
	}
	H = ac
	ah = ad
	o = aM
am:
	cZ = m.G1
	if H != 0 {
		goto an
	}
	aN = 1
ao:
	ai = 0
	c0 = m.G1
	if base.B2i32(c0 == ai)|base.B2i32(af == ai) != 0 {
		goto ap
	}
	aO = ai
aq:
	if aO != 0 {
		goto ar
	}
	aj = ah
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	ak = H
	al = F
au:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(af == 1) != 0 {
		goto av
	}
aw:
	c7 = m.G1
	if c7 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		p = n
		q = k
		r = 3
		goto a
	}
	goto F
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ac = cK
	F = cL
	ad = cM
	G = cN
	ae = cO
	aM = cP
	goto ai
f:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aV
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	goto e
aj:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	af = cW
	goto ak
al:
	cY = m.G0
	d = cY - 32
	m.G0 = d
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	H = base.B2i32(G == ag)
	ah = ag
	o = d
	goto am
an:
	aN = cZ
	goto ao
ap:
	aO = aN
	goto aq
ar:
	aP = 0
	m.StepsLeft = b - 1
	c1 = Fn7989(m, G, ae, aP, -1)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aS = H
		aT = F
		aU = ah
		aV = aP
		goto f
	}
	aj = c1
	goto as
at:
	aQ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aQ
	ak = o + 8
	al = aQ
	goto au
av:
	m.StepsLeft = b - 1
	c5 = Fn10979(m, 4974, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	aR = 1
	c6 = m.G1
	if c6 == aR {
		aS = ak
		aT = al
		aU = aj
		aV = aR
		goto f
	}
	goto aw
ax:
	m.G0 = o + 32
	goto e
G:
	dj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b
	return dj
I:
	aX = 0
	dl = m.G1
	if dl == 2 {
		goto ay
	}
	I = am
	ao = aX
	ap = 1
az:
	dt = m.G1
	if dt == 2 {
		goto aA
	}
	aq = aX
aB:
	dA = m.G1
	aY = 0
	if base.B2i32(dA == aY)|base.B2i32(aq == aY) != 0 {
		goto aC
	}
	ar = I
aD:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aq == 1) != 0 {
		goto aE
	}
aF:
	dF = m.G1
	if dF == 0 {
		goto aG
	}
aH:
	dP = m.G1
	if dP == 1 {
		p = am
		q = aW
		r = 4
		goto a
	}
	goto J
ay:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	dr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(an)+8))
	I = dq
	ao = dr
	ap = ds
	goto az
g:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a1
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a0
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto aH
aA:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aq = dz
	goto aB
aC:
	m.StepsLeft = b - 1
	dB = Fn10738(m, I, ao, ap)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		a0 = I
		a1 = 0
		goto g
	}
	ar = dB
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5150(m, ar)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dE = m.G1
	if dE == aZ {
		a0 = ar
		a1 = aZ
		goto g
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, a1, a2, a3, a4, a5, s, a6, a7, a8, a9, c, t, j, au, ba int32
	var bb, bc, bd, be, bf, bg, e, bh, u, bi, bj, av, L, aw, bk, bl int32
	var v, bm, bn, N, ax, bo, ay, bp, bq, w, br, az, x, bs, aA, aB int32
	var bt, bu, bv, bw, bx, f, by, bz, bA, bB, bC, bD, y, O, P, Q int32
	var R, aC, bE, bF, bG, bH, bI, bJ, bK, aD, bL, bM, S, bN, aE, bO int32
	var bP, aF, bQ, bR, bS, bT, bU, bV, bW, g, bX, bY, bZ, aG, b0, T int32
	var b1, U, k, b2, z, b3, V, A, b4, B, b5, b6, W, b7, C, b8 int32
	var aH, X, b9, ca, cb, cc, cd, D, ce, cf, cg, ch, Y, Z, aa, ab int32
	var ci, cj, ck, cl, cm, cn, co, cp, aI, aJ, cq, cr, l, cs, ct, cu int32
	var cv, cw, cx, cy, E, cz, cA, cB, aK, cC, n, cD, F, cE, cF, cG int32
	var cH, cI, h, cJ, cK, cL, cM, cN, cO, ac, G, ad, H, ae, aL, cP int32
	var cQ, cR, cS, cT, cU, cV, af, cW, cX, d, ag, I, ah, o, cY, aM int32
	var ai, cZ, aN, aO, c0, c1, aj, c2, aP, ak, al, c3, c4, aQ, c5, c6 int32
	var aR, aS, aT, aU, c7, c8, c9, da, db, dc, i, dd, de, df, dg, dh int32
	var di, am, aV, dj, aW, dk, dl, dm, dn, do, an, dp, dq, dr, J, ao int32
	var ap, ds, dt, du, dv, dw, dx, dy, aq, dz, aX, dA, dB, ar, dC, aY int32
	var dD, dE, aZ, a0, dF, dG, dH, dI, dJ, dK, as, dL, dM, dN, dO, dP int32
	var p, q, r, dQ, dR, dS, dT, dU, dV, K, dW, dX, dY int32
	_ = c4
	at = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	c = l0
	t = l1
	j = l2
	au = at
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	e = at
k:
	bh = m.G1
	if bh != 0 {
		goto l
	}
	u = base.B2i32(2 <= uint32(c))
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	v = u
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	x = v
q:
	bs = m.G1
	aA = 0
	if base.B2i32(bs == aA)|base.B2i32(e == aA) != 0 {
		goto r
	}
	T = c
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	U = T
	k = x
u:
	b2 = m.G1
	if b2 != 0 {
		goto v
	}
	z = base.B2i32(U == 0)
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	A = z
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	W = A
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	C = W
b:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	n = C
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	am = n
	aV = k
H:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	dP = m.G1
	if dP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = a6
	t = a9
	j = a7
	au = a8
	goto i
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = r
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto k
l:
	u = au
	goto m
n:
	if u != 0 {
		am = c
		aV = u
		goto H
	}
	bj = m.G0
	av = 16
	L = bj - av
	m.G0 = L
	m.StepsLeft = b - 1
	aw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aw
	bk = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	bl = Fn10719(m, bk)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + av
	v = base.B2i32(bl != 0)
	goto o
p:
	if v != 0 {
		U = c
		k = v
		goto u
	}
	bn = m.G0
	N = bn - 16
	m.G0 = N
	m.StepsLeft = b - 1
	ax = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ax
	bo = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	ay = Fn10743(m, bo)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto L
	}
	w = 0
M:
	m.G0 = N + 16
	if w&1 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	br = Fn9892(m, w)
	a = m.M
	b = m.StepsLeft
	az = br
O:
	x = az
	goto q
L:
	bp = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+32)))
	w = bq
	goto M
N:
	az = w<<8 | 14
	goto O
r:
	aB = 0
	bt = m.G1
	if bt == 2 {
		goto P
	}
	y = j
	O = x
	P = c
	Q = t
	R = 2202
	aC = aB
Q:
	bE = m.G1
	if bE == 2 {
		goto R
	}
	aD = aB
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	S = aC
U:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(aD == aE) != 0 {
		goto V
	}
	aF = y
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		p = c
		q = x
		r = 0
		goto a
	}
	T = aG
	goto s
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = by
	O = bz
	P = bA
	Q = bB
	R = bC
	aC = bD
	goto Q
Y:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	aG = 0
	goto c
R:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aD = bK
	goto S
T:
	m.StepsLeft = b - 1
	bM = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	S = bM
	goto U
V:
	m.StepsLeft = b - 1
	bO = Fn4813(m, y, O, P, Q, R, S)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto Y
	}
	aF = bO
	goto W
X:
	aG = aF
	goto c
t:
	m.StepsLeft = b
	return T
v:
	z = U
	goto w
x:
	if z != 0 {
		C = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if V == 2 {
		C = V
		goto b
	}
	A = V
	goto y
z:
	B = 1
	m.StepsLeft = b - 1
	b5 = Fn4595(m, j, A, B, B, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == B {
		p = A
		q = k
		r = B
		goto a
	}
	W = b5
	goto A
B:
	m.StepsLeft = b
	return W
C:
	aH = 2
	X = 0
	b9 = m.G1
	if b9 == aH {
		goto Z
	}
	Y = 10
	Z = aH
	aa = X
	ab = X
aa:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto ab
	}
	aI = X
ac:
	if base.B2i32(ci == 0)|base.B2i32(aI == 0) != 0 {
		goto ad
	}
	l = ab
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		p = C
		q = k
		r = 2
		goto a
	}
	n = aK
	goto D
Z:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Y = ce
	Z = cf
	aa = cg
	ab = ch
	goto aa
ag:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aJ
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	aK = 0
	goto d
ab:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aI = cp
	goto ac
ad:
	aJ = 0
	m.StepsLeft = b - 1
	cq = Fn5542(m, aJ, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ag
	}
	l = cq
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(l+4))) = Y
	aK = l
	goto d
E:
	F = 0
	cE = m.G1
	if cE == 2 {
		goto ah
	}
	ac = j
	G = 3169
	ad = F
	H = 2243
	ae = n
	aL = F
ai:
	cP = m.G1
	if cP == 2 {
		goto aj
	}
	af = F
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	I = ac
	ah = ad
	o = aL
am:
	cY = m.G1
	if I != 0 {
		goto an
	}
	aM = 1
ao:
	ai = 0
	cZ = m.G1
	if base.B2i32(cZ == ai)|base.B2i32(af == ai) != 0 {
		goto ap
	}
	aN = ai
aq:
	if aN != 0 {
		goto ar
	}
	aj = ah
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	ak = I
	al = G
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(af == 1) != 0 {
		goto av
	}
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		p = n
		q = k
		r = 3
		goto a
	}
	goto F
ah:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 24
	cI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ac = cJ
	G = cK
	ad = cL
	H = cM
	ae = cN
	aL = cO
	goto ai
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aU
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 24
	goto e
aj:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	af = cV
	goto ak
al:
	cX = m.G0
	d = cX - 32
	m.G0 = d
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	I = base.B2i32(H == ag)
	ah = ag
	o = d
	goto am
an:
	aM = cY
	goto ao
ap:
	aN = aM
	goto aq
ar:
	aO = 0
	m.StepsLeft = b - 1
	c0 = Fn7989(m, H, ae, aO, -1)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aR = I
		aS = G
		aT = ah
		aU = aO
		goto f
	}
	aj = c0
	goto as
at:
	aP = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aP
	ak = o + 8
	al = aP
	goto au
av:
	m.StepsLeft = b - 1
	c4 = Fn10979(m, 4974, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c5 = m.G1
	if c5 == aQ {
		aR = ak
		aS = al
		aT = aj
		aU = aQ
		goto f
	}
	goto aw
ax:
	m.G0 = o + 32
	goto e
G:
	di = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b
	return di
I:
	aW = 0
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	J = am
	ao = aW
	ap = 1
az:
	ds = m.G1
	if ds == 2 {
		goto aA
	}
	aq = aW
aB:
	dz = m.G1
	aX = 0
	if base.B2i32(dz == aX)|base.B2i32(aq == aX) != 0 {
		goto aC
	}
	ar = J
aD:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aq == 1) != 0 {
		goto aE
	}
aF:
	dE = m.G1
	if dE == 0 {
		goto aG
	}
aH:
	dO = m.G1
	if dO == 1 {
		p = am
		q = aV
		r = 4
		goto a
	}
	goto J
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	dq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(an)+8))
	J = dp
	ao = dq
	ap = dr
	goto az
g:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = a0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto aH
aA:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aq = dy
	goto aB
aC:
	m.StepsLeft = b - 1
	dA = Fn10738(m, J, ao, ap)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aZ = J
		a0 = 0
		goto g
	}
	ar = dA
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5150(m, ar)
	a = m.M
	b = m.StepsLeft
	aY = 1
	dD = m.G1
	if dD == aY {
		aZ = ar
		a0 = aY
		goto g
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, bv, bw, bx, by, E, bz, bA, bB, bC, aD, c, d, p, bD, bE int32
	var bF, bG, bH, bI, bJ, j, bK, F, bL, bM, bN, aE, W, bO, bP, bQ int32
	var bR, bS, G, bT, bU, bV, bW, h, H, aF, X, bX, bY, bZ, b0, b1 int32
	var b2, b3, Y, b4, b5, I, b6, aG, b7, b8, e, b9, Z, ca, cb, aH int32
	var cc, cd, aI, ce, aJ, aK, aL, cf, cg, ch, ci, cj, ck, J, cl, cm int32
	var cn, aa, co, aM, f, cp, cq, i, cr, cs, aN, aO, ct, k, cu, cv int32
	var cw, cx, cy, K, cz, cA, cB, cC, ab, aP, aQ, aR, cD, cE, cF, cG int32
	var cH, cI, cJ, ac, cK, cL, aS, L, ad, cM, aT, aU, aV, l, n, aW int32
	var ae, N, aX, cN, aY, cO, af, aZ, O, q, ag, ah, r, s, ai, aj int32
	var cP, a0, a1, cQ, cR, P, a2, cS, ak, cT, Q, R, cU, cV, a3, cW int32
	var a4, a5, a6, cX, cY, cZ, c0, c1, c2, S, c3, c4, c5, a7, a8, c6 int32
	var al, c7, am, c8, a9, c9, t, ba, da, db, dc, an, dd, ao, de, g int32
	var df, dg, dh, di, dj, u, dk, dl, dm, dn, do, ap, aq, bb, bc, bd int32
	var dp, dq, dr, ds, dt, du, dv, ar, dw, dx, be, as, at, dy, bf, bg int32
	var bh, bi, o, au, av, aw, bj, dz, bk, dA, ax, bl, T, ay, az, v int32
	var aA, dB, bm, bn, dC, dD, U, dE, w, dF, bo, dG, bp, dH, bq, br int32
	var dI, dJ, dK, dL, dM, dN, x, dO, dP, dQ, bs, dR, bt, y, dS, dT int32
	var aB, dU, dV, aC, dW, dX, dY, dZ, z, A, B, C, D, d0, d1, d2 int32
	var d3, d4, d5, V, d6, d7, d8 int32
	_ = dX
	bu = m.G1
	if bu == 2 {
		goto o
	}
	aD = l0
	c = l1
	d = l2
	p = l3
p:
	bD = m.G1
	if bD == 2 {
		goto q
	}
	j = 0
r:
	bK = m.G1
	if bK != 0 {
		goto s
	}
	F = 2
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
v:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(j == aE) != 0 {
		goto w
	}
	aM = F
x:
	f = aM
f:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	i = p
z:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto A
	}
	if i != 0 {
		aB = d
		goto g
	}
	aN = base.B2i32(d < 2)
B:
	if aN != 0 {
		goto C
	}
	aO = 1
D:
	if aO != 0 {
		goto E
	}
	am = d
F:
	c8 = m.G1
	a9 = 1
	c9 = m.G1
	if c9 != 0 {
		goto G
	}
	t = base.B2i32(am != a9)
H:
	if t != 0 {
		goto I
	}
	ba = a9
J:
	if ba != 0 {
		goto K
	}
	ao = t
L:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	bt = ao
N:
	y = bt
h:
	dS = m.G1
	if dS == 0 {
		goto O
	}
P:
	aB = y
g:
	dU = m.G1
	if dU == 0 {
		goto Q
	}
	aC = c
R:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
i:
	dZ = m.G1
	if dZ == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aD = bz
	c = bA
	d = bB
	p = bC
	goto p
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = D
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = C
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	m.StepsLeft = b
	return 0
q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	j = bJ
	goto r
s:
	F = aD
	goto t
u:
	switch d {
	case 0:
		f = F
		goto f
	case 1:
		goto U
	default:
	}
	goto v
U:
	bM = *(*int32)(unsafe.Add(a, uint32(p)))
	f = bM
	goto f
w:
	W = 0
	bO = m.G1
	if bO == 2 {
		goto V
	}
	h = d
	H = p
	aF = W
	X = W
W:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	Y = W
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	I = aF
aa:
	b6 = m.G1
	aG = 0
	if base.B2i32(b6 == aG)|base.B2i32(Y == aG) != 0 {
		goto ab
	}
	e = I
ac:
	b9 = m.G1
	if b9 != 0 {
		goto ad
	}
	Z = base.B2i32(h <= 0)
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
ag:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Y == 1) != 0 {
		goto ah
	}
ai:
	cd = m.G1
	if cd == 0 {
		goto aj
	}
d:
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
		z = F
		A = c
		B = d
		C = p
		D = 0
		goto a
	}
	aM = aa
	goto x
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = bT
	H = bW
	aF = bU
	X = bV
	goto W
j:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aL
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aK
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aa = 0
	goto e
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Y = b3
	goto Y
Z:
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	I = b5
	goto aa
ab:
	m.StepsLeft = b - 1
	b7 = Fn3907(m, I, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aJ = I
		aK = X
		aL = 0
		goto j
	}
	e = b7
	goto ac
ad:
	Z = X
	goto ae
af:
	if Z != 0 {
		goto d
	}
	if H == 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3911(m, e, 0, h, H, e)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cc = m.G1
	if cc == aH {
		aJ = e
		aK = Z
		aL = aH
		goto j
	}
	goto ai
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI&-4161537 | h<<15
	aa = e
	goto e
ak:
	aa = e
	goto e
y:
	cq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = cq
	goto z
A:
	aN = i
	goto B
C:
	aO = cr
	goto D
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 1) != 0 {
		goto al
	}
	al = d
am:
	c7 = m.G1
	if c7 == 0 {
		y = al
		goto h
	}
	am = al
	goto F
al:
	k = 0
	cu = m.G1
	if cu == 2 {
		goto an
	}
	ab = f
	aP = k
	aQ = k
	aR = k
ao:
	cD = m.G1
	if cD == 2 {
		goto ap
	}
	ac = k
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
	l = ab
	n = aP
	aW = k
	ae = aQ
	N = aR
	aX = k
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	ai = l
	aj = n
au:
	cP = m.G1
	a0 = 0
	if base.B2i32(cP == a0)|base.B2i32(ac == a0) != 0 {
		goto av
	}
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	P = ai
	a2 = aj
ay:
	cS = m.G1
	if cS != 0 {
		goto az
	}
	ak = N + 12
aA:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ac == 1) != 0 {
		goto aB
	}
	a3 = P
aC:
	cW = m.G1
	if cW == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = 1
	c6 = m.G1
	if c6 == a8 {
		z = f
		A = c
		B = d
		C = i
		D = a8
		goto a
	}
	al = a7
	goto am
an:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ab = cz
	aP = cA
	aQ = cC
	aR = cB
	goto ao
l:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a6
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ae
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a7 = 0
	goto k
ap:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ac = cJ
	goto aq
ar:
	cL = m.G0
	aS = 16
	L = cL - aS
	m.G0 = L
	ad = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ab
	cM = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(cM+aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aU & 2147418113
	l = aT
	n = aV
	aW = base.B2i32(aV == 858980353)
	ae = ad
	N = L
	aX = aU
	goto as
at:
	if aW != 0 {
		r = l
		s = n
		goto b
	}
	if n == 1145307137 {
		r = l
		s = n
		goto b
	}
	if aX&2 == 0 {
		goto aE
	}
	O = l
	q = n
aF:
	if q == 858980353 {
		r = O
		s = q
		goto b
	}
	ag = base.B2i32(q == 1145307137)
	if q == 1145307137 {
		r = O
		s = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O-4)))
	if ah != 0 {
		P = ah
		a2 = ag
		goto ay
	}
	r = ah
	s = ag
b:
	ai = r
	aj = s
	goto au
aE:
	aY = l
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	af = cO & -4
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if aZ&2 == 0 {
		aY = af
		goto aG
	}
	O = af
	q = aZ & 2147418113
	goto aF
av:
	a1 = 0
	m.StepsLeft = b - 1
	Fn10759(m, 16846408, 2, a1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a4 = ai
		a5 = aj
		a6 = a1
		goto l
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ak = a2
	goto aA
aB:
	Q = 1
	R = 0
	m.StepsLeft = b - 1
	cU = Fn10970(m, ae, P, Q, ak, R, R, R, R, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == Q {
		a4 = P
		a5 = ak
		a6 = Q
		goto l
	}
	a3 = cU
	goto aC
aD:
	m.G0 = N + 16
	a7 = a3
	goto k
G:
	t = am
	goto H
I:
	ba = c8
	goto J
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 2) != 0 {
		goto aH
	}
	an = t
aI:
	dd = m.G1
	if dd == 0 {
		y = an
		goto h
	}
	ao = an
	goto L
aH:
	m.StepsLeft = b - 1
	db = Fn10971(m, f)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		z = f
		A = c
		B = t
		C = i
		D = 2
		goto a
	}
	an = db
	goto aI
M:
	g = 0
	df = m.G1
	if df == 2 {
		goto aJ
	}
	ap = g
	aq = g
	bb = g
	bc = g
	bd = g
aK:
	dp = m.G1
	if dp == 2 {
		goto aL
	}
	ar = g
aM:
	dw = m.G1
	if dw == 0 {
		goto aN
	}
	bi = g
	o = bb
	au = bc
	av = g
	aw = bd
	bj = g
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	aA = o
aQ:
	dB = m.G1
	bm = 0
	if base.B2i32(dB == bm)|base.B2i32(ar == bm) != 0 {
		goto aR
	}
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	U = aA
aU:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ar == 1) != 0 {
		goto aV
	}
	bp = U
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dR = m.G1
	if dR == 1 {
		z = f
		A = c
		B = ao
		C = i
		D = 3
		goto a
	}
	bt = bs
	goto N
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	do = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ap = dk
	aq = dl
	bb = dm
	bc = do
	bd = dn
	goto aK
n:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = br
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = au
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 20
	bs = 0
	goto m
aL:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ar = dv
	goto aM
aN:
	dx = m.G0
	be = 16
	as = dx - be
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	dy = *(*int32)(unsafe.Add(a, uint32(at+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(dy+be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = bg & 2147418113
	bi = base.B2i32(bh == 858980353)
	o = bf
	au = at
	av = bh
	aw = as
	bj = bg
	goto aO
aP:
	if bi != 0 {
		v = o
		goto c
	}
	if av == 1145307137 {
		v = o
		goto c
	}
	if bj&2 == 0 {
		goto aY
	}
	T = o
	ay = av
aZ:
	if ay == 858980353 {
		v = T
		goto c
	}
	if ay == 1145307137 {
		v = T
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(T-4)))
	if az != 0 {
		U = az
		goto aU
	}
	v = az
c:
	aA = v
	goto aQ
aY:
	bk = o
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bk-4)))
	ax = dA & -4
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bl&2 == 0 {
		bk = ax
		goto a0
	}
	T = ax
	ay = bl & 2147418113
	goto aZ
aR:
	bn = 0
	m.StepsLeft = b - 1
	Fn10759(m, 16846408, 2, bn)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bq = aA
		br = bn
		goto n
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	w = 0
	m.StepsLeft = b - 1
	dF = Fn10970(m, au, U, ap, aq, w, w, w, w, w)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dG = m.G1
	if dG == bo {
		bq = U
		br = bo
		goto n
	}
	bp = dF
	goto aW
aX:
	m.G0 = aw + 16
	bs = bp
	goto m
O:
	if y&-3 == 0 {
		goto a1
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dT == 0 {
		goto i
	}
	goto P
a1:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 1
	aB = y
	goto g
Q:
	dV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aC = dV
	goto R
S:
	m.StepsLeft = b - 1
	dX = Fn3927(m, aC, f)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		z = f
		A = aC
		B = aB
		C = i
		D = 4
		goto a
	}
	goto i
T:
	m.StepsLeft = b
	return 2
}
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, N, O, P, Q, R, d, S, T, U, V, W, X, c, v, w int32
	var x, j, B, Y, Z, aa, ab, ac, ad, ae, k, af, e, ag, ah, C int32
	var D, E, f, g, ai, y, F, aj, G, ak, al, am, H, an, p, q int32
	var ao, ap, I, aq, z, ar, h, l, n, as, at, au, J, K, L, av int32
	var aw, A, ax, ay, az, r, s, t, u, aA, aB, aC, aD, aE, aF, i int32
	var aG, aH, aI int32
	o = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	v = l1
	w = l2
	x = l3
	j = o
	B = o
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	k = o
f:
	af = m.G1
	if af != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	E = o
	f = j
	g = e
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
l:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(k == G) != 0 {
		goto m
	}
n:
	al = m.G1
	if al == 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = c
r:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	z = q
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	h = z
	l = f
	n = g
b:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	au = m.G1
	if au == 0 {
		goto x
	}
	J = h
	K = l
	L = n
y:
	av = m.G1
	if av == 0 {
		goto z
	}
	A = J
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	az = m.G1
	if az == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = S
	v = T
	w = U
	x = V
	j = X
	B = W
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = u
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 24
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
	k = ae
	goto f
g:
	e = B
	goto h
i:
	if e != 0 {
		h = c
		l = j
		n = e
		goto b
	}
	if c&3 != 0 {
		h = c
		l = j
		n = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		h = c
		l = j
		n = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	f = C
	g = D
	goto j
k:
	y = E
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 19357652 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if F != 0 {
		y = F
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5019(m, g, 19357652)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		r = c
		s = f
		t = g
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if f&1 == 0 {
		goto F
	}
	p = H
G:
	if p == 0 {
		J = p
		K = f
		L = g
		goto y
	}
	q = p
	goto r
F:
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	p = an
	goto G
s:
	m.StepsLeft = b - 1
	ap = Fn4777(m, q, v, w, x)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		r = q
		s = f
		t = g
		u = I
		goto a
	}
	z = ap
	goto t
u:
	m.StepsLeft = b
	return z
v:
	m.StepsLeft = b - 1
	Fn5020(m, h, 16831487)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[47]))
	A = aw
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, A, 16831396, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		r = A
		s = K
		t = L
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, c, p, q, Z int32
	var r, aF, aG, aH, aI, aJ, aK, aL, d, aM, s, aN, aO, aa, G, ab int32
	var aP, aQ, t, aR, aS, H, ac, aT, ad, aU, aV, u, aW, ae, aX, af int32
	var I, ag, aY, aZ, v, w, a0, ah, a1, a2, J, a3, K, ai, g, a4 int32
	var x, h, a5, L, y, a6, a7, aj, a8, ak, z, e, a9, A, ba, bb int32
	var bc, bd, be, B, bf, bg, bh, bi, N, O, P, Q, bj, bk, bl, bm int32
	var bn, bo, bp, bq, al, am, br, bs, i, bt, bu, bv, bw, bx, by, bz int32
	var C, bA, bB, bC, an, bD, D, bE, bF, bG, R, bH, S, ao, ap, bI int32
	var aq, bJ, bK, bL, bM, bN, T, bO, bP, bQ, E, U, V, bR, bS, bT int32
	var bU, bV, bW, bX, W, bY, ar, bZ, b0, X, b1, as, b2, b3, at, au int32
	var b4, b5, b6, b7, b8, b9, Y, ca, cb, cc, cd, ce, j, k, l, n int32
	var cf, cg, ch, ci, cj, ck, o, cl, cm, cn int32
	F = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	c = l0
	p = l1
	q = l2
	Z = F
	r = F
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = F
h:
	aM = m.G1
	if aM != 0 {
		goto i
	}
	s = base.B2i32(2 <= uint32(c))
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = s
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	v = t
	w = r
n:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(d == ah) != 0 {
		goto o
	}
	J = c
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	K = J
	ai = v
	g = w
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	x = K
	h = ai
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	y = x
v:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	ak = h
x:
	z = y
	e = ak
b:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	D = z
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	R = D
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	S = R
	ao = e
	ap = g
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	ce = m.G1
	if ce == 0 {
		goto G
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
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	p = aE
	q = aB
	Z = aC
	r = aD
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = n
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	d = aL
	goto h
i:
	s = Z
	goto j
k:
	if s != 0 {
		S = c
		ao = s
		ap = r
		goto D
	}
	aO = m.G0
	aa = 16
	G = aO - aa
	m.G0 = G
	m.StepsLeft = b - 1
	ab = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	aP = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	aQ = Fn10719(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + aa
	t = base.B2i32(aQ != 0)
	goto l
m:
	if t != 0 {
		K = c
		ai = t
		g = r
		goto r
	}
	aS = m.G0
	H = aS - 16
	m.G0 = H
	m.StepsLeft = b - 1
	ac = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	aT = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	m.StepsLeft = b - 1
	ad = Fn10743(m, aT)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto H
	}
	u = 0
I:
	m.G0 = H + 16
	if u&1 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aW = Fn9892(m, u)
	a = m.M
	b = m.StepsLeft
	ae = aW
K:
	aX = m.G0
	af = 16
	I = aX - af
	m.G0 = I
	m.StepsLeft = b - 1
	ag = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	aY = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	aZ = Fn10718(m, aY)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + af
	v = ae
	w = aZ
	goto n
H:
	aU = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	u = aV
	goto I
J:
	ae = u<<8 | 14
	goto K
o:
	m.StepsLeft = b - 1
	a1 = Fn4813(m, q, v, c, p, 2393, w)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		j = c
		k = v
		l = w
		n = 0
		goto a
	}
	J = a1
	goto p
q:
	m.StepsLeft = b
	return J
s:
	x = base.B2i32(K == 0)
	h = 1
	goto t
u:
	if x != 0 {
		z = x
		e = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L == 2 {
		z = L
		e = h
		goto b
	}
	y = L
	goto v
w:
	m.StepsLeft = b - 1
	a7 = Fn7566(m, y)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a8 = m.G1
	if a8 == aj {
		j = y
		k = h
		l = g
		n = aj
		goto a
	}
	ak = a7
	goto x
y:
	A = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	N = e
	O = A
	P = A
	Q = A
M:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto N
	}
	al = A
O:
	if base.B2i32(bj == 0)|base.B2i32(al == 0) != 0 {
		goto P
	}
	i = Q
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		j = z
		k = e
		l = g
		n = 2
		goto a
	}
	D = an
	goto z
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	N = bf
	O = bg
	P = bh
	Q = bi
	goto M
S:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = am
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(C))) = N
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	an = 0
	goto c
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	al = bq
	goto O
P:
	am = 0
	m.StepsLeft = b - 1
	br = Fn5542(m, am, 20506, 16)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	i = br
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = P
	*(*int32)(unsafe.Add(a, uint32(i+8))) = O
	*(*int32)(unsafe.Add(a, uint32(i+4))) = N
	an = i
	goto c
A:
	m.StepsLeft = b - 1
	bF = Fn4901(m, q, 2395, D)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = D
		k = e
		l = g
		n = 3
		goto a
	}
	R = bF
	goto B
C:
	m.StepsLeft = b
	return R
E:
	aq = 0
	bJ = m.G1
	if bJ == 2 {
		goto T
	}
	E = S
	U = aq
	V = 1
U:
	bR = m.G1
	if bR == 2 {
		goto V
	}
	W = aq
W:
	bY = m.G1
	ar = 0
	if base.B2i32(bY == ar)|base.B2i32(W == ar) != 0 {
		goto X
	}
	X = E
Y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(W == 1) != 0 {
		goto Z
	}
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
ac:
	cd = m.G1
	if cd == 1 {
		j = S
		k = ao
		l = ap
		n = 4
		goto a
	}
	goto F
T:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	bP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	E = bO
	U = bP
	V = bQ
	goto U
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = au
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = at
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	goto ac
V:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = bX
	goto W
X:
	m.StepsLeft = b - 1
	bZ = Fn10738(m, E, U, V)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		at = E
		au = 0
		goto d
	}
	X = bZ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5150(m, X)
	a = m.M
	b = m.StepsLeft
	as = 1
	b2 = m.G1
	if b2 == as {
		at = X
		au = as
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, aN, d, c, W int32
	var X, Y, Z, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, aa, aX, aY int32
	var aZ, ab, B, ac, a0, ad, C, g, p, D, a1, ae, af, a2, a3, a4 int32
	var a5, a6, ag, a7, a8, q, ah, a9, ba, bb, bc, bd, be, bf, ai, bg int32
	var bh, E, bi, aj, bj, bk, ak, bl, bm, bn, bo, bp, bq, br, al, bs int32
	var bt, bu, am, bv, n, bw, bx, by, bz, bA, bB, F, bC, bD, bE, r int32
	var G, H, bF, bG, bH, bI, bJ, bK, bL, I, bM, an, bN, bO, bP, ao int32
	var bQ, bR, ap, bS, bT, bU, bV, bW, bX, J, bY, bZ, b0, aq, b1, b2 int32
	var b3, b4, ar, b5, s, b6, as, b7, b8, h, b9, ca, t, cb, cc, cd int32
	var ce, cf, i, cg, ch, ci, cj, ck, cl, K, u, L, v, N, at, cm int32
	var cn, co, cp, cq, cr, cs, O, ct, cu, e, P, w, Q, o, cv, au int32
	var R, cw, av, aw, cx, cy, S, cz, ax, T, U, cA, cB, ay, cC, cD int32
	var az, aA, aB, aC, cE, cF, cG, cH, cI, cJ, j, cK, cL, cM, cN, cO int32
	var x, y, z, A, cP, cQ, cR, cS, cT, cU, k, cV, cW, cX int32
	_, _ = bP, cB
	V = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	d = l0
	c = l1
	W = l2
	X = l3
	Y = l4
	Z = V
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	l = V
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	C = W
	g = X
	p = Y
	D = Z
m:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(l == ae) != 0 {
		goto n
	}
	n = p
o:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	s = c
s:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
	h = d
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aI
	c = aN
	W = aJ
	X = aK
	Y = aL
	Z = aM
	goto i
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = A
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto k
l:
	aW = m.G0
	aa = aW - 16
	m.G0 = aa
	aX = *(*int32)(unsafe.Add(a, _consts[48]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aY&32 != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ab = aZ
B:
	B = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac&8192 != 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	ad = a0
D:
	C = B
	g = aa
	p = ad
	D = aX
	goto m
A:
	ab = c + 12
	goto B
C:
	ad = int32(uint32(ac)>>15) & 127
	goto D
n:
	af = 0
	a2 = m.G1
	if a2 == 2 {
		goto E
	}
	q = p
	ah = af
F:
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	ai = af
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = ah
J:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ai == aj) != 0 {
		goto K
	}
	ak = q
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		x = d
		y = c
		z = p
		A = 0
		goto a
	}
	n = am
	goto o
E:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	q = a7
	ah = a8
	goto F
N:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	am = 0
	goto b
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, _consts[19]))
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	bj = Fn3907(m, E, q)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto N
	}
	ak = bj
	goto L
M:
	am = ak
	goto b
p:
	bx = m.G1
	if bx == 2 {
		goto O
	}
	r = d
	G = D
	H = n
P:
	bF = m.G1
	if bF == 2 {
		goto Q
	}
	I = 0
R:
	bM = m.G1
	an = 0
	if base.B2i32(bM == an)|base.B2i32(I == an) != 0 {
		goto S
	}
T:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(I == 1) != 0 {
		goto U
	}
V:
	bR = m.G1
	if bR == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	b1 = m.G1
	if b1 == aq {
		x = d
		y = c
		z = n
		A = aq
		goto a
	}
	goto q
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 12
	bB = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	r = bC
	G = bD
	H = bE
	goto P
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	goto c
Q:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	I = bL
	goto R
S:
	m.StepsLeft = b - 1
	Fn10596(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		ap = 0
		goto d
	}
	goto T
U:
	m.StepsLeft = b - 1
	bP = Fn10600(m, r, G, H)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bQ = m.G1
	if bQ == ao {
		ap = ao
		goto d
	}
	goto V
r:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 != 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ar = b4
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	s = b5
	goto s
W:
	ar = c + 12
	goto X
t:
	as = 2
	m.StepsLeft = b - 1
	b7 = Fn3909(m, as, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		x = d
		y = s
		z = n
		A = as
		goto a
	}
	h = b7
	goto u
v:
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
e:
	goto w
x:
	t = 0
	cb = m.G1
	if cb == 2 {
		goto Y
	}
	K = s
	u = 3169
	L = t
	v = 2415
	N = h
	at = t
Z:
	cm = m.G1
	if cm == 2 {
		goto aa
	}
	O = t
ab:
	ct = m.G1
	if ct == 0 {
		goto ac
	}
	w = K
	Q = L
	o = at
ad:
	cv = m.G1
	if w != 0 {
		goto ae
	}
	au = 1
af:
	R = 0
	cw = m.G1
	if base.B2i32(cw == R)|base.B2i32(O == R) != 0 {
		goto ag
	}
	av = R
ah:
	if av != 0 {
		goto ai
	}
	S = Q
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
	T = w
	U = u
al:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(O == 1) != 0 {
		goto am
	}
an:
	cD = m.G1
	if cD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		x = h
		y = s
		z = n
		A = 3
		goto a
	}
	goto y
Y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	K = cg
	u = ch
	L = ci
	v = cj
	N = ck
	at = cl
	goto Z
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aC
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	goto f
aa:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	O = cs
	goto ab
ac:
	cu = m.G0
	e = cu - 32
	m.G0 = e
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	w = base.B2i32(v == P)
	Q = P
	o = e
	goto ad
ae:
	au = cv
	goto af
ag:
	av = au
	goto ah
ai:
	aw = 0
	m.StepsLeft = b - 1
	cx = Fn7989(m, v, N, aw, -1)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		az = w
		aA = u
		aB = Q
		aC = aw
		goto g
	}
	S = cx
	goto aj
ak:
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ax
	T = o + 8
	U = ax
	goto al
am:
	m.StepsLeft = b - 1
	cB = Fn10979(m, 4974, T, S, U)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cC = m.G1
	if cC == ay {
		az = T
		aA = U
		aB = S
		aC = ay
		goto g
	}
	goto an
ao:
	m.G0 = o + 32
	goto f
z:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, c, j, k int32
	var l, d, F, ao, ap, aq, ar, as, at, au, n, av, aw, G, H, ax int32
	var I, J, K, L, ay, z, az, e, N, aA, aB, O, P, aC, aD, g int32
	var aE, aF, p, h, aG, aH, Q, aI, o, aJ, q, R, S, T, aK, A int32
	var B, C, r, aL, aM, U, V, W, X, Y, aN, D, Z, aa, ab, ac int32
	var aO, aP, E, aQ, aR, aS, s, t, u, v, w, x, aT, aU, aV, aW int32
	var aX, aY, i, aZ, a0, a1 int32
	y = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	c = l0
	j = l1
	k = l2
	l = l3
	d = l4
	F = y
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	n = y
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	e = F
	N = y
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
k:
	aB = m.G1
	O = 0
	if base.B2i32(aB == O)|base.B2i32(n == O) != 0 {
		goto l
	}
	g = l
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	p = j
	h = k
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	o = p
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	C = c
	r = d
s:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
u:
	U = C
	V = o
	W = h
	X = g
	Y = r
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	D = U
	Z = V
	aa = W
	ab = X
	ac = Y
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	E = D
z:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	m.StepsLeft = b
	return
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c = ai
	j = aj
	k = ak
	l = al
	d = am
	F = an
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = x
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 24
	m.StepsLeft = b
	return
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	n = au
	goto g
h:
	aw = m.G0
	G = 16
	H = aw - G
	m.G0 = H
	ax = m.G0
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	if I != 0 {
		z = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ax-G)+12)) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if L == K {
		z = K
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L+12)))
	z = ay
b:
	az = *(*int32)(unsafe.Add(a, uint32(z+312)))
	e = H
	N = base.B2i32(az == 2)
	goto i
j:
	if N != 0 {
		U = c
		V = j
		W = k
		X = l
		Y = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	goto k
l:
	P = 0
	m.StepsLeft = b - 1
	aC = Fn4987(m, P, j, k, l, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		s = c
		t = j
		u = k
		v = l
		w = d
		x = P
		goto a
	}
	g = aC
	goto m
n:
	aF = *(*int32)(unsafe.Add(a, _consts[49]))
	p = aF
	h = e + 12
	goto o
p:
	m.StepsLeft = b - 1
	aH = Fn9322(m, p, c, h)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		s = c
		t = p
		u = h
		v = g
		w = d
		x = Q
		goto a
	}
	o = aH
	goto q
r:
	if o == 0 {
		D = c
		Z = o
		aa = h
		ab = g
		ac = d
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		A = c
		B = 2
		goto c
	}
	R = 0
	S = base.B2i32(q&1 == R)
	if S == R {
		goto D
	}
	m.StepsLeft = b - 1
	aK = Fn9892(m, q)
	a = m.M
	b = m.StepsLeft
	A = S
	B = aK
c:
	C = A
	r = B
	goto s
D:
	T = q << 8
	A = T
	B = T | 14
	goto c
t:
	m.StepsLeft = b - 1
	Fn4992(m, g, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = C
		t = o
		u = h
		v = g
		w = r
		x = 2
		goto a
	}
	goto u
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	E = aP
	goto z
A:
	m.StepsLeft = b - 1
	Fn4979(m, E, 16907421, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = E
		t = Z
		u = aa
		v = ab
		w = ac
		x = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, c, d, q int32
	var y, H, I, am, an, ao, ap, aq, ar, as, e, at, au, J, av, n int32
	var f, aw, K, ax, ay, az, L, aA, N, aB, h, aC, r, aD, O, aE int32
	var aF, aG, aH, aI, s, aJ, aK, aL, aM, z, A, o, P, aN, aO, aP int32
	var aQ, aR, aS, aT, Q, aU, aV, B, C, aW, R, aX, aY, S, aZ, a0 int32
	var a1, a2, a3, a4, a5, t, a6, a7, a8, T, a9, U, V, ba, p, bb int32
	var bc, W, bd, be, bf, bg, bh, u, bi, bj, bk, bl, D, E, v, X int32
	var bm, bn, bo, bp, bq, br, bs, Y, bt, bu, F, G, bv, Z, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, w, bF, bG, bH, bI, bJ, aa, bK, bL int32
	var bM, bN, bO, i, j, k, bP, bQ, bR, bS, bT, bU, l, bV, bW, bX int32
	_, _ = bw, bK
	x = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	d = l1
	q = l2
	y = l3
	H = x
	I = x
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	e = x
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	n = H
	f = I
j:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(e == K) != 0 {
		goto k
	}
l:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	N = n
n:
	aB = m.G1
	if aB != 0 {
		goto o
	}
	h = base.B2i32(d == 0)
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	r = d
r:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
	U = r
t:
	V = U
u:
	ba = m.G1
	if ba != 0 {
		goto v
	}
	p = base.B2i32(q == 0)
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
y:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
b:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
e:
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
	c = ag
	d = al
	q = ah
	y = ai
	H = aj
	I = ak
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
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
	e = as
	goto h
i:
	au = m.G0
	J = au - 32
	m.G0 = J
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = av - 1
	f = J
	goto j
k:
	m.StepsLeft = b - 1
	Fn9453(m, c, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = d
		j = n
		k = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	az = Fn9457(m, c, 16899571, 14)
	a = m.M
	b = m.StepsLeft
	L = 1
	aA = m.G1
	if aA == L {
		i = d
		j = n
		k = L
		goto a
	}
	N = az
	goto n
o:
	h = N
	goto p
q:
	if h != 0 {
		V = d
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	r = f + 16
	goto r
s:
	O = 0
	aE = m.G1
	if aE == 2 {
		goto G
	}
	z = c
	A = 16812628
	o = r
	P = O
H:
	aN = m.G1
	if aN == 2 {
		goto I
	}
	Q = O
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	C = P
L:
	aW = m.G1
	R = 0
	if base.B2i32(aW == R)|base.B2i32(Q == R) != 0 {
		goto M
	}
	S = o
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		i = r
		j = h
		k = 2
		goto a
	}
	U = T
	goto t
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	z = aJ
	A = aK
	o = aL
	P = aM
	goto H
P:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	T = 0
	goto c
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Q = aT
	goto J
K:
	aV = m.G0
	B = aV - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	C = B
	goto L
M:
	m.StepsLeft = b - 1
	aX = Fn9296(m, z, A, o)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto P
	}
	S = aX
	goto N
O:
	m.G0 = C + 16
	T = S
	goto c
v:
	p = V
	goto w
x:
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto y
z:
	W = 0
	bd = m.G1
	if bd == 2 {
		goto Q
	}
	D = c
	E = 16904358
	v = f
	X = W
R:
	bm = m.G1
	if bm == 2 {
		goto S
	}
	Y = W
T:
	bt = m.G1
	if bt == 0 {
		goto U
	}
	G = X
V:
	bv = m.G1
	Z = 0
	if base.B2i32(bv == Z)|base.B2i32(Y == Z) != 0 {
		goto W
	}
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		i = p
		j = h
		k = 3
		goto a
	}
	goto b
Q:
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
	D = bi
	E = bj
	v = bk
	X = bl
	goto R
Z:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	goto d
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Y = bs
	goto T
U:
	bu = m.G0
	F = bu - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = v
	G = F
	goto V
W:
	m.StepsLeft = b - 1
	bw = Fn9296(m, D, E, v)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = G + 16
	goto d
A:
	aa = 1
	m.StepsLeft = b - 1
	bK = Fn9457(m, c, 17014968, aa)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aa {
		i = p
		j = h
		k = 4
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn4992(m, c, y)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = p
		j = h
		k = 5
		goto a
	}
	goto D
E:
	m.G0 = f + 32
	goto F
}
func Fn5106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, d, c, Y, Z, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, aV, aW, s, aX, t, aY, aa, u int32
	var aZ, E, h, ab, ac, ad, ae, F, af, ag, ah, G, ai, aj, a0, j int32
	var ak, k, v, a1, al, a2, a3, w, a4, a5, i, a6, a7, a8, a9, ba int32
	var bb, H, bc, bd, be, I, J, x, bf, bg, bh, bi, bj, bk, bl, K int32
	var bm, am, bn, bo, y, bp, an, bq, br, ao, ap, bs, bt, bu, bv, bw int32
	var bx, L, by, bz, bA, aq, ar, bB, e, bC, N, bD, O, as, P, bE int32
	var Q, bF, bG, bH, bI, bJ, R, bK, bL, bM, l, at, au, bN, bO, bP int32
	var bQ, bR, bS, bT, av, bU, aw, bV, z, A, bW, ax, S, bX, bY, f int32
	var bZ, T, ay, b0, az, aA, b1, b2, b3, b4, b5, b6, U, b7, b8, b9 int32
	var aB, ca, V, cb, W, aC, cc, aD, B, cd, ce, cf, cg, X, ch, ci int32
	var cj, n, o, p, q, ck, cl, cm, cn, co, cp, C, cq, cr, cs int32
	D = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = l0
	c = l1
	Y = D
	Z = D
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	g = D
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	k = Y
	v = Z
m:
	a1 = m.G1
	al = 0
	if base.B2i32(a1 == al)|base.B2i32(g == al) != 0 {
		goto n
	}
	w = c
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	i = v
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	e = w
s:
	bC = m.G1
	if bC != 0 {
		goto t
	}
	N = base.B2i32(d != 26)
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	P = N
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	V = P
y:
	cb = m.G1
	if cb == 0 {
		B = V
		goto z
	}
	W = V
d:
	aC = 1
	cc = m.G1
	if cc != 0 {
		goto A
	}
	aD = d<<(uint(aC)%32) | aC
B:
	B = aD
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	X = B
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	d = aJ
	c = aM
	Y = aK
	Z = aL
	goto i
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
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
	g = aT
	goto k
l:
	aV = *(*int32)(unsafe.Add(a, _consts[50]))
	if c&3 == 0 {
		h = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		goto J
	}
	s = c + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		j = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		j = t
		goto c
	}
	aa = 3
	u = c + aa
	if u&aa == 0 {
		h = u
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		j = u
		goto c
	}
	E = c + 4
	if E&3 != 0 {
		j = E
		goto c
	}
	h = E
b:
	ab = h - 5
	ac = h - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	F = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = F
		goto K
	}
	ah = ae
	G = F
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a0 != 0 {
		ah = aj
		G = G + ai
		goto L
	}
	j = aj
c:
	ak = j - c
M:
	k = aV
	v = ak
	goto m
J:
	ak = 0
	goto M
n:
	m.StepsLeft = b - 1
	a2 = Fn9884(m, c, v)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		n = c
		o = k
		p = v
		q = 0
		goto a
	}
	w = a2
	goto o
p:
	a5 = *(*int32)(unsafe.Add(a, _consts[51]))
	i = a5
	goto q
r:
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	I = k
	J = w
	x = i
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	K = 0
Q:
	bm = m.G1
	am = 0
	if base.B2i32(bm == am)|base.B2i32(K == am) != 0 {
		goto R
	}
	y = x
S:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(K == 1) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = 1
	bB = m.G1
	if bB == ar {
		n = w
		o = k
		p = i
		q = ar
		goto a
	}
	e = aq
	goto s
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	be = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = bc
	J = bd
	x = be
	goto O
f:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ap
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = I
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	aq = 0
	goto e
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto Q
R:
	m.StepsLeft = b - 1
	bn = Fn4334(m, I, J, x)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ao = x
		ap = 0
		goto f
	}
	y = bn
	goto S
T:
	m.StepsLeft = b - 1
	Fn11009(m, y)
	a = m.M
	b = m.StepsLeft
	an = 1
	bq = m.G1
	if bq == an {
		ao = y
		ap = an
		goto f
	}
	goto U
V:
	aq = y
	goto e
t:
	N = k
	goto u
v:
	if N != 0 {
		goto W
	}
	O = 20111960
X:
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	W = O
	goto d
Y:
	as = base.B2i32(0 <= d+1073741824)
	if 0 <= d+1073741824 {
		W = as
		goto d
	}
	P = as
	goto w
W:
	if d != 6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = e
	O = 20111956
	goto X
x:
	Q = 0
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	l = d
	at = Q
	au = Q
aa:
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	av = Q
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	z = at
	A = au
ae:
	bW = m.G1
	ax = 0
	if base.B2i32(bW == ax)|base.B2i32(av == ax) != 0 {
		goto af
	}
	f = z
ag:
	bZ = m.G1
	if bZ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G1
	if ca == 1 {
		n = e
		o = P
		p = i
		q = 2
		goto a
	}
	V = aB
	goto y
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	l = bK
	at = bL
	au = bM
	goto aa
ai:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aB = 0
	goto g
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	av = bT
	goto ac
ad:
	aw = l >> 31
	bV = *(*int32)(unsafe.Add(a, _consts[20]))
	z = bV
	A = aw ^ l - aw
	goto ae
af:
	S = 1
	m.StepsLeft = b - 1
	bX = Fn4117(m, z, S, S)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == S {
		goto ai
	}
	f = bX
	goto ag
ah:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T&16384 != 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = A
	az = T
	aA = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aA
	if l < 0 {
		goto al
	}
am:
	aB = f
	goto g
aj:
	ay = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	az = ay
	aA = A
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = az & -8193
	goto am
A:
	aD = W
	goto B
C:
	m.StepsLeft = b - 1
	Fn10674(m, e, 16837507, B)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = e
		o = B
		p = i
		q = 3
		goto a
	}
	goto D
E:
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	X = cg
	goto F
G:
	m.StepsLeft = b - 1
	Fn9331(m, X, d, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = e
		o = X
		p = i
		q = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return e
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bk, bl, bm, bn, bo, r, bp, bq, br, bs, bt, s, e, E, aD int32
	var U, bu, bv, bw, bx, by, bz, bA, g, bB, bC, aE, V, aF, bD, bE int32
	var F, bF, bG, W, aG, bH, aH, bI, bJ, G, aI, aJ, bK, aK, H, X int32
	var bL, aL, Y, bM, bN, bO, bP, bQ, h, bR, bS, bT, bU, bV, bW, I int32
	var Z, aa, ab, ac, aM, bX, bY, bZ, b0, b1, b2, b3, aN, b4, b5, ad int32
	var b6, aO, b7, b8, aP, b9, ca, cb, cc, cd, ce, cf, i, cg, ch, ci int32
	var aQ, cj, ae, ck, j, aR, af, cl, cm, cn, t, k, co, aS, cp, cq int32
	var aT, cr, ag, cs, u, ct, cu, aU, ah, aV, cv, cw, v, cx, J, cy int32
	var cz, cA, cB, cC, c, cD, cE, cF, cG, cH, cI, cJ, cK, ai, aj, ak int32
	var al, am, aW, aX, aY, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, an int32
	var ao, cU, cV, a0, K, ap, aq, ar, cW, a1, cX, cY, a2, cZ, c0, c1 int32
	var c2, c3, c4, c5, d, c6, c7, c8, a3, c9, l, da, L, db, dc, dd int32
	var de, df, N, dg, dh, di, dj, f, n, w, a4, dk, dl, dm, dn, do int32
	var dp, dq, as, dr, o, ds, dt, a5, a6, a7, O, P, du, at, a8, dv int32
	var a9, dw, dx, dy, Q, R, dz, dA, au, dB, ba, dC, dD, bb, bc, bd int32
	var be, dE, dF, dG, dH, dI, dJ, S, dK, dL, dM, dN, dO, av, dP, dQ int32
	var dR, dS, dT, p, dU, dV, dW, dX, dY, dZ, aw, ax, ay, az, bf, bg int32
	var d0, d1, d2, d3, d4, d5, d6, bh, d7, d8, aA, bi, aB, aC, d9, bj int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, q, ej, ek, el, em, en, x int32
	var y, z, A, B, C, eo, ep, eq, er, es, et, D, eu, ev, ew int32
	_ = ea
	T = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	s = l0
	e = l1
	E = l2
	aD = T
	U = T
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	g = T
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	F = aD
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	H = F
	X = U
o:
	bL = m.G1
	aL = 0
	if base.B2i32(bL == aL)|base.B2i32(g == aL) != 0 {
		goto p
	}
	ae = s
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	j = ae
	aR = H
	af = X
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	t = E
	k = aR
u:
	co = m.G1
	if t != 0 {
		goto v
	}
	aS = 1
w:
	if aS != 0 {
		goto x
	}
	u = t
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	v = af
A:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	l = e
C:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bp
	e = bt
	E = bq
	aD = br
	U = bs
	goto i
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = C
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(D))) = x
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = B
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = b
	return 0
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	g = bA
	goto k
l:
	bC = m.G0
	aE = 16
	V = bC - aE
	m.G0 = V
	m.StepsLeft = b - 1
	aF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	bD = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	bE = Fn10719(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aE
	F = base.B2i32(bE != 0)
	goto m
n:
	if F != 0 {
		j = s
		aR = F
		af = U
		goto s
	}
	bG = m.G0
	W = bG - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aG = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aG
	bH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	m.StepsLeft = b - 1
	aH = Fn10743(m, bH)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto I
	}
	G = 0
J:
	m.G0 = W + 16
	aI = 0
	aJ = base.B2i32(G&1 == aI)
	if aJ == aI {
		goto K
	}
	m.StepsLeft = b - 1
	bK = Fn9892(m, G)
	a = m.M
	b = m.StepsLeft
	aK = bK
L:
	H = aK
	X = aJ
	goto o
I:
	bI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	G = bJ
	goto J
K:
	aK = G<<8 | 14
	goto L
p:
	Y = 0
	bM = m.G1
	if bM == 2 {
		goto M
	}
	I = E
	Z = H
	aa = s
	ab = e
	ac = Y
	aM = Y
N:
	bX = m.G1
	if bX == 2 {
		goto O
	}
	aN = Y
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	ad = aM
R:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(aN == aO) != 0 {
		goto S
	}
	aP = I
T:
	b9 = m.G1
	if b9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		x = s
		y = e
		z = E
		A = H
		B = X
		C = 0
		goto a
	}
	ae = aQ
	goto q
M:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = bR
	Z = bS
	aa = bT
	ab = bU
	ac = bV
	aM = bW
	goto N
V:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aQ = 0
	goto c
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aN = b3
	goto P
Q:
	m.StepsLeft = b - 1
	b5 = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	ad = b5
	goto R
S:
	m.StepsLeft = b - 1
	b7 = Fn4813(m, I, Z, aa, ab, ac, ad)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto V
	}
	aP = b7
	goto T
U:
	aQ = aP
	goto c
r:
	m.StepsLeft = b
	return ae
t:
	cm = *(*int32)(unsafe.Add(a, _consts[54]))
	cn = *(*int32)(unsafe.Add(a, _consts[55]))
	t = cn
	k = cm
	goto u
v:
	aS = co
	goto w
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto W
	}
	ag = t
X:
	cs = m.G1
	if cs == 0 {
		goto Y
	}
Z:
	u = ag
	goto y
W:
	m.StepsLeft = b - 1
	cq = Fn9884(m, 16847470, 4)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cr = m.G1
	if cr == aT {
		x = j
		y = e
		z = t
		A = k
		B = af
		C = aT
		goto a
	}
	ag = cq
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[55])) = ag
	goto Z
z:
	cu = m.G0
	aU = 16
	ah = cu - aU
	m.G0 = ah
	m.StepsLeft = b - 1
	aV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aV
	cv = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	cw = Fn10718(m, cv)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aU
	v = base.B2i32(cw != 0)
	goto A
B:
	J = 0
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	ai = k
	aj = u
	ak = j
	al = e
	am = v
	aW = J
	aX = J
	aY = J
ab:
	cL = m.G1
	if cL == 2 {
		goto ac
	}
	aZ = J
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	K = am
	ap = aW
	aq = aX
	ar = aY
af:
	cW = m.G1
	a1 = 0
	if base.B2i32(cW == a1)|base.B2i32(aZ == a1) != 0 {
		goto ag
	}
	a2 = K
ah:
	cZ = m.G1
	if cZ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = m.G1
	if c9 == 1 {
		x = j
		y = e
		z = u
		A = k
		B = v
		C = 2
		goto a
	}
	l = a3
	goto C
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = cD
	aj = cE
	ak = cF
	al = cG
	am = cH
	aW = cK
	aX = cI
	aY = cJ
	goto ab
aj:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 32
	a3 = 0
	goto d
ac:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cR
	goto ad
ae:
	cT = m.G0
	an = cT - 16
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	cU = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	if am != 0 {
		goto ak
	}
	a0 = 1
al:
	K = a0
	ap = cV
	aq = an
	ar = ao
	goto af
ak:
	a0 = 4
	goto al
ag:
	m.StepsLeft = b - 1
	cX = Fn10959(m, ar, ai, aj, ak, al, K, ap)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aj
	}
	a2 = cX
	goto ah
ai:
	m.G0 = aq + 16
	a3 = a2
	goto d
D:
	L = 0
	db = m.G1
	if db == 2 {
		goto am
	}
	f = l
	n = 19359568
	w = L
	a4 = L
an:
	dk = m.G1
	if dk == 2 {
		goto ao
	}
	as = L
ap:
	dr = m.G1
	if dr != 0 {
		goto aq
	}
	o = base.B2i32(f == 0)
ar:
	ds = m.G1
	if ds == 0 {
		goto as
	}
	a7 = L
	O = w
	P = o
at:
	du = m.G1
	if du == 0 {
		goto au
	}
av:
	dv = m.G1
	a9 = 0
	if base.B2i32(dv == a9)|base.B2i32(as == a9) != 0 {
		goto aw
	}
ax:
	dx = m.G1
	if dx == 0 {
		goto ay
	}
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	Q = O
	R = P
b:
	dz = m.G1
	if dz == 0 {
		goto aB
	}
	au = n
aC:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(as == 1) != 0 {
		goto aD
	}
aE:
	dD = m.G1
	if dD == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dN = m.G1
	if dN == 1 {
		x = j
		y = l
		z = u
		A = k
		B = v
		C = 3
		goto a
	}
	goto E
am:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	dh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	di = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = dg
	n = dh
	w = dj
	a4 = di
	goto an
f:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = be
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bc
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto e
ao:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	as = dq
	goto ap
aq:
	o = a4
	goto ar
as:
	if o != 0 {
		Q = w
		R = o
		goto b
	}
	if f&3 != 0 {
		Q = w
		R = o
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if dt&31 != 12 {
		Q = w
		R = o
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	a6 = a5 & -2
	a7 = a6
	O = a5
	P = a6
	goto at
au:
	at = a7
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == at {
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if a8 != 0 {
		at = a8
		goto aG
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5019(m, P, n)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bb = n
		bc = O
		bd = P
		be = 0
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if O&1 == 0 {
	}
	goto e
aB:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	au = dA
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5020(m, f, au)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dC = m.G1
	if dC == ba {
		bb = au
		bc = Q
		bd = R
		be = ba
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	av = 0
	dP = m.G1
	if dP == 2 {
		goto aH
	}
	aw = 2567
	ax = l
	ay = 2575
	az = l
	bf = av
	bg = av
aI:
	d0 = m.G1
	if d0 == 2 {
		goto aJ
	}
	bh = av
aK:
	d7 = m.G1
	if d7 == 0 {
		goto aL
	}
	aB = bf
	aC = bg
aM:
	d9 = m.G1
	bj = 0
	if base.B2i32(d9 == bj)|base.B2i32(bh == bj) != 0 {
		goto aN
	}
aO:
	ec = m.G1
	if ec == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		x = j
		y = l
		z = u
		A = k
		B = v
		C = 4
		goto a
	}
	goto G
aH:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aw = dU
	ax = dV
	ay = dW
	az = dX
	bf = dZ
	bg = dY
	goto aI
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
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aB
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	goto g
aJ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bh = d6
	goto aK
aL:
	d8 = m.G0
	aA = d8 - 16
	m.G0 = aA
	m.StepsLeft = b - 1
	bi = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	aB = bi
	aC = aA
	goto aM
aN:
	m.StepsLeft = b - 1
	ea = Fn5193(m, aB, aw, ax, ay, az)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = aC + 16
	goto g
H:
	m.StepsLeft = b
	return 2
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bk, bl, bm, bn, bo, r, bp, bq, br, bs, bt, s, e, E, aD int32
	var U, bu, bv, bw, bx, by, bz, bA, g, bB, bC, aE, V, aF, bD, bE int32
	var F, bF, bG, W, aG, bH, aH, bI, bJ, G, aI, aJ, bK, aK, H, X int32
	var bL, aL, Y, bM, bN, bO, bP, bQ, h, bR, bS, bT, bU, bV, bW, I int32
	var Z, aa, ab, ac, aM, bX, bY, bZ, b0, b1, b2, b3, aN, b4, b5, ad int32
	var b6, aO, b7, b8, aP, b9, ca, cb, cc, cd, ce, cf, i, cg, ch, ci int32
	var aQ, cj, ae, ck, j, aR, af, cl, cm, cn, t, k, co, aS, cp, cq int32
	var aT, cr, ag, cs, u, ct, cu, aU, ah, aV, cv, cw, v, cx, J, cy int32
	var cz, cA, cB, cC, c, cD, cE, cF, cG, cH, cI, cJ, cK, ai, aj, ak int32
	var al, am, aW, aX, aY, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, an int32
	var ao, cU, cV, a0, K, ap, aq, ar, cW, a1, cX, cY, a2, cZ, c0, c1 int32
	var c2, c3, c4, c5, d, c6, c7, c8, a3, c9, l, da, L, db, dc, dd int32
	var de, df, N, dg, dh, di, dj, f, n, w, a4, dk, dl, dm, dn, do int32
	var dp, dq, as, dr, o, ds, dt, a5, a6, a7, O, P, du, at, a8, dv int32
	var a9, dw, dx, dy, Q, R, dz, dA, au, dB, ba, dC, dD, bb, bc, bd int32
	var be, dE, dF, dG, dH, dI, dJ, S, dK, dL, dM, dN, dO, av, dP, dQ int32
	var dR, dS, dT, p, dU, dV, dW, dX, dY, dZ, aw, ax, ay, az, bf, bg int32
	var d0, d1, d2, d3, d4, d5, d6, bh, d7, d8, aA, bi, aB, aC, d9, bj int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, q, ej, ek, el, em, en, x int32
	var y, z, A, B, C, eo, ep, eq, er, es, et, D, eu, ev, ew int32
	_ = ea
	T = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	s = l0
	e = l1
	E = l2
	aD = T
	U = T
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	g = T
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	F = aD
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	H = F
	X = U
o:
	bL = m.G1
	aL = 0
	if base.B2i32(bL == aL)|base.B2i32(g == aL) != 0 {
		goto p
	}
	ae = s
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	j = ae
	aR = H
	af = X
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	t = E
	k = aR
u:
	co = m.G1
	if t != 0 {
		goto v
	}
	aS = 1
w:
	if aS != 0 {
		goto x
	}
	u = t
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	v = af
A:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	l = e
C:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bp
	e = bt
	E = bq
	aD = br
	U = bs
	goto i
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = C
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(D))) = x
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = B
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = b
	return 0
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	g = bA
	goto k
l:
	bC = m.G0
	aE = 16
	V = bC - aE
	m.G0 = V
	m.StepsLeft = b - 1
	aF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	bD = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	bE = Fn10719(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aE
	F = base.B2i32(bE != 0)
	goto m
n:
	if F != 0 {
		j = s
		aR = F
		af = U
		goto s
	}
	bG = m.G0
	W = bG - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aG = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aG
	bH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	m.StepsLeft = b - 1
	aH = Fn10743(m, bH)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto I
	}
	G = 0
J:
	m.G0 = W + 16
	aI = 0
	aJ = base.B2i32(G&1 == aI)
	if aJ == aI {
		goto K
	}
	m.StepsLeft = b - 1
	bK = Fn9892(m, G)
	a = m.M
	b = m.StepsLeft
	aK = bK
L:
	H = aK
	X = aJ
	goto o
I:
	bI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	G = bJ
	goto J
K:
	aK = G<<8 | 14
	goto L
p:
	Y = 0
	bM = m.G1
	if bM == 2 {
		goto M
	}
	I = E
	Z = H
	aa = s
	ab = e
	ac = Y
	aM = Y
N:
	bX = m.G1
	if bX == 2 {
		goto O
	}
	aN = Y
P:
	b4 = m.G1
	if b4 == 0 {
		goto Q
	}
	ad = aM
R:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(aN == aO) != 0 {
		goto S
	}
	aP = I
T:
	b9 = m.G1
	if b9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cj = m.G1
	if cj == 1 {
		x = s
		y = e
		z = E
		A = H
		B = X
		C = 0
		goto a
	}
	ae = aQ
	goto q
M:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = bR
	Z = bS
	aa = bT
	ab = bU
	ac = bV
	aM = bW
	goto N
V:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aQ = 0
	goto c
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aN = b3
	goto P
Q:
	m.StepsLeft = b - 1
	b5 = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	ad = b5
	goto R
S:
	m.StepsLeft = b - 1
	b7 = Fn4813(m, I, Z, aa, ab, ac, ad)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto V
	}
	aP = b7
	goto T
U:
	aQ = aP
	goto c
r:
	m.StepsLeft = b
	return ae
t:
	cm = *(*int32)(unsafe.Add(a, _consts[54]))
	cn = *(*int32)(unsafe.Add(a, _consts[55]))
	t = cn
	k = cm
	goto u
v:
	aS = co
	goto w
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto W
	}
	ag = t
X:
	cs = m.G1
	if cs == 0 {
		goto Y
	}
Z:
	u = ag
	goto y
W:
	m.StepsLeft = b - 1
	cq = Fn9884(m, 16847470, 4)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cr = m.G1
	if cr == aT {
		x = j
		y = e
		z = t
		A = k
		B = af
		C = aT
		goto a
	}
	ag = cq
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[55])) = ag
	goto Z
z:
	cu = m.G0
	aU = 16
	ah = cu - aU
	m.G0 = ah
	m.StepsLeft = b - 1
	aV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aV
	cv = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	cw = Fn10718(m, cv)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aU
	v = base.B2i32(cw != 0)
	goto A
B:
	J = 0
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	ai = k
	aj = u
	ak = j
	al = e
	am = v
	aW = J
	aX = J
	aY = J
ab:
	cL = m.G1
	if cL == 2 {
		goto ac
	}
	aZ = J
ad:
	cS = m.G1
	if cS == 0 {
		goto ae
	}
	K = am
	ap = aW
	aq = aX
	ar = aY
af:
	cW = m.G1
	a1 = 0
	if base.B2i32(cW == a1)|base.B2i32(aZ == a1) != 0 {
		goto ag
	}
	a2 = K
ah:
	cZ = m.G1
	if cZ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = m.G1
	if c9 == 1 {
		x = j
		y = e
		z = u
		A = k
		B = v
		C = 2
		goto a
	}
	l = a3
	goto C
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = cD
	aj = cE
	ak = cF
	al = cG
	am = cH
	aW = cK
	aX = cI
	aY = cJ
	goto ab
aj:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 32
	a3 = 0
	goto d
ac:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cR
	goto ad
ae:
	cT = m.G0
	an = cT - 16
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	cU = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	if am != 0 {
		goto ak
	}
	a0 = 1
al:
	K = a0
	ap = cV
	aq = an
	ar = ao
	goto af
ak:
	a0 = 4
	goto al
ag:
	m.StepsLeft = b - 1
	cX = Fn10959(m, ar, ai, aj, ak, al, K, ap)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aj
	}
	a2 = cX
	goto ah
ai:
	m.G0 = aq + 16
	a3 = a2
	goto d
D:
	L = 0
	db = m.G1
	if db == 2 {
		goto am
	}
	f = l
	n = 19359568
	w = L
	a4 = L
an:
	dk = m.G1
	if dk == 2 {
		goto ao
	}
	as = L
ap:
	dr = m.G1
	if dr != 0 {
		goto aq
	}
	o = base.B2i32(f == 0)
ar:
	ds = m.G1
	if ds == 0 {
		goto as
	}
	a7 = L
	O = w
	P = o
at:
	du = m.G1
	if du == 0 {
		goto au
	}
av:
	dv = m.G1
	a9 = 0
	if base.B2i32(dv == a9)|base.B2i32(as == a9) != 0 {
		goto aw
	}
ax:
	dx = m.G1
	if dx == 0 {
		goto ay
	}
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	Q = O
	R = P
b:
	dz = m.G1
	if dz == 0 {
		goto aB
	}
	au = n
aC:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(as == 1) != 0 {
		goto aD
	}
aE:
	dD = m.G1
	if dD == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dN = m.G1
	if dN == 1 {
		x = j
		y = l
		z = u
		A = k
		B = v
		C = 3
		goto a
	}
	goto E
am:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 16
	df = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	dh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	di = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = dg
	n = dh
	w = dj
	a4 = di
	goto an
f:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = be
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bc
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto e
ao:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	as = dq
	goto ap
aq:
	o = a4
	goto ar
as:
	if o != 0 {
		Q = w
		R = o
		goto b
	}
	if f&3 != 0 {
		Q = w
		R = o
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if dt&31 != 12 {
		Q = w
		R = o
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	a6 = a5 & -2
	a7 = a6
	O = a5
	P = a6
	goto at
au:
	at = a7
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == at {
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if a8 != 0 {
		at = a8
		goto aG
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5019(m, P, n)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bb = n
		bc = O
		bd = P
		be = 0
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if O&1 == 0 {
	}
	goto e
aB:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	au = dA
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5020(m, f, au)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dC = m.G1
	if dC == ba {
		bb = au
		bc = Q
		bd = R
		be = ba
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	av = 0
	dP = m.G1
	if dP == 2 {
		goto aH
	}
	aw = 2585
	ax = l
	ay = 2575
	az = l
	bf = av
	bg = av
aI:
	d0 = m.G1
	if d0 == 2 {
		goto aJ
	}
	bh = av
aK:
	d7 = m.G1
	if d7 == 0 {
		goto aL
	}
	aB = bf
	aC = bg
aM:
	d9 = m.G1
	bj = 0
	if base.B2i32(d9 == bj)|base.B2i32(bh == bj) != 0 {
		goto aN
	}
aO:
	ec = m.G1
	if ec == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		x = j
		y = l
		z = u
		A = k
		B = v
		C = 4
		goto a
	}
	goto G
aH:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 24
	dT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aw = dU
	ax = dV
	ay = dW
	az = dX
	bf = dZ
	bg = dY
	goto aI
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
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aB
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	goto g
aJ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bh = d6
	goto aK
aL:
	d8 = m.G0
	aA = d8 - 16
	m.G0 = aA
	m.StepsLeft = b - 1
	bi = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	aB = bi
	aC = aA
	goto aM
aN:
	m.StepsLeft = b - 1
	ea = Fn5193(m, aB, aw, ax, ay, az)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = aC + 16
	goto g
H:
	m.StepsLeft = b
	return 2
}
func Fn5465(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, q, U, V, W, c, C, i, X, Y, Z int32
	var aa, ab, ac, ad, j, ae, e, af, ag, D, E, f, F, g, ah, z int32
	var G, ai, H, aj, ak, al, I, am, k, an, ao, r, ap, aq, J, ar int32
	var A, as, h, l, n, at, au, av, K, L, N, aw, ax, B, ay, az int32
	var aA, s, t, u, v, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ int32
	var aK, d, aL, x, o, O, y int64
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	C = p
	i = p
	d = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	j = p
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	f = e
	F = p
	g = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(j == H) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	r = c
	x = d
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	h = A
	l = f
	n = g
	o = x
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	K = h
	L = l
	N = n
	O = o
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	B = K
A:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = U
	C = W
	i = V
	d = aK
	goto d
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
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
	j = ad
	goto f
g:
	e = C
	goto h
i:
	if e != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	if c&3 != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	f = E
	F = E
	g = D
	goto j
k:
	z = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19359656 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if G != 0 {
		z = G
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5019(m, f, 19359656)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = c
		t = f
		u = g
		y = d
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if g&1 == 0 {
		goto F
	}
	k = I
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if an == 0 {
		K = k
		L = f
		N = g
		O = d
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k+72)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+80)))
	r = ao
	x = aL
	goto r
F:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	k = am
	goto G
s:
	m.StepsLeft = b - 1
	aq = Fn10258(m, x, r)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		s = r
		t = f
		u = g
		y = x
		v = J
		goto a
	}
	A = aq
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5020(m, h, 16798913)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = h
		t = l
		u = n
		y = o
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ax
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16798918, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = B
		t = L
		u = N
		y = O
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5466(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, q, U, V, W, c, C, i, X, Y, Z int32
	var aa, ab, ac, ad, j, ae, e, af, ag, D, E, f, F, g, ah, z int32
	var G, ai, H, aj, ak, al, I, am, k, an, ao, r, ap, aq, J, ar int32
	var A, as, h, l, n, at, au, av, K, L, N, aw, ax, B, ay, az int32
	var aA, s, t, u, v, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ int32
	var aK, d, aL, x, o, O, y int64
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	C = p
	i = p
	d = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	j = p
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	f = e
	F = p
	g = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(j == H) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	r = c
	x = d
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	h = A
	l = f
	n = g
	o = x
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	K = h
	L = l
	N = n
	O = o
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	B = K
A:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = U
	C = W
	i = V
	d = aK
	goto d
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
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
	j = ad
	goto f
g:
	e = C
	goto h
i:
	if e != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	if c&3 != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	f = E
	F = E
	g = D
	goto j
k:
	z = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19359656 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if G != 0 {
		z = G
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5019(m, f, 19359656)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = c
		t = f
		u = g
		y = d
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if g&1 == 0 {
		goto F
	}
	k = I
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if an == 0 {
		K = k
		L = f
		N = g
		O = d
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k+88)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+96)))
	r = ao
	x = aL
	goto r
F:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	k = am
	goto G
s:
	m.StepsLeft = b - 1
	aq = Fn10258(m, x, r)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		s = r
		t = f
		u = g
		y = x
		v = J
		goto a
	}
	A = aq
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5020(m, h, 16798913)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = h
		t = l
		u = n
		y = o
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ax
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16798918, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = B
		t = L
		u = N
		y = O
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5467(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, P, Q, R, S, T, q, U, V, W, c, C, i, X, Y, Z int32
	var aa, ab, ac, ad, j, ae, e, af, ag, D, E, f, F, g, ah, z int32
	var G, ai, H, aj, ak, al, I, am, k, an, ao, r, ap, aq, J, ar int32
	var A, as, h, l, n, at, au, av, K, L, N, aw, ax, B, ay, az int32
	var aA, s, t, u, v, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ int32
	var aK, d, aL, x, o, O, y int64
	p = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	c = l0
	C = p
	i = p
	d = 0
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	j = p
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	f = e
	F = p
	g = i
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(j == H) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	r = c
	x = d
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	h = A
	l = f
	n = g
	o = x
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	K = h
	L = l
	N = n
	O = o
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	B = K
A:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(q)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = U
	C = W
	i = V
	d = aK
	goto d
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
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
	j = ad
	goto f
g:
	e = C
	goto h
i:
	if e != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	if c&3 != 0 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		h = c
		l = e
		n = i
		o = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	f = E
	F = E
	g = D
	goto j
k:
	z = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19359656 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if G != 0 {
		z = G
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5019(m, f, 19359656)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		s = c
		t = f
		u = g
		y = d
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = c + 20
	if g&1 == 0 {
		goto F
	}
	k = I
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+144))))
	if an == 0 {
		K = k
		L = f
		N = g
		O = d
		goto y
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k+104)))
	ao = *(*int32)(unsafe.Add(a, uint32(k+112)))
	r = ao
	x = aL
	goto r
F:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	k = am
	goto G
s:
	m.StepsLeft = b - 1
	aq = Fn10258(m, x, r)
	a = m.M
	b = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		s = r
		t = f
		u = g
		y = x
		v = J
		goto a
	}
	A = aq
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5020(m, h, 16798913)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		s = h
		t = l
		u = n
		y = o
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ax
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16798918, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = B
		t = L
		u = N
		y = O
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5516(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, q, j, D int32
	var E, F, G, al, am, an, ao, ap, aq, ar, x, as, at, H, I, au int32
	var c, f, d, k, av, aw, ax, l, ay, J, K, az, aA, aB, aC, aD int32
	var r, aE, aF, aG, aH, n, o, s, t, aI, aJ, aK, aL, aM, aN, aO int32
	var y, aP, aQ, L, aR, aS, N, aT, aU, z, aV, u, aW, aX, O, aY int32
	var P, aZ, Q, R, a0, a1, a2, a3, a4, a5, v, a6, a7, a8, A, a9 int32
	var g, ba, bb, bc, bd, be, p, w, bf, bg, S, bh, bi, bj, T, B int32
	var bk, bl, U, bm, V, C, bn, W, X, Y, Z, bo, bp, bq, br, bs int32
	var bt, h, bu, bv, bw int32
	var bx, by int64
	i = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	q = l0
	j = l1
	D = i
	E = i
	F = i
	G = i
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	x = i
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	c = D
	f = E
	d = F
	k = G
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	l = k
m:
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(x == J) != 0 {
		goto n
	}
	g = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	p = g
	w = l
a:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	B = c
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
	V = p
u:
	C = V
c:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	q = af
	j = ak
	D = ag
	E = ai
	F = ah
	G = aj
	goto g
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = Z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Y
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	x = ar
	goto i
j:
	at = m.G0
	H = at - 32
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(j+12)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	c = au
	f = I
	d = H
	k = base.B2i32(I == 0)
	goto k
l:
	if k == 0 {
		goto w
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ax != 0 {
		p = f
		w = k
		goto a
	}
x:
	l = base.B2i32(f != 0)
	goto m
w:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aw == 0 {
		goto x
	}
	p = f
	w = k
	goto a
n:
	K = 0
	az = m.G1
	if az == 2 {
		goto y
	}
	n = -2
	o = q
	s = c
	t = l
z:
	aI = m.G1
	if aI == 2 {
		goto A
	}
	y = K
B:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto C
	}
	L = base.B2i32(n == -2)
D:
	if aP|L == 0 {
		goto E
	}
F:
	aS = m.G1
	N = 0
	if base.B2i32(aS == N)|base.B2i32(y == N) != 0 {
		goto G
	}
	z = n
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	u = z
J:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(y == 1) != 0 {
		goto K
	}
	P = u
L:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		W = c
		X = f
		Y = l
		Z = 0
		goto d
	}
	g = A
	goto o
y:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	n = aE
	o = aF
	s = aG
	t = aH
	goto z
e:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	A = 0
	goto b
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	y = aO
	goto B
C:
	L = K
	goto D
E:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aR != 47 {
		u = n
		goto J
	}
	goto F
G:
	m.StepsLeft = b - 1
	aT = Fn12465(m, o, s, t)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		Q = n
		R = 0
		goto e
	}
	z = aT
	goto H
I:
	A = z
	goto b
K:
	m.StepsLeft = b - 1
	aX = Fn12430(m, u, o, s, t)
	a = m.M
	b = m.StepsLeft
	O = 1
	aY = m.G1
	if aY == O {
		Q = u
		R = O
		goto e
	}
	P = aX
	goto L
M:
	A = P
	goto b
p:
	if 0 <= g {
		C = g
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[33]))
	if bb != 52 {
		C = g
		goto c
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bd != 0 {
		p = g
		w = l
		goto a
	}
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(be)
	goto q
r:
	if c != 0 {
		goto N
	}
	T = 0
O:
	B = T
	goto s
N:
	bx = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	bg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = 1000
	bh = base.I32_div_s(bg, S)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bj = base.I32_div_s(bi, S)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_s(bj)
	T = d
	goto O
t:
	m.StepsLeft = b - 1
	bl = Fn12455(m, q, B)
	a = m.M
	b = m.StepsLeft
	U = 1
	bm = m.G1
	if bm == U {
		W = B
		X = p
		Y = w
		Z = U
		goto d
	}
	V = bl
	goto u
v:
	m.G0 = d + 32
	m.StepsLeft = b
	return C
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, i, X, Y, Z, aa, ab, e, d, f, c int32
	var C, ac, ad, ae, af, ag, ah, ai, j, aj, D, y, k, ak, p, al int32
	var l, am, E, F, G, an, ao, n, ap, aq, g, h, ar, H, as, I int32
	var at, q, au, r, av, J, aw, ax, z, ay, K, L, A, N, az, O int32
	var P, Q, R, aA, aB, B, aC, aD, aE, s, t, u, v, w, aF, aG int32
	var aH, aI, aJ, aK, o, aL, aM, aN int32
	x = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	e = l0
	d = l1
	f = l2
	c = l3
	C = x
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	j = x
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	y = x
	k = C
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	l = k
j:
	am = m.G1
	E = 0
	if base.B2i32(am == E)|base.B2i32(j == E) != 0 {
		goto k
	}
	n = c
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	g = n
	h = l
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	q = g
o:
	au = m.G1
	if au != 0 {
		goto p
	}
	r = q + 20
q:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
	z = d
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
u:
	K = r
	L = z
	A = q
	N = h
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	O = K
	P = L
	Q = A
	R = N
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	B = O
z:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = X
	d = Y
	f = Z
	c = aa
	C = ab
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = w
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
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
	D = *(*int32)(unsafe.Add(a, uint32(c+60)))
	y = D
	k = base.B2i32(D&2 == 0)
	goto h
i:
	if k != 0 {
		g = c
		h = k
		goto b
	}
	if y&5 == 0 {
		O = e
		P = d
		Q = c
		R = k
		goto x
	}
	p = f + 20
	if 512 < uint32(p) {
		g = c
		h = p
		goto b
	}
	if y&4 == 0 {
		goto D
	}
E:
	l = p
	goto j
D:
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(al-1) < 4294967294 {
		g = c
		h = p
		goto b
	}
	goto E
k:
	F = 1
	G = 0
	m.StepsLeft = b - 1
	an = Fn5550(m, e, d, F, G, c, l)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == F {
		s = e
		t = d
		u = c
		v = l
		w = G
		goto a
	}
	n = an
	goto l
m:
	aq = base.B2i32(f == 0)
	if f == 0 {
		K = aq
		L = d
		A = n
		N = l
		goto v
	}
	base.MemoryFill(m, n+20, int32(0), f)
	m.StepsLeft = b
	return n
n:
	H = 0
	m.StepsLeft = b - 1
	as = Fn5550(m, e, d, H, H, g, 24)
	a = m.M
	b = m.StepsLeft
	I = 1
	at = m.G1
	if at == I {
		s = e
		t = d
		u = g
		v = h
		w = I
		goto a
	}
	q = as
	goto o
p:
	r = e
	goto q
r:
	J = 1
	m.StepsLeft = b - 1
	aw = Fn5554(m, J, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == J {
		s = r
		t = d
		u = q
		v = h
		w = 2
		goto a
	}
	z = aw
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	goto u
w:
	m.StepsLeft = b
	return A
y:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aB
	goto z
A:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16780288, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		s = B
		t = P
		u = Q
		v = R
		w = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, e, c, d, z, Y, A, Z, B, f, C, D, l int32
	var E, n, g, F, G, o, aa, H, I, ab, J, ac, K, h, L, N int32
	var p, O, q, i, P, Q, r, R, j, S, T, s, U, t, k, V int32
	var W, u, X int32
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	w = v & 3
	if w == 1 {
		goto b
	}
	x = -8
	if w != 0 {
		goto d
	}
	y = x
e:
	e = v&x + y
f:
	m.StepsLeft = b - 1
	Fn12631(m, l1)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(e) <= 8191 {
		goto g
	}
	if c == 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = I
	if I < c {
		goto h
	}
	K = 0 - c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = h - K
	if uint32(L) <= uint32(h) {
		goto j
	}
	N = 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == p {
		goto l
	}
	O = p
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if h != p {
		goto i
	}
	q = l0 + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	P = i - K
	if uint32(P) <= uint32(i) {
		goto o
	}
	Q = 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == r {
		goto q
	}
	R = r
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if i != r {
		goto n
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = j - e
	if uint32(S) <= uint32(j) {
		goto s
	}
	T = 0
t:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == s {
		goto u
	}
	U = s
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	if j != s {
		goto a
	}
	t = l0 + 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	V = k - e
	if uint32(V) <= uint32(k) {
		goto x
	}
	W = 0
y:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if k == u {
		goto z
	}
	X = u
A:
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	if k != u {
		goto w
	}
c:
	m.StepsLeft = b
	return
b:
	e = 0
	goto f
d:
	y = -4
	goto e
g:
	d = c - e
	*(*int32)(unsafe.Add(a, _consts[58])) = d
	if 4294950912 < uint32(d+-8192) {
		goto c
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = z
	if z < d {
		goto B
	}
	B = 0 - d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = f - B
	if uint32(C) <= uint32(f) {
		goto D
	}
	D = 0
E:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == l {
		goto F
	}
	E = l
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if f != l {
		goto C
	}
	n = l0 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	F = g - B
	if uint32(F) <= uint32(g) {
		goto I
	}
	G = 0
J:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = base.B2i32(g == o)
	if g == o {
		goto K
	}
	H = o
L:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if aa == 0 {
		goto H
	}
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + d
	A = l0 + 4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + d
	m.StepsLeft = b
	return
D:
	D = C
	goto E
F:
	E = D
	goto G
I:
	G = F
	goto J
K:
	H = G
	goto L
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab + c
	J = l0 + 4
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + c
	goto a
j:
	N = L
	goto k
l:
	O = N
	goto m
o:
	Q = P
	goto p
q:
	R = Q
	goto r
s:
	T = S
	goto t
u:
	U = T
	goto v
x:
	W = V
	goto y
z:
	X = W
	goto A
}
func Fn5929(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, N, O, P, Q, R, S, T, b, U, V, W, X, Y, Z, aa int32
	var h, ab, p, g, ac, ad, q, r, i, f, s, ae, t, j, u, af int32
	var v, ag, ah, ai, w, aj, ak, k, al, d, am, x, an, ao, ap, aq int32
	var ar, y, as, at, e, z, au, av, aw, ax, ay, az, aA, A, aB, aC int32
	var l, aD, aE, n, aF, B, C, aG, aH, D, E, aI, aJ, aK, aL, aM int32
	var aN, aO, F, aP, aQ, aR, G, H, aS, I, aT, J, K, aU, aV, aW int32
	var aX, aY, L, aZ, a0, a1, a2, a3 int32
	o = 0
	N = m.G1
	if N == 2 {
		goto g
	}
	b = l0
h:
	U = m.G1
	if U == 2 {
		goto i
	}
	h = o
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	g = o
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
n:
	ai = m.G1
	w = 0
	if base.B2i32(ai == w)|base.B2i32(h == w) != 0 {
		goto o
	}
	k = b
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	d = k
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	I = d
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	b = T
	goto h
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + L
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
	m.StepsLeft = c
	return 0
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto j
k:
	p = 0
	g = base.B2i32(b == p) | base.B2i32(b&3 != p)
	goto l
m:
	if g == 0 {
		goto u
	}
	q = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(q)%32)&43 != 0 {
		goto v
	}
	r = 0
w:
	if r != 0 {
		goto b
	}
	i = b&1 | 20
x:
	if uint32(i) < 4 {
		goto c
	}
	if i == 26 {
		goto y
	}
	if g != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j&31 != 26 {
		goto b
	}
	if j&127002 == 53274 {
		goto b
	}
	if j&131072 != 0 {
		goto z
	}
	u = 1610612736
A:
	v = u
B:
	if v&67633151 != 0 {
		d = b
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	if ag != ah {
		d = b
		goto a
	}
	goto n
C:
	if f&131072 != 0 {
		d = b
		goto a
	}
	goto c
b:
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = af
	goto B
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	i = ad & 31
	goto x
v:
	r = base.B2i32(uint32(q) <= 5)
	goto w
y:
	if g != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f&127007 == 53274 {
		goto C
	}
	if f&31 != 26 {
		goto d
	}
	if f&127002 == 53274 {
		goto d
	}
	if f&131072 != 0 {
		goto D
	}
	s = 1610612736
E:
	t = s
F:
	if t&67633151 == 0 {
		goto c
	}
	d = b
	goto a
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = ae
	goto F
D:
	s = 1879048193
	goto E
z:
	u = 1879048193
	goto A
o:
	m.StepsLeft = c - 1
	aj = Fn9411(m, b)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		J = b
		K = 0
		goto e
	}
	k = aj
	goto p
q:
	m.StepsLeft = c
	return k
r:
	x = 0
	an = m.G1
	if an == 2 {
		goto G
	}
	e = d
	z = x
H:
	au = m.G1
	if au == 2 {
		goto I
	}
	A = x
J:
	aB = m.G1
	if aB == 0 {
		goto K
	}
	l = z
L:
	aD = m.G1
	if aD == 0 {
		goto M
	}
	n = l
N:
	aF = m.G1
	B = 0
	if base.B2i32(aF == B)|base.B2i32(A == B) != 0 {
		goto O
	}
	D = e
P:
	E = D
Q:
	aI = m.G1
	if aI == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = 1
	aS = m.G1
	if aS == H {
		J = d
		K = H
		goto e
	}
	I = G
	goto s
G:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	at = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = as
	z = at
	goto H
S:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	G = 0
	goto f
I:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	A = aA
	goto J
K:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(aC&18432 == 2048)
	goto L
M:
	if l != 0 {
		E = e
		goto Q
	}
	m.StepsLeft = c - 1
	aE = Fn7518(m, e)
	a = m.M
	c = m.StepsLeft
	n = aE
	goto N
O:
	C = 1
	m.StepsLeft = c - 1
	aG = Fn9419(m, n, e, C)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == C {
		goto S
	}
	D = aG
	goto P
R:
	G = E
	goto f
t:
	m.StepsLeft = c
	return I
}
func Fn6054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, be, bf, bg, bh, bi, i, bj, bk, bl, bm, bn, ac, G, ad, H int32
	var ae, bo, bp, bq, br, bs, bt, bu, I, bv, af, ag, J, s, j, bw int32
	var ah, ai, bx, by, bz, bA, bB, bC, bD, c, bE, bF, bG, bH, bI, bJ int32
	var bK, aj, bL, ak, bM, bN, bO, al, bP, bQ, am, an, bR, bS, bT, bU int32
	var bV, bW, ao, bX, bY, bZ, b0, b1, ap, b2, f, b3, K, b4, b5, L int32
	var k, b6, N, b7, l, b8, b9, ca, cb, cc, t, cd, ce, cf, cg, u int32
	var aq, ar, as, ch, ci, cj, ck, cl, cm, cn, at, co, cp, O, au, av int32
	var aw, ax, ay, cq, v, cr, az, w, aA, x, cs, aB, ct, aC, aD, aE int32
	var aF, aG, cu, P, Q, cv, aH, R, cw, cx, cy, cz, cA, cB, cC, cD int32
	var y, cE, cF, cG, aI, cH, cI, aJ, aK, aL, S, aM, aN, aO, cJ, d int32
	var cK, n, cL, z, cM, A, cN, B, cO, T, g, aP, aQ, aR, aS, U int32
	var aT, aU, aV, V, aW, aX, cP, o, C, cQ, cR, W, aY, X, h, Y int32
	var p, aZ, Z, a0, a1, D, E, a2, a3, cS, a4, a5, F, cT, e, cU int32
	var a6, cV, cW, aa, cX, a7, cY, a8, ab, cZ, a9, ba, bb, bc, c0, c1 int32
	var c2, c3, c4, c5, q, c6, c7, c8, bd int32
	r = 0
	be = m.G1
	if be == 2 {
		goto p
	}
	ac = l0
	G = l1
	ad = r
	H = r
	ae = r
q:
	bo = m.G1
	if bo == 2 {
		goto r
	}
	I = r
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	J = ac
	s = ad
	j = ae
u:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)|base.B2i32(I == ah) != 0 {
		goto v
	}
	f = H
w:
	b3 = m.G1
	if b3 != 0 {
		goto x
	}
	K = base.B2i32(f == 2)
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	L = K
	k = s
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	N = L
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
e:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	a8 = k
F:
	ab = a8
f:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = bj
	G = bn
	ad = bk
	H = bl
	ae = bm
	goto q
g:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bc
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	m.StepsLeft = b
	return 0
r:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	I = bu
	goto s
t:
	af = m.G0
	ag = af - 16
	m.G0 = ag
	J = af
	s = 2
	j = ag
	goto u
v:
	ai = 0
	bx = m.G1
	if bx == 2 {
		goto H
	}
	c = G
I:
	bE = m.G1
	if bE == 2 {
		goto J
	}
	aj = ai
K:
	bL = m.G1
	if bL != 0 {
		goto L
	}
	ak = base.B2i32(c == 0)
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
O:
	bO = m.G1
	al = 0
	if base.B2i32(bO == al)|base.B2i32(aj == al) != 0 {
		goto P
	}
	am = c
Q:
	an = am
R:
	bR = m.G1
	if bR == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G1
	if b2 == 1 {
		a9 = J
		ba = s
		bb = H
		bc = 0
		goto g
	}
	f = ap
	goto w
H:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	c = bD
	goto I
T:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ao
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = c
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ao
	ap = 0
	goto h
J:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aj = bK
	goto K
L:
	ak = ai
	goto M
N:
	if ak != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&31 == 5 {
		an = c
		goto R
	}
i:
	goto O
P:
	m.StepsLeft = b - 1
	bP = Fn7564(m, c, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto T
	}
	am = bP
	goto Q
S:
	ap = an
	goto h
x:
	K = J
	goto y
z:
	if K != 0 {
		ab = s
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[42]))
	L = b5
	k = 0
	goto A
B:
	if L != 0 {
		goto e
	}
	N = j + 12
	goto C
D:
	l = 0
	b8 = m.G1
	if b8 == 2 {
		goto U
	}
	u = N
	aq = l
	ar = l
	as = l
V:
	ch = m.G1
	if ch == 2 {
		goto W
	}
	at = l
X:
	co = m.G1
	if co == 0 {
		goto Y
	}
	az = l
	w = aq
	aA = ar
	x = as
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	Q = aA
ab:
	cv = m.G1
	aH = 0
	if base.B2i32(cv == aH)|base.B2i32(at == aH) != 0 {
		goto ac
	}
j:
	cx = m.G1
	if cx == 0 {
		goto ad
	}
k:
	aI = 1
	cH = m.G1
	if cH == aI {
		a9 = N
		ba = k
		bb = f
		bc = aI
		goto g
	}
	goto e
U:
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
	u = cd
	aq = cg
	ar = ce
	as = cf
	goto V
ae:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = R
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	goto k
W:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	at = cn
	goto X
Y:
	cp = m.G0
	O = cp - 16
	m.G0 = O
	au = *(*int32)(unsafe.Add(a, _consts[41]))
	av = *(*int32)(unsafe.Add(a, _consts[42]))
	if av != 0 {
		v = av
		goto l
	}
	m.StepsLeft = b - 1
	aw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if ay == ax {
		v = ax
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	v = cq
l:
	cr = *(*int32)(unsafe.Add(a, uint32(au+44)))
	az = base.B2i32(v != cr)
	w = O
	aA = v
	x = au
	goto Z
aa:
	if az == 0 {
		goto af
	}
	aD = *(*int32)(unsafe.Add(a, _consts[42]))
	if aD != 0 {
		P = aD
		goto m
	}
	m.StepsLeft = b - 1
	aE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if aG == aF {
		P = aF
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	P = cu
m:
	Q = P
	goto ab
af:
	aB = x + 48
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	goto j
ac:
	R = 0
	m.StepsLeft = b - 1
	Fn11375(m, Q, x, R, R, u)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ae
	}
	goto j
ad:
	m.G0 = w + 16
	goto k
E:
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		F = k
		goto n
	}
	aL = f + 16
	S = aJ + 4
	aM = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 61
	m.StepsLeft = b - 1
	aO = Fn12606(m, aM, aN)
	a = m.M
	b = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cJ == aN {
		goto ah
	}
	d = 0
ai:
	if d == 0 {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	n = d + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cL == 0 {
		goto aj
	}
	z = d + 2
	if z&3 == 0 {
		g = z
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cM == 0 {
		o = z
		goto b
	}
	bd = 3
	A = d + bd
	if A&bd == 0 {
		g = A
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cN == 0 {
		o = A
		goto b
	}
	B = d + 4
	if B&3 == 0 {
		g = B
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cO == 0 {
		o = B
		goto b
	}
	T = d + 5
	if T&3 != 0 {
		o = T
		goto b
	}
	g = T
a:
	aP = g - 5
	aQ = g - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 4
	aS = aP + aR
	U = aQ + aR
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = U
		goto ak
	}
	aV = aS
	V = U
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 1
	aX = aV + aW
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cP != 0 {
		aV = aX
		V = V + aW
		goto al
	}
	o = aX
b:
	C = o - n
am:
	if cK != C {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cQ&32 != 0 {
		goto an
	}
	W = aL
ao:
	if C == 0 {
		goto ap
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aY == 0 {
		goto aq
	}
	X = d + 2
	h = W
	Y = C - 1
	p = aY
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p != aZ {
		D = h
		E = p
		goto d
	}
	if aZ == 0 {
		D = h
		E = p
		goto d
	}
	if Y == 0 {
		D = h
		E = p
		goto d
	}
	Z = 1
	a0 = h + Z
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a1 != 0 {
		X = X + Z
		h = a0
		Y = Y - Z
		p = a1
		goto ar
	}
	D = a0
	E = 0
d:
	a2 = D
	a3 = E
as:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = a3 - cS
at:
	if a4 != 0 {
		goto c
	}
	F = 6
n:
	cT = *(*int32)(unsafe.Add(a, _consts[42]))
	if cT != 0 {
		ab = F
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	cU = *(*int32)(unsafe.Add(a, uint32(e+184)))
	a6 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if cU != a6 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cW = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cV != cW {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9990(m, e, a6)
	a = m.M
	b = m.StepsLeft
o:
	aa = e + 48
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	a7 = cX - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7
	*(*int32)(unsafe.Add(a, uint32(j+12))) = a7
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cY == 0 {
		goto au
	}
av:
	a8 = F
	goto F
aw:
	F = k
	goto n
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a5 != 0 {
		S = S + 4
		aM = a5
		goto ag
	}
	goto aw
ah:
	d = aO
	goto ai
aj:
	C = 0
	goto am
an:
	cR = *(*int32)(unsafe.Add(a, uint32(aL)))
	W = cR
	goto ao
ap:
	a4 = 0
	goto at
aq:
	a2 = W
	a3 = 0
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto av
G:
	m.G0 = j + 16
	m.StepsLeft = b
	return ab
}
func Fn6379(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aF, aG, aH, aI, aJ, F, aK, aL, aM, c, aa, x, aN, aO, aP int32
	var aQ, aR, aS, aT, d, aU, h, aV, G, H, i, j, aW, ab, I, aX int32
	var ac, aY, aZ, y, a0, k, z, a1, l, e, a2, ad, n, J, K, L int32
	var a3, N, a4, a5, a6, a7, a8, ae, a9, ba, af, ag, bb, bc, bd, be int32
	var bf, bg, bh, ah, bi, bj, A, bk, O, ai, bl, bm, P, Q, B, bn int32
	var aj, bo, bp, R, bq, ak, br, bs, al, C, bt, bu, bv, bw, bx, by int32
	var bz, am, bA, bB, bC, S, an, bD, ao, o, f, p, bE, ap, bF, bG int32
	var bH, bI, bJ, aq, bK, bL, D, ar, bM, bN, bO, bP, bQ, bR, bS, as int32
	var bT, bU, at, q, bV, bW, T, au, bX, U, av, V, bY, aw, bZ, b0 int32
	var W, b1, b2, b3, b4, b5, b6, b7, ax, b8, b9, ca, ay, cb, az, aA int32
	var aB, X, cc, g, r, s, cd, ce, cf, aC, aD, aE, cg, ch, Y, ci int32
	var cj, ck, t, u, v, w, cl, cm, cn, co, cp, cq, Z, cr, cs, ct int32
	E = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	c = l0
	aa = E
	x = E
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	d = E
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	i = h
	j = x
o:
	aW = m.G1
	if i != 0 {
		goto p
	}
	ab = 1
q:
	I = 0
	aX = m.G1
	if base.B2i32(aX == I)|base.B2i32(d == I) != 0 {
		goto r
	}
	ac = I
s:
	if ac != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	k = c
	z = i
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	J = k
	K = z
	L = j
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	ao = K
A:
	o = J
	f = ao
	p = L
b:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	az = p
C:
	aA = o
	aB = f
	X = az
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	g = aA
	r = aB
	s = X
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	aC = g
	aD = r
	aE = s
I:
	cg = m.G1
	if cg == 0 {
		goto J
	}
	Y = aC
K:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	ck = m.G1
	if ck == 0 {
		goto N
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
	F = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = aK
	aa = aM
	x = aL
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = w
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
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
	h = aa
	goto m
n:
	if h != 0 {
		g = c
		r = h
		s = x
		goto c
	}
	if c&3 != 0 {
		g = c
		r = h
		s = x
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = G & 2048
	if H != 0 {
		g = c
		r = G
		s = H
		goto c
	}
	i = base.B2i32(G&16415 != 16389)
	j = H
	goto o
p:
	ab = aW
	goto q
r:
	ac = ab
	goto s
t:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		t = c
		u = i
		v = j
		w = 0
		goto a
	}
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if y == 0 {
		aC = y
		aD = i
		aE = j
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y+72)))
	k = y
	z = a0
	goto w
x:
	if z != 0 {
		o = k
		f = z
		p = j
		goto b
	}
	l = 2
	e = *(*int32)(unsafe.Add(a, uint32(k+68)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	ad = 0
	n = base.B2i32(a2&l == ad)
	if n == ad {
		goto O
	}
	if e != 0 {
		o = n
		f = e
		p = l
		goto b
	}
	J = n
	K = e
	L = l
	goto y
O:
	if e != 0 {
		o = n
		f = e
		p = l
		goto b
	}
	aA = n
	aB = e
	X = l
	goto D
z:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	af = N
	ag = N
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	ah = N
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	A = ag
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	Q = af
	B = A
W:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ah == aj) != 0 {
		goto X
	}
	R = Q
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	al = B
aa:
	C = al
d:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	bD = m.G1
	if bD == an {
		t = J
		u = K
		v = L
		w = an
		goto a
	}
	ao = S
	goto A
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ba
	ag = a9
	goto Q
ac:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	S = 0
	goto e
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = bh
	goto S
T:
	bj = *(*int32)(unsafe.Add(a, _consts[60]))
	A = bj
	goto U
V:
	if A != 0 {
		C = A
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	if !(0 <= O) {
		Q = O
		B = 0
		goto W
	}
	ai = O & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[62]))
	if ai < bl {
		goto ad
	}
	P = 0
ae:
	*(*int32)(unsafe.Add(a, _consts[60])) = P
	S = P
	goto e
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[63])))
	P = bm
	goto ae
X:
	m.StepsLeft = b - 1
	bo = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto ac
	}
	R = bo
	goto Y
Z:
	if R < 0 {
		C = B
		goto d
	}
	ak = R & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[62]))
	if br <= ak {
		C = 0
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak<<4)+uint32(_consts[63])))
	al = bs
	goto aa
ab:
	S = C
	goto e
B:
	ap = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	D = f
	ar = ap
ag:
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	as = ap
ai:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
	q = ar
ak:
	bV = m.G1
	if bV == 0 {
		goto al
	}
	V = D
am:
	bY = m.G1
	aw = 0
	if base.B2i32(bY == aw)|base.B2i32(as == aw) != 0 {
		goto an
	}
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
	W = V
f:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = m.G1
	if cb == 1 {
		t = o
		u = f
		v = p
		w = 2
		goto a
	}
	az = ay
	goto C
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	D = bK
	ar = bL
	goto ag
ar:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = V
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = q
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	ay = 0
	goto g
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	as = bS
	goto ai
aj:
	bU = m.G0
	at = bU - 16
	m.G0 = at
	q = at
	goto ak
al:
	if D == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D+68)))
	T = bW & 16777215
	au = base.B2i32(255 < uint32(T))
	if au == 0 {
		goto at
	}
	av = au
au:
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	V = av
	goto am
as:
	W = 2
	goto f
at:
	bX = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	U = Fn3937(m, bX, T)
	a = m.M
	b = m.StepsLeft
	if U != 2 {
		W = U
		goto f
	}
	av = U
	goto au
an:
	m.StepsLeft = b - 1
	Fn5009(m, 16795314, q)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.G0 = q + 16
	ay = W
	goto g
E:
	m.StepsLeft = b
	return X
F:
	m.StepsLeft = b - 1
	Fn5120(m, g)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = g
		u = r
		v = s
		w = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ch = *(*int32)(unsafe.Add(a, _consts[26]))
	Y = ch
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		t = Y
		u = aD
		v = aE
		w = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6520(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aR, aS, aT, aU, aV, t, aW, aX, aY, aZ, c, i, ar, j, a0 int32
	var a1, a2, a3, a4, a5, a6, k, a7, e, a8, a9, as, at, T, u, l int32
	var ba, v, U, V, bb, au, bc, bd, av, be, aw, ax, bf, ay, w, W int32
	var bg, x, bh, bi, bj, bk, bl, y, bm, bn, bo, bp, z, X, az, Y int32
	var bq, br, bs, bt, bu, bv, bw, A, bx, by, B, bz, aA, Z, f, g int32
	var h, bA, d, bB, aB, aC, C, n, D, aa, bC, E, ab, ac, bD, aD int32
	var bE, bF, ad, bG, aE, bH, F, bI, ae, aF, aG, af, aH, aI, aJ, bJ int32
	var aK, ag, ah, ai, bK, bL, G, bM, aL, bN, bO, o, H, I, J, bP int32
	var bQ, bR, aj, ak, al, am, an, bS, bT, bU, bV, bW, bX, K, bY, bZ int32
	var b0, aM, aN, b1, L, b2, ao, ap, p, q, r, b3, b4, b5, aO, aP int32
	var aQ, b6, b7, aq, b8, b9, ca, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, S, ch, ci, cj int32
	s = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	i = s
	ar = s
	j = s
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	k = s
i:
	a7 = m.G1
	if a7 != 0 {
		goto j
	}
	e = base.B2i32(c == 0)
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	T = i
	u = e
	l = j
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	V = T
o:
	bb = m.G1
	au = 0
	if base.B2i32(bb == au)|base.B2i32(k == au) != 0 {
		goto p
	}
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	av = V
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	w = av
	W = u
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	L = W
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	p = w
	q = L
	r = l
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aO = p
	aP = q
	aQ = r
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = c
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aW
	i = aZ
	ar = aY
	j = aX
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	k = a6
	goto i
j:
	e = ar
	goto k
l:
	if e != 0 {
		p = i
		q = e
		r = j
		goto b
	}
	if c&3 != 0 {
		p = i
		q = e
		r = j
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		p = i
		q = e
		r = j
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	T = at
	u = at
	l = as
	goto m
n:
	v = T
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 19361264 {
		av = v
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if U != 0 {
		v = U
		goto H
	}
	V = U
	goto o
p:
	m.StepsLeft = b - 1
	Fn5019(m, u, 19361264)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		N = c
		O = V
		P = u
		Q = l
		R = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	ax = l & 1
	if ax != 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = bf
J:
	w = ay
	W = ax
	goto u
I:
	ay = aw
	goto J
v:
	x = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	z = w
	X = x
	az = x
	Y = x
L:
	bq = m.G1
	if bq == 2 {
		goto M
	}
	A = x
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	B = az
P:
	bz = m.G1
	if B != 0 {
		goto Q
	}
	aA = 1
R:
	if aA != 0 {
		goto S
	}
	af = z
	aH = X
	aI = B
	aJ = Y
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aK = af
	ag = aH
	ah = aI
	ai = aJ
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	G = aK
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
	o = G
	H = ag
	I = ah
	J = ai
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = 1
	b1 = m.G1
	if b1 == aN {
		N = c
		O = w
		P = W
		Q = l
		R = aN
		goto a
	}
	L = aM
	goto w
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bm
	X = bp
	az = bn
	Y = bo
	goto L
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = an
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	aM = 0
	goto e
M:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	A = bw
	goto N
O:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	B = base.B2i32(by&2 == 0)
	goto P
Q:
	aA = bz
	goto R
S:
	Z = z
	f = X
	g = B
	h = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto af
	}
	C = Z
	n = f
	D = g
	aa = h
ag:
	bC = m.G1
	if bC == 0 {
		goto ah
	}
	ac = aa
ai:
	bD = m.G1
	aD = 0
	if base.B2i32(bD == aD)|base.B2i32(A == aD) != 0 {
		goto aj
	}
ak:
	bF = m.G1
	if bF == 0 {
		goto al
	}
	ad = ac
am:
	bG = m.G1
	if bG == 0 {
		goto an
	}
	aF = C
	aG = D
ao:
	af = aF
	aH = n
	aI = aG
	aJ = ad
	goto T
af:
	d = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if d == 2 {
		aK = d
		ag = f
		ah = g
		ai = h
		goto V
	}
	if d == 0 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	if d&3 != 0 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if bB&31 != 12 {
		o = d
		H = f
		I = g
		J = h
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = aB & -2
	C = d
	n = aB
	D = aC
	aa = aC
	goto ag
ah:
	E = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 19361264 {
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
	Fn5019(m, D, 19361264)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aj = C
		ak = n
		al = D
		am = ac
		an = 0
		goto d
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aE = C + 20
	if n&1 == 0 {
		goto aq
	}
	F = aE
ar:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	ae = bI & 2
	if ae != 0 {
		Z = F
		f = n
		g = ae
		h = ad
		goto ae
	}
	aF = F
	aG = ae
	goto ao
aq:
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = bH
	goto ar
U:
	aM = af
	goto e
W:
	bL = *(*int32)(unsafe.Add(a, _consts[65]))
	G = bL
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, G, 16987525, 0)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bN = m.G1
	if bN == aL {
		aj = G
		ak = ag
		al = ah
		am = ai
		an = aL
		goto d
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5020(m, o, 16830111)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aj = o
		ak = H
		al = I
		am = J
		an = 2
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ao = L + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		aO = ao
		aP = L
		aQ = ap
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	m.StepsLeft = b
	return c
y:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16830111)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		N = c
		O = p
		P = q
		Q = r
		R = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[66]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 16986433, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		N = aq
		O = aO
		P = aP
		Q = aQ
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, d, g int32
	var i, R, S, o, p, aB, aC, aD, aE, aF, aG, aH, j, aI, aJ, T int32
	var q, e, aK, U, aL, V, F, W, G, r, H, aM, X, aN, aO, aP int32
	var aQ, aR, aS, aT, s, aU, aV, aW, aX, aY, aZ, a0, a1, Y, Z, a2 int32
	var a3, aa, a4, a5, a6, a7, a8, a9, ab, ba, bb, bc, bd, be, ac, bf int32
	var ad, I, k, bg, t, u, l, n, bh, bi, ae, bj, af, bk, bl, bm int32
	var v, w, x, bn, bo, bp, J, ag, ah, ai, aj, bq, ak, br, bs, bt int32
	var bu, bv, K, bw, bx, by, y, L, N, bz, bA, bB, bC, bD, bE, bF int32
	var O, bG, al, bH, bI, P, bJ, am, bK, bL, an, ao, bM, bN, bO, bP int32
	var bQ, bR, Q, bS, bT, bU, bV, bW, z, A, B, C, D, E, bX, bY int32
	var bZ, b0, b1, b2, f, b3, b4, b5 int32
	h = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	d = l0
	g = l1
	i = l2
	R = h
	S = h
	o = h
	p = h
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	j = h
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	q = R
	e = S
j:
	aK = m.G1
	if q != 0 {
		goto k
	}
	U = 1
l:
	if U != 0 {
		goto m
	}
	J = d
	ag = g
	ah = q
	ai = o
	aj = p
n:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 3) != 0 {
		goto o
	}
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = au
	g = aA
	i = av
	R = aw
	S = ax
	o = ay
	p = az
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = E
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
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
	j = aH
	goto h
i:
	aJ = m.G0
	T = aJ - 16
	m.G0 = T
	q = base.B2i32(4 <= uint32(d))
	e = T
	goto j
k:
	U = aK
	goto l
m:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	r = q
	H = o
s:
	aM = m.G1
	X = 0
	if base.B2i32(aM == X)|base.B2i32(j == X) != 0 {
		goto t
	}
	ad = r
u:
	I = H
	k = ad
b:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	t = d
	u = g
	l = I
	n = p
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	af = t
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	v = af
	w = u
	x = k
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	J = v
	ag = w
	ah = x
	ai = l
	aj = n
	goto n
r:
	V = 0
	if d == V {
		I = o
		k = V
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	W = 0
	G = base.B2i32(F&1 == W)
	if G != W {
		r = F
		H = G
		goto s
	}
	I = G
	k = F >> 1
	goto b
t:
	aN = m.G1
	if aN == 2 {
		goto E
	}
	s = r
F:
	aU = m.G1
	aV = m.G1
	if aV == 2 {
		goto G
	}
	Y = 0
H:
	if base.B2i32(aU == 0)|base.B2i32(Y == 0) != 0 {
		goto I
	}
	aa = s
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		z = d
		A = g
		B = r
		C = H
		D = p
		E = 0
		goto a
	}
	ad = ac
	goto u
E:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	s = aT
	goto F
L:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + ab
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = s
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + ab
	ac = 0
	goto c
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	Y = a1
	goto H
I:
	Z = 0
	m.StepsLeft = b - 1
	a2 = Fn7372(m, s, Z)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto L
	}
	aa = a2
	goto J
K:
	ac = aa
	goto c
v:
	t = d - 1
	u = g + 4
	l = e + 12
	n = e + 8
	goto w
x:
	m.StepsLeft = b - 1
	bi = Fn6616(m, i, t, u, l, n)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bj = m.G1
	if bj == ae {
		z = t
		A = u
		B = k
		C = l
		D = n
		E = ae
		goto a
	}
	af = bi
	goto y
z:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = k & 255
	w = bm
	x = bl
	goto A
B:
	m.StepsLeft = b - 1
	Fn6554(m, i, v, w, x)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		z = v
		A = w
		B = x
		C = l
		D = n
		E = 2
		goto a
	}
	goto C
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return i
o:
	ak = 0
	br = m.G1
	if br == 2 {
		goto M
	}
	y = J
	L = ak
	N = 3
N:
	bz = m.G1
	if bz == 2 {
		goto O
	}
	O = ak
P:
	bG = m.G1
	al = 0
	if base.B2i32(bG == al)|base.B2i32(O == al) != 0 {
		goto Q
	}
	P = y
R:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(O == 1) != 0 {
		goto S
	}
T:
	bL = m.G1
	if bL == 0 {
		goto U
	}
V:
	bV = m.G1
	if bV == 1 {
		z = J
		A = ag
		B = ah
		C = ai
		D = aj
		E = 3
		goto a
	}
	goto p
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	by = *(*int32)(unsafe.Add(a, uint32(K)+8))
	y = bw
	L = bx
	N = by
	goto N
d:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ao
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	goto V
O:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	O = bF
	goto P
Q:
	m.StepsLeft = b - 1
	bH = Fn10738(m, y, L, N)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		an = y
		ao = 0
		goto d
	}
	P = bH
	goto R
S:
	m.StepsLeft = b - 1
	Fn5150(m, P)
	a = m.M
	b = m.StepsLeft
	am = 1
	bK = m.G1
	if bK == am {
		an = P
		ao = am
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, j, as, at, au, av, k, o, D, E, aw int32
	var ax, ay, az, aA, aB, aC, t, aD, aE, F, u, G, g, h, v, H int32
	var aF, p, aG, I, J, aH, K, L, aI, aJ, aK, aL, aM, w, aN, N int32
	var aO, aP, aQ, aR, aS, aT, aU, O, aV, P, aW, q, aX, Q, R, aY int32
	var aZ, b, a0, S, T, U, a1, V, a2, a3, a4, a5, a6, a7, a8, x int32
	var a9, ba, bb, y, bc, W, X, z, bd, A, r, be, bf, B, bg, Y int32
	var bh, bi, Z, aa, ab, bj, bk, bl, bm, bn, bo, l, bp, bq, br int32
	var bs, s, d, ac, ad, ae, af, ag, ah, ai, aj, n, bt, bu, f, ak int64
	var al, e, C, am int64
	i = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	k = l0
	o = l1
	s = 0
	D = i
	E = i
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	t = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	g = D
	h = E
	v = i
	H = i
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	p = k
	n = s
k:
	aG = m.G1
	if aG|p == 0 {
		goto l
	}
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(t == K) != 0 {
		goto m
	}
	W = h
n:
	X = p
	z = W
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	A = X
	C = n
	r = z
b:
	be = m.G1
	if be == 0 {
		goto q
	}
	B = A
r:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int64)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+20))
	k = as
	o = at
	s = bs
	D = av
	E = au
	goto e
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = g
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = c
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto g
h:
	aE = m.G0
	F = aE - 16
	m.G0 = F
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = u + 8
	g = F
	h = u
	v = G
	H = base.B2i32(uint32(G) < uint32(u))
	goto i
j:
	if H != 0 {
		A = k
		C = s
		r = h
		goto b
	}
	if uint32(o) < uint32(v) {
		A = k
		C = s
		r = h
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(k+h)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	ac = 40
	ad = 65280
	ae = 56
	af = 8
	ag = 4278190080
	ah = 24
	ai = 16711680
	aj = int64(uint64(d)>>(uint(ac)%64))&ad | int64(uint64(d)>>(uint(ae)%64)) | (int64(uint64(d)>>(uint(af)%64))&ag | int64(uint64(d)>>(uint(ah)%64))&ai) | (d&ai<<(uint(ah)%64) | d&ag<<(uint(af)%64) | (d&ad<<(uint(ac)%64) | d<<(uint(ae)%64)))
	p = base.B2i32(2147483647 < uint64(aj+1073741824))
	n = aj
	goto k
l:
	I = 1
	J = base.I32_wrap_i64(n) << (uint(I) % 32)
	X = J
	z = J | I
	goto o
m:
	L = 0
	aI = m.G1
	if aI == 2 {
		goto v
	}
	f = n
	N = L
	ak = 0
w:
	aO = m.G1
	if aO == 2 {
		goto x
	}
	O = L
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	q = N
	e = ak
A:
	aX = m.G1
	Q = 0
	if base.B2i32(aX == Q)|base.B2i32(O == Q) != 0 {
		goto B
	}
	b = q
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bc = m.G1
	if bc == 1 {
		Z = p
		am = n
		aa = h
		ab = 0
		goto c
	}
	W = y
	goto n
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	bt = *(*int64)(unsafe.Add(a, uint32(w)))
	bu = *(*int64)(unsafe.Add(a, uint32(w)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = bt
	N = aN
	ak = bu
	goto w
E:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = e
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	y = 0
	goto a
x:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	O = aU
	goto y
z:
	if !(uint64(f+1073741824) <= 2147483647) {
		al = f >> 63
		aW = *(*int32)(unsafe.Add(a, _consts[20]))
		q = aW
		e = al ^ f - al
		goto A
	}
	P = 1
	y = base.I32_wrap_i64(f)<<(uint(P)%32) | P
	goto a
B:
	R = 1
	m.StepsLeft = c - 1
	aY = Fn4117(m, q, 2, R)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == R {
		goto E
	}
	b = aY
	goto C
D:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S&16384 != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = e
	if 4294967296 <= uint64(e) {
		goto G
	}
	V = base.B2i32(base.I32_wrap_i64(e) != 0)
H:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = V
I:
	if f < 0 {
		goto J
	}
K:
	y = b
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto L
	}
	T = 0
M:
	if 4294967296 <= uint64(e) {
		goto N
	}
	U = T
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = S&-16744449 | U
	goto I
L:
	T = 32768
	goto M
N:
	U = 65536
	goto O
G:
	V = 2
	goto H
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 & -8193
	goto K
p:
	m.G0 = g + 16
	m.StepsLeft = c
	return z
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	B = bf
	goto r
s:
	m.StepsLeft = c - 1
	Fn4979(m, B, 16969191, g)
	a = m.M
	c = m.StepsLeft
	Y = 1
	bh = m.G1
	if bh == Y {
		Z = B
		am = C
		aa = r
		ab = Y
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, h, Q, R, S, T, U, c, d, i, B int32
	var j, V, W, X, Y, Z, aa, ab, q, ac, ad, C, r, k, ae, af int32
	var D, E, F, e, f, ag, s, G, ah, H, ai, aj, ak, I, al, l int32
	var am, an, n, o, ao, J, ap, aq, t, u, v, ar, as, w, at, au int32
	var av, x, y, z, A, aw, ax, ay, az, aA, aB, p, aC, aD, aE int32
	g = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	d = l1
	i = g
	B = g
	j = g
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	q = g
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	r = g
	k = B
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	F = r
	e = i
	f = j
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
m:
	ah = m.G1
	H = 0
	if base.B2i32(ah == H)|base.B2i32(q == H) != 0 {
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
	n = e
	o = f
a:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	t = c
	u = n
	v = o
c:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	w = t
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
y:
	av = m.G1
	if av == 0 {
		goto z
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
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = Q
	d = R
	i = U
	B = S
	j = T
	goto e
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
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
	q = ab
	goto g
h:
	ad = m.G0
	C = ad - 16
	m.G0 = C
	r = base.B2i32(c == 0)
	k = C
	goto i
j:
	if r != 0 {
		n = i
		o = j
		goto a
	}
	if c&3 != 0 {
		n = i
		o = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		n = i
		o = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	E = D & -2
	F = E
	e = E
	f = D
	goto k
l:
	s = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19361984 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if G != 0 {
		s = G
		goto A
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5019(m, e, 19361984)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		x = c
		y = e
		z = f
		A = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	I = c + 20
	if f&1 == 0 {
		goto B
	}
	l = I
C:
	if d < 0 {
		t = l
		u = e
		v = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am <= d {
		t = l
		u = e
		v = f
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d<<2+l+4)))
	m.G0 = k + 16
	m.StepsLeft = b
	return an
B:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	l = al
	goto C
s:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16786813)
	a = m.M
	b = m.StepsLeft
	J = 1
	ap = m.G1
	if ap == J {
		x = c
		y = n
		z = o
		A = J
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	as = *(*int32)(unsafe.Add(a, _consts[67]))
	w = as
	goto w
x:
	m.StepsLeft = b - 1
	Fn4979(m, w, 16895708, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		x = w
		y = u
		z = v
		A = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7017(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, D, E, F, G, H, i, I, J, K, d, n, o, L, N, O int32
	var P, Q, R, S, p, T, b, q, r, s, t, e, U, u, v, j int32
	var V, w, x, W, y, z, X, k, Y, A, f, g, Z, B, aa, ab int32
	var C, ac, ad, ae, af, ag, ah, l, ai, aj, ak int32
	var al int64
	h = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	n = h
	o = h
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	p = h
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	f = n
	g = o
h:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(p == B) != 0 {
		goto i
	}
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
a:
	m.StepsLeft = c
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = I
	n = K
	o = J
	goto d
l:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto f
g:
	al = *(*int64)(unsafe.Add(a, uint32(d+16)))
	b = base.I32_wrap_i64(al)
	if b&1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 255 < uint32(q) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 255 < uint32(r) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if 255 < uint32(s) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if 255 < uint32(t) {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if e&64 != 0 {
		goto m
	}
n:
	u = b + 24
	v = e & 48
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if 255 < uint32(j) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 127 < uint32(V) {
		goto a
	}
	w = e & 32
	x = s + (q + r) + int32(uint32(e)>>2)&1
	if e&16 != 0 {
		goto o
	}
	y = 0
	if w == y {
		goto b
	}
	z = y
p:
	X = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if X != x+z {
		goto a
	}
b:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d+17))) = k
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d+20))) = k
	if v != 0 {
		goto q
	}
	A = k
r:
	f = A
	g = b
	goto h
m:
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if U != t-1 {
		goto a
	}
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if W != x+j {
		goto a
	}
	if w == 0 {
		goto b
	}
	z = j + 1
	goto p
q:
	A = u
	goto r
i:
	m.StepsLeft = c - 1
	Fn7014(m, d, g, f)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto l
	}
	goto j
k:
	if f != 0 {
		goto s
	}
	C = 24
t:
	m.StepsLeft = c - 1
	Fn5740(m, g, C)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	C = 40
	goto t
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, p int32
	var A, S, T, g, U, V, W, a9, ba, bb, bc, bd, be, bf, k, bg int32
	var ar, B, bh, bi, bj, bk, bl, C, bm, bn, bo, bp, c, as, l, at int32
	var bq, br, bs, bt, bu, bv, bw, X, bx, n, h, by, bz, au, av, Y int32
	var q, r, bA, D, Z, aa, bB, aw, bC, bD, ax, bE, ay, ab, bF, az int32
	var aA, ac, E, ad, ae, bG, s, F, G, H, bH, aB, bI, bJ, aC, aD int32
	var aE, aF, aG, bK, bL, bM, bN, bO, bP, I, bQ, bR, bS, aH, bT, af int32
	var bU, aI, bV, bW, t, i, o, bX, bY, bZ, aJ, J, b0, b1, aK, b2 int32
	var K, b3, b4, b5, aL, L, b6, aM, b7, b8, b9, ca, cb, ag, cc, cd int32
	var ce, N, j, aN, cf, cg, ch, ci, cj, ck, cl, O, cm, cn, ah, d int32
	var co, aO, ai, cp, aP, cq, cr, P, cs, ct, cu, Q, cv, cw, aQ, cx int32
	var aj, cy, R, ak, cz, cA, cB, aR, cC, al, am, an, cD, cE, cF, cG int32
	var cH, cI, ao, cJ, cK, cL, aS, cM, ap, aT, cN, aq, cO, aU, cP, cQ int32
	var aV, cR, u, v, w, x, y, cS, cT, cU, cV, cW, cX, f, cY, cZ int32
	var c0 int32
	z = 0
	aW = m.G1
	if aW == 2 {
		goto j
	}
	p = l0
	A = l1
	S = l2
	T = l3
	g = l4
	U = z
	V = z
	W = z
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	k = z
m:
	bg = m.G1
	ar = 0
	if base.B2i32(bg == ar)|base.B2i32(k == ar) != 0 {
		goto n
	}
	af = U
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	t = af
	i = V
	o = W
q:
	bX = m.G1
	if bX == 0 {
		goto r
	}
	J = t
s:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	K = J
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	aL = K
w:
	L = aL
d:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 3) != 0 {
		goto x
	}
	ap = L
y:
	if g != 0 {
		goto z
	}
	aT = 19367468
A:
	cN = m.G1
	if cN != 0 {
		goto B
	}
	aq = aT
C:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 4) != 0 {
		goto D
	}
	aV = p
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 32
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = a1
	A = a8
	S = a2
	T = a3
	g = a4
	U = a5
	V = a6
	W = a7
	goto k
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 32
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
	k = bf
	goto m
n:
	B = 0
	bh = m.G1
	if bh == 2 {
		goto G
	}
	c = p
	as = B
	l = B
	at = B
H:
	bq = m.G1
	if bq == 2 {
		goto I
	}
	X = B
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	n = as
	h = at
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	Y = n
	q = l
	r = h
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	aa = Y
P:
	bB = m.G1
	aw = 0
	if base.B2i32(bB == aw)|base.B2i32(X == aw) != 0 {
		goto Q
	}
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	ax = aa
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	az = c
	aA = ax
V:
	ac = az
	E = aA
	ad = q
	ae = r
e:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	s = ac
	F = E
	G = ad
	H = ae
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(X == 1) != 0 {
		goto X
	}
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		u = g
		v = U
		w = V
		x = W
		y = 0
		goto a
	}
	af = aH
	goto o
G:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c = bm
	as = bn
	l = bp
	at = bo
	goto H
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aG
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aE
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aH = 0
	goto f
I:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	X = bw
	goto J
K:
	n = 0
	h = base.B2i32(c == 2)
	goto L
M:
	if h != 0 {
		ac = c
		E = n
		ad = l
		ae = h
		goto e
	}
	if c == 0 {
		s = c
		F = n
		G = l
		H = h
		goto b
	}
	if c&3 != 0 {
		s = c
		F = n
		G = l
		H = h
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&31 != 12 {
		s = c
		F = n
		G = l
		H = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	Y = av
	q = au
	r = av
	goto N
O:
	D = Y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 19472700 {
		ax = D
		goto T
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if Z != 0 {
		D = Z
		goto aa
	}
	aa = Z
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5019(m, r, 19472700)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aC = c
		aD = aa
		aE = q
		aF = r
		aG = 0
		goto g
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ay = c + 20
	ab = q & 1
	if ab != 0 {
		ac = ab
		E = ay
		ad = q
		ae = r
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = ab
	aA = bF
	goto V
W:
	aH = E
	goto f
X:
	m.StepsLeft = b - 1
	Fn5020(m, s, 16917328)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		aC = s
		aD = F
		aE = G
		aF = H
		aG = aB
		goto g
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aI = *(*int32)(unsafe.Add(a, uint32(af+16)))
	bV = *(*int32)(unsafe.Add(a, _consts[41]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+560)))
	t = aI
	i = bW
	o = base.B2i32(aI < 0)
	goto q
r:
	if o != 0 {
		L = t
		goto d
	}
	if i&-3 == 0 {
		L = t
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, _consts[41]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+572)))
	if bZ&8 != 0 {
		goto ab
	}
	aJ = t
ac:
	J = aJ
	goto s
ab:
	aJ = 0
	goto ac
t:
	m.StepsLeft = b - 1
	b1 = Fn10225(m, J)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b2 = m.G1
	if b2 == aK {
		u = g
		v = J
		w = i
		x = o
		y = aK
		goto a
	}
	K = b1
	goto u
v:
	m.StepsLeft = b - 1
	b4 = Fn5930(m, i, A, K)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = g
		v = K
		w = i
		x = o
		y = 2
		goto a
	}
	aL = b4
	goto w
x:
	aM = 0
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	N = 16942210
	j = 6
	aN = aM
ae:
	cf = m.G1
	if cf == 2 {
		goto af
	}
	O = aM
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	d = aN
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
	ai = N
ak:
	cp = m.G1
	aP = 0
	if base.B2i32(cp == aP)|base.B2i32(O == aP) != 0 {
		goto al
	}
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	P = ai
h:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
	Q = P
ap:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(O == 1) != 0 {
		goto aq
	}
	aj = Q
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	R = aj
	ak = j
at:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(O == 2) != 0 {
		goto au
	}
	aR = R
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cM = m.G1
	if cM == 1 {
		u = g
		v = L
		w = i
		x = o
		y = 3
		goto a
	}
	ap = aS
	goto y
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	N = cc
	j = ce
	aN = cd
	goto ae
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = an
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = d
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	aS = 0
	goto i
af:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	O = cl
	goto ag
ah:
	cn = m.G0
	ah = cn - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 1610612736
	d = ah
	goto ai
aj:
	if N != 0 {
		P = N
		goto h
	}
	aO = 17014971
	if j == 0 {
		P = aO
		goto h
	}
	ai = aO
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5015(m, 16909970, 755, 16820588, 16953221)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		al = ai
		am = j
		an = 0
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	ct = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct
	cu = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(cu)
	Q = d + 4
	goto ap
aq:
	m.StepsLeft = b - 1
	cw = Fn9416(m, Q)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cx = m.G1
	if cx == aQ {
		al = Q
		am = j
		an = aQ
		goto c
	}
	aj = cw
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	R = d + 4
	ak = d + 30
	goto at
au:
	m.StepsLeft = b - 1
	cA = Fn9390(m, 20118320, R, ak)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		al = R
		am = ak
		an = 2
		goto c
	}
	aR = cA
	goto av
aw:
	m.G0 = d + 32
	aS = aR
	goto i
z:
	aT = 20083024
	goto A
B:
	aq = g
	goto C
D:
	aU = 0
	m.StepsLeft = b - 1
	cP = Fn7028(m, p, ap, A, S, aU, T, aU, 7, aq, 2)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		u = aq
		v = ap
		w = i
		x = o
		y = 4
		goto a
	}
	aV = cP
	goto E
F:
	m.StepsLeft = b
	return aV
}
func Fn7418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ai, aj, ak, al, am, y, an, ao, d, c, ap, aq, ar, as, at int32
	var au, av, e, aw, ax, z, f, ay, A, g, az, B, C, aA, D, E int32
	var aB, aC, aD, aE, aF, F, aG, aH, i, G, aI, aJ, aK, aL, aM, aN int32
	var aO, H, aP, aQ, j, k, aR, I, aS, aT, J, aU, aV, aW, aX, aY int32
	var aZ, a0, K, a1, a2, a3, L, a4, v, a5, l, a6, a7, a8, a9, ba int32
	var bb, bc, bd, n, be, bf, bg, bh, bi, bj, bk, bl, N, O, bm, bn int32
	var P, bo, bp, bq, br, bs, bt, Q, bu, bv, bw, bx, by, R, S, bz int32
	var h, bA, bB, bC, bD, bE, bF, bG, bH, o, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, T, U, bQ, bR, V, bS, bT, bU, bV, bW, bX, W, bY, bZ int32
	var b0, b1, b2, X, b3, w, b4, Y, b5, b6, b7, b8, b9, Z, ca, cb int32
	var p, aa, cc, cd, ce, cf, cg, ch, ci, ab, cj, ck, q, r, cl, ac int32
	var cm, cn, ad, co, cp, cq, cr, cs, ct, cu, ae, cv, cw, cx, af, cy int32
	var ag, cz, s, t, u, cA, cB, cC, cD, cE, cF, ah, cG, cH, cI int32
	x = 0
	ai = m.G1
	if ai == 2 {
		goto j
	}
	d = l0
	c = l1
k:
	ap = m.G1
	if ap == 2 {
		goto l
	}
	e = x
m:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto n
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	f = d + 4
a:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	g = c + 4
b:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	B = base.B2i32(ay != az)
o:
	if B != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	l = d
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = l
u:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	w = c
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	ag = h
y:
	cz = m.G1
	if cz == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = an
	c = ao
	goto k
c:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = u
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = t
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	m.StepsLeft = b
	return 0
l:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	e = av
	goto m
n:
	B = x
	goto o
d:
	switch d {
	case 0:
		f = 20116836
		goto a
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	if d&1 != 0 {
		goto C
	}
	z = 20118364
D:
	f = z
	goto a
B:
	f = 20116832
	goto a
A:
	f = 20116828
	goto a
C:
	z = 20116764
	goto D
e:
	switch c {
	case 0:
		g = 20116836
		goto b
	default:
	case 2:
		goto E
	case 6:
		goto F
	}
	if c&1 != 0 {
		goto G
	}
	A = 20118364
H:
	g = A
	goto b
F:
	g = 20116832
	goto b
E:
	g = 20116828
	goto b
G:
	A = 20116764
	goto H
p:
	C = aw
	goto q
r:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(e == D) != 0 {
		goto I
	}
	v = d
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	l = v
	goto s
I:
	E = 0
	aB = m.G1
	if aB == 2 {
		goto L
	}
	i = d
	G = E
M:
	aI = m.G1
	if aI == 2 {
		goto N
	}
	H = E
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
	k = G
Q:
	aR = m.G1
	I = 0
	if base.B2i32(aR == I)|base.B2i32(H == I) != 0 {
		goto R
	}
	J = i
S:
	aU = m.G1
	if aU == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G1
	if a4 == 1 {
		s = d
		t = c
		u = 0
		goto c
	}
	v = L
	goto J
L:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = aG
	G = aH
	goto M
U:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	L = 0
	goto f
N:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	H = aO
	goto O
P:
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	k = j
	goto Q
R:
	m.StepsLeft = b - 1
	aS = Fn3909(m, 2, k)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto U
	}
	J = aS
	goto S
T:
	m.G0 = k + 16
	L = J
	goto f
K:
	m.StepsLeft = b
	return v
t:
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	n = l
W:
	be = m.G1
	bf = m.G1
	if bf == 2 {
		goto X
	}
	N = 0
Y:
	if base.B2i32(be == 0)|base.B2i32(N == 0) != 0 {
		goto Z
	}
	P = n
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = 1
	bz = m.G1
	if bz == S {
		s = l
		t = c
		u = S
		goto c
	}
	h = R
	goto u
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto W
ac:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + Q
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = n
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + Q
	R = 0
	goto g
X:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	N = bl
	goto Y
Z:
	O = 1
	m.StepsLeft = b - 1
	bm = Fn7580(m, n, O)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == O {
		goto ac
	}
	P = bm
	goto aa
ab:
	R = P
	goto g
v:
	bB = m.G1
	if bB == 2 {
		goto ad
	}
	o = c
ae:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto af
	}
	T = 0
ag:
	if base.B2i32(bI == 0)|base.B2i32(T == 0) != 0 {
		goto ah
	}
	V = o
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G1
	if b3 == 1 {
		s = h
		t = c
		u = 2
		goto c
	}
	w = X
	goto w
ad:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	o = bH
	goto ae
ak:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + W
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + W
	X = 0
	goto h
af:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto ag
ah:
	U = 1
	m.StepsLeft = b - 1
	bQ = Fn7580(m, o, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == U {
		goto ak
	}
	V = bQ
	goto ai
aj:
	X = V
	goto h
x:
	Y = 0
	b5 = m.G1
	if b5 == 2 {
		goto al
	}
	p = h
	aa = Y
am:
	cc = m.G1
	if cc == 2 {
		goto an
	}
	ab = Y
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	r = aa
aq:
	cl = m.G1
	ac = 0
	if base.B2i32(cl == ac)|base.B2i32(ab == ac) != 0 {
		goto ar
	}
	ad = p
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cy = m.G1
	if cy == 1 {
		s = h
		t = w
		u = 3
		goto c
	}
	ag = af
	goto y
al:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p = ca
	aa = cb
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
	ae = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	af = 0
	goto i
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ab = ci
	goto ao
ap:
	ck = m.G0
	q = ck - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	r = q
	goto aq
ar:
	m.StepsLeft = b - 1
	cm = Fn3909(m, 2, r)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto au
	}
	ad = cm
	goto as
at:
	m.G0 = r + 16
	af = ad
	goto i
z:
	m.StepsLeft = b
	return ag
}
func Fn7535(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a1, a2, a3, a4, a5, E, a6, a7, a8, q, r, l, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, al, F, bh, bi, bj, bk, bl, s, bm, bn int32
	var bo, bp, t, G, H, I, bq, br, bs, bt, bu, bv, bw, bx, am, an int32
	var by, bz, ao, bA, bB, bC, bD, bE, bF, bG, u, bH, bI, bJ, ap, bK int32
	var v, bL, J, bM, bN, bO, bP, bQ, K, bR, bS, bT, d, aq, L, bU int32
	var bV, bW, bX, bY, bZ, b0, N, b1, b2, ar, as, b3, O, P, b4, at int32
	var Q, b5, b6, f, b7, R, b8, b9, ca, cb, au, cc, av, aw, cd, ax int32
	var ay, az, ce, cf, cg, ch, ci, cj, S, ck, cl, cm, T, aA, cn, c int32
	var co, U, aB, aC, cp, cq, V, W, n, cr, aD, cs, X, ct, cu, cv int32
	var cw, cx, aE, cy, cz, aF, aG, cA, cB, cC, cD, cE, cF, cG, aH, cH int32
	var cI, w, cJ, Y, aI, cK, cL, Z, aa, x, cM, aJ, cN, cO, ab, cP int32
	var aK, cQ, cR, aL, y, cS, cT, cU, cV, cW, cX, cY, aM, cZ, c0, c1 int32
	var ac, c2, aN, k, c3, c4, ad, c5, aO, aP, z, c6, c7, c8, A, c9 int32
	var o, ae, da, aQ, db, dc, dd, de, df, aR, dg, dh, B, aS, di, af int32
	var dj, dk, dl, dm, dn, do, dp, dq, aT, dr, ds, ag, dt, aU, du, dv int32
	var ah, dw, dx, dy, dz, dA, dB, aV, dC, dD, dE, aW, dF, p, dG, dH int32
	var ai, dI, dJ, dK, aj, dL, aX, aY, aZ, dM, dN, dO, a0, C, dP, g int32
	var h, i, j, dQ, dR, dS, dT, dU, dV, ak, dW, dX, dY int32
	D = 0
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	q = l0
	r = D
	l = D
n:
	a9 = m.G1
	if a9 == 2 {
		goto o
	}
	e = D
p:
	bg = m.G1
	al = 0
	if base.B2i32(bg == al)|base.B2i32(e == al) != 0 {
		goto q
	}
	v = q
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	c = v
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	n = r
v:
	cr = m.G1
	if n != 0 {
		goto w
	}
	aD = 1
x:
	if aD != 0 {
		goto y
	}
	k = n
z:
	c3 = m.G1
	if c3 == 0 {
		goto A
	}
	ad = l
B:
	c5 = m.G1
	if c5|ad == 0 {
		goto C
	}
	z = ad
D:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	A = k
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	o = A
	ae = z
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	p = ae
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	ai = o
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	aj = ai
N:
	dL = m.G1
	if aj != 0 {
		goto O
	}
	aX = 1
P:
	if aX == 0 {
		C = c
		goto b
	}
	aY = aj
	aZ = p
Q:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	a0 = c
S:
	C = a0
b:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = a6
	r = a8
	l = a7
	goto n
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = j
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = i
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	m.StepsLeft = b
	return 0
o:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	e = bf
	goto p
q:
	F = 0
	bh = m.G1
	if bh == 2 {
		goto U
	}
	t = q
	G = 2865
	H = F
	I = F
V:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto W
	}
	am = F
X:
	if base.B2i32(bq == 0)|base.B2i32(am == 0) != 0 {
		goto Y
	}
	ao = t
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bK = m.G1
	if bK == 1 {
		g = q
		h = r
		i = l
		j = 0
		goto a
	}
	v = ap
	goto r
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bm
	G = bn
	H = bo
	I = bp
	goto V
ab:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	ap = 0
	goto g
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = bx
	goto X
Y:
	an = 1
	m.StepsLeft = b - 1
	by = Fn10805(m, t, G, H, I, an)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == an {
		goto ab
	}
	ao = by
	goto Z
aa:
	ap = ao
	goto g
s:
	J = 0
	bM = m.G1
	if bM == 2 {
		goto ac
	}
	d = v
	aq = J
	L = J
ad:
	bU = m.G1
	if bU == 2 {
		goto ae
	}
	N = J
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	P = aq
ah:
	b4 = m.G1
	at = 0
	if base.B2i32(b4 == at)|base.B2i32(N == at) != 0 {
		goto ai
	}
	f = P
aj:
	b7 = m.G1
	if b7 != 0 {
		goto ak
	}
	R = base.B2i32(f == 0)
al:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
an:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(N == 1) != 0 {
		goto ao
	}
	av = f
ap:
	aw = av
aq:
	cd = m.G1
	if cd == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	cn = m.G1
	if cn == aA {
		g = v
		h = r
		i = l
		j = aA
		goto a
	}
	c = T
	goto t
ac:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	bS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = bR
	aq = bT
	L = bS
	goto ad
h:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = az
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	T = 0
	goto c
ae:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	N = b0
	goto af
ag:
	b2 = base.B2i32(d == 0)
	if d == 0 {
		O = b2
		goto d
	}
	ar = d & 3
	if ar != 0 {
		O = ar
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = base.B2i32(as&31 != 5)
	if as&31 != 5 {
		O = b3
		goto d
	}
	T = d
	goto c
d:
	P = O
	goto ah
ai:
	Q = 0
	m.StepsLeft = b - 1
	b5 = Fn10772(m, d, 3473, Q, Q)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ax = P
		ay = L
		az = Q
		goto h
	}
	f = b5
	goto aj
ak:
	R = L
	goto al
am:
	if R != 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b9&31 == 5 {
		aw = f
		goto aq
	}
i:
	goto an
ao:
	m.StepsLeft = b - 1
	cb = Fn7534(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	cc = m.G1
	if cc == au {
		ax = f
		ay = R
		az = au
		goto h
	}
	av = cb
	goto ap
ar:
	T = aw
	goto c
u:
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	if U != 0 {
		W = U
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[69]))
	if aB < 0 {
		W = U
		goto j
	}
	aC = aB & 16777215
	cp = *(*int32)(unsafe.Add(a, _consts[62]))
	if aC < cp {
		goto as
	}
	V = 0
at:
	*(*int32)(unsafe.Add(a, _consts[68])) = V
	W = V
j:
	n = W
	goto v
as:
	cq = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[63])))
	V = cq
	goto at
w:
	aD = cr
	goto x
y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto au
	}
	aN = n
av:
	k = aN
	goto z
au:
	X = 0
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	aF = X
	aG = X
ax:
	cA = m.G1
	if cA == 2 {
		goto ay
	}
	aH = X
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	w = aG
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	aa = aF
	x = w
aD:
	cM = m.G1
	aJ = 0
	if base.B2i32(cM == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aE
	}
	ab = aa
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	aL = x
aH:
	y = aL
e:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c2 = m.G1
	if c2 == 1 {
		g = c
		h = n
		i = l
		j = 2
		goto a
	}
	aN = ac
	goto av
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = cz
	aG = cy
	goto ax
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aa
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	ac = 0
	goto f
ay:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto az
aA:
	cI = *(*int32)(unsafe.Add(a, _consts[60]))
	w = cI
	goto aB
aC:
	if w != 0 {
		y = w
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[61]))
	if !(0 <= Y) {
		aa = Y
		x = 0
		goto aD
	}
	aI = Y & 16777215
	cK = *(*int32)(unsafe.Add(a, _consts[62]))
	if aI < cK {
		goto aK
	}
	Z = 0
aL:
	*(*int32)(unsafe.Add(a, _consts[60])) = Z
	ac = Z
	goto f
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[63])))
	Z = cL
	goto aL
aE:
	m.StepsLeft = b - 1
	cN = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aJ
	}
	ab = cN
	goto aF
aG:
	if ab < 0 {
		y = x
		goto e
	}
	aK = ab & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[62]))
	if cQ <= aK {
		y = 0
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[63])))
	aL = cR
	goto aH
aI:
	ac = y
	goto f
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ad = base.B2i32(c4 != 1)
	goto B
C:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	aP = base.B2i32(aO&1 == 0)
	if aO&1 == 0 {
		o = k
		ae = aP
		goto H
	}
	z = aP
	goto D
E:
	m.StepsLeft = b - 1
	c7 = Fn9433(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = c
		h = k
		i = z
		j = 3
		goto a
	}
	A = c7
	goto F
G:
	if A == 0 {
		aY = A
		aZ = z
		goto Q
	}
	C = c
	goto b
I:
	aQ = 0
	db = m.G1
	if db == 2 {
		goto aM
	}
	B = c
	aS = aQ
aN:
	di = m.G1
	if di != 0 {
		goto aO
	}
	af = 0
aP:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aQ
	}
	aT = aQ
aR:
	if base.B2i32(dj == 0)|base.B2i32(aT == 0) != 0 {
		goto aS
	}
	ag = B
aT:
	dt = m.G1
	if dt == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		g = c
		h = o
		i = ae
		j = 4
		goto a
	}
	p = aW
	goto J
aV:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = af
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 8
	aW = 0
	goto k
aM:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aR)))
	dh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	B = dg
	aS = dh
	goto aN
aO:
	af = aS
	goto aP
aQ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aT = dq
	goto aR
aS:
	m.StepsLeft = b - 1
	dr = Fn4504(m, B)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aV
	}
	ag = dr
	goto aT
aU:
	if ag < 0 {
		ah = af
		goto l
	}
	aU = ag & 16777215
	du = *(*int32)(unsafe.Add(a, _consts[62]))
	if du <= aU {
		ah = 0
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU<<4)+uint32(_consts[63])))
	ah = dv
l:
	aW = ah
	goto k
K:
	dH = base.B2i32(o == p)
	if o == p {
		C = c
		goto b
	}
	ai = dH
	goto L
M:
	m.StepsLeft = b - 1
	dJ = Fn9433(m, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = c
		h = ai
		i = p
		j = 5
		goto a
	}
	aj = dJ
	goto N
O:
	aX = dL
	goto P
R:
	m.StepsLeft = b - 1
	dN = Fn9578(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = c
		h = aY
		i = aZ
		j = 6
		goto a
	}
	a0 = dN
	goto S
T:
	m.StepsLeft = b
	return C
}
func Fn7627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bs, bt, bu, bv, bw, k, bx, by, bz, bA, bB, bC, A, ah, B int32
	var aT, ai, aj, bD, bE, bF, bG, bH, bI, bJ, f, bK, bL, C, D, s int32
	var bM, aU, bN, bO, d, bP, bQ, e, g, bR, bS, E, bT, bU, bV, bW int32
	var bX, F, bY, bZ, b0, b1, ak, aV, al, am, b2, b3, b4, b5, b6, b7 int32
	var b8, G, b9, ca, H, I, l, cb, aW, cc, cd, J, ce, aX, cf, K int32
	var L, cg, ch, aY, ci, N, cj, ck, cl, aZ, cm, an, ao, ap, aq, cn int32
	var co, cp, cq, cr, cs, O, ct, cu, cv, a0, a1, cw, P, cx, cy, cz int32
	var Q, cA, ar, cB, cC, cD, cE, cF, as, cG, cH, cI, at, a2, au, cJ int32
	var cK, cL, cM, cN, cO, cP, t, cQ, cR, u, R, av, cS, a3, a4, cT int32
	var cU, v, cV, w, cW, aw, ax, cX, a5, cY, cZ, h, c0, c1, c2, c3 int32
	var c4, x, c5, c6, c7, a6, c8, S, T, U, c9, da, db, dc, dd, de int32
	var ay, df, dg, dh, a7, di, a8, V, dj, a9, dk, dl, dm, dn, do, W int32
	var dp, dq, dr, ds, X, i, Y, ba, dt, du, dv, dw, dx, dy, dz, az int32
	var dA, dB, bb, y, dC, bc, dD, dE, dF, dG, aA, dH, dI, bd, aB, dJ int32
	var aC, dK, dL, dM, be, bf, bg, dN, dO, dP, dQ, dR, dS, Z, dT, dU int32
	var dV, dW, dX, aa, dY, bh, dZ, d0, d1, d2, d3, aD, d4, d5, d6, ab int32
	var j, bi, d7, d8, d9, ea, eb, ec, ed, ac, ee, ef, aE, c, eg, bj int32
	var aF, eh, bk, ei, ej, ad, ek, el, em, ae, en, eo, bl, ep, aG, eq int32
	var af, aH, er, es, et, bm, eu, aI, aJ, aK, ev, ew, ex, ey, ez, eA int32
	var aL, eB, eC, eD, bn, eE, aM, eF, eG, eH, eI, eJ, eK, aN, eL, eM int32
	var eN, ag, aO, aP, eO, eP, eQ, eR, eS, eT, eU, aQ, eV, bo, eW, eX int32
	var aR, eY, bp, eZ, e0, bq, br, e1, e2, e3, e4, e5, e6, aS, e7, e8 int32
	var e9, fa, fb, n, o, p, q, fc, fd, fe, ff, fg, fh, r, fi, fj int32
	var fk int32
	_ = dK
	z = 0
	bs = m.G1
	if bs == 2 {
		goto p
	}
	A = l0
	ah = l1
	B = l2
	aT = z
	ai = z
	aj = z
q:
	bD = m.G1
	if bD == 2 {
		goto r
	}
	f = z
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	D = ah
	s = aT
u:
	bM = m.G1
	aU = 0
	if base.B2i32(bM == aU)|base.B2i32(f == aU) != 0 {
		goto v
	}
	d = D
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	e = ai
	g = aj
y:
	bR = m.G1
	if bR|g == 0 {
		goto z
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	P = d
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	Q = P
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	a8 = Q
F:
	V = a8
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	dX = m.G1
	if dX == 0 {
		goto J
	}
	aa = V
e:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	aM = aa
L:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	fb = m.G1
	if fb == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = bx
	ah = bC
	B = by
	aT = bz
	ai = bA
	aj = bB
	goto q
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = q
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	m.StepsLeft = b
	return 0
r:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto s
t:
	bL = m.G0
	C = bL - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ah
	D = C + 12
	s = C
	goto u
v:
	m.StepsLeft = b - 1
	bN = Fn9907(m, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		n = D
		o = ai
		p = aj
		q = 0
		goto a
	}
	d = bN
	goto w
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = bQ
	g = base.B2i32(d == 0)
	goto y
z:
	if base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) != 0 {
		V = d
		goto G
	}
	aa = d
	goto e
A:
	E = 0
	bT = m.G1
	if bT == 2 {
		goto P
	}
	ak = e
	aV = E
	al = E
	am = E
Q:
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	G = E
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	I = ak
	l = aV
U:
	cb = m.G1
	aW = 0
	if base.B2i32(cb == aW)|base.B2i32(G == aW) != 0 {
		goto V
	}
	J = am
W:
	ce = m.G1
	if ce == 0 {
		goto X
	}
	K = I
	L = al
Y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(G == 1) != 0 {
		goto Z
	}
	N = K
aa:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(G == 2) != 0 {
		goto ab
	}
	aZ = N
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = 1
	cw = m.G1
	if cw == a1 {
		n = d
		o = e
		p = g
		q = a1
		goto a
	}
	P = a0
	goto B
P:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = bY
	aV = b1
	al = bZ
	am = b0
	goto Q
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(O))) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ap
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	a0 = 0
	goto f
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	G = b8
	goto S
T:
	ca = m.G0
	H = ca - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	I = H + 12
	l = H
	goto U
V:
	m.StepsLeft = b - 1
	cc = Fn9512(m, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		an = I
		ao = al
		ap = am
		aq = 0
		goto c
	}
	J = cc
	goto W
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	K = aX
	L = cf
	goto Y
Z:
	m.StepsLeft = b - 1
	ch = Fn4506(m, K)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ci = m.G1
	if ci == aY {
		an = K
		ao = L
		ap = J
		aq = aY
		goto c
	}
	N = ch
	goto aa
ab:
	m.StepsLeft = b - 1
	ck = Fn9877(m, J, L, N, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		an = N
		ao = L
		ap = J
		aq = 2
		goto c
	}
	aZ = ck
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	a0 = base.B2i32(aZ == 10)
	goto f
C:
	cy = base.B2i32(P == 0)
	if P == 0 {
		aa = cy
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Q = cz
	goto D
E:
	ar = 0
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	at = Q
	a2 = ar
	au = ar
af:
	cJ = m.G1
	if cJ == 2 {
		goto ag
	}
	t = ar
ah:
	cQ = m.G1
	if cQ == 0 {
		goto ai
	}
	R = at
	av = a2
aj:
	cS = m.G1
	a3 = 0
	if base.B2i32(cS == a3)|base.B2i32(t == a3) != 0 {
		goto ak
	}
	v = R
al:
	cV = m.G1
	if cV != 0 {
		goto am
	}
	w = base.B2i32(v&1 == 0)
an:
	cW = m.G1
	if cW == 0 {
		goto ao
	}
	ax = v
ap:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(t == 1) != 0 {
		goto aq
	}
ar:
	cZ = m.G1
	if cZ == 0 {
		goto as
	}
	h = ax
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
av:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(t == 2) != 0 {
		goto aw
	}
ax:
	c4 = m.G1
	if c4 == 0 {
		goto ay
	}
	x = h
g:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(t == 3) != 0 {
		goto az
	}
	a6 = x
aA:
	c8 = m.G1
	if c8 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	di = m.G1
	if di == 1 {
		n = Q
		o = e
		p = g
		q = 2
		goto a
	}
	a8 = a7
	goto F
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	cH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = cG
	a2 = cI
	au = cH
	goto af
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = U
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = S
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = T
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	a7 = 0
	goto h
ag:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	t = cP
	goto ah
ai:
	cR = m.G0
	u = cR - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	R = u + 8 | 1
	av = u
	goto aj
ak:
	a4 = 0
	m.StepsLeft = b - 1
	cT = Fn9390(m, 20083416, R, a4)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		S = R
		T = au
		U = a4
		goto b
	}
	v = cT
	goto al
am:
	w = au
	goto an
ao:
	if w != 0 {
		h = v
		goto at
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v&-2)))
	if aw&255 == 14 {
		x = aw
		goto g
	}
	ax = aw
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cY = m.G1
	if cY == a5 {
		S = ax
		T = w
		U = a5
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if h == 0 {
		goto i
	}
	if h&2 != 0 {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c1&31 == 20 {
		x = h
		goto g
	}
i:
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		S = h
		T = w
		U = 2
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	c6 = Fn9874(m, x)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		S = x
		T = w
		U = 3
		goto b
	}
	a6 = c6
	goto aA
aB:
	m.G0 = av + 16
	a7 = a6
	goto h
H:
	a9 = 0
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	X = A
	i = V
	Y = B
	ba = a9
aD:
	dt = m.G1
	if dt == 2 {
		goto aE
	}
	az = a9
aF:
	dA = m.G1
	if dA == 0 {
		goto aG
	}
	y = ba
aH:
	dC = m.G1
	bc = 0
	if base.B2i32(dC == bc)|base.B2i32(az == bc) != 0 {
		goto aI
	}
aJ:
	dE = m.G1
	if dE == 0 {
		goto aK
	}
	aA = Y
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aB = i
aN:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(az == 1) != 0 {
		goto aO
	}
j:
	dM = m.G1
	if dM == 0 {
		goto aP
	}
k:
	dW = m.G1
	if dW == 1 {
		n = V
		o = e
		p = g
		q = 3
		goto a
	}
	goto I
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	dq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dp
	i = dq
	Y = dr
	ba = ds
	goto aD
l:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bg
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	goto k
aE:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	az = dz
	goto aF
aG:
	dB = m.G0
	bb = dB - 16
	m.G0 = bb
	y = bb
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10632(m, X, i, Y)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		be = i
		bf = Y
		bg = 0
		goto l
	}
	goto aJ
aK:
	dF = *(*int32)(unsafe.Add(a, _consts[41]))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+200))))
	aA = base.B2i32(dG&1 == 0)
	goto aL
aM:
	if aA != 0 {
		goto j
	}
	if i&1 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	dI = Fn9892(m, i)
	a = m.M
	b = m.StepsLeft
	bd = dI
aR:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bd
	aB = y + 12
	goto aN
aQ:
	bd = i<<8 | 14
	goto aR
aO:
	aC = 1
	m.StepsLeft = b - 1
	dK = Fn10856(m, X, 2929, aC, aB)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aC {
		be = aB
		bf = aA
		bg = aC
		goto l
	}
	goto j
aP:
	m.G0 = y + 16
	goto k
J:
	m.G0 = s + 16
	m.StepsLeft = b
	return B
K:
	bh = 0
	dZ = m.G1
	if dZ == 2 {
		goto aS
	}
	ab = 19369616
	j = 24
	bi = bh
aT:
	d7 = m.G1
	if d7 == 2 {
		goto aU
	}
	ac = bh
aV:
	ee = m.G1
	if ee == 0 {
		goto aW
	}
	c = bi
aX:
	eg = m.G1
	if eg == 0 {
		goto aY
	}
	aF = ab
aZ:
	eh = m.G1
	bk = 0
	if base.B2i32(eh == bk)|base.B2i32(ac == bk) != 0 {
		goto a0
	}
a1:
	ej = m.G1
	if ej == 0 {
		goto a2
	}
	ad = aF
m:
	ek = m.G1
	if ek == 0 {
		goto a3
	}
	ae = ad
a4:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ac == 1) != 0 {
		goto a5
	}
	aG = ae
a6:
	eq = m.G1
	if eq == 0 {
		goto a7
	}
	af = aG
	aH = j
a8:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ac == 2) != 0 {
		goto a9
	}
	bm = af
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eE = m.G1
	if eE == 1 {
		n = aa
		o = e
		p = g
		q = 4
		goto a
	}
	aM = bn
	goto L
aS:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ab = d4
	j = d6
	bi = d5
	goto aT
d:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = aK
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = c
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	bn = 0
	goto n
aU:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ac = ed
	goto aV
aW:
	ef = m.G0
	aE = ef - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 1610612736
	c = aE
	goto aX
aY:
	if ab != 0 {
		ad = ab
		goto m
	}
	bj = 17014971
	if j == 0 {
		ad = bj
		goto m
	}
	aF = bj
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5015(m, 16909970, 755, 16820588, 16953221)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aI = aF
		aJ = j
		aK = 0
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	el = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = el
	em = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(em)
	ae = c + 4
	goto a4
a5:
	m.StepsLeft = b - 1
	eo = Fn9416(m, ae)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ep = m.G1
	if ep == bl {
		aI = ae
		aJ = j
		aK = bl
		goto d
	}
	aG = eo
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	af = c + 4
	aH = c + 30
	goto a8
a9:
	m.StepsLeft = b - 1
	es = Fn9390(m, 20118320, af, aH)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		aI = af
		aJ = aH
		aK = 2
		goto d
	}
	bm = es
	goto ba
bb:
	m.G0 = c + 32
	bn = bm
	goto n
M:
	eG = m.G1
	if eG == 2 {
		goto bc
	}
	ag = aM
	aO = A
	aP = e
bd:
	eO = m.G1
	if eO == 2 {
		goto be
	}
	aQ = 0
bf:
	eV = m.G1
	bo = 0
	if base.B2i32(eV == bo)|base.B2i32(aQ == bo) != 0 {
		goto bg
	}
	aR = ag
bh:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aQ == 1) != 0 {
		goto bi
	}
bj:
	e0 = m.G1
	if e0 == 0 {
		goto bk
	}
bl:
	fa = m.G1
	if fa == 1 {
		n = aM
		o = e
		p = g
		q = 5
		goto a
	}
	goto N
bc:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	eM = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ag = eL
	aO = eM
	aP = eN
	goto bd
o:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = br
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bq
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	goto bl
be:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	aQ = eU
	goto bf
bg:
	m.StepsLeft = b - 1
	eW = Fn5037(m, ag, aO, aP)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bq = ag
		br = 0
		goto o
	}
	aR = eW
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5150(m, aR)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eZ = m.G1
	if eZ == bp {
		bq = aR
		br = bp
		goto o
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bb, bc, bd, be, bf, o, bg, bh, bi, bj, bk, p, U, aG, V int32
	var W, bl, bm, bn, bo, bp, bq, br, f, bs, bt, t, u, q, bu, aH int32
	var bv, bw, d, bx, by, e, g, bz, bA, X, bB, bC, bD, bE, bF, v int32
	var bG, bH, bI, bJ, Y, w, aI, aJ, bK, bL, bM, bN, bO, bP, bQ, aK int32
	var bR, bS, x, Z, aa, bT, aL, bU, bV, aM, bW, bX, bY, bZ, b0, b1 int32
	var b2, y, b3, b4, b5, aN, aO, b6, ab, b7, ac, b8, z, b9, ca, cb int32
	var cc, cd, A, ce, cf, cg, ch, ad, aP, ae, af, ci, cj, ck, cl, cm int32
	var cn, co, B, cp, cq, C, D, i, cr, aQ, cs, ct, E, cu, aR, cv int32
	var F, G, cw, cx, aS, cy, H, cz, cA, cB, aT, cC, aU, ag, ah, ai int32
	var aj, cD, cE, cF, cG, cH, cI, I, cJ, cK, cL, aV, cM, J, cN, cO int32
	var cP, K, cQ, cR, cS, cT, cU, cV, ak, cW, cX, cY, L, al, am, cZ int32
	var c0, c1, c2, c3, c4, c5, an, c6, aW, c7, c8, ao, c9, aX, da, db int32
	var aY, aZ, dc, dd, de, df, dg, dh, ap, di, dj, dk, dl, dm, N, dn int32
	var a0, do, dp, dq, dr, ds, aq, dt, du, dv, O, h, a1, dw, dx, dy int32
	var dz, dA, dB, dC, P, dD, dE, ar, c, dF, a2, as, dG, a3, dH, dI int32
	var Q, dJ, dK, dL, R, dM, dN, a4, dO, at, dP, S, au, dQ, dR, dS int32
	var a5, dT, av, aw, ax, dU, dV, dW, dX, dY, dZ, ay, d0, d1, d2, a6 int32
	var d3, az, d4, d5, d6, d7, d8, d9, aA, ea, eb, ec, T, aB, aC, ed int32
	var ee, ef, eg, eh, ei, ej, aD, ek, a7, el, em, aE, en, a8, eo, ep int32
	var a9, ba, eq, er, es, et, eu, ev, aF, ew, ex, ey, ez, eA, j, k int32
	var l, n, eB, eC, eD, eE, eF, eG, r, eH, eI, eJ int32
	s = 0
	bb = m.G1
	if bb == 2 {
		goto k
	}
	p = l0
	U = l1
	aG = s
	V = s
	W = s
l:
	bl = m.G1
	if bl == 2 {
		goto m
	}
	f = s
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	u = U
	q = aG
p:
	bu = m.G1
	aH = 0
	if base.B2i32(bu == aH)|base.B2i32(f == aH) != 0 {
		goto q
	}
	d = u
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	e = V
	g = W
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	ab = d
x:
	b7 = m.G1
	if b7 == 0 {
		goto y
	}
	ac = ab
z:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	J = ac
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	K = J
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	N = K
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	az = N
I:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	eA = m.G1
	if eA == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = bg
	U = bk
	aG = bh
	V = bi
	W = bj
	goto l
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = n
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 20
	m.StepsLeft = b
	return 0
m:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	f = br
	goto n
o:
	bt = m.G0
	t = bt - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = U
	u = t + 12
	q = t
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn9907(m, u)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = u
		k = V
		l = W
		n = 0
		goto a
	}
	d = bv
	goto r
s:
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = by
	g = base.B2i32(d == 0)
	goto t
u:
	if g != 0 {
		ac = d
		goto z
	}
	if base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) == 0 {
		N = d
		goto d
	}
	goto v
w:
	X = 0
	bB = m.G1
	if bB == 2 {
		goto M
	}
	Y = p
	w = d
	aI = X
	aJ = X
N:
	bK = m.G1
	if bK == 2 {
		goto O
	}
	aK = X
P:
	bR = m.G1
	if bR == 0 {
		goto Q
	}
	Z = aI
	aa = aJ
R:
	bT = m.G1
	aL = 0
	if base.B2i32(bT == aL)|base.B2i32(aK == aL) != 0 {
		goto S
	}
	aM = w
T:
	bW = m.G1
	if bW == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = 1
	b6 = m.G1
	if b6 == aO {
		j = d
		k = e
		l = g
		n = aO
		goto a
	}
	ab = aN
	goto x
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Y = bG
	w = bH
	aI = bJ
	aJ = bI
	goto N
V:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aN = 0
	goto e
O:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aK = bQ
	goto P
Q:
	bS = m.G0
	x = bS - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	Z = x + 12
	aa = x
	goto R
S:
	m.StepsLeft = b - 1
	bU = Fn10687(m, Y, w, Z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto V
	}
	aM = bU
	goto T
U:
	m.G0 = aa + 16
	aN = aM
	goto e
y:
	m.G0 = q + 16
	m.StepsLeft = b
	return ab
A:
	z = 0
	b9 = m.G1
	if b9 == 2 {
		goto W
	}
	ad = e
	aP = z
	ae = z
	af = z
X:
	ci = m.G1
	if ci == 2 {
		goto Y
	}
	B = z
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	D = ad
	i = aP
ab:
	cr = m.G1
	aQ = 0
	if base.B2i32(cr == aQ)|base.B2i32(B == aQ) != 0 {
		goto ac
	}
	E = af
ad:
	cu = m.G1
	if cu == 0 {
		goto ae
	}
	F = D
	G = ae
af:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(B == 1) != 0 {
		goto ag
	}
	H = F
ah:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(B == 2) != 0 {
		goto ai
	}
	aT = H
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		j = ac
		k = e
		l = g
		n = 2
		goto a
	}
	J = aV
	goto B
W:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ad = ce
	aP = ch
	ae = cf
	af = cg
	goto X
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aj
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aV = 0
	goto f
Y:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	B = co
	goto Z
aa:
	cq = m.G0
	C = cq - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ad
	D = C + 12
	i = C
	goto ab
ac:
	m.StepsLeft = b - 1
	cs = Fn9512(m, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ag = D
		ah = ae
		ai = af
		aj = 0
		goto b
	}
	E = cs
	goto ad
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	F = aR
	G = cv
	goto af
ag:
	m.StepsLeft = b - 1
	cx = Fn4506(m, F)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cy = m.G1
	if cy == aS {
		ag = F
		ah = G
		ai = E
		aj = aS
		goto b
	}
	H = cx
	goto ah
ai:
	m.StepsLeft = b - 1
	cA = Fn9877(m, E, G, H, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ag = H
		ah = G
		ai = E
		aj = 2
		goto b
	}
	aT = cA
	goto aj
ak:
	aU = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + aU
	m.G0 = i + 16
	aV = base.B2i32(aT == aU)
	goto f
C:
	cO = base.B2i32(J == 0)
	if J == 0 {
		N = cO
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = cP
	goto D
E:
	cR = m.G1
	if cR == 2 {
		goto al
	}
	L = 16820346
	al = p
	am = K
am:
	cZ = m.G1
	if cZ == 2 {
		goto an
	}
	an = 0
ao:
	c6 = m.G1
	aW = 0
	if base.B2i32(c6 == aW)|base.B2i32(an == aW) != 0 {
		goto ap
	}
	ao = L
aq:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ar
	}
as:
	db = m.G1
	if db == 0 {
		goto at
	}
au:
	dl = m.G1
	if dl == 1 {
		j = K
		k = e
		l = g
		n = 3
		goto a
	}
	goto F
al:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	L = cW
	al = cX
	am = cY
	goto am
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aZ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aY
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	goto au
an:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	an = c5
	goto ao
ap:
	m.StepsLeft = b - 1
	c7 = Fn9428(m, L)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aY = L
		aZ = 0
		goto g
	}
	ao = c7
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7557(m, ao, al, am)
	a = m.M
	b = m.StepsLeft
	aX = 1
	da = m.G1
	if da == aX {
		aY = ao
		aZ = aX
		goto g
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	a0 = 0
	do = m.G1
	if do == 2 {
		goto av
	}
	O = 19369648
	h = 46
	a1 = a0
aw:
	dw = m.G1
	if dw == 2 {
		goto ax
	}
	P = a0
ay:
	dD = m.G1
	if dD == 0 {
		goto az
	}
	c = a1
aA:
	dF = m.G1
	if dF == 0 {
		goto aB
	}
	as = O
aC:
	dG = m.G1
	a3 = 0
	if base.B2i32(dG == a3)|base.B2i32(P == a3) != 0 {
		goto aD
	}
aE:
	dI = m.G1
	if dI == 0 {
		goto aF
	}
	Q = as
h:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
	R = Q
aH:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(P == 1) != 0 {
		goto aI
	}
	at = R
aJ:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
	S = at
	au = h
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(P == 2) != 0 {
		goto aM
	}
	a5 = S
aN:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		j = N
		k = e
		l = g
		n = 4
		goto a
	}
	az = a6
	goto I
av:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	du = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	O = dt
	h = dv
	a1 = du
	goto aw
c:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = ax
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = c
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 12
	a6 = 0
	goto i
ax:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	P = dC
	goto ay
az:
	dE = m.G0
	ar = dE - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 1610612736
	c = ar
	goto aA
aB:
	if O != 0 {
		Q = O
		goto h
	}
	a2 = 17014971
	if h == 0 {
		Q = a2
		goto h
	}
	as = a2
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5015(m, 16909970, 755, 16820588, 16953221)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		av = as
		aw = h
		ax = 0
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	dL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dL)
	R = c + 4
	goto aH
aI:
	m.StepsLeft = b - 1
	dN = Fn9416(m, R)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dO = m.G1
	if dO == a4 {
		av = R
		aw = h
		ax = a4
		goto c
	}
	at = dN
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	S = c + 4
	au = c + 30
	goto aL
aM:
	m.StepsLeft = b - 1
	dR = Fn9390(m, 20118320, S, au)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		av = S
		aw = au
		ax = 2
		goto c
	}
	a5 = dR
	goto aN
aO:
	m.G0 = c + 32
	a6 = a5
	goto i
J:
	d5 = m.G1
	if d5 == 2 {
		goto aP
	}
	T = az
	aB = p
	aC = e
aQ:
	ed = m.G1
	if ed == 2 {
		goto aR
	}
	aD = 0
aS:
	ek = m.G1
	a7 = 0
	if base.B2i32(ek == a7)|base.B2i32(aD == a7) != 0 {
		goto aT
	}
	aE = T
aU:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(aD == 1) != 0 {
		goto aV
	}
aW:
	ep = m.G1
	if ep == 0 {
		goto aX
	}
aY:
	ez = m.G1
	if ez == 1 {
		j = az
		k = e
		l = g
		n = 5
		goto a
	}
	goto K
aP:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 12
	d9 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(aA)))
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	T = ea
	aB = eb
	aC = ec
	goto aQ
j:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ba
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = a9
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	goto aY
aR:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aD = ej
	goto aS
aT:
	m.StepsLeft = b - 1
	el = Fn5037(m, T, aB, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		a9 = T
		ba = 0
		goto j
	}
	aE = el
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5150(m, aE)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	eo = m.G1
	if eo == a8 {
		a9 = aE
		ba = a8
		goto j
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bb, bc, bd, be, bf, j, bg, bh, bi, bj, bk, bl, y, ab, z int32
	var aJ, ac, ad, bm, bn, bo, bp, bq, br, bs, f, bt, bu, A, B, r int32
	var bv, aK, bw, bx, d, by, bz, e, g, bA, bB, C, bC, bD, bE, bF int32
	var bG, D, bH, bI, bJ, bK, ae, aL, af, ag, bL, bM, bN, bO, bP, bQ int32
	var bR, E, bS, bT, F, G, k, bU, aM, bV, bW, H, bX, aN, bY, I int32
	var J, bZ, b0, aO, b1, K, b2, b3, b4, aP, b5, aQ, ah, ai, aj, ak int32
	var b6, b7, b8, b9, ca, cb, L, cc, cd, ce, aR, aS, cf, N, cg, ch int32
	var ci, O, cj, al, ck, cl, cm, cn, co, am, cp, cq, cr, an, aT, ao int32
	var cs, ct, cu, cv, cw, cx, cy, s, cz, cA, t, P, ap, cB, aU, aV int32
	var cC, cD, u, cE, v, cF, aq, ar, cG, aW, cH, cI, h, cJ, cK, cL int32
	var cM, cN, w, cO, cP, cQ, aX, cR, Q, R, S, cS, cT, cU, cV, cW int32
	var cX, as, cY, cZ, c0, aY, c1, aZ, T, c2, c3, c4, U, c5, a0, c6 int32
	var c7, c8, c9, da, at, db, dc, dd, V, i, a1, de, df, dg, dh, di int32
	var dj, dk, W, dl, dm, au, c, dn, a2, av, do, a3, dp, dq, X, dr int32
	var ds, dt, Y, du, dv, a4, dw, aw, dx, Z, ax, dy, dz, dA, a5, dB int32
	var ay, az, aA, dC, dD, dE, dF, dG, dH, aB, dI, dJ, dK, a6, dL, aC int32
	var dM, dN, dO, dP, dQ, dR, aD, dS, dT, dU, aa, aE, aF, dV, dW, dX int32
	var dY, dZ, d0, d1, aG, d2, a7, d3, d4, aH, d5, a8, d6, d7, a9, ba int32
	var d8, d9, ea, eb, ec, ed, aI, ee, ef, eg, eh, ei, l, n, o, p int32
	var ej, ek, el, em, en, eo, q, ep, eq, er int32
	x = 0
	bb = m.G1
	if bb == 2 {
		goto m
	}
	y = l0
	ab = l1
	z = l2
	aJ = x
	ac = x
	ad = x
n:
	bm = m.G1
	if bm == 2 {
		goto o
	}
	f = x
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	B = ab
	r = aJ
r:
	bv = m.G1
	aK = 0
	if base.B2i32(bv == aK)|base.B2i32(f == aK) != 0 {
		goto s
	}
	d = B
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	e = ac
	g = ad
v:
	bA = m.G1
	if bA|g == 0 {
		goto w
	}
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	N = d
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	O = N
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aZ = O
C:
	T = aZ
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	U = T
e:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	aC = U
I:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	ei = m.G1
	if ei == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bg
	ab = bl
	z = bh
	aJ = bi
	ac = bj
	ad = bk
	goto n
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	m.StepsLeft = b
	return 0
o:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto p
q:
	bu = m.G0
	A = bu - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	B = A + 12
	r = A
	goto r
s:
	m.StepsLeft = b - 1
	bw = Fn9907(m, B)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		l = B
		n = ac
		o = ad
		p = 0
		goto a
	}
	d = bw
	goto t
u:
	bz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = bz
	g = base.B2i32(d == 0)
	goto v
w:
	if base.B2i32(d&14 == 12)&base.B2i32(174 < uint32(d)) != 0 {
		T = d
		goto D
	}
	U = d
	goto e
x:
	C = 0
	bC = m.G1
	if bC == 2 {
		goto M
	}
	ae = e
	aL = C
	af = C
	ag = C
N:
	bL = m.G1
	if bL == 2 {
		goto O
	}
	E = C
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	G = ae
	k = aL
R:
	bU = m.G1
	aM = 0
	if base.B2i32(bU == aM)|base.B2i32(E == aM) != 0 {
		goto S
	}
	H = ag
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	I = G
	J = af
V:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(E == 1) != 0 {
		goto W
	}
	K = I
X:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(E == 2) != 0 {
		goto Y
	}
	aP = K
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cf = m.G1
	if cf == aS {
		l = d
		n = e
		o = g
		p = aS
		goto a
	}
	N = aR
	goto y
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ae = bH
	aL = bK
	af = bI
	ag = bJ
	goto N
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ak
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aj
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aR = 0
	goto f
O:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	E = bR
	goto P
Q:
	bT = m.G0
	F = bT - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ae
	G = F + 12
	k = F
	goto R
S:
	m.StepsLeft = b - 1
	bV = Fn9512(m, G)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		ah = G
		ai = af
		aj = ag
		ak = 0
		goto c
	}
	H = bV
	goto T
U:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	I = aN
	J = bY
	goto V
W:
	m.StepsLeft = b - 1
	b0 = Fn4506(m, I)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b1 = m.G1
	if b1 == aO {
		ah = I
		ai = J
		aj = H
		ak = aO
		goto c
	}
	K = b0
	goto X
Y:
	m.StepsLeft = b - 1
	b3 = Fn9877(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ah = K
		ai = J
		aj = H
		ak = 2
		goto c
	}
	aP = b3
	goto Z
aa:
	aQ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + aQ
	m.G0 = k + 16
	aR = base.B2i32(aP == aQ)
	goto f
z:
	ch = base.B2i32(N == 0)
	if N == 0 {
		U = ch
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	O = ci
	goto A
B:
	al = 0
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	an = O
	aT = al
	ao = al
ac:
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	s = al
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
	P = an
	ap = aT
ag:
	cB = m.G1
	aU = 0
	if base.B2i32(cB == aU)|base.B2i32(s == aU) != 0 {
		goto ah
	}
	u = P
ai:
	cE = m.G1
	if cE != 0 {
		goto aj
	}
	v = base.B2i32(u&1 == 0)
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	ar = u
am:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(s == 1) != 0 {
		goto an
	}
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	h = ar
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
as:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(s == 2) != 0 {
		goto at
	}
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	w = h
g:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 3) != 0 {
		goto aw
	}
	aX = w
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c1 = m.G1
	if c1 == 1 {
		l = O
		n = e
		o = g
		p = 2
		goto a
	}
	aZ = aY
	goto C
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	cq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = cp
	aT = cr
	ao = cq
	goto ac
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = S
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = R
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	aY = 0
	goto h
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	s = cy
	goto ae
af:
	cA = m.G0
	t = cA - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	P = t + 8 | 1
	ap = t
	goto ag
ah:
	aV = 0
	m.StepsLeft = b - 1
	cC = Fn9390(m, 20083416, P, aV)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		Q = P
		R = ao
		S = aV
		goto b
	}
	u = cC
	goto ai
aj:
	v = ao
	goto ak
al:
	if v != 0 {
		h = u
		goto aq
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u&-2)))
	if aq&255 == 14 {
		w = aq
		goto g
	}
	ar = aq
	goto am
an:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cH = m.G1
	if cH == aW {
		Q = ar
		R = v
		S = aW
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if h == 0 {
		goto i
	}
	if h&2 != 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if cK&31 == 20 {
		w = h
		goto g
	}
i:
	goto as
at:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		Q = h
		R = v
		S = 2
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	cP = Fn9874(m, w)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		Q = w
		R = v
		S = 3
		goto b
	}
	aX = cP
	goto ax
ay:
	m.G0 = ap + 16
	aY = aX
	goto h
E:
	m.StepsLeft = b - 1
	Fn10681(m, y, T, z)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = T
		n = e
		o = g
		p = 3
		goto a
	}
	goto F
G:
	m.G0 = r + 16
	m.StepsLeft = b
	return z
H:
	a0 = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	V = 19369648
	i = 46
	a1 = a0
aA:
	de = m.G1
	if de == 2 {
		goto aB
	}
	W = a0
aC:
	dl = m.G1
	if dl == 0 {
		goto aD
	}
	c = a1
aE:
	dn = m.G1
	if dn == 0 {
		goto aF
	}
	av = V
aG:
	do = m.G1
	a3 = 0
	if base.B2i32(do == a3)|base.B2i32(W == a3) != 0 {
		goto aH
	}
aI:
	dq = m.G1
	if dq == 0 {
		goto aJ
	}
	X = av
j:
	dr = m.G1
	if dr == 0 {
		goto aK
	}
	Y = X
aL:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(W == 1) != 0 {
		goto aM
	}
	aw = Y
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	Z = aw
	ax = i
aP:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(W == 2) != 0 {
		goto aQ
	}
	a5 = Z
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dL = m.G1
	if dL == 1 {
		l = U
		n = e
		o = g
		p = 4
		goto a
	}
	aC = a6
	goto I
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(at)))
	dc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	V = db
	i = dd
	a1 = dc
	goto aA
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aA
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = c
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	a6 = 0
	goto k
aB:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	W = dk
	goto aC
aD:
	dm = m.G0
	au = dm - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 1610612736
	c = au
	goto aE
aF:
	if V != 0 {
		X = V
		goto j
	}
	a2 = 17014971
	if i == 0 {
		X = a2
		goto j
	}
	av = a2
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5015(m, 16909970, 755, 16820588, 16953221)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ay = av
		az = i
		aA = 0
		goto d
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ds = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ds
	dt = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dt)
	Y = c + 4
	goto aL
aM:
	m.StepsLeft = b - 1
	dv = Fn9416(m, Y)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dw = m.G1
	if dw == a4 {
		ay = Y
		az = i
		aA = a4
		goto d
	}
	aw = dv
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	Z = c + 4
	ax = c + 30
	goto aP
aQ:
	m.StepsLeft = b - 1
	dz = Fn9390(m, 20118320, Z, ax)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		ay = Z
		az = ax
		aA = 2
		goto d
	}
	a5 = dz
	goto aR
aS:
	m.G0 = c + 32
	a6 = a5
	goto k
J:
	dN = m.G1
	if dN == 2 {
		goto aT
	}
	aa = aC
	aE = y
	aF = e
aU:
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	aG = 0
aW:
	d2 = m.G1
	a7 = 0
	if base.B2i32(d2 == a7)|base.B2i32(aG == a7) != 0 {
		goto aX
	}
	aH = aa
aY:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aG == 1) != 0 {
		goto aZ
	}
a0:
	d7 = m.G1
	if d7 == 0 {
		goto a1
	}
a2:
	eh = m.G1
	if eh == 1 {
		l = aC
		n = e
		o = g
		p = 5
		goto a
	}
	goto K
aT:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aa = dS
	aE = dT
	aF = dU
	goto aU
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ba
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = a9
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto a2
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aG = d1
	goto aW
aX:
	m.StepsLeft = b - 1
	d3 = Fn5037(m, aa, aE, aF)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a9 = aa
		ba = 0
		goto l
	}
	aH = d3
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5150(m, aH)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	d6 = m.G1
	if d6 == a8 {
		a9 = aH
		ba = a8
		goto l
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ay, az, aA, aB, aC, g, aD, aE, aF, aG, aH, aI, aJ, aK, d int32
	var o, u, R, S, T, U, V, aL, aM, aN, aO, aP, aQ, aR, v, aS int32
	var aT, h, w, aU, W, x, aV, X, Y, aW, Z, aa, y, z, A, l int32
	var p, B, C, aX, ab, j, aY, aZ, a0, a1, a2, e, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, b, n, D, q, E, ac, ad, ae, F, bc, bd int32
	var be, bf, bg, bh, bi, G, bj, bk, af, bl, bm, bn, ag, ah, bo, bp int32
	var r, s, H, I, bq, ai, br, bs, aj, bt, ak, bu, bv, al, bw, bx int32
	var by, t, J, K, L, bz, bA, am, bB, an, bC, ao, ap, aq, ar, as int32
	var bD, bE, bF, bG, bH, bI, f, bJ, bK, bL, bM, bN, bO, N, bP, bQ int32
	var bR, O, P, Q, bS, at, bT, bU, au, av, aw, ax, bV, bW, bX, bY int32
	var bZ, b0, i, b1, b2, b3 int32
	k = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	d = l0
	o = l1
	u = l2
	R = k
	S = k
	T = k
	U = k
	V = k
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	v = k
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	y = o
	z = u
	A = R
	l = S
	p = T
	B = U
	C = V
j:
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(v == ab) != 0 {
		goto k
	}
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	N = y
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	O = d
	P = N
	Q = z
p:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
a:
	bU = m.G1
	if bU == 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 32
	aC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = aD
	o = aE
	u = aF
	R = aK
	S = aG
	T = aH
	U = aI
	V = aJ
	goto f
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ax
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = A
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
	m.StepsLeft = c
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	v = aR
	goto h
i:
	aT = m.G0
	h = aT - 32
	m.G0 = h
	w = d + 40
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	W = d + 144
	x = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	aV = *(*int32)(unsafe.Add(a, uint32(d+48)))
	X = *(*int32)(unsafe.Add(a, uint32(d+36)))
	Y = 4
	aW = *(*int32)(unsafe.Add(a, uint32(l3+Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(u+Y)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o - X
	aa = aV - X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	y = aa
	z = Z
	A = W
	l = h
	p = x
	B = w
	C = aU
	goto j
k:
	j = 0
	aY = m.G1
	if aY == 2 {
		goto t
	}
	b = d
	n = j
	D = 16889746
	q = l
	E = j
	ac = j
	ad = j
	ae = j
	F = j
u:
	bc = m.G1
	if bc == 2 {
		goto v
	}
	G = j
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	r = n
	s = ac
	H = ad
	I = ae
y:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(G == ai) != 0 {
		goto z
	}
	aj = r
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = b
	J = aj
	K = E
	L = F
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(G == 1) != 0 {
		goto D
	}
	an = t
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
c:
	bM = m.G1
	if bM == 1 {
		au = d
		av = y
		aw = z
		ax = 0
		goto b
	}
	goto l
t:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 36
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a3
	n = bb
	D = a4
	q = a5
	E = a6
	ac = a7
	ad = a8
	ae = a9
	F = ba
	goto u
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 36
	goto c
v:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	G = bi
	goto w
x:
	bk = m.G0
	af = bk - 16
	m.G0 = af
	if n != 0 {
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ag = bm - bn
	ah = b + 144
H:
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+180)))
	r = bp
	s = af
	H = ag
	I = bo
	goto y
G:
	bl = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ag = bl
	ah = n + 8
	goto H
z:
	m.StepsLeft = c - 1
	br = Fn6218(m, r)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ao = b
		ap = r
		aq = E
		ar = F
		as = 0
		goto d
	}
	aj = br
	goto A
B:
	ak = b + 240
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bv = bu | 4096
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	al = b + 260
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+152)))
	by = *(*int32)(unsafe.Add(a, uint32(b+156)))
	t = by
	J = al
	K = bw
	L = bx
	goto C
D:
	m.StepsLeft = c - 1
	bA = Fn4978(m, K, L, I, H, t, D, q)
	a = m.M
	c = m.StepsLeft
	am = 1
	bB = m.G1
	if bB == am {
		ao = t
		ap = J
		aq = K
		ar = L
		as = am
		goto d
	}
	an = bA
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	m.G0 = s + 16
	goto c
m:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	N = base.B2i32(p != bO)
	goto n
o:
	if N != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+260)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	O = bR
	P = bQ
	Q = l + 16
	goto p
q:
	m.StepsLeft = c - 1
	Fn7870(m, l, P, Q, p, O)
	a = m.M
	c = m.StepsLeft
	at = 1
	bT = m.G1
	if bT == at {
		au = O
		av = P
		aw = Q
		ax = at
		goto b
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	m.G0 = l + 32
	goto s
}
func Fn8441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, i, K, q, L, N, e, r, c, O, s, f, t, u, j, d int32
	var P, v, w, x, k, g, y, z, A, Q, h, l, B, R, C, D int32
	var S, E, n, F, o, G, H, I, J int32
	p = 0
	i = l0 + 2500
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if p < q {
		L = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
		o = L
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 624
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = p
		r = N
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = l0 + e
			O = *(*int32)(unsafe.Add(a, uint32(c+1588)))
			s = c + 4
			f = *(*int32)(unsafe.Add(a, uint32(s)))
			t = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = O ^ (0-f&t)&-1727483681 ^ int32(uint32(f&2147483646|r&-2147483648)>>(uint(t)%32))
			if e == 904 {
				break
			}
			S = *(*int32)(unsafe.Add(a, uint32(c+1592)))
			E = 8
			n = *(*int32)(unsafe.Add(a, uint32(c+E)))
			F = 1
			*(*int32)(unsafe.Add(a, uint32(s))) = S ^ (0-n&F)&-1727483681 ^ int32(uint32(n&2147483646|f&-2147483648)>>(uint(F)%32))
			e = e + E
			r = n
			continue
			break
		}
		u = f
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = c + j
			P = *(*int32)(unsafe.Add(a, uint32(d-904)))
			v = 0
			w = 8
			x = d + w
			k = *(*int32)(unsafe.Add(a, uint32(x)))
			g = 1
			y = -1727483681
			z = 2147483646
			A = -2147483648
			*(*int32)(unsafe.Add(a, uint32(d+4))) = P ^ (v-k&g)&y ^ int32(uint32(k&z|u&A)>>(uint(g)%32))
			Q = *(*int32)(unsafe.Add(a, uint32(d-900)))
			h = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(x))) = Q ^ (v-h&g)&y ^ int32(uint32(h&z|k&A)>>(uint(g)%32))
			l = j + w
			if l != 1584 {
				u = h
				j = l
				continue
			}
			break
			break
		}
		B = c + l
		R = *(*int32)(unsafe.Add(a, uint32(B-904)))
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		D = 1
		*(*int32)(unsafe.Add(a, uint32(B+4))) = R ^ (0-C&D)&-1727483681 ^ int32(uint32(C&2147483646|h&-2147483648)>>(uint(D)%32))
		o = l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2496))) = o + 4
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = int32(uint32(G)>>11) ^ G
	I = H<<7&-1658038656 ^ H
	J = I<<15&-272236544 ^ I
	m.StepsLeft = b
	return int32(uint32(J)>>18) ^ J
}
func Fn8528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, J, K, L, N, O, e, P, Q, R, S, T, b, c, o, v int32
	var w, U, V, W, X, Y, Z, aa, p, ab, q, ac, ad, ae, x, af int32
	var ag, ah, y, ai, h, f, i, aj, z, ak, al, r, am, an, ao, A int32
	var ap, aq, ar, B, as, j, s, at, au, C, av, D, aw, k, ax, t int32
	var ay, u, E, F, l, az, G, H, I, aA, aB, aC, aD, aE, aF, g int32
	var aG, aH, aI int32
	n = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	b = l0
	c = l1
	o = l2
	v = n
	w = n
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	p = n
h:
	ab = m.G1
	if ab != 0 {
		goto i
	}
	q = 6
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	h = o
	f = q
	i = w
l:
	aj = m.G1
	z = 0
	if base.B2i32(aj == z)|base.B2i32(p == z) != 0 {
		goto m
	}
	r = h
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	j = r
	s = i
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	D = j
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	F = f
t:
	l = F
a:
	az = m.G1
	if az == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = P
	c = T
	o = Q
	v = R
	w = S
	goto f
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = I
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	p = aa
	goto h
i:
	q = v
	goto j
k:
	if o != 0 {
		l = q
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if ad&4064 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+20)))
	x = ae
w:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if ag&4064 != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = ah
y:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	h = af
	f = 0
	i = ai
	goto l
v:
	x = b + 16
	goto w
x:
	y = c + 16
	goto y
m:
	m.StepsLeft = d - 1
	ak = Fn8551(m, h, i)
	a = m.M
	d = m.StepsLeft
	al = m.G1
	if al == 1 {
		G = h
		H = i
		I = 0
		goto b
	}
	r = ak
	goto n
o:
	if r == 0 {
		l = f
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if an&4064 != 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	A = ao
A:
	ap = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aq&4064 != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	B = ar
C:
	as = *(*int32)(unsafe.Add(a, uint32(B+4)))
	j = ap
	s = as
	goto p
z:
	A = b + 16
	goto A
B:
	B = c + 16
	goto C
q:
	m.StepsLeft = d - 1
	au = Fn8551(m, j, s)
	a = m.M
	d = m.StepsLeft
	C = 1
	av = m.G1
	if av == C {
		G = j
		H = s
		I = C
		goto b
	}
	D = au
	goto r
s:
	if D == 0 {
		l = f
		goto a
	}
	k = 0
	if b == k {
		t = k
		goto c
	}
	if b&3 != 0 {
		t = 0
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(ax) >> 31)
c:
	if c == 0 {
		u = k
		goto d
	}
	if c&3 != 0 {
		u = k
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(uint32(ay) >> 31)
d:
	if u^t != 0 {
		goto D
	}
	E = 6
E:
	F = E
	goto t
D:
	E = 0
	goto E
u:
	m.StepsLeft = d
	return l
}
func Fn8530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, J, K, L, N, O, e, P, Q, R, S, T, b, c, o, v int32
	var w, U, V, W, X, Y, Z, aa, p, ab, q, ac, ad, ae, x, af int32
	var ag, ah, y, ai, h, f, i, aj, z, ak, al, r, am, an, ao, A int32
	var ap, aq, ar, B, as, j, s, at, au, C, av, D, aw, k, ax, t int32
	var ay, u, E, F, l, az, G, H, I, aA, aB, aC, aD, aE, aF, g int32
	var aG, aH, aI int32
	n = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	b = l0
	c = l1
	o = l2
	v = n
	w = n
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	p = n
h:
	ab = m.G1
	if ab != 0 {
		goto i
	}
	q = 6
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	h = o
	f = q
	i = w
l:
	aj = m.G1
	z = 0
	if base.B2i32(aj == z)|base.B2i32(p == z) != 0 {
		goto m
	}
	r = h
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	j = r
	s = i
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	D = j
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	F = f
t:
	l = F
a:
	az = m.G1
	if az == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = P
	c = T
	o = Q
	v = R
	w = S
	goto f
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = I
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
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
	p = aa
	goto h
i:
	q = v
	goto j
k:
	if o != 0 {
		l = q
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if ad&4064 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+20)))
	x = ae
w:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if ag&4064 != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	y = ah
y:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	h = af
	f = 0
	i = ai
	goto l
v:
	x = b + 16
	goto w
x:
	y = c + 16
	goto y
m:
	m.StepsLeft = d - 1
	ak = Fn8552(m, h, i)
	a = m.M
	d = m.StepsLeft
	al = m.G1
	if al == 1 {
		G = h
		H = i
		I = 0
		goto b
	}
	r = ak
	goto n
o:
	if r == 0 {
		l = f
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if an&4064 != 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+20)))
	A = ao
A:
	ap = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aq&4064 != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	B = ar
C:
	as = *(*int32)(unsafe.Add(a, uint32(B+4)))
	j = ap
	s = as
	goto p
z:
	A = b + 16
	goto A
B:
	B = c + 16
	goto C
q:
	m.StepsLeft = d - 1
	au = Fn8552(m, j, s)
	a = m.M
	d = m.StepsLeft
	C = 1
	av = m.G1
	if av == C {
		G = j
		H = s
		I = C
		goto b
	}
	D = au
	goto r
s:
	if D == 0 {
		l = f
		goto a
	}
	k = 0
	if b == k {
		t = k
		goto c
	}
	if b&3 != 0 {
		t = 0
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	t = int32(uint32(ax) >> 31)
c:
	if c == 0 {
		u = k
		goto d
	}
	if c&3 != 0 {
		u = k
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(uint32(ay) >> 31)
d:
	if u^t != 0 {
		goto D
	}
	E = 6
E:
	F = E
	goto t
D:
	E = 0
	goto E
u:
	m.StepsLeft = d
	return l
}
func Fn8567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, bu, bv, bw, bx, by, v, bz, bA, bB, f, aH, aI, bC, bD, bE int32
	var bF, bG, bH, bI, l, bJ, aJ, ae, g, bK, bL, aK, aL, bM, e, bN int32
	var n, w, bO, aM, aN, bP, bQ, bR, bS, bT, af, bU, bV, c, aO, bW int32
	var bX, bY, bZ, b0, b1, b2, o, b3, ag, b4, b5, aP, aQ, ah, b6, aR int32
	var b7, b8, aS, b9, ca, p, cb, cc, aT, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, aU, cm, cn, aV, co, x, y, cp, cq, cr, cs, ct, cu, ai int32
	var cv, cw, cx, cy, cz, cA, z, cB, aW, cC, cD, cE, cF, cG, aj, cH int32
	var cI, d, aX, cJ, cK, cL, cM, cN, cO, cP, q, cQ, ak, cR, cS, aY int32
	var aZ, al, cT, a0, cU, cV, a1, cW, cX, r, cY, cZ, a2, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, a3, c9, da, a4, db, A, B, dc, dd, de int32
	var df, dg, dh, am, di, dj, dk, a5, dl, dm, dn, O, do, dp, dq, dr int32
	var ds, P, dt, du, dv, a6, a7, a8, dw, dx, dy, dz, dA, dB, dC, an int32
	var dD, dE, ao, a9, dF, Q, R, ap, dG, ba, dH, dI, h, dJ, aq, dK int32
	var dL, dM, bb, dN, dO, bc, bd, be, dP, dQ, dR, dS, dT, dU, S, dV int32
	var dW, dX, bf, dY, ar, dZ, C, D, d0, d1, d2, T, d3, d4, d5, d6 int32
	var d7, U, d8, d9, ea, bg, bh, bi, eb, ec, ed, ee, ef, eg, eh, as int32
	var ei, ej, at, bj, ek, V, W, au, el, bk, em, en, i, eo, av, ep int32
	var eq, er, bl, es, et, bm, bn, bo, eu, ev, ew, ex, ey, ez, X, eA int32
	var eB, eC, bp, eD, bq, eE, E, F, G, eF, eG, eH, eI, eJ, eK, H int32
	var eL, eM, eN int32
	var br, eO, eP, I, s, eQ, j, eR, eS, aw, ax, eT, ay, az, bs, eU float64
	var J, t, Y, eV, k, eW, eX, aA, aB, eY, aC, aD, bt, eZ, K, u float64
	var Z, aa, e0, aE, ab, ac, e1, aF, e2, aG, L, N float64
	ad = 0
	br = float64(0)
	bu = m.G1
	if bu == 2 {
		goto n
	}
	f = l0
	aH = ad
	I = br
	aI = ad
	s = br
o:
	bC = m.G1
	if bC == 2 {
		goto p
	}
	l = ad
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	ae = aH
	g = aI
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	w = ae
u:
	bO = m.G1
	aM = 0
	if base.B2i32(bO == aM)|base.B2i32(l == aM) != 0 {
		goto v
	}
	Y = I
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
	z = f
y:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
	Z = s
A:
	dm = m.G1
	if dm != 0 {
		goto B
	}
	aa = base.F64_div(Y, Z)
C:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	ar = z
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	C = ar
	D = w
	ab = aa
	ac = Z
i:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	aF = ab
H:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
	bq = C
J:
	eE = m.G1
	if eE == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eO = *(*float64)(unsafe.Add(a, uint32(v)+20))
	eP = *(*float64)(unsafe.Add(a, uint32(v)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bz
	aH = bB
	I = eP
	aI = bA
	s = eO
	goto o
c:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = G
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(H)+20)) = N
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 28
	m.StepsLeft = b
	return 0
p:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	l = bI
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = aJ & 1
	g = aJ
	goto s
t:
	if ae == 0 {
		goto L
	}
M:
	e = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if e&1 != 0 {
		C = f
		D = e
		ab = I
		ac = s
		goto i
	}
	if e == 0 {
		n = e
		goto d
	}
	if e&2 != 0 {
		n = e
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN&31 == 10 {
		C = f
		D = e
		ab = I
		ac = s
		goto i
	}
	n = e
d:
	w = n
	goto u
L:
	bL = base.B2i32(g == 0)
	if g == 0 {
		n = bL
		goto d
	}
	aK = g & 2
	if aK != 0 {
		n = aK
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = base.B2i32(aL&31 != 10)
	if aL&31 != 10 {
		n = bM
		goto d
	}
	goto M
v:
	aN = 0
	bP = m.G1
	if bP == 2 {
		goto N
	}
	c = g
	aO = aN
	j = float64(0)
O:
	bW = m.G1
	if bW == 2 {
		goto P
	}
	o = aN
Q:
	b3 = m.G1
	if b3 != 0 {
		goto R
	}
	ag = base.B2i32(c == 0)
S:
	b4 = m.G1
	if b4 == 0 {
		goto T
	}
	ah = ag
U:
	b6 = m.G1
	aR = 0
	if base.B2i32(b6 == aR)|base.B2i32(o == aR) != 0 {
		goto V
	}
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
	aS = ah
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	p = aS
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 1) != 0 {
		goto ad
	}
	aw = j
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
	ax = aw
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(o == 2) != 0 {
		goto ah
	}
	ay = ax
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	az = ay
ak:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(o == 3) != 0 {
		goto al
	}
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	bs = az
ao:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(o == 4) != 0 {
		goto ap
	}
	aV = c
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cy = m.G1
	if cy == 1 {
		E = f
		F = w
		L = I
		N = s
		G = 0
		goto c
	}
	Y = t
	goto w
N:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	eQ = *(*float64)(unsafe.Add(a, uint32(af)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c = bU
	aO = bV
	j = eQ
	goto O
e:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = x
	*(*float64)(unsafe.Add(a, uint32(ai)+8)) = J
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	t = float64(0)
	goto a
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	o = b2
	goto Q
R:
	ag = aO
	goto S
T:
	if ag == 0 {
		goto as
	}
at:
	aP = 0
	aQ = base.B2i32(c&1 == aP)
	if aQ == aP {
		goto au
	}
	ah = aQ
	goto U
as:
	b5 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aS = b5
		goto Y
	}
	goto at
au:
	t = base.F64_convert_i32_s(c >> 1)
	goto a
V:
	m.StepsLeft = b - 1
	Fn5041(m, c, 16799056)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		x = ah
		J = j
		y = 0
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ca&31 - 4
	goto aa
ab:
	switch p {
	case 0:
		goto av
	case 1:
		az = j
		goto ak
	default:
		bs = j
		goto ao
	case 6:
	case 11:
		ax = j
		goto ag
	}
	goto ac
av:
	eR = *(*float64)(unsafe.Add(a, uint32(c+12)))
	t = eR
	goto a
ad:
	m.StepsLeft = b - 1
	eS = Fn4176(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cd = m.G1
	if cd == aT {
		x = p
		J = j
		y = aT
		goto e
	}
	aw = eS
	goto ae
af:
	t = aw
	goto a
ah:
	m.StepsLeft = b - 1
	eT = Fn7584(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		x = p
		J = ax
		y = 2
		goto e
	}
	ay = eT
	goto ai
aj:
	t = ay
	goto a
al:
	m.StepsLeft = b - 1
	Fn5041(m, c, 16799056)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		x = p
		J = az
		y = 3
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aU = 4
	m.StepsLeft = b - 1
	cm = Fn7561(m, c, aU, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		x = p
		J = bs
		y = aU
		goto e
	}
	aV = cm
	goto aq
ar:
	eU = *(*float64)(unsafe.Add(a, uint32(aV+12)))
	t = eU
	goto a
x:
	cA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	z = cA
	goto y
z:
	aW = 0
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	d = z
	aX = aW
	k = float64(0)
ax:
	cJ = m.G1
	if cJ == 2 {
		goto ay
	}
	q = aW
az:
	cQ = m.G1
	if cQ != 0 {
		goto aA
	}
	ak = base.B2i32(d == 0)
aB:
	cR = m.G1
	if cR == 0 {
		goto aC
	}
	al = ak
aD:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(q == a0) != 0 {
		goto aE
	}
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	a1 = al
aH:
	cW = m.G1
	if cW == 0 {
		goto aI
	}
	r = a1
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
aL:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(q == 1) != 0 {
		goto aM
	}
	aA = k
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	aB = aA
aP:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(q == 2) != 0 {
		goto aQ
	}
	aC = aB
aR:
	c4 = m.G1
	if c4 == 0 {
		goto aS
	}
	aD = aC
aT:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(q == 3) != 0 {
		goto aU
	}
aV:
	c7 = m.G1
	if c7 == 0 {
		goto aW
	}
	bt = aD
aX:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 4) != 0 {
		goto aY
	}
	a4 = d
aZ:
	db = m.G1
	if db == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = 1
	dl = m.G1
	if dl == a5 {
		E = z
		F = w
		L = Y
		N = s
		G = a5
		goto c
	}
	Z = u
	goto A
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aj)))
	eV = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d = cH
	aX = cI
	k = eV
	goto ax
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = B
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = A
	*(*float64)(unsafe.Add(a, uint32(am)+8)) = K
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	u = float64(0)
	goto b
ay:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	q = cP
	goto az
aA:
	ak = aX
	goto aB
aC:
	if ak == 0 {
		goto a1
	}
a2:
	aY = 0
	aZ = base.B2i32(d&1 == aY)
	if aZ == aY {
		goto a3
	}
	al = aZ
	goto aD
a1:
	cS = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		a1 = cS
		goto aH
	}
	goto a2
a3:
	u = base.F64_convert_i32_s(d >> 1)
	goto b
aE:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		A = al
		K = k
		B = 0
		goto f
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	r = cX&31 - 4
	goto aJ
aK:
	switch r {
	case 0:
		goto a4
	case 1:
		aD = k
		goto aT
	default:
		bt = k
		goto aX
	case 6:
	case 11:
		aB = k
		goto aP
	}
	goto aL
a4:
	eW = *(*float64)(unsafe.Add(a, uint32(d+12)))
	u = eW
	goto b
aM:
	m.StepsLeft = b - 1
	eX = Fn4176(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c0 = m.G1
	if c0 == a2 {
		A = r
		K = k
		B = a2
		goto f
	}
	aA = eX
	goto aN
aO:
	u = aA
	goto b
aQ:
	m.StepsLeft = b - 1
	eY = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		A = r
		K = aB
		B = 2
		goto f
	}
	aC = eY
	goto aR
aS:
	u = aC
	goto b
aU:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		A = r
		K = aD
		B = 3
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	a3 = 4
	m.StepsLeft = b - 1
	c9 = Fn7561(m, d, a3, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		A = r
		K = bt
		B = a3
		goto f
	}
	a4 = c9
	goto aZ
a0:
	eZ = *(*float64)(unsafe.Add(a, uint32(a4+12)))
	u = eZ
	goto b
B:
	aa = Y
	goto C
D:
	O = 0
	do = m.G1
	if do == 2 {
		goto a5
	}
	aE = aa
	a6 = O
	a7 = O
	a8 = O
a6:
	dw = m.G1
	if dw == 2 {
		goto a7
	}
	an = O
a8:
	dD = m.G1
	if dD == 0 {
		goto a9
	}
	Q = a6
	R = a7
	ap = a8
ba:
	dG = m.G1
	ba = 0
	if base.B2i32(dG == ba)|base.B2i32(an == ba) != 0 {
		goto bb
	}
	h = Q
bc:
	dJ = m.G1
	if dJ == 0 {
		goto bd
	}
	aq = R
be:
	dK = m.G1
	if dK == 0 {
		goto bf
	}
bg:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(an == 1) != 0 {
		goto bh
	}
g:
	dO = m.G1
	if dO == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dY = m.G1
	if dY == 1 {
		E = z
		F = w
		L = aa
		N = Z
		G = 2
		goto c
	}
	ar = bf
	goto E
a5:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 20
	ds = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ds)))
	e0 = *(*float64)(unsafe.Add(a, uint32(P)))
	dt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	du = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aE = e0
	a6 = dv
	a7 = dt
	a8 = du
	goto a6
k:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = be
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ap
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bf = 0
	goto j
a7:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	an = dC
	goto a8
a9:
	dE = m.G0
	ao = dE - 16
	m.G0 = ao
	m.StepsLeft = b - 1
	a9 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a9
	dF = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = a9
	R = dF
	ap = ao
	goto ba
bb:
	m.StepsLeft = b - 1
	dH = Fn5541(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bc = Q
		bd = R
		be = 0
		goto k
	}
	h = dH
	goto bc
bd:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aE
	aq = base.B2i32(h == 0)
	goto be
bf:
	if aq != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dL&8 != 0 {
		goto g
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn10498(m, h)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dN = m.G1
	if dN == bb {
		bc = h
		bd = aq
		be = bb
		goto k
	}
	goto g
bi:
	m.G0 = ap + 16
	bf = h
	goto j
F:
	m.StepsLeft = b
	return ar
G:
	m.StepsLeft = b - 1
	e1 = Fn7389(m, g, D)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		E = C
		F = D
		L = ab
		N = ac
		G = 3
		goto c
	}
	aF = e1
	goto H
I:
	T = 0
	d3 = m.G1
	if d3 == 2 {
		goto bj
	}
	aG = aF
	bg = T
	bh = T
	bi = T
bk:
	eb = m.G1
	if eb == 2 {
		goto bl
	}
	as = T
bm:
	ei = m.G1
	if ei == 0 {
		goto bn
	}
	V = bg
	W = bh
	au = bi
bo:
	el = m.G1
	bk = 0
	if base.B2i32(el == bk)|base.B2i32(as == bk) != 0 {
		goto bp
	}
	i = V
bq:
	eo = m.G1
	if eo == 0 {
		goto br
	}
	av = W
bs:
	ep = m.G1
	if ep == 0 {
		goto bt
	}
bu:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(as == 1) != 0 {
		goto bv
	}
h:
	et = m.G1
	if et == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		E = C
		F = D
		L = aF
		N = ac
		G = 4
		goto c
	}
	bq = bp
	goto J
bj:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d7)))
	e2 = *(*float64)(unsafe.Add(a, uint32(U)))
	d8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aG = e2
	bg = ea
	bh = d8
	bi = d9
	goto bk
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bo
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*float64)(unsafe.Add(a, uint32(X))) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = au
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	bp = 0
	goto l
bl:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	as = eh
	goto bm
bn:
	ej = m.G0
	at = ej - 16
	m.G0 = at
	m.StepsLeft = b - 1
	bj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	ek = *(*int32)(unsafe.Add(a, _consts[45]))
	V = bj
	W = ek
	au = at
	goto bo
bp:
	m.StepsLeft = b - 1
	em = Fn5541(m, V, W, 4, 20)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bm = V
		bn = W
		bo = 0
		goto m
	}
	i = em
	goto bq
br:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = aG
	av = base.B2i32(i == 0)
	goto bs
bt:
	if av != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eq&8 != 0 {
		goto h
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn10498(m, i)
	a = m.M
	b = m.StepsLeft
	bl = 1
	es = m.G1
	if es == bl {
		bm = i
		bn = av
		bo = bl
		goto m
	}
	goto h
bw:
	m.G0 = au + 16
	bp = i
	goto l
K:
	m.StepsLeft = b
	return bq
}
func Fn8624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bb, bc, bd, be, bf, O, bg, bh, bi, g, n, o, bj, bk, bl int32
	var bm, bn, bo, bp, e, bq, br, ao, ap, bs, bt, t, bu, aq, ar, bv int32
	var bw, bx, by, bz, as, bA, bB, p, at, bC, bD, bE, bF, bG, bH, bI int32
	var P, bJ, u, bK, au, av, aw, ax, ay, Q, v, bL, az, bM, bN, R int32
	var bO, w, aA, bP, bQ, aB, bR, aC, bS, aD, aE, aF, bT, bU, bV, bW int32
	var bX, bY, aG, bZ, b0, b1, x, b2, y, b3, b4, q, b5, aH, b6, b7 int32
	var b8, b9, ca, S, cb, cc, cd, h, r, aI, ce, cf, cg, ch, ci, cj int32
	var ck, z, cl, aJ, cm, A, aK, cn, aL, co, cp, T, cq, c, cr, B int32
	var cs, ct, cu, cv, aM, cw, U, cx, i, cy, cz, cA, aN, cB, V, W int32
	var X, cC, cD, cE, cF, cG, cH, Y, cI, cJ, cK, C, aO, cL, D, cM int32
	var aP, cN, cO, cP, cQ, cR, aQ, cS, cT, s, aR, cU, cV, cW, cX, cY int32
	var cZ, c0, Z, c1, E, c2, aS, aT, aU, aV, aW, aa, F, c3, aX, c4 int32
	var c5, ab, c6, G, aY, c7, c8, aZ, c9, a0, da, a1, a2, a3, db, dc int32
	var dd, de, df, dg, a4, dh, di, dj, H, dk, ac, dl, a5, f, dm, d int32
	var dn, I, do, dp, dq, ad, dr, J, ae, ds, a6, dt, du, dv, dw, dx int32
	var af, dy, dz, dA, K, ag, ah, dB, dC, dD, dE, dF, dG, dH, ai, dI int32
	var a7, dJ, dK, aj, dL, a8, dM, dN, a9, ba, dO, dP, dQ, dR, dS, dT int32
	var ak, dU, dV, dW, dX, dY, L, N, dZ, d0, al, d1, d2, d3, j, k int32
	var l, d4, d5, d6, d7, d8, d9, am, ea, eb, ec int32
	an = 0
	bb = m.G1
	if bb == 2 {
		goto k
	}
	g = l0
	n = l1
	o = l2
l:
	bj = m.G1
	if bj == 2 {
		goto m
	}
	e = an
n:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto o
	}
	ao = base.B2i32(2 <= uint32(g))
p:
	if ao != 0 {
		goto q
	}
	ap = 1
r:
	if ap != 0 {
		goto s
	}
	J = g
	ae = n
t:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 4) != 0 {
		goto u
	}
v:
	dY = m.G1
	if dY == 0 {
		goto w
	}
	L = J
	N = ae
e:
	dZ = m.G1
	if dZ == 0 {
		goto x
	}
	al = L
y:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
A:
	d3 = m.G1
	if d3 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	bh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g = bg
	n = bh
	o = bi
	goto l
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = l
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = j
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	m.StepsLeft = b
	return 0
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto n
o:
	ao = an
	goto p
q:
	ap = bq
	goto r
s:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	t = g
D:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(e == aq) != 0 {
		goto E
	}
	y = t
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	q = n
H:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	D = y
J:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	ac = D
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	a5 = ac
	f = q
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	I = a5
P:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	ad = I
R:
	dr = m.G1
	if dr == 0 {
		goto S
	}
	J = ad
	ae = f
	goto t
C:
	if g != 0 {
		a5 = g
		f = n
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o+12)))
	t = bt
	goto D
E:
	ar = 0
	bv = m.G1
	if bv == 2 {
		goto T
	}
	p = t
	at = ar
U:
	bC = m.G1
	if bC == 2 {
		goto V
	}
	P = ar
W:
	bJ = m.G1
	if bJ != 0 {
		goto X
	}
	u = base.B2i32(p&1 == 0)
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	Q = p
	v = u
aa:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(P == az) != 0 {
		goto ab
	}
	R = Q
ac:
	bO = m.G1
	if bO == 0 {
		goto ad
	}
	w = R
	aA = v
ae:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
	aC = w
ag:
	bS = m.G1
	if bS == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		j = t
		k = n
		l = 0
		goto a
	}
	y = x
	goto F
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	p = bA
	at = bB
	goto U
h:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	x = 0
	goto b
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	P = bI
	goto W
X:
	u = at
	goto Y
Z:
	if u != 0 {
		w = p
		aA = u
		goto ae
	}
	au = 0
	av = p >> 1
	aw = au - av
	ax = base.B2i32(av == -1073741824)
	if ax != au {
		Q = ax
		v = aw
		goto aa
	}
	ay = 1
	x = aw<<(uint(ay)%32) | ay
	goto b
ab:
	m.StepsLeft = b - 1
	bM = Fn4138(m, v)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aD = Q
		aE = v
		aF = 0
		goto h
	}
	R = bM
	goto ac
ad:
	x = R
	goto b
af:
	m.StepsLeft = b - 1
	bQ = Fn4189(m, w)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bR = m.G1
	if bR == aB {
		aD = w
		aE = aA
		aF = aB
		goto h
	}
	aC = bQ
	goto ag
ah:
	x = aC
	goto b
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	q = b4
	goto H
I:
	aH = 0
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	h = y
	r = q
	aI = aH
aj:
	ce = m.G1
	if ce == 2 {
		goto ak
	}
	z = aH
al:
	cl = m.G1
	aJ = 1
	cm = m.G1
	if cm != 0 {
		goto am
	}
	A = base.B2i32(h&aJ == 0)
an:
	if A != 0 {
		goto ao
	}
	aK = aJ
ap:
	if aK != 0 {
		goto aq
	}
	c = h
ar:
	cr = m.G1
	if cr != 0 {
		goto as
	}
	B = base.B2i32(c == 0)
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(z == 1) != 0 {
		goto aw
	}
	U = c
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	i = U
f:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(z == 2) != 0 {
		goto az
	}
	aN = i
aA:
	cB = m.G1
	if cB == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cL = m.G1
	if cL == aO {
		j = y
		k = q
		l = aO
		goto a
	}
	D = C
	goto J
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	cc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = cb
	r = cd
	aI = cc
	goto aj
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = X
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	C = 0
	goto c
ak:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	z = ck
	goto al
am:
	A = aI
	goto an
ao:
	aK = cl
	goto ap
aq:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(z == aL) != 0 {
		goto aC
	}
	T = h
aD:
	cq = m.G1
	if cq == 0 {
		goto aE
	}
	c = T
	goto ar
aC:
	m.StepsLeft = b - 1
	co = Fn7357(m, h, r, 3697)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		V = h
		W = A
		X = 0
		goto g
	}
	T = co
	goto aD
aE:
	C = T
	goto c
as:
	B = A
	goto at
au:
	if B != 0 {
		i = c
		goto f
	}
	if c&2 != 0 {
		i = c
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if ct&31 != 10 {
		i = c
		goto f
	}
	goto av
aw:
	m.StepsLeft = b - 1
	cv = Fn4203(m, c, r)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cw = m.G1
	if cw == aM {
		V = c
		W = B
		X = aM
		goto g
	}
	U = cv
	goto ax
ay:
	C = U
	goto c
az:
	m.StepsLeft = b - 1
	cz = Fn7390(m, i, r)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		V = i
		W = B
		X = 2
		goto g
	}
	aN = cz
	goto aA
aB:
	C = aN
	goto c
K:
	aP = 0
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	s = D
	aR = aP
aG:
	cU = m.G1
	if cU == 2 {
		goto aH
	}
	Z = aP
aI:
	c1 = m.G1
	if c1 != 0 {
		goto aJ
	}
	E = base.B2i32(s&1 == 0)
aK:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	aa = s
	F = E
aM:
	c3 = m.G1
	aX = 0
	if base.B2i32(c3 == aX)|base.B2i32(Z == aX) != 0 {
		goto aN
	}
	ab = aa
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	G = ab
	aY = F
aQ:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(Z == 1) != 0 {
		goto aR
	}
	a0 = G
aS:
	da = m.G1
	if da == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = m.G1
	if dk == 1 {
		j = D
		k = q
		l = 2
		goto a
	}
	ac = H
	goto L
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	s = cS
	aR = cT
	goto aG
i:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a3
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	H = 0
	goto d
aH:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	Z = c0
	goto aI
aJ:
	E = aR
	goto aK
aL:
	if E != 0 {
		G = s
		aY = E
		goto aQ
	}
	aS = 0
	aT = s >> 1
	aU = aS - aT
	aV = base.B2i32(aT == -1073741824)
	if aV != aS {
		aa = aV
		F = aU
		goto aM
	}
	aW = 1
	H = aU<<(uint(aW)%32) | aW
	goto d
aN:
	m.StepsLeft = b - 1
	c4 = Fn4138(m, F)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		a1 = aa
		a2 = F
		a3 = 0
		goto i
	}
	ab = c4
	goto aO
aP:
	H = ab
	goto d
aR:
	m.StepsLeft = b - 1
	c8 = Fn4189(m, G)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	c9 = m.G1
	if c9 == aZ {
		a1 = G
		a2 = aY
		a3 = aZ
		goto i
	}
	a0 = c8
	goto aS
aT:
	H = a0
	goto d
M:
	m.StepsLeft = b
	return ac
O:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d&1 == 0 {
		goto aU
	}
aV:
	I = d
	goto P
aU:
	if d == 0 {
		L = d
		N = f
		goto e
	}
	if d&2 != 0 {
		L = d
		N = f
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if dn&31 != 10 {
		L = d
		N = f
		goto e
	}
	goto aV
Q:
	m.StepsLeft = b - 1
	dp = Fn8575(m, o, I, 4098)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = I
		k = f
		l = 3
		goto a
	}
	ad = dp
	goto R
S:
	m.StepsLeft = b
	return ad
u:
	a6 = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	K = J
	ag = a6
	ah = 1
aX:
	dB = m.G1
	if dB == 2 {
		goto aY
	}
	ai = a6
aZ:
	dI = m.G1
	a7 = 0
	if base.B2i32(dI == a7)|base.B2i32(ai == a7) != 0 {
		goto a0
	}
	aj = K
a1:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ai == 1) != 0 {
		goto a2
	}
a3:
	dN = m.G1
	if dN == 0 {
		goto a4
	}
a5:
	dX = m.G1
	if dX == 1 {
		j = J
		k = ae
		l = 4
		goto a
	}
	goto v
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	K = dy
	ag = dz
	ah = dA
	goto aX
j:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = ba
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	goto a5
aY:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ai = dH
	goto aZ
a0:
	m.StepsLeft = b - 1
	dJ = Fn10738(m, K, ag, ah)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		a9 = K
		ba = 0
		goto j
	}
	aj = dJ
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5150(m, aj)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dM = m.G1
	if dM == a8 {
		a9 = aj
		ba = a8
		goto j
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	al = d0
	goto y
z:
	m.StepsLeft = b - 1
	Fn4979(m, al, 16829542, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		j = al
		k = N
		l = 5
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, be, bf, bg, bh, bi, z, bj, bk, bl, bm, av, aw, R, ax, bn int32
	var bo, bp, bq, br, bs, bt, g, bu, bv, ay, az, bw, h, bx, d, by int32
	var bz, bA, bB, aA, bC, bD, S, bE, aB, bF, T, bG, bH, aC, i, bI int32
	var bJ, aD, bK, bL, aE, aF, U, bM, bN, A, c, V, n, bO, aG, bP int32
	var bQ, W, o, aH, bR, B, bS, C, bT, bU, bV, bW, bX, D, bY, bZ int32
	var b0, b1, e, aI, aJ, aK, b2, b3, b4, b5, b6, b7, b8, aL, b9, ca int32
	var X, aM, p, cb, cc, Y, E, Z, aa, cd, aN, ce, cf, F, cg, aO int32
	var ch, ci, ab, cj, ck, cl, cm, cn, co, G, cp, cq, cr, aP, cs, H int32
	var ct, cu, aQ, cv, cw, aR, I, cx, cy, q, cz, aS, cA, cB, cC, ac int32
	var cD, J, cE, r, cF, cG, cH, cI, cJ, j, cK, cL, cM, cN, cO, cP int32
	var ad, ae, af, ag, aT, aU, cQ, cR, cS, cT, cU, cV, cW, aV, cX, cY int32
	var aW, ah, ai, cZ, s, aX, aj, aY, c0, ak, aZ, a0, al, c1, t, c2 int32
	var a1, am, an, c3, a2, a3, c4, c5, a4, c6, c7, c8, c9, da, db, dc int32
	var k, dd, de, df, a5, dg, K, dh, L, di, dj, dk, dl, dm, N, dn int32
	var do, dp, dq, ao, a6, a7, a8, dr, ds, dt, du, dv, dw, dx, a9, dy int32
	var dz, ap, u, dA, f, dB, dC, dD, dE, dF, dG, ba, dH, dI, aq, dJ int32
	var bb, dK, ar, dL, O, as, at, au, dM, bc, bd, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, P, dV, dW, dX, dY, dZ, v, w, x, y, d0, d1, d2 int32
	var d3, d4, d5, Q, d6, d7, d8 int32
	l = 0
	be = m.G1
	if be == 2 {
		goto o
	}
	av = l0
	aw = l
	R = l
	ax = l
p:
	bn = m.G1
	if bn == 2 {
		goto q
	}
	g = l
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	c = av
	V = aw
	n = ax
t:
	bO = m.G1
	if bO != 0 {
		goto u
	}
	if V != 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = base.B2i32(aG&31 == 5)
	if aG&31 == 5 {
		aR = bP
		I = R
		goto v
	}
g:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	W = 16851166
	o = bQ
	aH = base.B2i32(c == 2)
w:
	bR = m.G1
	B = 0
	bS = m.G1
	if base.B2i32(aH&base.B2i32(bR == B) == B)&(base.B2i32(bS == B)|base.B2i32(g == B)) != 0 {
		goto x
	}
	H = W
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	aR = H
	I = o
v:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	q = aR
F:
	cz = m.G1
	if q != 0 {
		goto G
	}
	aS = 1
H:
	if aS != 0 {
		goto I
	}
	J = q
J:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	K = c
L:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	dZ = m.G1
	if dZ == 0 {
		goto O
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
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	av = bj
	aw = bk
	R = bm
	ax = bl
	goto p
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = y
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	m.StepsLeft = b
	return 0
q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	g = bt
	goto r
s:
	bv = m.G0
	ay = 16
	az = bv - ay
	m.G0 = az
	bw = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(bw-ay)+12)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bx
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != 0 {
		goto Q
	}
R:
	bA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB&2147418113 == 1717960705 {
		goto S
	}
	aA = d + 28
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aA) < uint32(bC+bD<<2) {
		d = aA
		goto P
	}
d:
	aE = h + 68
T:
	aF = 2
	U = *(*int32)(unsafe.Add(a, uint32(aE)))
	if U == 0 {
		A = aF
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if bM&126976 != 8192 {
		A = aF
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U+8)))
	A = bN
h:
	c = A
	V = base.B2i32(A == 0)
	n = az
	goto t
i:
	aE = i - 8
	goto T
e:
	bI = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bI == i {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = 5
	if bJ&aD != aD {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if bL&1 == 0 {
		goto i
	}
	goto d
S:
	bH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if aC == 0 {
		goto d
	}
	i = aC
	goto e
U:
	S = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bE&2 != 0 {
		i = S
		goto e
	}
	aB = S
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aB-4)))
	T = bF & -4
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bG&2 == 0 {
		aB = T
		goto V
	}
	i = T
	goto e
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bz != 0 {
		goto U
	}
	goto R
u:
	W = V
	o = R
	aH = l
	goto w
x:
	C = 0
	bT = m.G1
	if bT == 2 {
		goto W
	}
	e = c
	aI = C
	aJ = C
	aK = C
X:
	b2 = m.G1
	if b2 == 2 {
		goto Y
	}
	aL = C
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	Y = e
	E = aI
	Z = aJ
	aa = aK
ab:
	cd = m.G1
	aN = 0
	if base.B2i32(cd == aN)|base.B2i32(aL == aN) != 0 {
		goto ac
	}
	F = E
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cs = m.G1
	if cs == 1 {
		v = c
		w = W
		x = o
		y = 0
		goto a
	}
	H = aP
	goto y
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e = bY
	aI = bZ
	aJ = b1
	aK = b0
	goto X
af:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Z
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aP = 0
	goto j
Y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aL = b8
	goto Z
aa:
	ca = m.G0
	X = ca - 16
	m.G0 = X
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	p = e + 4
b:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	cc = Fn7517(m, cb)
	a = m.M
	b = m.StepsLeft
	Y = 0
	E = cc
	Z = X + 15
	aa = X
	goto ab
k:
	switch e {
	case 0:
		p = 20116836
		goto b
	default:
	case 2:
		goto ag
	case 6:
		goto ah
	}
	if e&1 != 0 {
		goto ai
	}
	aM = 20118364
aj:
	p = aM
	goto b
ah:
	p = 20116832
	goto b
ag:
	p = 20116828
	goto b
ai:
	aM = 20116764
	goto aj
ac:
	m.StepsLeft = b - 1
	ce = Fn10497(m, E, Z, 4875)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto af
	}
	F = ce
	goto ad
ae:
	if F == 2 {
		ab = Y
		goto l
	}
	aO = F + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if ch&32 == 0 {
		ab = aO
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	ab = ci
l:
	m.G0 = aa + 16
	aP = ab
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, o, 16966105, n)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		v = c
		w = H
		x = o
		y = aQ
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cy = *(*int32)(unsafe.Add(a, _consts[70]))
	q = cy
	goto F
G:
	aS = cz
	goto H
I:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto ak
	}
	ac = q
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
an:
	J = ac
	goto J
ak:
	m.StepsLeft = b - 1
	cB = Fn9884(m, 16833565, 4)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		v = c
		w = q
		x = I
		y = 2
		goto a
	}
	ac = cB
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[70])) = ac
	goto an
K:
	r = 0
	cF = m.G1
	if cF == 2 {
		goto ao
	}
	ad = c
	ae = J
	af = r
	ag = r
	aT = r
	aU = r
ap:
	cQ = m.G1
	if cQ == 2 {
		goto aq
	}
	aV = r
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
	am = aT
	an = aU
at:
	c3 = m.G1
	a2 = 0
	if base.B2i32(c3 == a2)|base.B2i32(aV == a2) != 0 {
		goto au
	}
	a4 = am
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dg = m.G1
	if dg == 1 {
		v = c
		w = J
		x = I
		y = 3
		goto a
	}
	K = a5
	goto L
ao:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = cK
	ae = cP
	af = cL
	ag = cM
	aT = cN
	aU = cO
	goto ap
ax:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = a3
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 24
	a5 = 0
	goto m
aq:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aV = cW
	goto ar
as:
	cY = m.G0
	aW = 16
	ah = cY - aW
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	cZ = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	s = *(*int32)(unsafe.Add(a, uint32(cZ+aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = aX & 2147418113
	if aj == 858980353 {
		t = 0
		goto c
	}
	if aj == 1145307137 {
		t = 0
		goto c
	}
	if aX&2 == 0 {
		goto ay
	}
	a0 = s
	al = aj
az:
	if al == 858980353 {
		t = 0
		goto c
	}
	if al == 1145307137 {
		t = 0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a0-4)))
	t = c1
c:
	*(*int32)(unsafe.Add(a, uint32(ai+80))) = t
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = c2 | 2048
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	am = a1
	an = ah
	goto at
ay:
	aY = s
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	ak = c0 & -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aZ&2 == 0 {
		aY = ak
		goto aA
	}
	a0 = ak
	al = aZ & 2147418113
	goto az
au:
	a3 = 0
	m.StepsLeft = b - 1
	c4 = Fn10805(m, ad, ae, af, ag, a3)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ax
	}
	a4 = c4
	goto av
aw:
	m.G0 = an + 16
	a5 = a4
	goto m
M:
	L = 0
	di = m.G1
	if di == 2 {
		goto aB
	}
	ao = K
	a6 = L
	a7 = L
	a8 = L
aC:
	dr = m.G1
	if dr == 2 {
		goto aD
	}
	a9 = L
aE:
	dy = m.G1
	if dy == 0 {
		goto aF
	}
	as = a6
	at = a7
	au = a8
aG:
	dM = m.G1
	bc = 0
	if base.B2i32(dM == bc)|base.B2i32(a9 == bc) != 0 {
		goto aH
	}
aI:
	dO = m.G1
	if dO == 0 {
		goto aJ
	}
n:
	dY = m.G1
	if dY == 1 {
		v = K
		w = J
		x = I
		y = 4
		goto a
	}
	goto N
aB:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	do = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ao = dn
	a6 = do
	a7 = dq
	a8 = dp
	goto aC
aK:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bd
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = at
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	goto n
aD:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a9 = dx
	goto aE
aF:
	dz = m.G0
	ap = dz - 16
	m.G0 = ap
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = u
	dA = *(*int32)(unsafe.Add(a, uint32(u+8)))
	f = dA
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if dB != 0 {
		goto aM
	}
aN:
	dD = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE&2147418113 == 1717960705 {
		goto aO
	}
	ba = f + 28
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	dI = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(ba) < uint32(dH+dI<<2) {
		f = ba
		goto aL
	}
	O = 0
f:
	as = O
	at = u
	au = ap
	goto aG
aP:
	aq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dJ&2 != 0 {
		O = aq
		goto f
	}
	bb = aq
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	ar = dK & -4
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dL&2 == 0 {
		bb = ar
		goto aQ
	}
	O = ar
	goto f
aM:
	dC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dC != 0 {
		goto aP
	}
	goto aN
aO:
	dF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	O = dG
	goto f
aH:
	bd = 0
	m.StepsLeft = b - 1
	Fn10813(m, at, as, bd, ao)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aK
	}
	goto aI
aJ:
	m.G0 = au + 16
	goto n
O:
	m.G0 = n + 16
	m.StepsLeft = b
	return K
}
func Fn9130(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ak, al, am, an, ao, f, ap, aq, ar, as, at, g, K, L, N int32
	var n, au, av, aw, ax, ay, az, aA, h, aB, O, P, o, i, d, aC int32
	var aD, p, aE, Q, R, aF, aG, c, aH, aI, q, aJ, aK, aL, aM, aN int32
	var aO, S, aP, aQ, r, C, aR, aS, aT, aU, aV, aW, aX, aY, T, aZ int32
	var a0, U, a1, a2, a3, a4, a5, a6, a7, V, a8, a9, ba, W, X, bb int32
	var j, bc, Y, bd, k, s, t, be, u, bf, bg, bh, bi, bj, bk, D int32
	var bl, bm, bn, E, F, G, bo, bp, bq, br, bs, bt, bu, bv, Z, bw int32
	var bx, by, bz, bA, bB, bC, bD, H, bE, bF, bG, bH, bI, I, bJ, bK int32
	var bL, bM, bN, bO, aa, bP, bQ, v, J, bR, bS, bT, bU, bV, bW, bX int32
	var bY, ab, bZ, b0, ac, b1, b2, b3, b4, b5, b6, b7, ad, b8, b9, ca int32
	var ae, cb, af, cc, cd, ag, ah, ai, aj, ce, w, x, y, z, A, B int32
	var cf, cg, ch, ci, cj, ck, l, cl, cm, cn int32
	_ = bw
	e = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	g = l0
	K = e
	L = e
	N = e
	n = e
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	h = e
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	o = K
	i = L
	d = N
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	p = g
l:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(h == Q) != 0 {
		goto m
	}
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	c = p
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	q = o
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	j = q
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	k = i
	s = d
	t = n
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	u = j
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	I = u
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	af = I
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ag = af
F:
	ah = c
	ai = ag
	aj = s
G:
	ce = m.G1
	if ce == 0 {
		goto H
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
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ap
	K = at
	L = aq
	N = ar
	n = as
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = B
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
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
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(uint32(O) >> 25)
	o = O
	i = base.B2i32(P == 127)
	d = P
	goto j
k:
	if i != 0 {
		c = g
		goto p
	}
	if d != 0 {
		ah = g
		ai = o
		aj = d
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	p = aD
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	Fn4979(m, p, 16783521, R)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		w = p
		x = o
		y = i
		z = d
		A = n
		B = R
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aI = *(*int32)(unsafe.Add(a, _consts[71]))
	q = aI
	goto r
s:
	aK = m.G1
	if aK == 2 {
		goto I
	}
	r = c
	C = q
J:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto K
	}
	T = 0
L:
	if base.B2i32(aR == 0)|base.B2i32(T == 0) != 0 {
		goto M
	}
	U = r
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bb = m.G1
	if bb == X {
		w = c
		x = q
		y = i
		z = d
		A = n
		B = X
		goto a
	}
	j = W
	goto t
I:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = aP
	C = aQ
	goto J
P:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	W = 0
	goto b
K:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto L
M:
	m.StepsLeft = b - 1
	aZ = Fn10580(m, r, C, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto P
	}
	U = aZ
	goto N
O:
	W = U
	goto b
u:
	Y = j >> 1
	bd = *(*int32)(unsafe.Add(a, _consts[71]))
	k = bd
	s = Y
	t = base.B2i32(uint32(Y) < 128)
	goto v
w:
	if t != 0 {
		I = j
		goto B
	}
	u = j | 1 - 2
	goto x
y:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	E = c
	F = k
	G = u
R:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto S
	}
	Z = 0
T:
	if base.B2i32(bo == 0)|base.B2i32(Z == 0) != 0 {
		goto U
	}
c:
	bH = m.G1
	if bH == 1 {
		w = c
		x = u
		y = k
		z = s
		A = t
		B = 2
		goto a
	}
	goto z
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = bl
	F = bm
	G = bn
	goto R
V:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto c
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Z = bv
	goto T
U:
	m.StepsLeft = b - 1
	bw = Fn10600(m, E, F, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto V
	}
	goto c
A:
	m.StepsLeft = b
	return 0
C:
	bK = m.G1
	if bK == 2 {
		goto W
	}
	v = c
	J = k
X:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto Y
	}
	ab = 0
Z:
	if base.B2i32(bR == 0)|base.B2i32(ab == 0) != 0 {
		goto aa
	}
	ac = v
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		w = c
		x = I
		y = k
		z = s
		A = t
		B = 3
		goto a
	}
	af = ae
	goto D
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = bP
	J = bQ
	goto X
ad:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = J
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	ae = 0
	goto d
Y:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ab = bY
	goto Z
aa:
	m.StepsLeft = b - 1
	bZ = Fn10586(m, v, J, 2)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ad
	}
	ac = bZ
	goto ab
ac:
	ae = ac
	goto d
E:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = cd
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai&33554431 | aj<<25 - 33554432
	m.StepsLeft = b
	return 0
}
func Fn9158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, N, O, P, Q, R, o, S, T, U, V, c, A, h, p, W int32
	var X, Y, Z, aa, ab, ac, i, ad, d, ae, x, B, C, D, q, e int32
	var f, af, y, E, ag, F, ah, ai, aj, G, ak, H, al, j, am, an int32
	var ao, I, ap, aq, k, l, n, ar, as, at, J, K, L, au, av, z int32
	var aw, ax, ay, r, s, t, u, v, az, aA, aB, aC, aD, aE, w, aF int32
	var aG, aH int32
	_ = ao
	g = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	c = l0
	A = g
	h = g
	p = g
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	i = g
g:
	ad = m.G1
	if ad != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	D = g
	q = d
	e = h
	f = p
k:
	af = m.G1
	if af == 0 {
		goto l
	}
m:
	ag = m.G1
	F = 0
	if base.B2i32(ag == F)|base.B2i32(i == F) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	j = q
s:
	am = m.G1
	if am == 0 {
		goto t
	}
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
c:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	k = j
	l = e
	n = f
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	J = k
	K = l
	L = n
A:
	au = m.G1
	if au == 0 {
		goto B
	}
	z = c
C:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	ay = m.G1
	if ay == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = S
	A = T
	h = V
	p = U
	goto e
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = v
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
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
	i = ac
	goto g
h:
	d = A
	goto i
j:
	if d != 0 {
		k = d
		l = h
		n = p
		goto b
	}
	if c&3 != 0 {
		k = d
		l = h
		n = p
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&31 != 12 {
		k = d
		l = h
		n = x
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	q = C
	e = B
	f = x
	goto k
l:
	y = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 19472892 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if E != 0 {
		y = E
		goto G
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5019(m, q, 19472892)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		r = c
		s = q
		t = e
		u = f
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = c + 20
	if e&1 != 0 {
		goto H
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ak
I:
	al = *(*int32)(unsafe.Add(a, uint32(H+8)))
	j = base.B2i32(al == 19472956)
	goto s
H:
	H = G
	goto I
t:
	if j != 0 {
		goto c
	}
	if 33554432 <= uint32(f) {
		J = j
		K = e
		L = f
		goto A
	}
	goto u
v:
	m.StepsLeft = b - 1
	ao = Fn9201(m, c, 19472956)
	a = m.M
	b = m.StepsLeft
	I = 1
	ap = m.G1
	if ap == I {
		r = c
		s = j
		t = e
		u = f
		v = I
		goto a
	}
	goto c
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16796565)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		r = c
		s = k
		t = l
		u = n
		v = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	z = av
	goto C
D:
	m.StepsLeft = b - 1
	Fn4979(m, z, 16842392, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = z
		s = J
		t = K
		u = L
		v = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, f, l, g int32
	var n, R, S, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, T, h, s int32
	var aT, U, aU, V, W, aV, aW, G, p, aX, X, Y, aY, aZ, H, a0 int32
	var t, q, a1, Z, r, a2, I, a3, a4, a5, a6, a7, i, a8, a9, ba int32
	var bb, bc, bd, J, u, v, w, aa, ab, be, bf, bg, bh, bi, bj, bk int32
	var K, bl, bm, L, ac, bn, bo, bp, x, y, N, bq, ad, ae, br, bs int32
	var d, bt, bu, af, z, A, O, bv, ag, ah, ai, bw, aj, ak, al, am int32
	var bx, an, by, bz, ao, ap, aq, ar, bA, bB, bC, bD, bE, bF, j, bG int32
	var bH, bI, as, at, bJ, c, bK, bL, bM, bN, bO, P, au, av, bP, aw int32
	var ax, ay, bQ, bR, Q, bS, bT, bU, B, C, D, E, bV, bW, bX, bY int32
	var bZ, b0, k, b1, b2, b3 int32
	_ = bN
	F = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	f = l0
	l = l1
	g = l2
	n = l3
	R = F
	S = F
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = F
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	h = R
	s = S
k:
	aT = m.G1
	if h != 0 {
		goto l
	}
	U = 1
m:
	if U != 0 {
		goto n
	}
	aw = f
	ax = l
	ay = h
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	Q = aw
q:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(o == 3) != 0 {
		goto r
	}
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aE
	l = aJ
	g = aF
	n = aG
	R = aH
	S = aI
	goto g
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = E
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 24
	m.StepsLeft = b
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto i
j:
	aS = m.G0
	T = aS - 16
	m.G0 = T
	h = base.B2i32(g < 0)
	s = T
	goto k
l:
	U = aT
	goto m
n:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	p = l
v:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(o == X) != 0 {
		goto w
	}
	H = f
x:
	a0 = m.G1
	if a0 == 0 {
		P = H
		au = p
		av = h
		goto y
	}
	t = H
	q = p
z:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
	r = h
B:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	c = t
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
F:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
H:
	P = c
	au = q
	av = r
y:
	bP = m.G1
	if bP == 0 {
		goto I
	}
	aw = P
	ax = au
	ay = av
	goto o
u:
	if l != 0 {
		t = f
		q = l
		goto z
	}
	V = 0
	if n < V {
		G = V
		goto c
	}
	W = n & 16777215
	aV = *(*int32)(unsafe.Add(a, _consts[62]))
	if aV <= W {
		G = 0
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[63])))
	G = aW
c:
	p = G
	goto v
w:
	Y = 0
	m.StepsLeft = b - 1
	aY = Fn9412(m, f, Y, g, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		B = f
		C = p
		D = h
		E = Y
		goto a
	}
	H = aY
	goto x
A:
	Z = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	r = Z
	goto B
C:
	I = 0
	a3 = m.G1
	if a3 == 2 {
		goto J
	}
	J = r
	u = t
	v = 8197
	w = 24
	aa = I
	ab = I
K:
	be = m.G1
	if be == 2 {
		goto L
	}
	K = I
M:
	bl = m.G1
	if bl == 0 {
		goto N
	}
	x = J
	y = aa
	N = ab
O:
	bq = m.G1
	ad = 0
	if base.B2i32(bq == ad)|base.B2i32(K == ad) != 0 {
		goto P
	}
	d = x
Q:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if d&3 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&31 != 26 {
		goto b
	}
	if z&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z & -131078
	ah = z
	ai = af
S:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aj = ah
	ak = ai
	al = base.B2i32(bw&64 == 0)
T:
	if al != 0 {
		goto U
	}
	am = 1
V:
	if am != 0 {
		goto W
	}
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	bJ = m.G1
	if bJ == at {
		B = t
		C = q
		D = r
		E = at
		goto a
	}
	c = as
	goto D
J:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = a8
	u = bd
	v = a9
	w = ba
	aa = bb
	ab = bc
	goto K
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
	as = 0
	goto d
L:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	K = bk
	goto M
N:
	bm = m.G0
	L = bm - 16
	m.G0 = L
	ac = 12
	bn = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+328)))
	x = bp
	y = L
	N = L + ac
	goto O
P:
	ae = 1
	m.StepsLeft = b - 1
	br = Fn5539(m, x, u, v, ae, w, N)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == ae {
		ao = x
		ap = v
		aq = w
		ar = 0
		goto e
	}
	d = br
	goto Q
R:
	aj = v
	ak = w
	al = u
	goto T
b:
	A = int32(uint32(af-12) >> 2)
	O = 127
	bv = base.B2i32(uint32(A) < uint32(O))
	if uint32(A) < uint32(O) {
		goto Z
	}
	ag = O
aa:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ag<<19 | 1610612736
	ah = bv
	ai = A
	goto S
Z:
	ag = A
	goto aa
U:
	am = bt
	goto V
W:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(K == 1) != 0 {
		goto ab
	}
ac:
	goto X
ab:
	m.StepsLeft = b - 1
	Fn5540(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	by = m.G1
	if by == an {
		ao = d
		ap = aj
		aq = ak
		ar = an
		goto e
	}
	goto ac
Y:
	m.G0 = y + 16
	as = d
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
	*(*int32)(unsafe.Add(a, uint32(c+16))) = q
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bL | 1073741824
	goto F
G:
	m.StepsLeft = b - 1
	bN = Fn4536(m, c, n)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		B = c
		C = q
		D = r
		E = 2
		goto a
	}
	goto H
I:
	m.G0 = s + 16
	m.StepsLeft = b
	return P
p:
	bR = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = bR
	goto q
r:
	m.StepsLeft = b - 1
	Fn4979(m, Q, 16967691, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		B = Q
		C = ax
		D = ay
		E = 3
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bA, bB, bC, bD, bE, o, bF, bG, bH, bI, bJ, w, aw, ax, ay int32
	var az, bK, bL, bM, bN, bO, bP, bQ, x, bR, bS, aA, aB, aC, W, bT int32
	var p, q, r, y, bU, aD, z, bV, aE, X, bW, bX, bY, bZ, b0, g int32
	var b1, b2, b3, b4, b5, b6, Y, A, B, C, aF, aG, b7, b8, b9, ca int32
	var cb, cc, cd, Z, ce, cf, aa, aH, cg, ch, ci, D, E, ab, cj, aI int32
	var aJ, ck, cl, d, cm, cn, aK, F, G, ac, co, aL, aM, aN, cp, aO int32
	var aP, aQ, aR, cq, aS, cr, cs, aT, aU, aV, aW, ct, cu, cv, cw, cx int32
	var cy, h, cz, cA, cB, aX, cC, s, cD, aY, i, aZ, cE, a0, H, cF int32
	var ad, cG, cH, cI, cJ, cK, j, cL, cM, cN, cO, cP, cQ, ae, I, J int32
	var K, a1, a2, cR, cS, cT, cU, cV, cW, cX, af, cY, cZ, ag, a3, c0 int32
	var c1, c2, L, N, ah, c3, a4, a5, c4, c5, e, c6, c7, a6, O, P int32
	var ai, c8, a7, a8, a9, c9, ba, bb, bc, bd, da, be, db, dc, bf, bg int32
	var bh, bi, dd, de, df, dg, dh, di, k, dj, dk, dl, bj, bk, dm, l int32
	var dn, aj, do, t, u, dp, dq, dr, ds, dt, Q, du, dv, dw, dx, f int32
	var bl, bm, R, dy, dz, dA, dB, dC, dD, dE, S, dF, dG, bn, dH, ak int32
	var c, bo, dI, bp, al, T, dJ, am, dK, bq, dL, dM, U, dN, dO, br int32
	var dP, an, dQ, bs, bt, dR, dS, dT, ao, ap, aq, dU, dV, dW, dX, dY int32
	var dZ, V, d0, d1, d2, bu, d3, ar, d4, d5, bv, d6, as, at, au, av int32
	var d7, d8, d9, ea, eb, ec, v, ed, ee, ef int32
	var bw, bx, by, bz int64
	n = 0
	bA = m.G1
	if bA == 2 {
		goto k
	}
	w = l0
	aw = n
	ax = n
	ay = n
	az = n
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	x = n
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	p = aw
	q = ax
	r = ay
	y = az
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	z = w
r:
	bV = m.G1
	aE = 0
	if base.B2i32(bV == aE)|base.B2i32(x == aE) != 0 {
		goto s
	}
	s = p
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
	i = z
	aZ = s
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	H = aZ
x:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
	l = H
z:
	dn = m.G1
	if dn == 0 {
		goto A
	}
	aj = q
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(x == 2) != 0 {
		goto C
	}
	ar = i
D:
	d4 = m.G1
	if d4 == 0 {
		goto E
	}
F:
	bv = l
G:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w = bF
	aw = bJ
	ax = bG
	ay = bH
	az = bI
	goto l
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = av
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = y
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	m.StepsLeft = b
	return 0
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	x = bQ
	goto n
o:
	bS = m.G0
	aA = bS - 16
	m.G0 = aA
	aB = w + 17
	aC = 24
	if uint32(aC) < uint32(aB) {
		goto I
	}
	W = aC
J:
	bT = *(*int32)(unsafe.Add(a, _consts[22]))
	p = base.B2i32(base.B2i32(uint32(W) < 513) == 0)
	q = W
	r = aA
	y = bT
	goto p
I:
	W = aB
	goto J
q:
	if p != 0 {
		i = w
		aZ = p
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aD
	z = aD
	goto r
s:
	X = 0
	bW = m.G1
	if bW == 2 {
		goto K
	}
	Y = z
	A = y
	B = 5
	C = q
	aF = X
	aG = X
L:
	b7 = m.G1
	if b7 == 2 {
		goto M
	}
	Z = X
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	D = Y
	E = aF
	ab = aG
P:
	cj = m.G1
	aI = 0
	if base.B2i32(cj == aI)|base.B2i32(Z == aI) != 0 {
		goto Q
	}
	d = D
R:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if d&3 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&31 != 26 {
		goto b
	}
	if F&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F & -131078
	aM = F
	aN = aK
T:
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	aO = aM
	aP = aN
	aQ = base.B2i32(cp&64 == 0)
U:
	if aQ != 0 {
		goto V
	}
	aR = 1
W:
	if aR != 0 {
		goto X
	}
Y:
	cs = m.G1
	if cs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		as = z
		at = p
		au = q
		av = 0
		goto a
	}
	s = aX
	goto t
K:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = b1
	A = b6
	B = b2
	C = b3
	aF = b4
	aG = b5
	goto L
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aW
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	aX = 0
	goto e
M:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Z = cd
	goto N
O:
	cf = m.G0
	aa = cf - 16
	m.G0 = aa
	aH = 12
	cg = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aH)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+328)))
	D = ci
	E = aa
	ab = aa + aH
	goto P
Q:
	aJ = 1
	m.StepsLeft = b - 1
	ck = Fn5539(m, D, A, B, aJ, C, ab)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aJ {
		aT = D
		aU = B
		aV = C
		aW = 0
		goto f
	}
	d = ck
	goto R
S:
	aO = B
	aP = C
	aQ = A
	goto U
b:
	G = int32(uint32(aK-12) >> 2)
	ac = 127
	co = base.B2i32(uint32(G) < uint32(ac))
	if uint32(G) < uint32(ac) {
		goto aa
	}
	aL = ac
ab:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aL<<19 | 1610612736
	aM = co
	aN = G
	goto T
aa:
	aL = G
	goto ab
V:
	aR = cm
	goto W
X:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(Z == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn5540(m, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cr = m.G1
	if cr == aS {
		aT = d
		aU = aO
		aV = aP
		aW = aS
		goto f
	}
	goto ad
Z:
	m.G0 = E + 16
	aX = d
	goto e
u:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(s+16))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aY
	bv = s
	goto G
w:
	a0 = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a0
	H = a0
	goto x
y:
	ad = 0
	cG = m.G1
	if cG == 2 {
		goto ae
	}
	ae = H
	I = y
	J = 8197
	K = 24
	a1 = ad
	a2 = ad
af:
	cR = m.G1
	if cR == 2 {
		goto ag
	}
	af = ad
ah:
	cY = m.G1
	if cY == 0 {
		goto ai
	}
	L = ae
	N = a1
	ah = a2
aj:
	c3 = m.G1
	a4 = 0
	if base.B2i32(c3 == a4)|base.B2i32(af == a4) != 0 {
		goto ak
	}
	e = L
al:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if e&3 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&31 != 26 {
		goto c
	}
	if O&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O & -131078
	a8 = O
	a9 = a6
an:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	ba = a8
	bb = a9
	bc = base.B2i32(c9&64 == 0)
ao:
	if bc != 0 {
		goto ap
	}
	bd = 1
aq:
	if bd != 0 {
		goto ar
	}
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = 1
	dm = m.G1
	if dm == bk {
		as = i
		at = H
		au = q
		av = bk
		goto a
	}
	l = bj
	goto z
ae:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = cL
	I = cQ
	J = cM
	K = cN
	a1 = cO
	a2 = cP
	goto af
h:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bi
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bj = 0
	goto g
ag:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	af = cX
	goto ah
ai:
	cZ = m.G0
	ag = cZ - 16
	m.G0 = ag
	a3 = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+a3)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	L = c2
	N = ag
	ah = ag + a3
	goto aj
ak:
	a5 = 1
	m.StepsLeft = b - 1
	c4 = Fn5539(m, L, I, J, a5, K, ah)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a5 {
		bf = L
		bg = J
		bh = K
		bi = 0
		goto h
	}
	e = c4
	goto al
am:
	ba = J
	bb = K
	bc = I
	goto ao
c:
	P = int32(uint32(a6-12) >> 2)
	ai = 127
	c8 = base.B2i32(uint32(P) < uint32(ai))
	if uint32(P) < uint32(ai) {
		goto au
	}
	a7 = ai
av:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = a7<<19 | 1610612736
	a8 = c8
	a9 = P
	goto an
au:
	a7 = P
	goto av
ap:
	bd = c6
	goto aq
ar:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(af == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn5540(m, e)
	a = m.M
	b = m.StepsLeft
	be = 1
	db = m.G1
	if db == be {
		bf = e
		bg = ba
		bh = bb
		bi = be
		goto h
	}
	goto ax
at:
	m.G0 = N + 16
	bj = e
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l+20))) = i
	*(*int64)(unsafe.Add(a, uint32(l+12))) = 0
	aj = l + 16
	goto B
C:
	t = 1
	u = 0
	dp = m.G1
	if dp == 2 {
		goto ay
	}
	f = i
	bl = u
	bm = u
	R = u
az:
	dy = m.G1
	if dy == 2 {
		goto aA
	}
	S = u
aB:
	dF = m.G1
	if dF == 0 {
		goto aC
	}
	ak = bl
	c = bm
	bo = u
	bx = 0
aD:
	dI = m.G1
	if dI == 0 {
		goto aE
	}
	am = R
aF:
	dK = m.G1
	bq = 0
	if base.B2i32(dK == bq)|base.B2i32(S == bq) != 0 {
		goto aG
	}
aH:
	dM = m.G1
	if dM == 0 {
		goto aI
	}
	U = am
aJ:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(S == 1) != 0 {
		goto aK
	}
	an = f
aL:
	dQ = m.G1
	if dQ == 0 {
		goto aM
	}
	bs = an
	bt = U
aN:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(S == 2) != 0 {
		goto aO
	}
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		as = i
		at = l
		au = aj
		av = 2
		goto a
	}
	ar = bu
	goto D
ay:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(Q)))
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	f = du
	bl = dx
	bm = dv
	R = dw
	goto az
d:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = aq
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ao
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ak
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bu = 0
	goto i
aA:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	S = dE
	goto aB
aC:
	dG = m.G0
	bn = dG - 32
	m.G0 = bn
	bw = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(t)
	dH = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = dH
	c = bn
	bo = base.I32_wrap_i64(int64(uint64(bw) >> 32))
	bx = bw
	goto aD
aE:
	if bo != 0 {
		T = R
		goto j
	}
	by = base.I64_extend_i32_u(t)
	bz = by * by
	if base.I32_wrap_i64(int64(uint64(bz)>>32)) != 0 {
		T = R
		goto j
	}
	bp = base.I32_wrap_i64(bx)
	al = bp + base.I32_wrap_i64(bz)
	if uint32(bp) <= uint32(al) {
		U = al
		goto aJ
	}
	T = al
j:
	m.StepsLeft = b - 1
	dJ = Fn5525(m)
	a = m.M
	b = m.StepsLeft
	if dJ != 0 {
		bs = f
		bt = T
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	am = T
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5526(m, ak, 16892166, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		ao = f
		ap = am
		aq = 0
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	dO = Fn5715(m, U)
	a = m.M
	b = m.StepsLeft
	br = 1
	dP = m.G1
	if dP == br {
		ao = f
		ap = U
		aq = br
		goto d
	}
	an = dO
	goto aL
aM:
	m.G0 = c + 32
	bu = an
	goto i
aO:
	m.StepsLeft = b - 1
	Fn5527(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		ao = bs
		ap = bt
		aq = 2
		goto d
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ar
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(d5)
	goto F
H:
	m.G0 = r + 16
	m.StepsLeft = b
	return bv
}
func Fn9526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, c, j int32
	var C, D, E, F, G, aj, ak, al, am, an, ao, ap, k, aq, ar, H int32
	var I, J, K, as, L, at, N, O, l, h, r, i, s, au, P, t int32
	var av, Q, aw, ax, n, ay, R, S, az, aA, u, e, o, aB, aC, T int32
	var aD, v, aE, w, aF, p, aG, aH, aI, U, q, aJ, V, x, W, y int32
	var z, A, B, aK, aL, aM, aN, aO, aP, f, aQ, aR, aS int32
	g = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	j = l1
	C = g
	D = g
	E = g
	F = g
	G = g
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = g
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	l = C
	h = D
	r = E
	i = F
	s = G
h:
	au = m.G1
	if l != 0 {
		goto i
	}
	P = 1
j:
	t = 0
	av = m.G1
	if base.B2i32(av == t)|base.B2i32(k == t) != 0 {
		goto k
	}
	Q = t
l:
	if Q != 0 {
		goto m
	}
	n = r
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	e = l
	o = n
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	v = c
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	w = v
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	p = w
v:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	U = p
x:
	q = U
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 28
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ac
	j = ai
	C = ad
	D = ae
	E = af
	F = ag
	G = ah
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 28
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
	H = 16
	I = ar - H
	m.G0 = I
	J = c + H
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&8192 != 0 {
		goto A
	}
	L = J
B:
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	N = 127
	O = int32(uint32(K)>>22) & N
	l = base.B2i32(O != N)
	h = L
	r = O
	i = I
	s = at
	goto h
A:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	L = as
	goto B
i:
	P = au
	goto j
k:
	Q = P
	goto l
m:
	m.StepsLeft = b - 1
	aw = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = c
		z = l
		A = r
		B = 0
		goto a
	}
	n = aw
	goto n
o:
	R = 0
	if n < R {
		u = R
		goto b
	}
	S = n & 16777215
	az = *(*int32)(unsafe.Add(a, _consts[62]))
	if az <= S {
		u = 0
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[63])))
	u = aA
b:
	e = h + s
	o = u
	goto p
q:
	m.StepsLeft = b - 1
	aC = Fn9502(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aD = m.G1
	if aD == T {
		y = c
		z = e
		A = o
		B = T
		goto a
	}
	v = aC
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	w = base.B2i32(v == 0)
	goto t
u:
	if w == 0 {
		q = j + h
		goto y
	}
	p = i + 12
	goto v
w:
	m.StepsLeft = b - 1
	aH = Fn9525(m, h, e, p, o)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		y = p
		z = e
		A = o
		B = 2
		goto a
	}
	U = aH
	goto x
z:
	m.G0 = i + 16
	if uint32(e) < uint32(q) {
		goto C
	}
	V = q
D:
	if q != 0 {
		goto E
	}
	x = 0
F:
	if x != 0 {
		goto G
	}
	W = e
H:
	m.StepsLeft = b
	return W - h
C:
	V = e
	goto D
E:
	x = V
	goto F
G:
	W = x
	goto H
}
func Fn9786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au, av, f int32
	var g, y, z, A, B, C, D, aw, ax, ay, az, aA, aB, aC, o, aD int32
	var E, F, aE, G, H, I, J, aF, K, aG, p, i, j, q, r, s int32
	var h, aH, aI, L, N, k, O, P, aJ, Q, aK, aL, R, aM, aN, S int32
	var l, t, aO, aP, T, U, n, V, W, aQ, aR, X, aS, Y, Z, aT int32
	var u, v, aa, aU, aV, ab, w, ac, ad, ae, x, aW, af, ag, ah, ai int32
	var aX, aY, aZ, a0, a1, a2, e, a3, a4, a5 int32
	c = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	f = l0
	g = l1
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	o = c
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	p = c
	i = y
	j = z
	q = A
	r = B
	s = C
	h = D
h:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto i
	}
	if p != 0 {
		x = h
		goto a
	}
	L = 127
	N = int32(uint32(q)>>22) & L
	k = N
	O = base.B2i32(N != L)
j:
	if O != 0 {
		goto k
	}
	P = 1
l:
	if P != 0 {
		goto m
	}
	l = j
	t = k
n:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto o
	}
	T = 127
	U = int32(uint32(l)>>22) & T
	n = U
	V = base.B2i32(U != T)
p:
	if V != 0 {
		goto q
	}
	W = 1
r:
	if W != 0 {
		goto s
	}
	Z = n
t:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	ae = h
v:
	x = ae
a:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = ao
	g = ap
	y = av
	z = aq
	A = as
	B = ar
	C = at
	D = au
	goto d
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ai
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	o = aC
	goto f
g:
	E = f + 16
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F&8192 != 0 {
		goto x
	}
	G = E
y:
	H = g + 16
	I = *(*int32)(unsafe.Add(a, uint32(f+12)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J&8192 != 0 {
		goto z
	}
	K = H
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	p = base.B2i32(I != aG)
	i = I
	j = J
	q = F
	r = G
	s = K
	h = 0
	goto h
x:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	G = aE
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	K = aF
	goto A
i:
	k = q
	O = p
	goto j
k:
	P = aH
	goto l
m:
	aJ = m.G1
	Q = 0
	if base.B2i32(aJ == Q)|base.B2i32(o == Q) != 0 {
		goto B
	}
	R = k
C:
	aM = m.G1
	if aM != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aN
E:
	l = S
	t = R
	goto n
B:
	m.StepsLeft = b - 1
	aK = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		af = f
		ag = j
		ah = k
		ai = 0
		goto b
	}
	R = aK
	goto C
D:
	S = j
	goto E
o:
	n = f
	V = l
	goto p
q:
	W = aO
	goto r
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
	Y = n
G:
	Z = Y
	goto t
F:
	m.StepsLeft = b - 1
	aR = Fn4504(m, g)
	a = m.M
	b = m.StepsLeft
	X = 1
	aS = m.G1
	if aS == X {
		af = n
		ag = l
		ah = t
		ai = X
		goto b
	}
	Y = aR
	goto G
u:
	if Z != t {
		x = h
		goto a
	}
	if i != 0 {
		goto H
	}
I:
	ad = 0
J:
	ae = base.B2i32(ad == 0)
	goto v
H:
	u = r
	v = s
	aa = i
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ab = aU - aV
	if ab != 0 {
		ad = ab
		goto J
	}
	w = 1
	ac = aa - w
	if ac != 0 {
		u = u + w
		v = v + w
		aa = ac
		goto K
	}
	goto I
w:
	m.StepsLeft = b
	return x
}
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Q, R, S, T, U, e, V, W, X, Y, Z, aa, h, j, k int32
	var x, y, z, ab, ac, ad, ae, af, ag, ah, o, ai, aj, l, A, B int32
	var ak, n, c, f, p, q, al, C, D, E, r, s, am, F, an, ao int32
	var t, ap, G, u, aq, H, d, v, ar, as, at, au, I, av, w, aw int32
	var J, ax, K, L, N, O, P, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	i = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	h = l0
	j = l1
	k = l2
	x = i
	y = i
	z = i
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	o = i
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	n = h
	c = k
	f = x
	p = y
	q = z
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	s = n
k:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(o == F) != 0 {
		goto l
	}
	t = c
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	G = s
	u = t
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	d = G
	v = j
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	w = d
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
x:
	J = w
y:
	ax = m.G1
	if ax == 0 {
		goto z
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
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = V
	j = aa
	k = W
	x = X
	y = Y
	z = Z
	goto e
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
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
	o = ah
	goto g
h:
	aj = m.G0
	l = aj - 16
	m.G0 = l
	A = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	n = base.B2i32(h == 0)
	c = h
	f = l
	p = B
	q = ak
	goto i
j:
	if n != 0 {
		r = n
		goto b
	}
	C = c & 3
	if C != 0 {
		r = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = base.B2i32(D&31 == 5)
	if D&31 == 5 {
		G = E
		u = c
		goto p
	}
	r = E
b:
	s = r
	goto k
l:
	m.StepsLeft = b - 1
	an = Fn7561(m, c, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		L = s
		N = j
		O = c
		P = 0
		goto a
	}
	t = an
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = H
	v = base.B2i32(H == 0)
	goto r
s:
	if v != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 == 5 {
		J = d
		goto y
	}
c:
	goto t
u:
	m.StepsLeft = b - 1
	au = Fn7561(m, d, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	I = 1
	av = m.G1
	if av == I {
		L = d
		N = v
		O = u
		P = I
		goto a
	}
	w = au
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	goto x
z:
	K = q + p<<3
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K+4))) = J
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
}
func Fn9795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an int32
	var c, k, h, w, x, y, z, A, B, ao, ap, aq, ar, as, at, au int32
	var p, av, C, D, E, F, G, H, aw, I, J, q, r, g, i, l int32
	var s, ax, ay, n, K, t, L, j, az, N, aA, aB, o, aC, O, P int32
	var Q, R, S, u, T, aD, aE, v, aF, aG, U, aH, V, aI, aJ, W int32
	var X, Y, Z, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto b
	}
	c = l0
	k = l1
	h = l2
	w = f
	x = f
	y = f
	z = f
	A = f
	B = f
c:
	ao = m.G1
	if ao == 2 {
		goto d
	}
	p = f
e:
	av = m.G1
	if av == 0 {
		goto f
	}
	J = f
	q = w
	r = x
	g = y
	i = z
	l = A
	s = B
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	j = r
i:
	az = m.G1
	N = 0
	if base.B2i32(az == N)|base.B2i32(p == N) != 0 {
		goto j
	}
	o = g
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	Q = c
	R = j
m:
	S = Q
	u = R
	T = o
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	v = S
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	V = k
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
b:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = af
	k = ag
	h = ah
	w = an
	x = ai
	y = aj
	z = ak
	A = al
	B = am
	goto c
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Z
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 36
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto e
f:
	C = 8
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	E = c + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = F - G
	aw = *(*int32)(unsafe.Add(a, uint32(h+C)))
	I = H + aw
	J = base.B2i32(uint32(I) <= uint32(D))
	q = H
	r = F
	g = I
	i = D
	l = E
	s = G
	goto g
h:
	if J != 0 {
		S = c
		u = r
		T = g
		goto n
	}
	if i == 0 {
		goto u
	}
	n = i
v:
	if uint32(n) < uint32(g) {
		goto w
	}
	L = n
x:
	j = L
	goto i
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = ay
	goto v
w:
	K = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(K), float64(1.2)))
	if uint32(t) < uint32(g) {
		K = t
		goto y
	}
	L = t
	goto x
j:
	m.StepsLeft = b - 1
	aA = Fn5735(m, s, j, i)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		W = c
		X = j
		Y = g
		Z = 0
		goto a
	}
	o = aA
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	O = c + 4
	P = q + o
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = O
	R = P
	goto m
o:
	aE = *(*int32)(unsafe.Add(a, uint32(h+28)))
	v = aE
	goto p
q:
	m.StepsLeft = b - 1
	aG = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, k, u, h)
	a = m.M
	b = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		W = v
		X = u
		Y = T
		Z = U
		goto a
	}
	V = aG
	goto r
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V + aJ
	goto t
}
func Fn9796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, ad, ae, c int32
	var h, u, v, w, x, y, z, af, ag, ah, ai, aj, ak, al, A, am int32
	var B, an, ao, C, D, g, n, o, ap, E, F, G, H, I, J, p int32
	var q, i, j, r, aq, ar, l, K, s, L, k, as, N, at, au, t int32
	var av, O, P, Q, aw, R, ax, ay, az, aA, aB, aC, aD, f, aE, aF int32
	var aG int32
	d = 0
	S = m.G1
	if S == 2 {
		goto b
	}
	c = l0
	h = l1
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
c:
	af = m.G1
	if af == 2 {
		goto d
	}
	A = d
e:
	am = m.G1
	if am == 0 {
		goto f
	}
	g = h
	n = x
	o = y
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	J = d
	p = u
	q = v
	i = w
	j = n
	r = z
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	k = q
k:
	as = m.G1
	N = 0
	if base.B2i32(as == N)|base.B2i32(A == N) != 0 {
		goto l
	}
	t = i
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	P = k
o:
	Q = P
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
a:
	m.StepsLeft = b
	return
b:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 32
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = X
	h = Y
	u = ae
	v = Z
	w = ab
	x = aa
	y = ac
	z = ad
	goto c
r:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 32
	m.StepsLeft = b
	return
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto e
f:
	B = h + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if an&32 != 0 {
		goto s
	}
	C = B
t:
	D = *(*int32)(unsafe.Add(a, uint32(h+12)))
	g = D
	n = base.B2i32(D == 0)
	o = C
	goto g
s:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ao
	goto t
h:
	if n != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = F - G
	I = H + g
	J = base.B2i32(uint32(I) <= uint32(E))
	p = H
	q = F
	i = I
	j = E
	r = G
	goto i
j:
	if J != 0 {
		Q = q
		goto p
	}
	if j == 0 {
		goto u
	}
	l = j
v:
	if uint32(l) < uint32(i) {
		goto w
	}
	L = l
x:
	k = L
	goto k
u:
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = ar
	goto v
w:
	K = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(K), float64(1.2)))
	if uint32(s) < uint32(i) {
		K = s
		goto y
	}
	L = s
	goto x
l:
	m.StepsLeft = b - 1
	at = Fn5735(m, r, k, j)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto r
	}
	t = at
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	O = p + t
	*(*int32)(unsafe.Add(a, uint32(c+4))) = O
	P = O
	goto o
q:
	if g != 0 {
		goto z
	}
A:
	R = c + 4
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + g
	goto a
z:
	base.MemoryCopy(m, Q, o, g)
	goto A
}
func Fn9926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, c, j, k, l, n, o, f, p, q, g, r, s, h, t int32
	var u, v, i int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e <= d {
		i = d
		goto a
	}
	if 174 < uint32(l1) {
		goto b
	}
	c = l1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = 2
	l = j + e<<(uint(k)%32)
	n = 1
	o = e - n
	f = c & o
	p = *(*int32)(unsafe.Add(a, uint32(l+f<<(uint(k)%32))))
	if c != int32(uint32(p)>>(uint(n)%32)) {
		goto d
	}
	u = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(j+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	i = 1
a:
	m.StepsLeft = b
	return i
b:
	c = int32(uint32(l1) >> 4)
	goto c
d:
	q = f
	g = 1
	r = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r&1 == 0 {
		i = d
		goto a
	}
	s = 1
	h = (q + g) & o
	t = *(*int32)(unsafe.Add(a, uint32(l+h<<2)))
	if c != int32(uint32(t)>>(uint(s)%32)) {
		q = h
		g = g + s
		r = t
		goto f
	}
	u = h
	goto e
}
func Fn10248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, f, n, o, A, p, q, B, W, C, X, aF, aG, aH, aI, aJ int32
	var aK, aL, r, aM, aN, g, D, aO, Y, s, aP, aQ, aR, aS, aT, E int32
	var aU, aV, aW, c, Z, aa, aX, aY, aZ, a0, a1, a2, a3, ab, a4, ac int32
	var t, F, ad, a5, ae, af, G, u, a6, ag, H, a7, ah, a8, a9, I int32
	var ba, bb, bc, bd, ai, aj, h, J, be, ak, bf, K, al, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, L, bp, bq, br, k, bs, v, bt, w, bu int32
	var N, am, x, O, i, P, l, bv, an, bw, bx, Q, by, bz, bA, ao int32
	var bB, bC, y, ap, z, bD, R, S, T, U, V, bE, bF, bG, bH, bI int32
	var bJ, e, bK, bL, bM int32
	j = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	f = l0
	n = l1
	o = l2
	A = l3
	p = l4
	q = l5
	B = j
	W = j
	C = j
	X = j
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	r = j
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	g = W
	D = X
j:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(r == Y) != 0 {
		goto k
	}
	v = B
l:
	bt = m.G1
	if bt != 0 {
		goto m
	}
	w = base.B2i32(uint32(q) < uint32(v))
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	i = n
	P = p
	l = v
p:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
r:
	bx = m.G1
	if bx != 0 {
		goto s
	}
	Q = l - i
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	ap = g
x:
	z = ap
c:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 40
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = av
	n = aE
	o = aw
	A = ax
	p = ay
	q = az
	B = aA
	W = aB
	C = aD
	X = aC
	goto f
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = V
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 40
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	r = aL
	goto h
i:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	g = 0
	D = aN
	goto j
k:
	s = 0
	aP = m.G1
	if aP == 2 {
		goto z
	}
	c = f
	Z = s
	aa = s
A:
	aX = m.G1
	if aX == 2 {
		goto B
	}
	ab = s
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	t = Z
	F = aa
	ad = s
E:
	a5 = m.G1
	if a5 == 0 {
		goto F
	}
	G = t
	u = F
G:
	a6 = m.G1
	if u != 0 {
		goto H
	}
	ag = 1
I:
	H = 0
	a7 = m.G1
	if base.B2i32(a7 == H)|base.B2i32(ab == H) != 0 {
		goto J
	}
	ah = H
K:
	if ah != 0 {
		goto L
	}
	I = G
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	ai = I
	aj = u
O:
	h = ai
	J = aj
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bs = m.G1
	if bs == 1 {
		R = n
		S = p
		T = B
		U = C
		V = 0
		goto d
	}
	v = k
	goto l
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = aU
	Z = aV
	aa = aW
	goto A
R:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = u
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	k = 0
	goto a
B:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	ab = a3
	goto C
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	t = ac
	F = -17
	ad = base.B2i32(uint32(ac&532676608) < 12582912)
	goto E
F:
	if ad != 0 {
		h = t
		J = F
		goto P
	}
	ae = 127
	af = int32(uint32(t)>>22) & ae
	G = af
	u = base.B2i32(af != ae)
	goto G
H:
	ag = a6
	goto I
J:
	ah = ag
	goto K
L:
	m.StepsLeft = b - 1
	a8 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto R
	}
	I = a8
	goto M
N:
	m.StepsLeft = b - 1
	bb = Fn4511(m, I)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = bd
	aj = -16 - bc
	goto O
Q:
	if h&8192 == 0 {
		goto S
	}
	if h&1073745920 != 0 {
		goto T
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+20)))
	k = bi
	goto a
S:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if h&31 != 26 {
		goto b
	}
	if h&118810 == 53274 {
		goto b
	}
	if h&131072 != 0 {
		goto U
	}
	ak = 1610612736
V:
	K = ak
W:
	al = 66584576
	if K&al != al {
		goto X
	}
	m.StepsLeft = b - 1
	bg = Fn5537(m, c)
	a = m.M
	b = m.StepsLeft
	k = bg + J
	goto a
b:
	bf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = bf
	goto W
U:
	ak = 1879048193
	goto V
X:
	k = J + (int32(uint32(K)>>17)&508 + 12)
	goto a
T:
	bh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = bh
	goto a
m:
	w = C
	goto n
o:
	if w != 0 {
		z = g
		goto c
	}
	N = n - D
	am = N + p<<1
	x = v
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(x) {
		goto Z
	}
	O = x << 1
	if uint32(O) < uint32(N) {
		z = g
		goto c
	}
	if uint32(O) <= uint32(q) {
		x = O
		goto Y
	}
	z = g
	goto c
Z:
	i = N
	P = am
	l = x
	goto p
q:
	m.StepsLeft = b - 1
	Fn9453(m, f, i)
	a = m.M
	b = m.StepsLeft
	an = 1
	bw = m.G1
	if bw == an {
		R = i
		S = P
		T = l
		U = w
		V = an
		goto d
	}
	goto r
s:
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	Fn9510(m, f, Q)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		R = i
		S = Q
		T = l
		U = w
		V = 2
		goto d
	}
	goto v
w:
	ao = f + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bB&32 != 0 {
		goto aa
	}
	y = ao
ab:
	*(*int32)(unsafe.Add(a, uint32(A))) = y + l
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	ap = i + y
	goto x
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = bC
	goto ab
y:
	m.StepsLeft = b
	return z
}
func Fn10288(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, bG, bH, bI, bJ, bK, ae, bL, bM, D, E, bN, bO, bP, bQ, bR int32
	var bS, bT, o, bU, aO, p, bV, bW, bX, bY, bZ, q, b0, b1, b2, b3 int32
	var b4, e, r, s, aP, aQ, b5, b6, b7, b8, b9, ca, cb, F, cc, cd int32
	var aR, n, t, ce, cf, aS, aT, af, u, v, cg, G, ag, ah, ch, aU int32
	var ci, cj, aV, ck, aW, cl, H, cm, w, x, y, cn, aX, co, cp, aY int32
	var aZ, a0, cq, cr, cs, ai, ct, cu, cv, aj, ak, al, am, cw, cx, cy int32
	var cz, cA, cB, z, cC, cD, cE, a1, cF, an, cG, I, cH, a2, a3, ao int32
	var cI, a4, cJ, cK, cL, cM, cN, ap, cO, a5, cP, cQ, cR, cS, cT, cU int32
	var cV, a6, cW, a7, cX, J, cY, a8, a9, cZ, c0, f, c1, ba, bb, bc int32
	var c2, bd, c3, c4, c5, c6, c7, c8, c9, aq, da, db, dc, ar, be, dd int32
	var as, de, bf, df, bg, j, dg, K, dh, at, au, av, bh, bi, bj, aw int32
	var di, ax, dj, dk, dl, dm, dn, L, do, dp, dq, dr, c, g, bk, bl int32
	var ds, dt, du, dv, dw, dx, dy, A, dz, dA, ay, N, O, dB, bm, bn int32
	var bo, az, dC, bp, dD, dE, aA, dF, d, P, dG, B, dH, dI, Q, dJ int32
	var aB, dK, dL, aC, dM, k, dN, dO, dP, aD, dQ, dR, dS, bq, aE, dT int32
	var R, S, T, U, dU, dV, dW, dX, dY, dZ, V, d0, d1, d2, br, d3 int32
	var bs, bt, h, d4, aF, d5, d6, d7, bu, d8, d9, ea, eb, ec, aG, ed int32
	var ee, ef, W, aH, bv, eg, eh, ei, ej, ek, el, em, bw, en, eo, aI int32
	var ep, bx, by, eq, er, bz, es, et, eu, ev, ew, ex, ey, aJ, ez, eA int32
	var eB, bA, eC, bB, bC, eD, X, Y, Z, eE, eF, eG, eH, eI, eJ, aK int32
	var eK, eL, eM int32
	var eN, aL, bD, aa, ab, C, eO, eP, l, bE, bF, i, aM, ac, ad int64
	aN = 0
	bG = m.G1
	if bG == 2 {
		goto o
	}
	D = l0
	E = aN
	aL = 0
p:
	bN = m.G1
	if bN == 2 {
		goto q
	}
	o = aN
r:
	bU = m.G1
	aO = 0
	if base.B2i32(bU == aO)|base.B2i32(o == aO) != 0 {
		goto s
	}
	an = D
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	I = an
	aa = aL
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	ao = I
	C = aa
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	as = ao
z:
	de = m.G1
	if de == 0 {
		j = as
		ac = C
		goto h
	}
	bf = as
	aM = C
A:
	df = m.G1
	if df != 0 {
		goto B
	}
	bg = base.I32_wrap_i64(aM)
C:
	j = bg
	ac = aM
h:
	dg = m.G1
	if dg != 0 {
		goto D
	}
	K = base.B2i32(j&1 == 0)
E:
	dh = m.G1
	if dh == 0 {
		goto F
	}
	aw = K
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	bs = j
I:
	bt = aw
	h = bs
J:
	d4 = m.G1
	if d4 != 0 {
		goto K
	}
	aF = base.B2i32(h == 0)
L:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
N:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
	bB = h
P:
	bC = bB
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	eN = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	D = bL
	E = bM
	aL = eN
	goto p
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = Z
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = X
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Y
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = ad
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	m.StepsLeft = b
	return 0
q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	o = bT
	goto r
s:
	p = 0
	bV = m.G1
	if bV == 2 {
		goto S
	}
	e = D
	r = p
	s = p
	aP = p
	aQ = p
T:
	b5 = m.G1
	if b5 == 2 {
		goto U
	}
	F = p
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	n = aP
	t = aQ
X:
	ce = m.G1
	if ce == 0 {
		goto Y
	}
	af = r
	u = s
	v = n
Z:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
	ah = af
ab:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(F == aU) != 0 {
		goto ac
	}
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	aV = ah
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	w = aV
	x = u
	y = v
c:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(F == 1) != 0 {
		goto ah
	}
ai:
	cp = m.G1
	if cp == 0 {
		goto aj
	}
	aY = w
	aZ = x
	a0 = y
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	ai = aY
am:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(F == 2) != 0 {
		goto an
	}
ao:
	cv = m.G1
	if cv == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cF = m.G1
	if cF == 1 {
		X = D
		Y = E
		ad = aL
		Z = 0
		goto a
	}
	an = a1
	goto t
S:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e = b0
	r = b1
	s = b4
	aP = b2
	aQ = b3
	goto T
d:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = am
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	a1 = 0
	goto i
U:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	F = cb
	goto V
W:
	cd = m.G0
	aR = cd - 16
	m.G0 = aR
	n = base.B2i32(e == 0)
	t = aR
	goto X
Y:
	if n != 0 {
		w = r
		x = s
		y = n
		goto c
	}
	if e&3 != 0 {
		w = r
		x = s
		y = n
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if cf&31 != 12 {
		w = r
		x = s
		y = n
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aT = aS & -2
	af = aT
	u = aS
	v = aT
	goto Z
aa:
	G = af
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 19477488 {
		aV = G
		goto af
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ag != 0 {
		G = ag
		goto aq
	}
	ah = ag
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5019(m, v, 19477488)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aj = ah
		ak = u
		al = v
		am = 0
		goto d
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aW = e + 20
	if u&1 == 0 {
		goto ar
	}
	H = aW
as:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(H+28))))
	if cm&14336 == 6144 {
		aY = H
		aZ = u
		a0 = v
		goto ak
	}
	m.G0 = t + 16
	a1 = H
	goto i
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	H = cl
	goto as
ah:
	m.StepsLeft = b - 1
	Fn5020(m, e, 16878308)
	a = m.M
	b = m.StepsLeft
	aX = 1
	co = m.G1
	if co == aX {
		aj = w
		ak = x
		al = y
		am = aX
		goto d
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	cs = Fn7518(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	ai = cr
	goto am
an:
	m.StepsLeft = b - 1
	Fn4979(m, ai, 16997271, t)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aj = ai
		ak = aZ
		al = a0
		am = 2
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bD = *(*int64)(unsafe.Add(a, uint32(an)))
	I = base.B2i32(bD&1 == 0)
	aa = bD
	goto v
w:
	if I != 0 {
		bf = I
		aM = aa
		goto A
	}
	ab = aa >> 1
	a2 = base.B2i32(2147483647 < uint64(ab+1073741824))
	if a2 != 0 {
		ao = a2
		C = ab
		goto x
	}
	a3 = 1
	j = base.I32_wrap_i64(ab)<<(uint(a3)%32) | a3
	ac = ab
	goto h
y:
	a4 = 0
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	l = C
	a5 = a4
	bE = 0
au:
	cP = m.G1
	if cP == 2 {
		goto av
	}
	a6 = a4
aw:
	cW = m.G1
	if cW == 0 {
		goto ax
	}
	J = a5
	i = bE
ay:
	cY = m.G1
	a8 = 0
	if base.B2i32(cY == a8)|base.B2i32(a6 == a8) != 0 {
		goto az
	}
	f = J
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = 1
	dd = m.G1
	if dd == be {
		X = ao
		Y = E
		ad = C
		Z = be
		goto a
	}
	as = ar
	goto z
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cN)))
	eO = *(*int64)(unsafe.Add(a, uint32(ap)))
	eP = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	l = eO
	a5 = cO
	bE = eP
	goto au
aC:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = l
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = i
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	ar = 0
	goto e
av:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto aw
ax:
	if !(uint64(l+1073741824) <= 2147483647) {
		bF = l >> 63
		cX = *(*int32)(unsafe.Add(a, _consts[20]))
		J = cX
		i = bF ^ l - bF
		goto ay
	}
	a7 = 1
	ar = base.I32_wrap_i64(l)<<(uint(a7)%32) | a7
	goto e
az:
	a9 = 1
	m.StepsLeft = b - 1
	cZ = Fn4117(m, J, 2, a9)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a9 {
		goto aC
	}
	f = cZ
	goto aA
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&16384 != 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(c2))) = i
	if 4294967296 <= uint64(i) {
		goto aE
	}
	bd = base.B2i32(base.I32_wrap_i64(i) != 0)
aF:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bd
aG:
	if l < 0 {
		goto aH
	}
aI:
	ar = f
	goto e
aD:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto aJ
	}
	bb = 0
aK:
	if 4294967296 <= uint64(i) {
		goto aL
	}
	bc = bb
aM:
	*(*int32)(unsafe.Add(a, uint32(f))) = ba&-16744449 | bc
	goto aG
aJ:
	bb = 32768
	goto aK
aL:
	bc = 65536
	goto aM
aE:
	bd = 2
	goto aF
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c3 & -8193
	goto aI
B:
	bg = bf
	goto C
D:
	K = E
	goto E
F:
	if K != 0 {
		bj = K
		goto j
	}
	at = j >> 1
	au = 1000000000
	av = base.I32_div_s(at, au)
	bh = base.B2i32(av*au != at)
	if av*au != at {
		bj = bh
		goto j
	}
	bi = 1
	bt = bh
	h = av<<(uint(bi)%32) | bi
	goto J
j:
	aw = bj
	goto G
H:
	ax = 0
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	c = j
	g = 2000000001
	bk = ax
	bl = ax
aO:
	ds = m.G1
	if ds == 2 {
		goto aP
	}
	A = ax
aQ:
	dz = m.G1
	if dz == 0 {
		goto aR
	}
	N = bk
	O = bl
aS:
	dB = m.G1
	if dB == 0 {
		goto aT
	}
	az = N
aU:
	dC = m.G1
	bp = 0
	if base.B2i32(dC == bp)|base.B2i32(A == bp) != 0 {
		goto aV
	}
	aA = g
aW:
	dF = m.G1
	if dF == 0 {
		aE = aA
		goto k
	}
	d = aA
	P = az
f:
	dG = m.G1
	if dG != 0 {
		goto aX
	}
	B = base.B2i32(d == 0)
aY:
	dH = m.G1
	if dH == 0 {
		goto aZ
	}
	Q = d
a0:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(A == 1) != 0 {
		goto a1
	}
	aC = Q
a2:
	dM = m.G1
	if dM == 0 {
		aE = aC
		goto k
	}
	k = aC
g:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(A == 2) != 0 {
		goto a3
	}
	aD = c
a4:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(A == 3) != 0 {
		goto a5
	}
	bq = k
a6:
	aE = bq
k:
	dT = m.G1
	if dT == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d3 = m.G1
	if d3 == 1 {
		X = j
		Y = aw
		ad = ac
		Z = 2
		goto a
	}
	bs = br
	goto I
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = do
	g = dr
	bk = dp
	bl = dq
	goto aO
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = U
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = R
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = O
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	br = 0
	goto l
aP:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	A = dy
	goto aQ
aR:
	dA = m.G0
	ay = dA - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = g
	N = base.B2i32(c == 0)
	O = ay
	goto aS
aT:
	if N != 0 {
		d = g
		P = N
		goto f
	}
	bm = c & 3
	if bm != 0 {
		d = g
		P = bm
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(bn&31 != 14)
	if bn&31 != 14 {
		d = g
		P = bo
		goto f
	}
	az = bo
	goto aU
aV:
	m.StepsLeft = b - 1
	dD = Fn4427(m, c, g)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		R = c
		S = g
		T = az
		U = 0
		goto b
	}
	aA = dD
	goto aW
aX:
	B = P
	goto aY
aZ:
	if B != 0 {
		k = d
		goto g
	}
	if d&3 != 0 {
		k = d
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI&31 != 4 {
		k = d
		goto g
	}
	Q = O + 12
	goto a0
a1:
	aB = 1
	m.StepsLeft = b - 1
	dK = Fn10891(m, c, 3729, aB, Q)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aB {
		R = c
		S = Q
		T = B
		U = aB
		goto b
	}
	aC = dK
	goto a2
a3:
	m.StepsLeft = b - 1
	dO = Fn7559(m, c, 15, 16852797, 16832302)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		R = c
		S = k
		T = B
		U = 2
		goto b
	}
	aD = dO
	goto a4
a5:
	m.StepsLeft = b - 1
	dR = Fn8566(m, aD, k)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		R = aD
		S = k
		T = B
		U = 3
		goto b
	}
	bq = dR
	goto a6
a7:
	m.G0 = O + 16
	br = aE
	goto l
K:
	aF = bt
	goto L
M:
	if aF != 0 {
		goto m
	}
	if h&3 != 0 {
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if d6&31 == 15 {
		bC = h
		goto Q
	}
m:
	goto N
O:
	bu = 0
	d8 = m.G1
	if d8 == 2 {
		goto a8
	}
	W = h
	aH = 3
	bv = bu
a9:
	eg = m.G1
	if eg == 2 {
		goto ba
	}
	bw = bu
bb:
	en = m.G1
	if en == 0 {
		goto bc
	}
	aI = bv
bd:
	ep = m.G1
	bx = 0
	if base.B2i32(ep == bx)|base.B2i32(bw == bx) != 0 {
		goto be
	}
	bz = W
bf:
	es = m.G1
	if es == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eC = m.G1
	if eC == 1 {
		X = h
		Y = aF
		ad = ac
		Z = 3
		goto a
	}
	bB = bA
	goto P
a8:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	ee = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	W = ed
	aH = ee
	bv = ef
	goto a9
bh:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = W
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bA = 0
	goto n
ba:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bw = em
	goto bb
bc:
	eo = *(*int32)(unsafe.Add(a, _consts[73]))
	aI = eo
	goto bd
be:
	by = 1
	m.StepsLeft = b - 1
	eq = Fn8586(m, aI, W, aH, by)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == by {
		goto bh
	}
	bz = eq
	goto bf
bg:
	bA = bz
	goto n
R:
	m.StepsLeft = b
	return bC
}
func Fn10289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, bt, bu, bv, bw, bx, k, by, bz, bA, bB, bC, f, c, ak, aL int32
	var al, bD, bE, bF, bG, bH, bI, bJ, l, bK, bL, aM, g, bM, aN, n int32
	var bN, bO, bP, bQ, bR, o, bS, bT, bU, bV, bW, d, p, q, aO, aP int32
	var bX, bY, bZ, b0, b1, b2, b3, Q, b4, b5, aQ, h, r, b6, b7, aR int32
	var aS, am, s, t, b8, R, an, ao, b9, aT, ca, cb, aU, cc, aV, cd int32
	var S, ce, u, v, w, cf, aW, cg, ch, aX, aY, aZ, ci, cj, ck, ap int32
	var cl, cm, cn, aq, ar, as, at, co, cp, cq, cr, cs, ct, x, cu, cv int32
	var cw, a0, cx, y, cy, i, cz, cA, cB, T, au, U, av, cC, V, cD int32
	var cE, cF, cG, cH, z, cI, cJ, cK, cL, cM, A, W, a1, aw, ax, cN int32
	var X, cO, cP, cQ, cR, cS, cT, cU, ay, cV, a2, cW, cX, Y, cY, cZ int32
	var a3, a4, a5, c0, c1, a6, c2, a7, c3, a8, a9, c4, ba, bb, c5, c6 int32
	var c7, c8, c9, da, B, db, dc, dd, bc, bd, de, az, df, Z, aA, dg int32
	var C, dh, di, dj, dk, dl, D, dm, dn, do, dp, dq, e, E, F, be int32
	var bf, dr, ds, dt, du, dv, dw, dx, aa, dy, dz, bg, j, G, dA, dB int32
	var bh, bi, aB, H, I, dC, ab, aC, aD, dD, bj, dE, dF, bk, dG, bl int32
	var dH, ac, dI, J, K, L, dJ, bm, dK, dL, bn, bo, bp, dM, dN, dO int32
	var aE, dP, dQ, dR, aF, aG, aH, aI, dS, dT, dU, dV, dW, dX, N, dY int32
	var dZ, d0, bq, d1, ad, d2, aJ, d3, d4, d5, ae, d6, br, bs, aK, d7 int32
	var af, ag, ah, ai, aj, d8, d9, ea, eb, ec, ed, O, ee, ef, eg int32
	var eh, ei int64
	P = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	f = l0
	c = l1
	ak = P
	aL = P
	al = P
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	l = P
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	g = aL
q:
	bM = m.G1
	aN = 0
	if base.B2i32(bM == aN)|base.B2i32(l == aN) != 0 {
		goto r
	}
	y = al
s:
	cy = m.G1
	if cy != 0 {
		goto t
	}
	i = base.B2i32(c == 0)
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	av = i
w:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	az = c
y:
	df = m.G1
	if df == 0 {
		aK = az
		goto g
	}
	Z = az
	aA = av
z:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ad = Z
B:
	d2 = m.G1
	if d2 == 0 {
		goto C
	}
	aJ = f
D:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	ae = ad
F:
	d6 = m.G1
	if d6 == 0 {
		goto G
	}
	bs = ae
H:
	aK = bs
g:
	d7 = m.G1
	if d7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = by
	c = bC
	ak = bz
	aL = bA
	al = bB
	goto m
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aj
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(O))) = af
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ai
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	l = bJ
	goto o
p:
	bL = m.G0
	aM = bL - 16
	m.G0 = aM
	g = aM
	goto q
r:
	n = 0
	bN = m.G1
	if bN == 2 {
		goto J
	}
	d = f
	p = n
	q = n
	aO = n
	aP = n
K:
	bX = m.G1
	if bX == 2 {
		goto L
	}
	Q = n
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	h = aO
	r = aP
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	am = p
	s = q
	t = h
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ao = am
S:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(Q == aT) != 0 {
		goto T
	}
U:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	aU = ao
W:
	cc = m.G1
	if cc == 0 {
		goto X
	}
	u = aU
	v = s
	w = t
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Q == 1) != 0 {
		goto Y
	}
Z:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	aX = u
	aY = v
	aZ = w
ab:
	ci = m.G1
	if ci == 0 {
		goto ac
	}
	ap = aX
ad:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(Q == 2) != 0 {
		goto ae
	}
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cx = m.G1
	if cx == 1 {
		af = f
		ag = c
		ah = ak
		ai = al
		aj = 0
		goto a
	}
	y = a0
	goto s
J:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d = bS
	p = bT
	q = bW
	aO = bU
	aP = bV
	goto K
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = at
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ar
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	a0 = 0
	goto h
L:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Q = b3
	goto M
N:
	b5 = m.G0
	aQ = b5 - 16
	m.G0 = aQ
	h = base.B2i32(d == 0)
	r = aQ
	goto O
P:
	if h != 0 {
		u = p
		v = q
		w = h
		goto b
	}
	if d&3 != 0 {
		u = p
		v = q
		w = h
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7&31 != 12 {
		u = p
		v = q
		w = h
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aS = aR & -2
	am = aS
	s = aR
	t = aS
	goto Q
R:
	R = am
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 19477488 {
		aU = R
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if an != 0 {
		R = an
		goto ah
	}
	ao = an
	goto S
T:
	m.StepsLeft = b - 1
	Fn5019(m, t, 19477488)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aq = ao
		ar = s
		as = t
		at = 0
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aV = d + 20
	if s&1 == 0 {
		goto ai
	}
	S = aV
aj:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(S+28))))
	if ce&14336 == 6144 {
		aX = S
		aY = s
		aZ = t
		goto ab
	}
	m.G0 = r + 16
	a0 = S
	goto h
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = cd
	goto aj
Y:
	m.StepsLeft = b - 1
	Fn5020(m, d, 16878308)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cg = m.G1
	if cg == aW {
		aq = u
		ar = v
		as = w
		at = aW
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ck = Fn7518(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	ap = cj
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 16997271, r)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aq = ap
		ar = aY
		as = aZ
		at = 2
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = ak
	goto u
v:
	if i != 0 {
		U = i
		goto d
	}
	if c&3 != 0 {
		U = i
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA&31 != 12 {
		U = i
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = cB & -2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 19477488 {
		Z = c
		aA = T
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if au != 0 {
		T = au
		goto ak
	}
	U = au
d:
	av = U
	goto w
x:
	V = 0
	cD = m.G1
	if cD == 2 {
		goto al
	}
	A = f
	W = c
	a1 = V
	aw = V
	ax = V
am:
	cN = m.G1
	if cN != 0 {
		goto an
	}
	X = 2
ao:
	cO = m.G1
	if cO == 2 {
		goto ap
	}
	ay = V
aq:
	cV = m.G1
	a2 = 0
	if base.B2i32(cV == a2)|base.B2i32(ay == a2) != 0 {
		goto ar
	}
	Y = aw
as:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto at
	}
	a3 = base.B2i32(Y&-9 == 2)
au:
	if a3 != 0 {
		goto av
	}
	a4 = 1
aw:
	if a4 != 0 {
		goto ax
	}
	a9 = X
ay:
	c4 = m.G1
	if c4 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bd = 1
	de = m.G1
	if de == bd {
		af = f
		ag = c
		ah = av
		ai = y
		aj = bd
		goto a
	}
	az = bc
	goto y
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cI
	W = cM
	a1 = cJ
	aw = cK
	ax = cL
	goto am
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bb
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ax
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bc = 0
	goto i
an:
	X = a1
	goto ao
ap:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ay = cU
	goto aq
ar:
	m.StepsLeft = b - 1
	cW = Fn10143(m, 2061, A, W)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ba = aw
		bb = 0
		goto j
	}
	Y = cW
	goto as
at:
	a3 = ax
	goto au
av:
	a4 = cY
	goto aw
ax:
	a5 = 1
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ay == a5) != 0 {
		goto aA
	}
	a7 = A
aB:
	c3 = m.G1
	if c3 != 0 {
		goto aC
	}
	a8 = a5 - a7<<1
aD:
	a9 = a8
	goto ay
aA:
	m.StepsLeft = b - 1
	c1 = Fn4132(m, Y, A, W)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c2 = m.G1
	if c2 == a6 {
		ba = Y
		bb = a6
		goto j
	}
	a7 = c1
	goto aB
aC:
	a8 = X
	goto aD
az:
	bc = a9
	goto i
A:
	C = 0
	dh = m.G1
	if dh == 2 {
		goto aE
	}
	e = Z
	E = C
	F = C
	be = C
	bf = C
aF:
	dr = m.G1
	if dr == 2 {
		goto aG
	}
	aa = C
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
	j = be
	G = bf
aJ:
	dA = m.G1
	if dA == 0 {
		goto aK
	}
	aB = E
	H = F
	I = j
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	aD = aB
aN:
	dD = m.G1
	bj = 0
	if base.B2i32(dD == bj)|base.B2i32(aa == bj) != 0 {
		goto aO
	}
aP:
	dF = m.G1
	if dF == 0 {
		goto aQ
	}
	bk = aD
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
	J = bk
	K = H
	L = I
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aa == 1) != 0 {
		goto aT
	}
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
	bn = J
	bo = K
	bp = L
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
	aE = bn
aY:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aa == 2) != 0 {
		goto aZ
	}
a0:
	dR = m.G1
	if dR == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		af = f
		ag = Z
		ah = aA
		ai = y
		aj = 2
		goto a
	}
	ad = bq
	goto B
aE:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 20
	dl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	do = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = dm
	E = dn
	F = dq
	be = do
	bf = dp
	goto aF
f:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aI
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aG
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	bq = 0
	goto k
aG:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aa = dx
	goto aH
aI:
	dz = m.G0
	bg = dz - 16
	m.G0 = bg
	j = base.B2i32(e == 0)
	G = bg
	goto aJ
aK:
	if j != 0 {
		J = E
		K = F
		L = j
		goto e
	}
	if e&3 != 0 {
		J = E
		K = F
		L = j
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		J = E
		K = F
		L = j
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bi = bh & -2
	aB = bi
	H = bh
	I = bi
	goto aL
aM:
	ab = aB
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 19477488 {
		bk = ab
		goto aR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aC != 0 {
		ab = aC
		goto a2
	}
	aD = aC
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5019(m, I, 19477488)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		aF = aD
		aG = H
		aH = I
		aI = 0
		goto f
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bl = e + 20
	if H&1 == 0 {
		goto a3
	}
	ac = bl
a4:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(ac+28))))
	if dI&14336 == 6144 {
		bn = ac
		bo = H
		bp = I
		goto aW
	}
	m.G0 = G + 16
	bq = ac
	goto k
a3:
	dH = *(*int32)(unsafe.Add(a, uint32(bl)))
	ac = dH
	goto a4
aT:
	m.StepsLeft = b - 1
	Fn5020(m, e, 16878308)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dK = m.G1
	if dK == bm {
		aF = J
		aG = K
		aH = L
		aI = bm
		goto f
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	dO = Fn7518(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	aE = dN
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4979(m, aE, 16997271, G)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		aF = aE
		aG = bo
		aH = bp
		aI = 2
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eh = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ei
	aJ = g + 8
	goto D
E:
	m.StepsLeft = b - 1
	d4 = Fn10339(m, aJ, g)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		af = aJ
		ag = ad
		ah = aA
		ai = y
		aj = 3
		goto a
	}
	ae = d4
	goto F
G:
	if ae == 0 {
		goto a5
	}
	if 0 < ae {
		goto a6
	}
	br = -1
a7:
	bs = br
	goto H
a5:
	aK = 1
	goto g
a6:
	br = 3
	goto a7
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return aK
}
func Fn10638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, bm, bn, bo, bp, bq, af, br, bs, bt, z, A, ax, bu, c, bv int32
	var bw, bx, by, bz, bA, bB, p, bC, ay, bD, bE, q, bF, ag, bG, bH int32
	var ah, bI, ai, B, bJ, C, bK, bL, bM, bN, bO, D, bP, bQ, bR, bS int32
	var d, i, r, az, bT, bU, bV, bW, bX, bY, bZ, aj, b0, j, b1, b2 int32
	var aA, aB, aC, E, F, b3, ak, aD, b4, aE, b5, b6, b7, aF, b8, aG int32
	var G, H, b9, ca, al, cb, aH, cc, cd, aI, aJ, aK, aL, ce, cf, cg int32
	var ch, ci, cj, I, ck, cl, cm, aM, aN, cn, g, co, cp, J, cq, K int32
	var cr, cs, ct, cu, cv, L, cw, cx, cy, cz, e, k, s, aO, cA, cB int32
	var cC, cD, cE, cF, cG, am, cH, l, cI, cJ, aP, aQ, aR, N, O, cK int32
	var an, aS, cL, aT, cM, cN, cO, aU, cP, aV, P, Q, cQ, cR, ao, cS int32
	var aW, cT, cU, aX, aY, aZ, a0, cV, cW, cX, cY, cZ, c0, R, c1, c2 int32
	var c3, a1, c4, h, c5, c6, S, c7, T, c8, ap, t, c9, u, da, db int32
	var dc, dd, de, v, df, dg, dh, di, f, w, a2, a3, dj, dk, dl, dm int32
	var dn, do, dp, aq, dq, dr, ar, a4, as, n, at, ds, dt, a5, a6, a7 int32
	var U, V, du, au, a8, dv, a9, dw, dx, dy, ba, dz, bb, bc, W, X int32
	var dA, bd, dB, dC, be, bf, bg, dD, dE, dF, dG, dH, dI, x, dJ, dK int32
	var dL, bh, dM, bi, dN, dO, bj, Y, dP, bk, o, dQ, Z, aa, ab, ac int32
	var dR, dS, dT, dU, dV, dW, av, dX, dY, dZ int32
	var d0, d1, d2, y, d3, ad, d4, ae, bl int64
	aw = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	z = l0
	A = l1
	ax = aw
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	c = 0
p:
	bv = m.G1
	if bv == 2 {
		goto q
	}
	p = aw
r:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(p == ay) != 0 {
		goto s
	}
	q = A
t:
	bF = m.G1
	if bF != 0 {
		goto u
	}
	ag = base.B2i32(q == 0)
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	ai = ag
	B = q
x:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	g = ai
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	J = B
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	h = J
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	S = c
F:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	ap = h
	t = S
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(p == 3) != 0 {
		goto I
	}
	bi = ap
J:
	dN = m.G1
	if dN == 0 {
		goto K
	}
	bj = t
L:
	Y = bj
c:
	dP = m.G1
	if dP != 0 {
		goto M
	}
	bk = 0
N:
	o = bk
a:
	dQ = m.G1
	if dQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	bs = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = br
	A = bt
	ax = bs
	goto n
b:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = ac
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Z
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ab
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	m.StepsLeft = b
	return 0
o:
	c = ax
	goto p
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	p = bB
	goto r
s:
	m.StepsLeft = b - 1
	bD = Fn10631(m, z, A)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Z = z
		aa = A
		ab = c
		ac = 0
		goto b
	}
	q = bD
	goto t
u:
	ag = z
	goto v
w:
	if ag != 0 {
		o = c
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bH != 10 {
		o = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bI = base.B2i32(ah == 0)
	if ah == 0 {
		o = c
		goto a
	}
	ai = bI
	B = ah
	goto x
y:
	C = 0
	bK = m.G1
	if bK == 2 {
		goto P
	}
	d = B
	i = 19480360
	r = C
	az = C
Q:
	bT = m.G1
	if bT == 2 {
		goto R
	}
	aj = C
S:
	b0 = m.G1
	if b0 != 0 {
		goto T
	}
	j = base.B2i32(d == 0)
U:
	b1 = m.G1
	if b1 == 0 {
		goto V
	}
	aC = C
	E = r
	F = j
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
Y:
	b4 = m.G1
	aE = 0
	if base.B2i32(b4 == aE)|base.B2i32(aj == aE) != 0 {
		goto Z
	}
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
ac:
	b7 = m.G1
	if b7 == 0 {
		goto ad
	}
	G = E
	H = F
d:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	al = i
af:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(aj == 1) != 0 {
		goto ag
	}
ah:
	cd = m.G1
	if cd == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = 1
	cn = m.G1
	if cn == aN {
		Z = ai
		aa = B
		ab = c
		ac = aN
		goto b
	}
	g = aM
	goto z
P:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d = bP
	i = bQ
	r = bS
	az = bR
	goto Q
h:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aL
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aJ
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aM = 0
	goto g
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aj = bZ
	goto S
T:
	j = az
	goto U
V:
	if j != 0 {
		G = r
		H = j
		goto d
	}
	if d&3 != 0 {
		G = r
		H = j
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2&31 != 12 {
		G = r
		H = j
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aB = aA & -2
	aC = aB
	E = aA
	F = aB
	goto W
X:
	ak = aC
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ak {
		goto ac
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aD != 0 {
		ak = aD
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5019(m, F, i)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aI = i
		aJ = E
		aK = F
		aL = 0
		goto h
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aF = d + 20
	if E&1 != 0 {
		goto ak
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b8
al:
	aM = aG
	goto g
ak:
	aG = aF
	goto al
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	al = ca
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5020(m, d, al)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cc = m.G1
	if cc == aH {
		aI = al
		aJ = G
		aK = H
		aL = aH
		goto h
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cp = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = cp
	goto B
C:
	K = 0
	cr = m.G1
	if cr == 2 {
		goto am
	}
	e = J
	k = 19480424
	s = K
	aO = K
an:
	cA = m.G1
	if cA == 2 {
		goto ao
	}
	am = K
ap:
	cH = m.G1
	if cH != 0 {
		goto aq
	}
	l = base.B2i32(e == 0)
ar:
	cI = m.G1
	if cI == 0 {
		goto as
	}
	aR = K
	N = s
	O = l
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
av:
	cL = m.G1
	aT = 0
	if base.B2i32(cL == aT)|base.B2i32(am == aT) != 0 {
		goto aw
	}
ax:
	cN = m.G1
	if cN == 0 {
		goto ay
	}
az:
	cO = m.G1
	if cO == 0 {
		goto aA
	}
	P = N
	Q = O
e:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	ao = k
aC:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(am == 1) != 0 {
		goto aD
	}
aE:
	cU = m.G1
	if cU == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c4 = m.G1
	if c4 == 1 {
		Z = g
		aa = J
		ab = c
		ac = 2
		goto b
	}
	h = a1
	goto D
am:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	cx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = cw
	k = cx
	s = cz
	aO = cy
	goto an
j:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aY
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a1 = 0
	goto i
ao:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	am = cG
	goto ap
aq:
	l = aO
	goto ar
as:
	if l != 0 {
		P = s
		Q = l
		goto e
	}
	if e&3 != 0 {
		P = s
		Q = l
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cJ&31 != 12 {
		P = s
		Q = l
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aQ = aP & -2
	aR = aQ
	N = aP
	O = aQ
	goto at
au:
	an = aR
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == an {
		goto az
	}
	aS = *(*int32)(unsafe.Add(a, uint32(an+52)))
	if aS != 0 {
		an = aS
		goto aG
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5019(m, O, k)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aX = k
		aY = N
		aZ = O
		a0 = 0
		goto j
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aU = e + 20
	if N&1 != 0 {
		goto aH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cP
aI:
	a1 = aV
	goto i
aH:
	aV = aU
	goto aI
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = cR
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5020(m, e, ao)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cT = m.G1
	if cT == aW {
		aX = ao
		aY = P
		aZ = Q
		a0 = aW
		goto j
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if h == 0 {
		o = c
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(h+8)))
	c6 = *(*int32)(unsafe.Add(a, _consts[41]))
	d1 = *(*int64)(unsafe.Add(a, uint32(c6+192)))
	S = base.B2i32(d0 == d1)
	goto F
G:
	if S == 0 {
		goto aJ
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	c8 = base.B2i32(T == 2)
	if T == 2 {
		Y = T
		goto c
	}
	ap = c8
	t = T
	goto H
aJ:
	*(*int64)(unsafe.Add(a, uint32(h+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 2
	Y = S
	goto c
I:
	u = 0
	da = m.G1
	if da == 2 {
		goto aK
	}
	f = t
	w = u
	a2 = u
	a3 = u
	y = 0
aL:
	dj = m.G1
	if dj == 2 {
		goto aM
	}
	aq = u
aN:
	dq = m.G1
	if dq == 0 {
		goto aO
	}
	as = u
	n = a2
	at = a3
aP:
	ds = m.G1
	if ds == 0 {
		goto aQ
	}
	a7 = as
	U = w
	V = n
	ad = y
aR:
	du = m.G1
	if du == 0 {
		goto aS
	}
aT:
	dv = m.G1
	a9 = 0
	if base.B2i32(dv == a9)|base.B2i32(aq == a9) != 0 {
		goto aU
	}
aV:
	dx = m.G1
	if dx == 0 {
		goto aW
	}
aX:
	dy = m.G1
	if dy == 0 {
		goto aY
	}
	W = U
	X = V
	ae = ad
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aq == 1) != 0 {
		goto aZ
	}
a0:
	dC = m.G1
	if dC == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dM = m.G1
	if dM == 1 {
		Z = g
		aa = ap
		ab = t
		ac = 3
		goto b
	}
	bi = bh
	goto J
aK:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 24
	de = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(v)))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(v)+12))
	di = *(*int32)(unsafe.Add(a, uint32(v)+20))
	f = df
	w = di
	a2 = dg
	a3 = dh
	y = d2
	goto aL
l:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bg
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = be
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 24
	bh = 0
	goto k
aM:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aq = dp
	goto aN
aO:
	dr = m.G0
	ar = dr - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	a4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a4
	as = a4
	n = base.B2i32(f == 0)
	at = ar
	goto aP
aQ:
	if n != 0 {
		W = w
		X = n
		ae = y
		goto f
	}
	if f&3 != 0 {
		W = w
		X = n
		ae = y
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if dt&31 != 12 {
		W = w
		X = n
		ae = y
		goto f
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(as+32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	a6 = a5 & -2
	a7 = a6
	U = a5
	V = a6
	ad = d3
	goto aR
aS:
	au = a7
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 19476224 {
		goto aX
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au+52)))
	if a8 != 0 {
		au = a8
		goto a2
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5019(m, V, 19476224)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		be = U
		bf = V
		bl = ad
		bg = 0
		goto l
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ba = f + 20
	if U&1 != 0 {
		goto a3
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = dz
a4:
	d4 = *(*int64)(unsafe.Add(a, uint32(bb)))
	m.G0 = at + 16
	if ad == d4 {
		goto a5
	}
	bc = 0
a6:
	bh = bc
	goto k
a3:
	bb = ba
	goto a4
a5:
	bc = 6
	goto a6
aZ:
	m.StepsLeft = b - 1
	Fn5020(m, f, 16782579)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dB = m.G1
	if dB == bd {
		be = W
		bf = X
		bl = ae
		bg = bd
		goto l
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if bi == 0 {
		Y = t
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if dO != 10 {
		o = g
		goto a
	}
	bj = g
	goto L
M:
	bk = Y
	goto N
O:
	m.StepsLeft = b
	return o
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bl, bm, bn, bo, bp, z, bq, br, bs, bt, A, B, q, C, bu int32
	var bv, bw, bx, by, bz, bA, r, bB, au, bC, bD, g, bE, ag, bF, bG int32
	var D, bH, ah, c, bI, E, bJ, bK, bL, bM, bN, F, bO, bP, bQ, bR int32
	var d, k, s, av, bS, bT, bU, bV, bW, bX, bY, ai, bZ, l, b0, b1 int32
	var aw, ax, ay, G, H, b2, aj, az, b3, aA, b4, b5, b6, aB, b7, aC int32
	var I, J, b8, b9, ak, ca, aD, cb, cc, aE, aF, aG, aH, cd, ce, cf int32
	var cg, ch, ci, K, cj, ck, cl, aI, aJ, cm, h, cn, co, L, cp, N int32
	var cq, cr, cs, ct, cu, O, cv, cw, cx, cy, e, n, t, aK, cz, cA int32
	var cB, cC, cD, cE, cF, al, cG, o, cH, cI, aL, aM, aN, P, Q, cJ int32
	var am, aO, cK, aP, cL, cM, cN, aQ, cO, aR, R, S, cP, cQ, an, cR int32
	var aS, cS, cT, aT, aU, aV, aW, cU, cV, cW, cX, cY, cZ, T, c0, c1 int32
	var c2, aX, c3, i, c4, c5, aY, aZ, U, c6, u, c7, c8, c9, da, db int32
	var v, dc, dd, de, df, f, w, a0, a1, dg, dh, di, dj, dk, dl, dm int32
	var ao, dn, do, ap, a2, aq, p, ar, dp, dq, a3, a4, a5, V, W, dr int32
	var as, a6, ds, a7, dt, du, dv, a8, dw, a9, ba, X, Y, dx, bb, dy int32
	var dz, bc, bd, be, dA, dB, dC, dD, dE, dF, x, dG, dH, dI, bf, dJ int32
	var bg, dK, bh, j, dL, bi, bj, dM, Z, aa, ab, ac, dN, dO, dP, dQ int32
	var dR, dS, ad, dT, dU, dV int32
	var dW, dX, dY, y, dZ, ae, d0, af, bk int64
	at = 0
	bl = m.G1
	if bl == 2 {
		goto l
	}
	A = l0
	B = l1
	q = l2
	C = at
m:
	bu = m.G1
	if bu == 2 {
		goto n
	}
	r = at
o:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(r == au) != 0 {
		goto p
	}
	g = B
q:
	bE = m.G1
	if bE != 0 {
		goto r
	}
	ag = base.B2i32(g == 0)
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	ah = ag
	c = g
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	h = C
w:
	cn = m.G1
	if cn == 0 {
		goto x
	}
	L = ah
y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(r == 2) != 0 {
		goto z
	}
	i = L
A:
	c4 = m.G1
	if c4 == 0 {
		goto B
	}
	U = i
C:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(r == 3) != 0 {
		goto D
	}
	bg = U
E:
	dK = m.G1
	if bg != 0 {
		goto F
	}
	bh = 1
G:
	if bh == 0 {
		bj = c
		goto H
	}
	j = c
a:
	dL = m.G1
	if dL != 0 {
		goto I
	}
	bi = 0
J:
	bj = bi
H:
	dM = m.G1
	if dM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	br = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = bq
	B = bt
	q = br
	C = bs
	goto m
b:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ac
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	m.StepsLeft = b
	return 0
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	r = bA
	goto o
p:
	m.StepsLeft = b - 1
	bC = Fn10631(m, A, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		Z = A
		aa = B
		ab = C
		ac = 0
		goto b
	}
	g = bC
	goto q
r:
	ag = A
	goto s
t:
	if ag != 0 {
		j = g
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bG != 10 {
		j = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bH = base.B2i32(D == 0)
	if D == 0 {
		j = D
		goto a
	}
	ah = bH
	c = D
	goto u
v:
	E = 0
	bJ = m.G1
	if bJ == 2 {
		goto L
	}
	d = c
	k = 19480360
	s = E
	av = E
M:
	bS = m.G1
	if bS == 2 {
		goto N
	}
	ai = E
O:
	bZ = m.G1
	if bZ != 0 {
		goto P
	}
	l = base.B2i32(d == 0)
Q:
	b0 = m.G1
	if b0 == 0 {
		goto R
	}
	ay = E
	G = s
	H = l
S:
	b2 = m.G1
	if b2 == 0 {
		goto T
	}
U:
	b3 = m.G1
	aA = 0
	if base.B2i32(b3 == aA)|base.B2i32(ai == aA) != 0 {
		goto V
	}
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	I = G
	J = H
c:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	ak = k
ab:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(ai == 1) != 0 {
		goto ac
	}
ad:
	cc = m.G1
	if cc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = 1
	cm = m.G1
	if cm == aJ {
		Z = ah
		aa = c
		ab = C
		ac = aJ
		goto b
	}
	h = aI
	goto w
L:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d = bO
	k = bP
	s = bR
	av = bQ
	goto M
g:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aF
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	aI = 0
	goto f
N:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ai = bY
	goto O
P:
	l = av
	goto Q
R:
	if l != 0 {
		I = s
		J = l
		goto c
	}
	if d&3 != 0 {
		I = s
		J = l
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&31 != 12 {
		I = s
		J = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ax = aw & -2
	ay = ax
	G = aw
	H = ax
	goto S
T:
	aj = ay
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aj {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if az != 0 {
		aj = az
		goto af
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5019(m, H, k)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		aE = k
		aF = G
		aG = H
		aH = 0
		goto g
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	aB = d + 20
	if G&1 != 0 {
		goto ag
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = b7
ah:
	aI = aC
	goto f
ag:
	aC = aB
	goto ah
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = b9
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5020(m, d, ak)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cb = m.G1
	if cb == aD {
		aE = ak
		aF = I
		aG = J
		aH = aD
		goto g
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	co = *(*int32)(unsafe.Add(a, uint32(h+8)))
	L = co
	goto y
z:
	N = 0
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	e = L
	n = 19480424
	t = N
	aK = N
aj:
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	al = N
al:
	cG = m.G1
	if cG != 0 {
		goto am
	}
	o = base.B2i32(e == 0)
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	aN = N
	P = t
	Q = o
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	cK = m.G1
	aP = 0
	if base.B2i32(cK == aP)|base.B2i32(al == aP) != 0 {
		goto as
	}
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
av:
	cN = m.G1
	if cN == 0 {
		goto aw
	}
	R = P
	S = Q
d:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	an = n
ay:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(al == 1) != 0 {
		goto az
	}
aA:
	cT = m.G1
	if cT == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		Z = L
		aa = c
		ab = h
		ac = 2
		goto b
	}
	i = aX
	goto A
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e = cv
	n = cw
	t = cy
	aK = cx
	goto aj
i:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aW
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aU
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	aX = 0
	goto h
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	al = cF
	goto al
am:
	o = aK
	goto an
ao:
	if o != 0 {
		R = t
		S = o
		goto d
	}
	if e&3 != 0 {
		R = t
		S = o
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if cI&31 != 12 {
		R = t
		S = o
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aM = aL & -2
	aN = aM
	P = aL
	Q = aM
	goto ap
aq:
	am = aN
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == am {
		goto av
	}
	aO = *(*int32)(unsafe.Add(a, uint32(am+52)))
	if aO != 0 {
		am = aO
		goto aC
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5019(m, Q, n)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aT = n
		aU = P
		aV = Q
		aW = 0
		goto i
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aQ = e + 20
	if P&1 != 0 {
		goto aD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cO
aE:
	aX = aR
	goto h
aD:
	aR = aQ
	goto aE
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	an = cQ
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5020(m, e, an)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cS = m.G1
	if cS == aS {
		aT = an
		aU = R
		aV = S
		aW = aS
		goto i
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if i != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	j = c
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aZ == 2 {
		j = c
		goto a
	}
	U = aZ
	goto C
aF:
	dW = *(*int64)(unsafe.Add(a, uint32(i+8)))
	c5 = *(*int32)(unsafe.Add(a, _consts[41]))
	dX = *(*int64)(unsafe.Add(a, uint32(c5+192)))
	if dW == dX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	aY = i + 8
	*(*int64)(unsafe.Add(a, uint32(aY))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 2
	j = aY
	goto a
D:
	u = 0
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	f = U
	w = u
	a0 = u
	a1 = u
	y = 0
aI:
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	ao = u
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	aq = u
	p = a0
	ar = a1
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	a5 = aq
	V = w
	W = p
	ae = y
aO:
	dr = m.G1
	if dr == 0 {
		goto aP
	}
aQ:
	ds = m.G1
	a7 = 0
	if base.B2i32(ds == a7)|base.B2i32(ao == a7) != 0 {
		goto aR
	}
aS:
	du = m.G1
	if du == 0 {
		goto aT
	}
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	X = V
	Y = W
	af = ae
e:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ao == 1) != 0 {
		goto aW
	}
aX:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		Z = U
		aa = c
		ab = h
		ac = 3
		goto b
	}
	bg = bf
	goto E
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(v)+12))
	df = *(*int32)(unsafe.Add(a, uint32(v)+20))
	f = dc
	w = df
	a0 = dd
	a1 = de
	y = dY
	goto aI
k:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = be
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bc
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 24
	bf = 0
	goto j
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ao = dm
	goto aK
aL:
	do = m.G0
	ap = do - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	a2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a2
	aq = a2
	p = base.B2i32(f == 0)
	ar = ap
	goto aM
aN:
	if p != 0 {
		X = w
		Y = p
		af = y
		goto e
	}
	if f&3 != 0 {
		X = w
		Y = p
		af = y
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if dq&31 != 12 {
		X = w
		Y = p
		af = y
		goto e
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(aq+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	a4 = a3 & -2
	a5 = a4
	V = a3
	W = a4
	ae = dZ
	goto aO
aP:
	as = a5
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 19476224 {
		goto aU
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if a6 != 0 {
		as = a6
		goto aZ
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5019(m, W, 19476224)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		bc = V
		bd = W
		bk = ae
		be = 0
		goto k
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	a8 = f + 20
	if V&1 != 0 {
		goto a0
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dw
a1:
	d0 = *(*int64)(unsafe.Add(a, uint32(a9)))
	m.G0 = ar + 16
	if ae == d0 {
		goto a2
	}
	ba = 0
a3:
	bf = ba
	goto j
a0:
	a9 = a8
	goto a1
a2:
	ba = 6
	goto a3
aW:
	m.StepsLeft = b - 1
	Fn5020(m, f, 16782579)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dy = m.G1
	if dy == bb {
		bc = X
		bd = Y
		bk = af
		be = bb
		goto k
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bh = dK
	goto G
I:
	bi = j
	goto J
K:
	m.StepsLeft = b
	return bj
}
func Fn10814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ai, aj, ak, al, am, n, an, ao, ap, c, e, H, aq, ar, as int32
	var at, au, av, aw, o, ax, ay, p, h, az, q, r, s, I, t, u int32
	var aA, J, K, aB, aC, i, L, aD, v, N, d, w, aE, aF, aG, O int32
	var aH, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var P, aW, aX, Q, aY, aZ, a0, a1, a2, a3, R, a4, a5, a6, a7, a8 int32
	var S, a9, x, ba, T, bb, U, V, y, z, bc, A, bd, be, bf, bg int32
	var bh, f, bi, bj, bk, bl, bm, B, k, C, W, X, bn, bo, bp, bq int32
	var br, bs, bt, Y, bu, bv, D, E, l, bw, Z, bx, by, aa, bz, bA int32
	var ab, bB, bC, bD, bE, bF, bG, g, bH, bI, bJ, ac, ad, bK, ae, bL int32
	var af, ag, ah, bM, bN, bO, bP, bQ, bR, F, bS, bT, bU int32
	G = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	c = l0
	e = l2
	H = G
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	o = G
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	N = l1
	d = e
	w = H
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
n:
	aG = m.G1
	O = 0
	if base.B2i32(aG == O)|base.B2i32(o == O) != 0 {
		goto o
	}
	x = d
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	V = c
r:
	y = V
	z = x
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	ae = y
u:
	bL = m.G1
	if bL == 0 {
		goto v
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
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = an
	e = ao
	H = ap
	goto h
b:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ah
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = w
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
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
	o = aw
	goto j
k:
	if e&1 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ay = Fn9892(m, e)
	a = m.M
	b = m.StepsLeft
	p = ay
x:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h&1 == 0 {
		goto y
	}
	if h&1024 != 0 {
		goto c
	}
	m.StepsLeft = b
	return 10
w:
	p = e<<8 | 14
	goto x
c:
	L = 4
	aD = *(*int32)(unsafe.Add(a, uint32(c+L)))
	v = *(*int32)(unsafe.Add(a, uint32(aD-L)))
	if v == 2 {
		goto z
	}
	N = base.B2i32(v == 0)
	d = v
	w = p
	goto l
A:
	q = 10
	r = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if r == 0 {
		i = q
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s <= 0 {
		i = q
		goto a
	}
	I = s
	t = r + 8
	u = 0 - s<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if aA == p {
		goto C
	}
	J = 4
	K = I - 1
	if K != 0 {
		I = K
		t = t + J
		u = u + J
		goto B
	}
	i = q
a:
	m.StepsLeft = b
	return i
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if az&64 == 0 {
		goto A
	}
	goto c
C:
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(u+aB)))
	i = aC
	goto a
z:
	m.StepsLeft = b
	return 10
m:
	if N != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 == 8 {
		y = c
		z = d
		goto s
	}
d:
	goto n
o:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	j = d
E:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto F
	}
	P = 0
G:
	if base.B2i32(aO == 0)|base.B2i32(P == 0) != 0 {
		goto H
	}
	Q = j
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G1
	if a9 == 1 {
		af = c
		ag = d
		ah = 0
		goto b
	}
	x = S
	goto p
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	j = aN
	goto E
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + R
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = j
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + R
	S = 0
	goto e
F:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	P = aV
	goto G
H:
	m.StepsLeft = b - 1
	aW = Fn7561(m, j, 8, 16858603, 3409)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	Q = aW
	goto I
J:
	S = Q
	goto e
q:
	T = 4
	bb = *(*int32)(unsafe.Add(a, uint32(c+T)))
	U = bb - T
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	V = U
	goto r
t:
	A = 0
	bd = m.G1
	if bd == 2 {
		goto L
	}
	B = z
	k = w
	C = 10
	W = A
	X = A
M:
	bn = m.G1
	if bn == 2 {
		goto N
	}
	Y = A
O:
	bu = m.G1
	if bu == 0 {
		goto P
	}
	E = W
	l = X
Q:
	bw = m.G1
	Z = 0
	if base.B2i32(bw == Z)|base.B2i32(Y == Z) != 0 {
		goto R
	}
	aa = k
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = 1
	bK = m.G1
	if bK == ad {
		af = y
		ag = z
		ah = ad
		goto b
	}
	ae = ac
	goto u
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = bi
	k = bj
	C = bk
	W = bm
	X = bl
	goto M
U:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ac = 0
	goto f
N:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	Y = bt
	goto O
P:
	bv = m.G0
	D = bv - 16
	m.G0 = D
	E = D + 12
	l = D
	goto Q
R:
	m.StepsLeft = b - 1
	bx = Fn5913(m, B, k, E)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto U
	}
	aa = bx
	goto S
T:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 16
	if aa != 0 {
		goto V
	}
	ab = C
W:
	ac = ab
	goto f
V:
	ab = bA
	goto W
v:
	m.StepsLeft = b
	return ae
}
func Fn11110(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aL, aM, aN, aO, aP, i, aQ, aR, aS, aT, aU, o, Y, Z, p int32
	var aa, aV, aW, aX, aY, aZ, a0, a1, j, a2, a3, K, ab, ac, a4, a5 int32
	var ad, ae, a6, q, r, s, a7, af, a8, a9, ba, bb, bc, t, bd, be int32
	var bf, bg, u, L, N, O, bh, bi, bj, bk, bl, bm, bn, bo, ag, bp int32
	var bq, ah, br, bs, bt, bu, bv, bw, bx, v, by, bz, bA, ai, bB, d int32
	var bC, w, bD, bE, bF, bG, bH, x, bI, bJ, bK, bL, c, f, k, aj int32
	var bM, bN, bO, bP, bQ, bR, bS, P, bT, g, bU, bV, ak, al, am, y int32
	var z, bW, Q, an, bX, ao, bY, bZ, b0, ap, b1, aq, A, B, b2, b3 int32
	var R, b4, ar, b5, b6, as, at, au, av, b7, b8, b9, ca, cb, cc, C int32
	var cd, ce, cf, aw, ax, cg, e, ch, ay, az, aA, aB, ci, S, aC, D int32
	var cj, ck, cl, aD, cm, cn, co, cp, cq, T, cr, cs, ct, U, E, aE int32
	var cu, cv, cw, cx, cy, cz, cA, V, cB, cC, aF, cD, cE, F, W, cF int32
	var aG, aH, cG, cH, l, cI, aI, cJ, cK, aJ, aK, cL, cM, cN, cO, cP int32
	var cQ, X, cR, cS, cT, cU, cV, G, H, I, J, cW, cX, cY, cZ, c0 int32
	var c1, n, c2, c3, c4 int32
	h = 0
	aL = m.G1
	if aL == 2 {
		goto i
	}
	o = l0
	Y = h
	Z = h
	p = h
	aa = h
j:
	aV = m.G1
	if aV == 2 {
		goto k
	}
	j = h
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	q = Y
	r = Z
	s = aa
n:
	a7 = m.G1
	af = 0
	if base.B2i32(a7 == af)|base.B2i32(j == af) != 0 {
		goto o
	}
	d = o
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	e = q
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	D = p
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 3) != 0 {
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
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = aQ
	Y = aU
	Z = aR
	p = aS
	aa = aT
	goto j
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = J
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	m.StepsLeft = b
	return 0
k:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	j = a1
	goto l
m:
	a3 = m.G0
	K = a3 - 16
	m.G0 = K
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	if ab != 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ac
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	ad = a5
A:
	ae = ad + 328
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = ae
	r = K
	s = a6
	goto n
z:
	ad = ab
	goto A
o:
	a8 = m.G1
	if a8 == 2 {
		goto B
	}
	u = s
	L = o
	N = 264
	O = 19481040
C:
	bh = m.G1
	bi = m.G1
	if bi == 2 {
		goto D
	}
	ag = 0
E:
	if base.B2i32(bh == 0)|base.B2i32(ag == 0) != 0 {
		goto F
	}
	ah = u
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		G = o
		H = q
		I = p
		J = 0
		goto a
	}
	d = ai
	goto p
B:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bd
	L = be
	N = bf
	O = bg
	goto C
I:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	ai = 0
	goto c
D:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ag = bo
	goto E
F:
	m.StepsLeft = b - 1
	bp = Fn5553(m, u, L, N, O)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto I
	}
	ah = bp
	goto G
H:
	ai = ah
	goto c
q:
	w = 0
	bD = m.G1
	if bD == 2 {
		goto J
	}
	c = d
	f = 19481040
	k = w
	aj = w
K:
	bM = m.G1
	if bM == 2 {
		goto L
	}
	P = w
M:
	bT = m.G1
	if bT != 0 {
		goto N
	}
	g = base.B2i32(c == 0)
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	am = w
	y = k
	z = g
Q:
	bW = m.G1
	if bW == 0 {
		goto R
	}
S:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(P == ao) != 0 {
		goto T
	}
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	A = y
	B = z
b:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	R = f
Z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
ab:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	cg = m.G1
	if cg == ax {
		G = d
		H = q
		I = p
		J = ax
		goto a
	}
	e = aw
	goto r
J:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = bI
	f = bJ
	k = bL
	aj = bK
	goto K
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = av
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aw = 0
	goto d
L:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	P = bS
	goto M
N:
	g = aj
	goto O
P:
	if g != 0 {
		A = k
		B = g
		goto b
	}
	if c&3 != 0 {
		A = k
		B = g
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV&31 != 12 {
		A = k
		B = g
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	al = ak & -2
	am = al
	y = ak
	z = al
	goto Q
R:
	Q = am
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == Q {
		goto W
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5019(m, z, f)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		as = f
		at = y
		au = z
		av = 0
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ap = c + 20
	if y&1 != 0 {
		goto ae
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = b1
af:
	aw = aq
	goto d
ae:
	aq = ap
	goto af
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = b3
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5020(m, c, R)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b5 = m.G1
	if b5 == ar {
		as = R
		at = A
		au = B
		av = ar
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = *(*int32)(unsafe.Add(a, _consts[42]))
	if ay != 0 {
		S = ay
		goto f
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if aB == az {
		S = az
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	S = ci
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	aC = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aC
	D = aC
	goto t
u:
	m.StepsLeft = b - 1
	Fn11109(m, e, d, D)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = d
		H = e
		I = D
		J = 2
		goto a
	}
	goto v
w:
	aD = 0
	cm = m.G1
	if cm == 2 {
		goto ag
	}
	U = e
	E = s
	aE = aD
ah:
	cu = m.G1
	if cu == 2 {
		goto ai
	}
	V = aD
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	F = U
	W = aE
al:
	cF = m.G1
	aG = 0
	if base.B2i32(cF == aG)|base.B2i32(V == aG) != 0 {
		goto am
	}
	l = E
an:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
g:
	cU = m.G1
	if cU == 1 {
		G = d
		H = e
		I = D
		J = 3
		goto a
	}
	goto x
ag:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 12
	cq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	cs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cr
	E = ct
	aE = cs
	goto ah
h:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = F
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	goto g
ai:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	V = cA
	goto aj
ak:
	cC = *(*int32)(unsafe.Add(a, _consts[74]))
	aF = 24
	cD = *(*int32)(unsafe.Add(a, uint32(U+aF)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+aF)))
	F = cE
	W = cC
	goto al
am:
	aH = 0
	m.StepsLeft = b - 1
	cG = Fn5551(m, E, W, aH, 19357652)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aJ = E
		aK = aH
		goto h
	}
	l = cG
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5557(m, l)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cJ = m.G1
	if cJ == aI {
		aJ = l
		aK = aI
		goto h
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = l
	*(*int32)(unsafe.Add(a, uint32(l+20))) = F
	goto g
y:
	m.G0 = r + 16
	m.StepsLeft = b
	return d
}
func Fn11301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, J, K, L, N, O, b, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, g, v, c, h, w, x, y, z, A, B, C int32
	var D, E, F, ad, ae, af, ag, ah, ai, aj, G, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, i, j, k, l, n, o, p, q int32
	var r, s, t, u, ax, H, ay, az, I, aA, aB, aC, aD, aE, aF, aG int32
	var d, aH, aI, aJ int32
	e = 0
	J = m.G1
	if J == 2 {
		goto a
	}
	g = l0
	v = l1
	c = l2
	h = l3
	w = e
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
b:
	ad = m.G1
	if ad == 2 {
		goto c
	}
	G = e
d:
	ak = m.G1
	if ak == 0 {
		goto e
	}
	i = v
	j = c
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = C
	s = D
	t = E
	u = F
f:
	ax = m.G1
	H = 0
	if base.B2i32(ax == H)|base.B2i32(G == H) != 0 {
		goto g
	}
	I = g
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 56
	O = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g = P
	v = Q
	c = R
	h = S
	w = ac
	x = T
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	F = ab
	goto b
j:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 56
	m.StepsLeft = f
	return 0
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = aj
	goto d
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	an = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+24)))
	as = *(*int32)(unsafe.Add(a, uint32(c+28)))
	at = *(*int32)(unsafe.Add(a, uint32(c+32)))
	au = *(*int32)(unsafe.Add(a, uint32(c+36)))
	av = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+44)))
	i = al
	j = aw
	k = av
	l = am
	n = an
	o = ao
	p = ap
	q = aq
	r = ar
	s = as
	t = at
	u = au
	goto f
g:
	m.StepsLeft = f - 1
	ay = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, k, j)
	a = m.M
	f = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto j
	}
	I = ay
	goto h
i:
	m.StepsLeft = f
	return I
}
func Fn11326(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, b, f, H, g, ad int32
	var ae, af, ag, ah, ai, aj, h, ak, e, al, am, I, J, D, q, r int32
	var an, s, E, F, ao, K, ap, aq, L, ar, N, as, G, O, at, i int32
	var j, k, au, P, av, aw, Q, ax, d, ay, az, aA, aB, R, aC, S int32
	var T, t, l, aD, n, u, v, w, aE, aF, aG, x, y, z, A, B int32
	var aH, aI, aJ, aK, aL, aM, C, aN, aO, aP int32
	o = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	f = o
	H = o
	g = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	h = o
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	D = f
	q = e
	r = g
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	F = D
m:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(h == K) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	L = F
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	i = L
	j = q
	k = r
s:
	au = m.G1
	if i != 0 {
		goto t
	}
	P = 1
u:
	if P == 0 {
		t = b
		l = i
		goto b
	}
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = i
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
y:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	S = b
	T = d
C:
	t = S
	l = T
b:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	n = t
	u = l
	v = j
	w = k
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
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
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = Z
	f = ac
	H = aa
	g = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = B
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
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
	h = aj
	goto g
h:
	e = H
	goto i
j:
	if e != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	if b&3 != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&31 != 12 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	J = I & -2
	D = J
	q = J
	r = I
	goto k
l:
	s = D
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 19482744 {
		L = s
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto H
	}
	F = E
	goto m
n:
	m.StepsLeft = c - 1
	Fn5019(m, q, 19482744)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		x = b
		y = F
		z = q
		A = r
		B = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = b + 20
	if r&1 == 0 {
		goto I
	}
	G = N
J:
	O = G + 4
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	i = at
	j = G
	k = O
	goto s
I:
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	G = as
	goto J
t:
	P = au
	goto u
v:
	m.StepsLeft = c - 1
	aw = Fn11327(m, b)
	a = m.M
	c = m.StepsLeft
	Q = 1
	ax = m.G1
	if ax == Q {
		x = b
		y = i
		z = j
		A = k
		B = Q
		goto a
	}
	d = aw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		t = b
		l = d
		goto b
	}
	if d&3 != 0 {
		t = b
		l = d
		goto b
	}
	goto y
z:
	m.StepsLeft = c - 1
	Fn5546(m, b, d)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		x = b
		y = d
		z = j
		A = k
		B = 2
		goto a
	}
	goto A
B:
	R = j + 4
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	S = R
	T = aC
	goto C
D:
	m.StepsLeft = c
	return l
E:
	m.StepsLeft = c - 1
	Fn5020(m, n, 16891641)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		x = n
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11329(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, b, f, H, g, ad int32
	var ae, af, ag, ah, ai, aj, h, ak, e, al, am, I, J, D, q, r int32
	var an, s, E, F, ao, K, ap, aq, L, ar, N, as, G, O, at, i int32
	var j, k, au, P, av, aw, Q, ax, d, ay, az, aA, aB, R, aC, S int32
	var T, t, l, aD, n, u, v, w, aE, aF, aG, x, y, z, A, B int32
	var aH, aI, aJ, aK, aL, aM, C, aN, aO, aP int32
	o = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	f = o
	H = o
	g = o
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	h = o
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	D = f
	q = e
	r = g
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	F = D
m:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(h == K) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	L = F
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	i = L
	j = q
	k = r
s:
	au = m.G1
	if i != 0 {
		goto t
	}
	P = 1
u:
	if P == 0 {
		t = b
		l = i
		goto b
	}
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	d = i
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
y:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	S = b
	T = d
C:
	t = S
	l = T
b:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	n = t
	u = l
	v = j
	w = k
c:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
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
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = Z
	f = ac
	H = aa
	g = ab
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = B
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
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
	h = aj
	goto g
h:
	e = H
	goto i
j:
	if e != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	if b&3 != 0 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&31 != 12 {
		n = b
		u = f
		v = e
		w = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	J = I & -2
	D = J
	q = J
	r = I
	goto k
l:
	s = D
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 19482744 {
		L = s
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto H
	}
	F = E
	goto m
n:
	m.StepsLeft = c - 1
	Fn5019(m, q, 19482744)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		x = b
		y = F
		z = q
		A = r
		B = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = b + 20
	if r&1 == 0 {
		goto I
	}
	G = N
J:
	O = G + 8
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	i = at
	j = G
	k = O
	goto s
I:
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	G = as
	goto J
t:
	P = au
	goto u
v:
	m.StepsLeft = c - 1
	aw = Fn11330(m, b)
	a = m.M
	c = m.StepsLeft
	Q = 1
	ax = m.G1
	if ax == Q {
		x = b
		y = i
		z = j
		A = k
		B = Q
		goto a
	}
	d = aw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		t = b
		l = d
		goto b
	}
	if d&3 != 0 {
		t = b
		l = d
		goto b
	}
	goto y
z:
	m.StepsLeft = c - 1
	Fn5546(m, b, d)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		x = b
		y = d
		z = j
		A = k
		B = 2
		goto a
	}
	goto A
B:
	R = j + 8
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	S = R
	T = aC
	goto C
D:
	m.StepsLeft = c
	return l
E:
	m.StepsLeft = c - 1
	Fn5020(m, n, 16891641)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		x = n
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, s, t, W int32
	var X, Y, Z, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, u, aa, c int32
	var k, e, v, aN, ab, K, aO, aP, f, aQ, L, aR, aS, g, aT, ac int32
	var aU, h, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, ad, ae, af int32
	var N, w, a5, a6, a7, a8, a9, ba, bb, x, bc, bd, ag, be, bf, n int32
	var y, z, bg, ah, bh, ai, bi, bj, O, bk, A, bl, aj, B, bm, bn int32
	var ak, bo, o, bp, al, am, P, Q, bq, br, bs, an, bt, ao, bu, R int32
	var S, T, U, bv, bw, bx, by, bz, bA, p, bB, bC, bD, ap, aq, bE int32
	var V, bF, q, bG, C, bH, ar, bI, bJ, D, bK, bL, bM, bN, bO, as int32
	var bP, E, bQ, F, G, H, I, J, bR, bS, bT, bU, bV, bW, i, bX int32
	var bY, bZ int32
	r = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	s = l0
	t = l1
	W = l2
	X = r
	Y = r
	Z = r
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	j = r
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	c = W
	k = X
	e = Y
	v = Z
j:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(j == ab) != 0 {
		goto k
	}
	f = t
l:
	aQ = m.G1
	if aQ != 0 {
		goto m
	}
	L = base.B2i32(f < 0)
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	g = L
p:
	aT = m.G1
	if g != 0 {
		goto q
	}
	ac = 1
r:
	if ac != 0 {
		goto s
	}
	q = e
t:
	bG = m.G1
	if bG != 0 {
		goto u
	}
	C = c + 4
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	D = f
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	as = q
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
D:
	E = as
b:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = ay
	t = aD
	W = az
	X = aA
	Y = aB
	Z = aC
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto h
i:
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	c = u
	k = u + 12
	e = 2
	v = aa
	goto j
k:
	K = 1
	m.StepsLeft = b - 1
	aO = Fn11338(m, v, s, t, K, K, k)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == K {
		F = s
		G = t
		H = k
		I = e
		J = 0
		goto a
	}
	f = aO
	goto l
m:
	L = s
	goto n
o:
	if L != 0 {
		E = e
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = aS
	goto p
q:
	ac = aT
	goto r
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	V = e
G:
	bF = m.G1
	if bF == 0 {
		E = V
		goto b
	}
	q = V
	goto t
F:
	h = 0
	aV = m.G1
	if aV == 2 {
		goto H
	}
	ad = h
	ae = h
	af = h
	N = h
	w = h
I:
	a5 = m.G1
	if a5 == 2 {
		goto J
	}
	x = h
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = ad
	y = ae
	z = af
M:
	bg = m.G1
	if y != 0 {
		goto N
	}
	ah = 1
O:
	if ah != 0 {
		goto P
	}
	A = n
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	B = y
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	o = A
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	P = B
	Q = w
W:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	an = N
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
aa:
	ao = o
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	bE = m.G1
	if bE == aq {
		F = g
		G = f
		H = k
		I = e
		J = aq
		goto a
	}
	V = ap
	goto G
H:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = a0
	ae = a4
	af = a1
	N = a3
	w = a2
	goto I
c:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	ap = 0
	goto d
J:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	x = bb
	goto K
L:
	bd = m.G0
	ag = bd - 16
	m.G0 = ag
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bf = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	n = be
	y = base.B2i32(bf == 0)
	z = ag
	goto M
N:
	ah = bg
	goto O
P:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(x == ai) != 0 {
		goto ad
	}
	O = n
ae:
	bk = m.G1
	if bk == 0 {
		ao = O
		goto ab
	}
	A = O
	goto Q
ad:
	m.StepsLeft = b - 1
	bi = Fn5542(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		R = n
		S = y
		T = w
		U = 0
		goto c
	}
	O = bi
	goto ae
R:
	m.StepsLeft = b - 1
	aj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	B = aj
	goto S
T:
	m.StepsLeft = b - 1
	bn = Fn5541(m, B, A, 7, 24)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bo = m.G1
	if bo == ak {
		R = A
		S = B
		T = w
		U = ak
		goto c
	}
	o = bn
	goto U
V:
	al = o + 20
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = o + 12
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	P = al
	Q = am
	goto W
X:
	m.StepsLeft = b - 1
	br = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		R = o
		S = P
		T = Q
		U = 2
		goto c
	}
	an = br
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	goto aa
ac:
	m.G0 = z + 16
	ap = ao
	goto d
u:
	C = k
	goto v
w:
	ar = 0
	m.StepsLeft = b - 1
	bI = Fn11325(m, v, f, g, C, ar, ar)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = g
		G = f
		H = C
		I = q
		J = 2
		goto a
	}
	D = bI
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bL != 0 {
		E = q
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	bN = Fn11327(m, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		F = g
		G = D
		H = C
		I = q
		J = 3
		goto a
	}
	as = bN
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto D
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return E
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, s, t, W int32
	var X, Y, Z, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, u, aa, c int32
	var k, e, v, aN, ab, K, aO, aP, f, aQ, L, aR, aS, g, aT, ac int32
	var aU, h, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, ad, ae, af int32
	var N, w, a5, a6, a7, a8, a9, ba, bb, x, bc, bd, ag, be, bf, n int32
	var y, z, bg, ah, bh, ai, bi, bj, O, bk, A, bl, aj, B, bm, bn int32
	var ak, bo, o, bp, al, am, P, Q, bq, br, bs, an, bt, ao, bu, R int32
	var S, T, U, bv, bw, bx, by, bz, bA, p, bB, bC, bD, ap, aq, bE int32
	var V, bF, q, bG, C, bH, ar, bI, bJ, D, bK, bL, bM, bN, bO, as int32
	var bP, E, bQ, F, G, H, I, J, bR, bS, bT, bU, bV, bW, i, bX int32
	var bY, bZ int32
	r = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	s = l0
	t = l1
	W = l2
	X = r
	Y = r
	Z = r
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	j = r
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	c = W
	k = X
	e = Y
	v = Z
j:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(j == ab) != 0 {
		goto k
	}
	f = t
l:
	aQ = m.G1
	if aQ != 0 {
		goto m
	}
	L = base.B2i32(f < 0)
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	g = L
p:
	aT = m.G1
	if g != 0 {
		goto q
	}
	ac = 1
r:
	if ac != 0 {
		goto s
	}
	q = e
t:
	bG = m.G1
	if bG != 0 {
		goto u
	}
	C = c + 4
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	D = f
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	as = q
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
D:
	E = as
b:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = ay
	t = aD
	W = az
	X = aA
	Y = aB
	Z = aC
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto h
i:
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	c = u
	k = u + 12
	e = 2
	v = aa
	goto j
k:
	K = 1
	m.StepsLeft = b - 1
	aO = Fn11338(m, v, s, t, K, K, k)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == K {
		F = s
		G = t
		H = k
		I = e
		J = 0
		goto a
	}
	f = aO
	goto l
m:
	L = s
	goto n
o:
	if L != 0 {
		E = e
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = aS
	goto p
q:
	ac = aT
	goto r
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	V = e
G:
	bF = m.G1
	if bF == 0 {
		E = V
		goto b
	}
	q = V
	goto t
F:
	h = 0
	aV = m.G1
	if aV == 2 {
		goto H
	}
	ad = h
	ae = h
	af = h
	N = h
	w = h
I:
	a5 = m.G1
	if a5 == 2 {
		goto J
	}
	x = h
K:
	bc = m.G1
	if bc == 0 {
		goto L
	}
	n = ad
	y = ae
	z = af
M:
	bg = m.G1
	if y != 0 {
		goto N
	}
	ah = 1
O:
	if ah != 0 {
		goto P
	}
	A = n
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	B = y
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	o = A
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	P = B
	Q = w
W:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	an = N
Y:
	bt = m.G1
	if bt == 0 {
		goto Z
	}
aa:
	ao = o
ab:
	bu = m.G1
	if bu == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	bE = m.G1
	if bE == aq {
		F = g
		G = f
		H = k
		I = e
		J = aq
		goto a
	}
	V = ap
	goto G
H:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = a0
	ae = a4
	af = a1
	N = a3
	w = a2
	goto I
c:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
	ap = 0
	goto d
J:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	x = bb
	goto K
L:
	bd = m.G0
	ag = bd - 16
	m.G0 = ag
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bf = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	n = be
	y = base.B2i32(bf == 0)
	z = ag
	goto M
N:
	ah = bg
	goto O
P:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(x == ai) != 0 {
		goto ad
	}
	O = n
ae:
	bk = m.G1
	if bk == 0 {
		ao = O
		goto ab
	}
	A = O
	goto Q
ad:
	m.StepsLeft = b - 1
	bi = Fn5542(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		R = n
		S = y
		T = w
		U = 0
		goto c
	}
	O = bi
	goto ae
R:
	m.StepsLeft = b - 1
	aj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aj
	B = aj
	goto S
T:
	m.StepsLeft = b - 1
	bn = Fn5541(m, B, A, 7, 24)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bo = m.G1
	if bo == ak {
		R = A
		S = B
		T = w
		U = ak
		goto c
	}
	o = bn
	goto U
V:
	al = o + 20
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = o + 12
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	P = al
	Q = am
	goto W
X:
	m.StepsLeft = b - 1
	br = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		R = o
		S = P
		T = Q
		U = 2
		goto c
	}
	an = br
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	goto aa
ac:
	m.G0 = z + 16
	ap = ao
	goto d
u:
	C = k
	goto v
w:
	ar = 0
	m.StepsLeft = b - 1
	bI = Fn11325(m, v, f, g, C, ar, ar)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = g
		G = f
		H = C
		I = q
		J = 2
		goto a
	}
	D = bI
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bL != 0 {
		E = q
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	bN = Fn11330(m, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		F = g
		G = D
		H = C
		I = q
		J = 3
		goto a
	}
	as = bN
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	goto D
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return E
}
func Fn11445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ak, al, am, an, ao, j, ap, aq, ar, as, at, k, c, L, N int32
	var B, au, av, aw, ax, ay, az, aA, g, aB, aC, C, O, D, s, aD int32
	var P, t, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, e, h, l, Q int32
	var aN, aO, aP, aQ, aR, aS, aT, E, aU, i, aV, aW, R, S, T, v int32
	var w, aX, F, U, aY, V, aZ, a0, a1, W, a2, X, x, y, a3, a4 int32
	var G, a5, Y, a6, a7, Z, aa, ab, ac, a8, a9, ba, bb, bc, bd, z int32
	var be, bf, bg, ad, bh, f, bi, bj, ae, bk, af, bl, A, bm, bn, bo int32
	var H, ag, I, ah, J, bp, bq, br, d, bs, bt, bu, ai, bv, aj, bw int32
	var bx, K, by, bz, bA, n, o, p, bB, bC, bD, bE, bF, bG, q, bH int32
	var bI, bJ int32
	r = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = l0
	c = l1
	L = r
	N = r
	B = r
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	g = r
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	D = L
	s = N
k:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(g == P) != 0 {
		goto l
	}
	f = B
m:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	af = k
o:
	bl = m.G1
	if bl != 0 {
		goto p
	}
	A = base.B2i32(c == 2)
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	J = A
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	d = J
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
y:
	ai = d
z:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	aj = ai
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	K = aj
D:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = ap
	c = at
	L = aq
	N = ar
	B = as
	goto g
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	m.StepsLeft = b
	return 0
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = aA
	goto i
j:
	aC = m.G0
	C = aC - 16
	m.G0 = C
	O = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = O
	D = C
	s = O
	goto k
l:
	t = 0
	aE = m.G1
	if aE == 2 {
		goto H
	}
	e = k
	h = 19481040
	l = t
	Q = t
I:
	aN = m.G1
	if aN == 2 {
		goto J
	}
	E = t
K:
	aU = m.G1
	if aU != 0 {
		goto L
	}
	i = base.B2i32(e == 0)
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
	T = t
	v = l
	w = i
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
Q:
	aY = m.G1
	V = 0
	if base.B2i32(aY == V)|base.B2i32(E == V) != 0 {
		goto R
	}
S:
	a0 = m.G1
	if a0 == 0 {
		goto T
	}
U:
	a1 = m.G1
	if a1 == 0 {
		goto V
	}
	x = v
	y = w
b:
	a3 = m.G1
	if a3 == 0 {
		goto W
	}
	G = h
X:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(E == 1) != 0 {
		goto Y
	}
Z:
	a7 = m.G1
	if a7 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		n = k
		o = B
		p = 0
		goto a
	}
	f = ad
	goto m
H:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e = aJ
	h = aK
	l = aM
	Q = aL
	goto I
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ac
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ad = 0
	goto d
J:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	E = aT
	goto K
L:
	i = Q
	goto M
N:
	if i != 0 {
		x = l
		y = i
		goto b
	}
	if e&3 != 0 {
		x = l
		y = i
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&31 != 12 {
		x = l
		y = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+16)))
	S = R & -2
	T = S
	v = R
	w = S
	goto O
P:
	F = T
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == F {
		goto U
	}
	U = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if U != 0 {
		F = U
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5019(m, w, h)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Z = h
		aa = v
		ab = w
		ac = 0
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	W = e + 20
	if v&1 != 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a2
ad:
	ad = X
	goto d
ac:
	X = W
	goto ad
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	G = a4
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5020(m, e, G)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		Z = G
		aa = x
		ab = y
		ac = Y
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	bj = Fn11392(m, s, f, 5171, 10)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bk = m.G1
	if bk == ae {
		n = k
		o = f
		p = ae
		goto a
	}
	af = bj
	goto o
p:
	A = af
	goto q
r:
	if A != 0 {
		ai = A
		goto z
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 12 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = bo & -2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 19466208 {
		I = 6
		goto af
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ag != 0 {
		H = ag
		goto ae
	}
c:
	I = 0
af:
	ah = base.B2i32(I == 0)
	if I == 0 {
		aj = ah
		goto B
	}
	J = ah
	goto s
t:
	m.StepsLeft = b - 1
	bq = Fn5715(m, 28)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = J
		o = f
		p = 2
		goto a
	}
	d = bq
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5171
	*(*int64)(unsafe.Add(a, uint32(d))) = 282020437557249
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	goto w
x:
	m.StepsLeft = b - 1
	Fn11389(m, s, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = d
		o = f
		p = 3
		goto a
	}
	goto y
A:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
C:
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bx
	goto D
E:
	m.StepsLeft = b - 1
	Fn4979(m, K, 16908494, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		n = K
		o = f
		p = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at, au, av int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 56) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 56
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 56, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 7
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	m.StepsLeft = f
	return b
}
func Fn11627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 48
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 11
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	m.StepsLeft = f
	return b
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at, au int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 52) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 52
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 52, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 53
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = as
	at = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	m.StepsLeft = f
	return b
}
func Fn11679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at, au int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 52) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 52
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 52, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 68
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	m.StepsLeft = f
	return b
}
func Fn11704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 48) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 48
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 48, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 95
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	m.StepsLeft = f
	return b
}
func Fn11712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at, au int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 52) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 52
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 52, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 104
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	m.StepsLeft = f
	return b
}
func Fn11755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, C, D, E, F, G, c, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, j, k, l, n, o, p, q, r, s, u, T, U, V int32
	var W, X, Y, Z, v, aa, w, e, x, ab, ac, t, y, z, h, ad int32
	var A, ae, af, B, b, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	var ar, as, at, au int64
	i = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	o = l5
	p = l6
	q = l7
	r = l8
	s = l9
	u = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	v = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	e = u
	x = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(v == A) != 0 {
		goto j
	}
	B = e
k:
	b = B
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = H
	j = S
	k = I
	l = J
	n = K
	o = L
	p = N
	q = O
	r = P
	s = Q
	u = R
	goto c
n:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 44
	m.StepsLeft = f
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	e = w
	x = base.B2i32(w == 0)
	goto g
h:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = ac - t
	z = e + t
	h = (-12 - z) & 3
	if uint32(y) < uint32(h) {
		goto a
	}
	if !(uint32(y-h) < 52) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + t + 52
		b = h + (z + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ae = Fn11503(m, g, 52, 4)
	a = m.M
	f = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto n
	}
	B = ae
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	ah = 147
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	ar = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	m.StepsLeft = f
	return b
}
func Fn11925(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ab, ac, ad, ae, af, i, ag, ah, ai, aj, c, j, J, t, ak int32
	var al, am, an, ao, ap, aq, k, ar, as, l, at, au, av, n, u, d int32
	var aw, ax, ay, az, o, p, v, q, aA, K, aB, aC, e, w, h, x int32
	var aD, aE, y, z, A, B, aF, L, aG, aH, aI, aJ, aK, aL, aM, N int32
	var aN, aO, aP, aQ, aR, aS, aT, O, aU, aV, f, C, aW, P, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9, R, ba, bb, S int32
	var T, U, V, bc, W, bd, be, bf, bg, bh, bi, bj, X, bk, bl, bm int32
	var bn, bo, bp, bq, Y, br, bs, g, D, bt, Z, bu, bv, bw, bx, by int32
	var bz, bA, bB, aa, bC, bD, bE, bF, bG, bH, bI, E, F, G, H, I int32
	var bJ, bK, bL, bM, bN, bO, r, bP, bQ, bR int32
	_, _ = aX, bu
	s = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	c = l0
	j = l1
	J = s
	t = s
c:
	ak = m.G1
	if ak == 2 {
		goto d
	}
	k = s
e:
	ar = m.G1
	if ar == 0 {
		goto f
	}
	l = J
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	o = c
	p = j
	v = l
	q = t
i:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(k == K) != 0 {
		goto j
	}
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	e = o
	w = p
	h = v
	x = q
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	y = e
	z = w
	A = h
	B = x
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	S = y
	T = z
	U = A
	V = B
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	m.StepsLeft = b
	return
b:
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
	c = ag
	j = ah
	J = ai
	t = aj
	goto c
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto e
f:
	as = *(*int32)(unsafe.Add(a, uint32(c+212)))
	l = as
	goto g
h:
	if l != 0 {
		e = c
		w = j
		h = l
		x = t
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+204)))
	av = *(*int32)(unsafe.Add(a, uint32(c+172)))
	n = au - av + j
	u = c + 380
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d != 0 {
		goto w
	}
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c+384)))
	if uint32(d) < uint32(ay) {
		goto y
	}
	o = c + 4
	p = n
	v = d
	q = u
	goto i
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c+388)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+d<<2-4)))
	if uint32(n) <= uint32(ax) {
		y = c
		z = n
		A = d
		B = u
		goto o
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c+380))) = d + 1
	az = *(*int32)(unsafe.Add(a, uint32(c+388)))
	*(*int32)(unsafe.Add(a, uint32(az+d<<2))) = n
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn11598(m, o, q, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		E = o
		F = p
		G = v
		H = q
		I = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e+176)))
	if uint32(aE) < uint32(h) {
		S = e
		T = w
		U = h
		V = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+208))) = h
	m.StepsLeft = b
	return
p:
	L = 0
	aG = m.G1
	if aG == 2 {
		goto z
	}
	N = L
A:
	aN = m.G1
	if aN == 2 {
		goto B
	}
	O = L
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	C = N
E:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(O == P) != 0 {
		goto F
	}
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
I:
	R = 1
	ba = m.G1
	if ba == R {
		E = y
		F = z
		G = A
		H = B
		I = R
		goto a
	}
	goto q
z:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto A
J:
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
	*(*int32)(unsafe.Add(a, uint32(a6))) = C
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
	goto I
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = aT
	goto C
D:
	aV = m.G0
	f = aV - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16893834
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16859136
	*(*int32)(unsafe.Add(a, uint32(f))) = 16914324
	C = f
	goto E
F:
	m.StepsLeft = b - 1
	aX = Fn12569(m, 20085776, 17012994, C)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = 0
	bd = m.G1
	if bd == 2 {
		goto K
	}
	X = W
L:
	bk = m.G1
	if bk == 2 {
		goto M
	}
	Y = W
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	D = X
P:
	bt = m.G1
	Z = 0
	if base.B2i32(bt == Z)|base.B2i32(Y == Z) != 0 {
		goto Q
	}
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
T:
	bH = m.G1
	if bH == 1 {
		E = S
		F = T
		G = U
		H = V
		I = 2
		goto a
	}
	goto u
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	X = bj
	goto L
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + aa
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = D
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + aa
	goto T
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Y = bq
	goto N
O:
	bs = m.G0
	g = bs - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16894130
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(g))) = 16894169
	D = g
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn12569(m, 20085776, 17012994, D)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, w, h int32
	var L, N, x, ax, ay, az, aA, aB, aC, aD, o, aE, aF, O, aG, c int32
	var p, aH, P, aI, Q, R, aJ, aK, aL, aM, aN, aO, aP, S, aQ, aR int32
	var aS, aT, aU, aV, aW, T, aX, aY, i, y, aZ, U, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, V, a8, a9, ba, bb, bc, bd, be, bf, W, bg, X int32
	var Y, z, Z, bh, bi, q, r, s, bj, bk, aa, bl, t, bm, bn, ab int32
	var A, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, u, B, C int32
	var D, E, ac, bz, bA, bB, bC, bD, bE, bF, ad, bG, ae, e, af, bH int32
	var bI, F, ag, ah, v, bJ, ai, bK, bL, aj, f, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, bU, bV, bW, ak, bX, al, bY, G, H, I, J, K int32
	var bZ, b0, b1, b2, b3, b4, l, b5, b6, b7 int32
	var b8, b9 int64
	_ = a0
	n = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	w = l1
	h = l2
	L = n
	N = n
	x = n
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = n
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	c = L
	p = N
i:
	aH = m.G1
	if p != 0 {
		goto j
	}
	P = 1
k:
	if P != 0 {
		goto l
	}
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	q = h
	r = p
	s = x
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = d
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	al = t
u:
	bY = m.G1
	if bY == 0 {
		goto v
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
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	w = aw
	h = as
	L = at
	N = au
	x = av
	goto e
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = K
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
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
	o = aD
	goto g
h:
	aF = m.G0
	O = aF - 32
	m.G0 = O
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	c = O
	p = base.B2i32(aG == 73)
	goto i
j:
	P = aH
	goto k
l:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(o == Q) != 0 {
		goto w
	}
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	goto m
w:
	R = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	S = R
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	T = R
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = S
E:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(T == U) != 0 {
		goto F
	}
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	bd = m.G1
	if bd == 1 {
		G = d
		H = h
		I = p
		J = x
		K = 0
		goto a
	}
	goto x
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = aP
	goto A
J:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + V
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + V
	goto I
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	T = aW
	goto C
D:
	aY = m.G0
	i = aY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4808
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16870051
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(i))) = 16914708
	y = i
	goto E
F:
	m.StepsLeft = b - 1
	a0 = Fn12569(m, 20085776, 17012994, y)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = d + 28
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1
	Y = bg + X
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 72
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	Z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z - z
	bh = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z - bh
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z - X
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bi
	r = c + 12
	s = Y
	goto o
p:
	m.StepsLeft = b - 1
	bk = Fn11954(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bl = m.G1
	if bl == aa {
		G = d
		H = q
		I = r
		J = s
		K = aa
		goto a
	}
	t = bk
	goto q
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto s
t:
	ab = 2
	A = 0
	bo = m.G1
	if bo == ab {
		goto K
	}
	u = q
	B = s
	C = ab
	D = c
	E = t
	ac = A
L:
	bz = m.G1
	if bz == 2 {
		goto M
	}
	ad = A
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	e = ac
	af = A
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	bJ = m.G1
	ai = 0
	if base.B2i32(bJ == ai)|base.B2i32(ad == ai) != 0 {
		goto S
	}
	aj = e
T:
	f = aj
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		G = t
		H = q
		I = r
		J = s
		K = 2
		goto a
	}
	al = ak
	goto u
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = bt
	B = by
	C = bu
	D = bv
	E = bw
	ac = bx
	goto L
W:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	ak = 0
	goto b
M:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ad = bF
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ae
	af = base.B2i32(ae == 0)
	goto P
Q:
	if af != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ag = bI - F
	ah = e + F
	v = (-12 - ah) & 3
	if uint32(ag) < uint32(v) {
		goto c
	}
	if !(uint32(ag-v) < 20) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + F + 20
		f = v + (ah + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn11503(m, u, 20, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto W
	}
	aj = bK
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(C)
	bN = 69
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bN)
	b9 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b9
	ak = f
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, am, an, ao, ap, aq, g, ar, as, at, au, av, aw, d, w, h int32
	var L, N, x, ax, ay, az, aA, aB, aC, aD, o, aE, aF, O, aG, c int32
	var p, aH, P, aI, Q, R, aJ, aK, aL, aM, aN, aO, aP, S, aQ, aR int32
	var aS, aT, aU, aV, aW, T, aX, aY, i, y, aZ, U, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, V, a8, a9, ba, bb, bc, bd, be, bf, W, bg, X int32
	var Y, z, Z, bh, bi, q, r, s, bj, bk, aa, bl, t, bm, bn, ab int32
	var A, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, u, B, C int32
	var D, E, ac, bz, bA, bB, bC, bD, bE, bF, ad, bG, ae, e, af, bH int32
	var bI, F, ag, ah, v, bJ, ai, bK, bL, aj, f, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, bU, bV, bW, ak, bX, al, bY, G, H, I, J, K int32
	var bZ, b0, b1, b2, b3, b4, l, b5, b6, b7 int32
	var b8, b9 int64
	_ = a0
	n = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	d = l0
	w = l1
	h = l2
	L = n
	N = n
	x = n
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = n
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	c = L
	p = N
i:
	aH = m.G1
	if p != 0 {
		goto j
	}
	P = 1
k:
	if P != 0 {
		goto l
	}
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	q = h
	r = p
	s = x
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	t = d
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
	al = t
u:
	bY = m.G1
	if bY == 0 {
		goto v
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
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	w = aw
	h = as
	L = at
	N = au
	x = av
	goto e
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = K
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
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
	o = aD
	goto g
h:
	aF = m.G0
	O = aF - 32
	m.G0 = O
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	c = O
	p = base.B2i32(aG == 75)
	goto i
j:
	P = aH
	goto k
l:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(o == Q) != 0 {
		goto w
	}
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	goto m
w:
	R = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	S = R
A:
	aQ = m.G1
	if aQ == 2 {
		goto B
	}
	T = R
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = S
E:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(T == U) != 0 {
		goto F
	}
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	bd = m.G1
	if bd == 1 {
		G = d
		H = h
		I = p
		J = x
		K = 0
		goto a
	}
	goto x
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	S = aP
	goto A
J:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + V
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + V
	goto I
B:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	T = aW
	goto C
D:
	aY = m.G0
	i = aY - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 4860
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16869978
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(i))) = 16914799
	y = i
	goto E
F:
	m.StepsLeft = b - 1
	a0 = Fn12569(m, 20085776, 17012994, y)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto J
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	W = d + 28
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1
	Y = bg + X
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 74
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	Z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z - z
	bh = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z - bh
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z - X
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bi
	r = c + 12
	s = Y
	goto o
p:
	m.StepsLeft = b - 1
	bk = Fn11956(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bl = m.G1
	if bl == aa {
		G = d
		H = q
		I = r
		J = s
		K = aa
		goto a
	}
	t = bk
	goto q
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = b8
	goto s
t:
	ab = 2
	A = 0
	bo = m.G1
	if bo == ab {
		goto K
	}
	u = q
	B = s
	C = ab
	D = c
	E = t
	ac = A
L:
	bz = m.G1
	if bz == 2 {
		goto M
	}
	ad = A
N:
	bG = m.G1
	if bG == 0 {
		goto O
	}
	e = ac
	af = A
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
R:
	bJ = m.G1
	ai = 0
	if base.B2i32(bJ == ai)|base.B2i32(ad == ai) != 0 {
		goto S
	}
	aj = e
T:
	f = aj
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		G = t
		H = q
		I = r
		J = s
		K = 2
		goto a
	}
	al = ak
	goto u
K:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = bt
	B = by
	C = bu
	D = bv
	E = bw
	ac = bx
	goto L
W:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	ak = 0
	goto b
M:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ad = bF
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ae
	af = base.B2i32(ae == 0)
	goto P
Q:
	if af != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ag = bI - F
	ah = e + F
	v = (-12 - ah) & 3
	if uint32(ag) < uint32(v) {
		goto c
	}
	if !(uint32(ag-v) < 20) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + F + 20
		f = v + (ah + 12)
		goto U
	}
c:
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn11503(m, u, 20, 4)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto W
	}
	aj = bK
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(C)
	bN = 69
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bN)
	b9 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b9
	ak = f
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
}
func Fn11959(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, d, h, I int32
	var J, w, x, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, K, aN, c int32
	var o, aO, L, aP, N, z, O, aQ, P, Q, aR, R, aS, aT, p, q int32
	var r, s, t, aU, S, A, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3 int32
	var a4, a5, u, B, C, D, E, T, a6, a7, a8, a9, ba, bb, bc, U int32
	var bd, V, e, W, be, bf, F, X, Y, v, bg, Z, bh, bi, aa, f int32
	var bj, bk, bl, bm, bn, bo, bp, bq, j, br, bs, bt, ab, bu, G, bv int32
	var ac, ad, ae, af, ag, bw, ah, bx, by, bz, bA, bB, bC, bD, ai, bE int32
	var bF, bG, bH, bI, bJ, bK, aj, bL, bM, k, H, bN, ak, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, al, bW, bX, bY, bZ, b0, am, b1, b2, an, ao int32
	var ap, aq, ar, as, b3, b4, b5, b6, b7, b8, l, b9, ca, cb int32
	var cc, cd, ce, cf int64
	_ = bO
	n = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	d = l0
	h = l1
	I = n
	J = n
	w = n
	x = n
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	y = n
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	c = I
	o = J
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	p = d
	q = h
	r = o
	s = w
	t = x
l:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(y == S) != 0 {
		goto m
	}
	G = p
n:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	ac = G
	ad = q
	ae = r
	af = s
	ag = t
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ay
	h = aD
	I = az
	J = aA
	w = aB
	x = aC
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = as
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ar
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = b
	return 0
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	y = aK
	goto h
i:
	aM = m.G0
	K = aM - 32
	m.G0 = K
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	c = K
	o = base.B2i32(aN != 114)
	goto j
k:
	if o != 0 {
		ac = d
		ad = h
		ae = o
		af = w
		ag = x
		goto p
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+477))))
	if L != 1 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+472)))
	if uint32(aP) < 4 {
		goto u
	}
	N = 16
v:
	z = N
b:
	O = d + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = 8
	aR = *(*int32)(unsafe.Add(a, uint32(h+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR - R
	aS = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R - aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(d+356)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd
	p = c + 16
	q = aT
	r = P
	s = z
	t = c + Q
	goto l
t:
	if L != 255 {
		z = 0
		goto b
	}
	z = 32
	goto b
u:
	N = 18
	goto v
m:
	A = 0
	aV = m.G1
	if aV == 2 {
		goto w
	}
	u = q
	B = r
	C = s
	D = p
	E = t
	T = A
x:
	a6 = m.G1
	if a6 == 2 {
		goto y
	}
	U = A
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	e = T
	W = A
B:
	be = m.G1
	if be == 0 {
		goto C
	}
D:
	bg = m.G1
	Z = 0
	if base.B2i32(bg == Z)|base.B2i32(U == Z) != 0 {
		goto E
	}
	aa = e
F:
	f = aa
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		an = p
		ao = q
		ap = r
		aq = s
		ar = t
		as = 0
		goto a
	}
	G = ab
	goto n
w:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = a0
	B = a5
	C = a1
	D = a2
	E = a3
	T = a4
	goto x
I:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	ab = 0
	goto c
y:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	U = bc
	goto z
A:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	e = V
	W = base.B2i32(V == 0)
	goto B
C:
	if W != 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	X = bf - F
	Y = e + F
	v = (-12 - Y) & 3
	if uint32(X) < uint32(v) {
		goto d
	}
	if !(uint32(X-v) < 24) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = v + F + 24
		f = v + (Y + 12)
		goto G
	}
d:
	goto D
E:
	m.StepsLeft = b - 1
	bh = Fn11503(m, u, 24, 4)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto I
	}
	aa = bh
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(C)
	bk = 138
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bk)
	ce = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cf
	ab = f
	goto c
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return G
q:
	ah = 0
	bx = m.G1
	if bx == 2 {
		goto J
	}
	ai = ah
K:
	bE = m.G1
	if bE == 2 {
		goto L
	}
	aj = ah
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	H = ai
O:
	bN = m.G1
	ak = 0
	if base.B2i32(bN == ak)|base.B2i32(aj == ak) != 0 {
		goto P
	}
Q:
	bQ = m.G1
	if bQ == 0 {
		goto R
	}
S:
	am = 1
	b1 = m.G1
	if b1 == am {
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		as = am
		goto a
	}
	goto r
J:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = bD
	goto K
T:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + al
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = H
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + al
	goto S
L:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aj = bK
	goto M
N:
	bM = m.G0
	k = bM - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 6427
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16871709
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16909898
	*(*int32)(unsafe.Add(a, uint32(k))) = 16913972
	H = k
	goto O
P:
	m.StepsLeft = b - 1
	bO = Fn12569(m, 20085776, 17012994, H)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto T
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, P, Q, R, S, T, l, U, V, W, X, b, g, d, x, Y int32
	var Z, aa, ab, ac, ad, ae, r, af, ag, ah, y, ai, aj, e, z, ak int32
	var al, f, am, an, ao, A, ap, B, C, n, h, D, E, aq, F, ar int32
	var as, at, G, o, au, av, i, s, aw, ax, H, j, k, ay, az, aA int32
	var t, u, v, w, aB, I, aC, J, K, L, N, O, aD, aE, aF, aG int32
	var aH, aI, p, aJ, aK, aL int32
	q = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	b = l0
	g = l1
	d = l2
	x = q
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	r = q
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	e = x
	z = q
j:
	ak = m.G1
	al = m.G1
	if al != 0 {
		goto k
	}
	switch e {
	case 0:
		goto l
	default:
		j = d
		k = e
	case 8:
		goto m
	case 9:
		goto n
	}
b:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	t = b
	u = g
	v = j
	w = k
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
a:
	m.StepsLeft = c
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = U
	g = V
	d = W
	x = X
	goto f
d:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = c
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto h
i:
	if d != 0 {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b+320)))
	y = ah << 3
	ai = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aj = *(*int32)(unsafe.Add(a, uint32(y+ai)))
	e = aj - 16
	z = y
	goto j
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if ag == 54 {
		goto a
	}
	goto s
c:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	H = i
u:
	j = H
	k = s
	goto b
k:
	n = d
	h = e
	D = z
v:
	if D != 0 {
		goto w
	}
	E = 1
x:
	if E != 0 {
		goto y
	}
	o = n
z:
	au = m.G1
	if au == 0 {
		goto A
	}
	i = o
	s = h
	goto c
n:
	ap = base.B2i32(d == 0)
	if d == 0 {
		j = ap
		k = e
		goto b
	}
	B = b + 196
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	n = C
	h = B
	D = base.B2i32(C != 15)
	goto v
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b+196)))
	A = ao - 3
	switch A {
	case 0, 8:
		goto a
	default:
		j = A
		k = e
		goto b
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(b+196)))
	am = base.B2i32(17 < uint32(f))
	if 17 < uint32(f) {
		i = f
		s = am
		goto c
	}
	an = base.B2i32(int32(1)<<(uint(f)%32)&165896 == 0)
	if int32(1)<<(uint(f)%32)&165896 == 0 {
		i = f
		s = an
		goto c
	}
	goto a
w:
	E = ak
	goto x
y:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(r == F) != 0 {
		goto B
	}
C:
	as = m.G1
	if as != 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	G = at
E:
	o = G
	goto z
B:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		J = b
		K = g
		L = n
		N = h
		O = 0
		goto d
	}
	goto C
D:
	G = n
	goto E
A:
	av = base.B2i32(o == 17)
	if o == 17 {
		goto a
	}
	j = av
	k = h
	goto b
t:
	ax = base.B2i32(i == 54)
	if i == 54 {
		goto a
	}
	H = ax
	goto u
o:
	az = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	t = b + 276
	u = aA
	v = b + 4
	w = az
	goto p
q:
	m.StepsLeft = c - 1
	Fn11569(m, v, t, w, u, 299)
	a = m.M
	c = m.StepsLeft
	I = 1
	aC = m.G1
	if aC == I {
		J = t
		K = u
		L = v
		N = w
		O = I
		goto d
	}
	goto a
	goto a
}
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var b, j, s, F, G, H, I, t, u, ao, ap, aq, ar, as, at, au int32
	var v, av, aw, ax, w, J, K, ay, x, g, h, k, y, az, aA, aB int32
	var l, n, o, aC, L, aD, aE, aF, aG, aH, p, aI, aJ, aK, aL, q int32
	var z, A, B, aM, aN, aO, aP, aQ, aR, aS, aT, N, O, aU, aV, P int32
	var aW, aX, aY, aZ, a0, a1, a2, r, a3, a4, a5, Q, a6, C, a7, i int32
	var R, S, a8, D, a9, ba, E, bb, T, bc, bd, U, V, W, X, Y int32
	var Z, be, bf, bg, bh, bi, bj, d, bk, bl, bm int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	b = l0
	j = l1
	s = l2
	F = f
	G = f
	H = f
	I = f
	t = f
	u = f
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	v = f
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	x = j
	g = F
	h = G
	k = H
	y = I
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	l = x
	n = t
	o = u
k:
	aC = m.G1
	L = 0
	if base.B2i32(aC == L)|base.B2i32(v == L) != 0 {
		goto l
	}
	C = l
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
o:
	i = C
	R = n
	S = o
p:
	a8 = m.G1
	if a8 != 0 {
		goto q
	}
	D = base.B2i32(i == 0)
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	E = g
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(v == 1) != 0 {
		goto u
	}
a:
	bd = m.G1
	if bd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 36
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = af
	j = an
	s = ag
	F = ah
	G = ai
	H = aj
	I = ak
	t = al
	u = am
	goto e
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 36
	m.StepsLeft = e
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	v = au
	goto g
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	w = aw + ax
	J = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = b + 32
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	x = base.B2i32(w != ay)
	g = w
	h = w + J
	k = J
	y = K
	goto i
j:
	if x != 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if h == aA {
		aB = *(*int32)(unsafe.Add(a, uint32(b+40)))
		i = aB
		R = t
		S = u
		goto p
	}
w:
	l = b + 4
	n = b + 40
	o = b + 364
	goto k
l:
	aD = m.G1
	if aD == 2 {
		goto x
	}
	q = l
	z = o
	A = g
	B = k
y:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto z
	}
	N = 0
A:
	if base.B2i32(aM == 0)|base.B2i32(N == 0) != 0 {
		goto B
	}
	P = q
C:
	aW = m.G1
	if aW == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		U = l
		V = g
		W = h
		X = n
		Y = o
		Z = 0
		goto b
	}
	C = Q
	goto m
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aI
	z = aJ
	A = aK
	B = aL
	goto y
E:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = O
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	Q = 0
	goto c
z:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = aT
	goto A
B:
	O = 0
	m.StepsLeft = e - 1
	aU = Fn11557(m, q, z, A, B, O)
	a = m.M
	e = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto E
	}
	P = aU
	goto C
D:
	Q = P
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(b+36))) = h
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	goto o
q:
	D = h
	goto r
s:
	if D != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+172)))
	E = g - ba
	goto t
u:
	m.StepsLeft = e - 1
	Fn11866(m, b, i, E, k, s)
	a = m.M
	e = m.StepsLeft
	T = 1
	bc = m.G1
	if bc == T {
		U = i
		V = E
		W = D
		X = R
		Y = S
		Z = T
		goto b
	}
	goto a
v:
	m.StepsLeft = e
	return i
}
func Fn12100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var u, ah, ai, aj, ak, al, f, am, an, ao, ap, aq, ar, as, j, v int32
	var k, l, n, N, O, at, au, av, aw, ax, ay, az, P, aA, o, b int32
	var Q, aB, R, w, S, x, y, T, z, U, aC, aD, V, aE, p, A int32
	var B, C, q, D, aF, W, r, aG, aH, aI, aJ, aK, d, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, s, E, F, G, H, I, J, K, X, aU int32
	var aV, aW, aX, aY, aZ, a0, Y, a1, Z, g, aa, a2, a3, L, ab, ac int32
	var t, a4, ad, a5, a6, ae, c, a7, a8, a9, ba, bb, bc, bd, be, e int32
	var bf, bg, bh, af, bi, ag, bj, bk, bl, bm, bn, bo, bp, h, bq, br int32
	var bs int32
	var bt, bu, bv, bw, bx, by, bz, bA int64
	u = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	j = l0
	v = l1
	k = l2
	l = l3
	n = l4
	N = u
	O = u
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	P = u
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	p = j
	A = k
	B = l
	C = n
	q = N
	D = O
h:
	aF = m.G1
	W = 0
	if base.B2i32(aF == W)|base.B2i32(P == W) != 0 {
		goto i
	}
	ag = p
j:
	bj = m.G1
	if bj == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 28
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+24))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = am
	v = as
	k = an
	l = ao
	n = ap
	N = aq
	O = ar
	goto d
l:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 28
	m.StepsLeft = i
	return 0
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	P = az
	goto f
g:
	o = m.G0
	b = o + -64
	m.G0 = b
	Q = j + 28
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	w = 4
	S = *(*int32)(unsafe.Add(a, uint32(n+w)))
	x = *(*int32)(unsafe.Add(a, uint32(j+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S - x
	y = 8
	T = *(*int32)(unsafe.Add(a, uint32(n+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T - S
	z = *(*int32)(unsafe.Add(a, uint32(k+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T - z
	U = z - x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	aC = *(*int32)(unsafe.Add(a, uint32(k+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC - z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	aD = *(*int32)(unsafe.Add(a, uint32(l+y)))
	V = *(*int32)(unsafe.Add(a, uint32(l+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD - V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V - x
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	p = aE
	A = o + -40
	B = o + -48
	C = o + -56
	q = b
	D = R
	goto h
i:
	r = 0
	aG = m.G1
	if aG == 2 {
		goto m
	}
	s = p
	E = D
	F = r
	G = A
	H = v
	I = B
	J = C
	K = q
	X = r
n:
	aU = m.G1
	if aU == 2 {
		goto o
	}
	Y = r
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	g = X
	aa = r
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a4 = m.G1
	ad = 0
	if base.B2i32(a4 == ad)|base.B2i32(Y == ad) != 0 {
		goto u
	}
	ae = g
v:
	c = ae
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bi = m.G1
	if bi == 1 {
		goto l
	}
	ag = af
	goto j
m:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 36
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = aL
	E = aT
	F = aM
	G = aN
	H = aO
	I = aP
	J = aQ
	K = aR
	X = aS
	goto n
y:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 36
	af = 0
	goto a
o:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = a0
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	g = Z
	aa = base.B2i32(Z == 0)
	goto r
s:
	if aa != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ab = a3 - L
	ac = g + L
	t = (-12 - ac) & 3
	if uint32(ab) < uint32(t) {
		goto b
	}
	if !(uint32(ab-t) < 44) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = t + L + 44
		c = t + (ac + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = i - 1
	a5 = Fn11503(m, s, 44, 4)
	a = m.M
	i = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto y
	}
	ae = a5
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(F)
	a8 = 118
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a8)
	bx = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	af = c
	goto a
k:
	m.G0 = q - -64
	m.StepsLeft = i
	return ag
}
func Fn12556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, b, q int32
	var j, R, S, T, U, aM, aN, aO, aP, aQ, aR, aS, C, aT, aU, aV int32
	var g, D, V, W, X, aW, r, E, k, s, Y, Z, aX, aa, ab, t int32
	var aY, aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, F, G, n, ac, ad int32
	var a8, a9, ba, bb, bc, bd, be, ae, bf, bg, af, o, ag, H, bh, u int32
	var bi, ah, bj, bk, I, bl, bm, ai, J, bn, bo, bp, bq, br, bs, bt int32
	var p, bu, bv, bw, aj, bx, K, by, v, bz, ak, bA, bB, bC, bD, bE int32
	var w, bF, bG, bH, bI, L, N, O, al, bJ, bK, bL, bM, bN, bO, bP int32
	var am, bQ, bR, h, P, x, y, bS, an, ao, bT, bU, z, bV, ap, bW int32
	var aq, bX, bY, bZ, b0, b1, b2, A, b3, b4, b5, ar, as, b6, at, i int32
	var b7, au, b8, av, aw, B, b9, ax, ca, Q, ay, az, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	b = l0
	q = l1
	j = l2
	R = f
	S = f
	T = f
	U = f
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	C = f
i:
	aT = m.G1
	aU = m.G1
	if aU != 0 {
		goto j
	}
	aV = m.G0
	g = aV - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	W = 0
	X = j - base.B2i32(D != W)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = D
	E = V
	k = g
	s = aW
	Y = base.B2i32(X == W)
k:
	if Y != 0 {
		goto l
	}
	Z = 1
m:
	if Z != 0 {
		goto n
	}
	v = r
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(C == 1) != 0 {
		goto p
	}
	at = v
q:
	i = at
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = aF
	q = aG
	j = aH
	R = aI
	S = aL
	T = aJ
	U = aK
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = az
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	m.StepsLeft = c
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	C = aS
	goto i
j:
	r = R
	E = S
	k = T
	s = U
	Y = f
	goto k
l:
	Z = aT
	goto m
n:
	aX = m.G1
	aa = 0
	if base.B2i32(aX == aa)|base.B2i32(C == aa) != 0 {
		goto t
	}
	K = r
u:
	by = m.G1
	if by == 0 {
		i = K
		goto r
	}
	v = K
	goto o
t:
	ab = 2
	t = 0
	aY = m.G1
	if aY == ab {
		goto v
	}
	F = s
	G = k
	n = ab
	ac = t
	ad = t
w:
	a8 = m.G1
	if a8 == 2 {
		goto x
	}
	ae = t
y:
	bf = m.G1
	if bf == 0 {
		goto z
	}
	o = ac
	ag = t
	H = ad
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	u = H
C:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(ae == ah) != 0 {
		goto D
	}
	I = n
E:
	bl = m.G1
	if bl == 0 {
		goto F
	}
	ai = u
G:
	J = ai
b:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		ay = r
		az = 0
		goto a
	}
	K = aj
	goto u
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	F = a3
	G = a4
	n = a5
	ac = a7
	ad = a6
	goto w
I:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	aj = 0
	goto c
x:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto y
z:
	bg = m.G0
	af = bg - 16
	m.G0 = af
	o = af
	ag = base.B2i32(0 <= n)
	H = -1
	goto A
B:
	if ag != 0 {
		u = o + 12
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	J = H
	goto b
D:
	m.StepsLeft = c - 1
	bj = Fn12401(m, F, G, n, u)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto I
	}
	I = bj
	goto E
F:
	if I == 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
		ai = bm
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = I
	J = -1
	goto b
H:
	m.G0 = o + 16
	aj = J
	goto c
p:
	ak = 0
	bA = m.G1
	if bA == 2 {
		goto J
	}
	L = s
	N = E
	O = v
	al = ak
K:
	bJ = m.G1
	if bJ == 2 {
		goto L
	}
	am = ak
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	P = N
	x = O
	y = al
O:
	bS = m.G1
	an = 0
	if base.B2i32(bS == an)|base.B2i32(am == an) != 0 {
		goto P
	}
	z = x
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = 1
	b6 = m.G1
	if b6 == as {
		ay = v
		az = as
		goto a
	}
	at = ar
	goto q
J:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bF
	N = bG
	O = bH
	al = bI
	goto K
S:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	ar = 0
	goto d
L:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	am = bP
	goto M
N:
	bR = m.G0
	h = bR - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	P = h + 8
	x = h + 4
	y = h
	goto O
P:
	ao = 1
	m.StepsLeft = c - 1
	bT = Fn12401(m, L, P, ao, x)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == ao {
		goto S
	}
	z = bT
	goto Q
R:
	if z != 0 {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = bW
U:
	m.G0 = y + 16
	ar = aq
	goto d
T:
	if z == 76 {
		goto V
	}
	ap = z
W:
	*(*int32)(unsafe.Add(a, _consts[33])) = ap
	aq = -1
	goto U
V:
	ap = 8
	goto W
s:
	au = 0
	if i <= au {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(i) <= uint32(aw) {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B + (i - aw)
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b9 != 0 {
		goto Z
	}
aa:
	Q = j
e:
	m.G0 = k + 16
	m.StepsLeft = c
	return Q
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto ab
	}
	av = 16
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = b8 | av
	Q = au
	goto e
ab:
	av = 32
	goto ac
Y:
	Q = i
	goto e
Z:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + ax
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(q+j-ax))) = uint8(ca)
	goto aa
}
