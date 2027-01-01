package p143

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p133"
	"math"
	"unsafe"
)

func Fn120(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, H, I, J, K, L, o, N, O, P, d, g, w, Q, R, S int32
	var T, U, V, W, n, X, e, Y, Z, x, y, z, h, i, aa, p int32
	var A, ab, B, ac, ad, ae, C, af, b, ag, ah, f, j, k, ai, D int32
	var aj, ak, E, F, al, am, q, an, ao, ap, r, s, t, u, aq, ar int32
	var as, at, au, av, v, aw, ax, ay int32
	var G int64
	l = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	g = l
	w = l
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	n = l
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	e = base.B2i32(d == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	z = l
	h = g
	i = e
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(n == B) != 0 {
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
	j = h
	k = i
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = j
	F = k
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	q = d
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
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
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = N
	g = P
	w = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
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
	n = W
	goto f
g:
	e = w
	goto h
i:
	if e != 0 {
		j = g
		k = e
		goto a
	}
	if d&3 != 0 {
		j = g
		k = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&31 != 12 {
		j = g
		k = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = x & -2
	z = y
	h = x
	i = y
	goto j
k:
	p = z
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 25589584 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto A
	}
	goto l
m:
	m.StepsLeft = c - 1
	Fn5139(m, i, 25589584)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = d
		s = h
		t = i
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = d + 20
	if h&1 == 0 {
		goto B
	}
	b = C
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+381)))
	if ag == 1 {
		E = h
		F = i
		goto u
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(ah)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 328
	m.StepsLeft = c
	return d
B:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	b = af
	goto C
r:
	m.StepsLeft = c - 1
	Fn5140(m, d, 25217607)
	a = m.M
	c = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		r = d
		s = j
		t = k
		u = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	q = am
	goto w
x:
	m.StepsLeft = c - 1
	Fn5099(m, q, 25168946, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		r = q
		s = E
		t = F
		u = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, U, V, W, X, Y, f, Z, aa, ab, ac, ad, c, z, o, d int32
	var D, ae, af, ag, ah, ai, aj, ak, g, al, e, am, p, q, h, an int32
	var E, ao, F, ap, aq, ar, G, r, as, H, I, A, s, t, at, u int32
	var B, C, au, J, av, aw, K, ax, L, ay, N, O, P, Q, i, j int32
	var k, az, aA, aB, R, S, T, aC, aD, aE, v, w, x, y, aF, aG int32
	var aH, aI, aJ, aK, l, aL, aM, aN int32
	n = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	z = l1
	o = n
	d = n
	D = n
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	g = n
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	q = o
	h = e
j:
	an = m.G1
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
	as = m.G1
	if as == 0 {
		goto o
	}
	A = r
	s = d
	t = h
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	C = A
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	K = C
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	i = K
	j = s
	k = t
b:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	R = i
	S = j
	T = k
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = Z
	z = aa
	o = ab
	d = ad
	D = ac
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	m.StepsLeft = b
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = ak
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
	E = an
	goto l
m:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(g == F) != 0 {
		goto E
	}
F:
	aq = m.G1
	if aq != 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ar
H:
	r = G
	goto n
E:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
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
		R = r
		S = d
		T = h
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
	if u == 25589648 {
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
	Fn5139(m, t, 25589648)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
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
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ay
K:
	O = z & -3
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+41)) = uint8(base.B2i32(O != P))
	if O != 0 {
		goto L
	}
	Q = P
M:
	m.StepsLeft = b
	return Q
J:
	N = L
	goto K
L:
	Q = 6
	goto M
x:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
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
	Fn5140(m, c, 25259153)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		v = R
		w = S
		x = T
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn478(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, n, W, X, Y, c, e, f, Z, aa, ab int32
	var ac, ad, ae, af, o, ag, p, ah, ai, u, v, w, i, j, aj, q int32
	var x, ak, y, al, am, an, z, A, ao, d, r, B, ap, aq, g, C int32
	var D, s, E, F, G, H, I, J, K, L, k, l, ar, N, as, at int32
	var O, P, Q, au, av, aw, ax, ay, az, t, aA, aB, aC int32
	h = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	e = h
	f = h
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	o = h
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	p = base.B2i32(c == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	w = p
	i = e
	j = f
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
l:
	ak = m.G1
	y = 0
	if base.B2i32(ak == y)|base.B2i32(o == y) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	k = i
	l = j
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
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
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = W
	e = X
	f = Y
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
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
	p = h
	goto h
i:
	if p != 0 {
		k = e
		l = f
		goto a
	}
	if c&3 != 0 {
		k = e
		l = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		k = e
		l = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = u & -2
	w = v
	i = u
	j = v
	goto j
k:
	q = w
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 25603588 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if x != 0 {
		q = x
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, j, 25603588)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		O = i
		P = j
		Q = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = c + 20
	A = 1
	if i&A == 0 {
		goto v
	}
	d = z
w:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&128 != 0 {
		goto x
	}
	L = A
y:
	m.StepsLeft = b
	return L
v:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	d = ao
	goto w
x:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r&8 == 0 {
		goto z
	}
	K = B
A:
	L = int32(uint32(K)>>11)&62 | 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 8
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = ap + aq
	C = 86400
	if 86399 < uint32(g) {
		goto B
	}
	D = g
C:
	if g < 0 {
		goto D
	}
	s = D
E:
	E = 3600
	F = base.I32_div_s(s, E)
	G = s - F*E
	H = 60
	I = base.I32_div_s(base.I32_extend16_s(G), H)
	J = B&66977792 | F<<12 | base.I32_extend16_s(G-I*H) | base.I32_extend16_s(I)<<6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	K = J
	goto A
B:
	D = g - C
	goto C
D:
	s = g + C
	goto E
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25261850)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		O = k
		P = l
		Q = N
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn479(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, n, W, X, Y, c, e, f, Z, aa, ab int32
	var ac, ad, ae, af, o, ag, p, ah, ai, u, v, w, i, j, aj, q int32
	var x, ak, y, al, am, an, z, A, ao, d, r, B, ap, aq, g, C int32
	var D, s, E, F, G, H, I, J, K, L, k, l, ar, N, as, at int32
	var O, P, Q, au, av, aw, ax, ay, az, t, aA, aB, aC int32
	h = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	e = h
	f = h
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	o = h
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	p = base.B2i32(c == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	w = p
	i = e
	j = f
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
l:
	ak = m.G1
	y = 0
	if base.B2i32(ak == y)|base.B2i32(o == y) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	k = i
	l = j
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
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
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = W
	e = X
	f = Y
	goto d
b:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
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
	p = h
	goto h
i:
	if p != 0 {
		k = e
		l = f
		goto a
	}
	if c&3 != 0 {
		k = e
		l = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		k = e
		l = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = u & -2
	w = v
	i = u
	j = v
	goto j
k:
	q = w
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 25603588 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if x != 0 {
		q = x
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, j, 25603588)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		O = i
		P = j
		Q = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = c + 20
	A = 1
	if i&A == 0 {
		goto v
	}
	d = z
w:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&128 != 0 {
		goto x
	}
	L = A
y:
	m.StepsLeft = b
	return L
v:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	d = ao
	goto w
x:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r&8 == 0 {
		goto z
	}
	K = B
A:
	L = int32(uint32(K)>>5)&126 | 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 8
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = ap + aq
	C = 86400
	if 86399 < uint32(g) {
		goto B
	}
	D = g
C:
	if g < 0 {
		goto D
	}
	s = D
E:
	E = 3600
	F = base.I32_div_s(s, E)
	G = s - F*E
	H = 60
	I = base.I32_div_s(base.I32_extend16_s(G), H)
	J = B&66977792 | F<<12 | base.I32_extend16_s(G-I*H) | base.I32_extend16_s(I)<<6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	K = J
	goto A
B:
	D = g - C
	goto C
D:
	s = g + C
	goto E
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25261850)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		O = k
		P = l
		Q = N
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn480(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, T, U, V, W, n, X, Y, Z, c, e, f, aa, ab, ac int32
	var ad, ae, af, ag, o, ah, p, ai, aj, u, v, w, i, j, ak, q int32
	var x, al, y, am, an, ao, z, A, ap, d, r, B, aq, ar, g, C int32
	var D, s, E, F, G, H, I, J, K, L, N, k, l, as, O, at int32
	var au, P, Q, R, av, aw, ax, ay, az, aA, t, aB, aC, aD int32
	h = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	e = h
	f = h
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	o = h
f:
	ah = m.G1
	if ah != 0 {
		goto g
	}
	p = base.B2i32(c == 0)
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	w = p
	i = e
	j = f
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	y = 0
	if base.B2i32(al == y)|base.B2i32(o == y) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	k = i
	l = j
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = X
	e = Y
	f = Z
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = R
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Q
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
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
	o = ag
	goto f
g:
	p = h
	goto h
i:
	if p != 0 {
		k = e
		l = f
		goto a
	}
	if c&3 != 0 {
		k = e
		l = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		k = e
		l = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = u & -2
	w = v
	i = u
	j = v
	goto j
k:
	q = w
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 25603588 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if x != 0 {
		q = x
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, j, 25603588)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		P = i
		Q = j
		R = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = c + 20
	A = 1
	if i&A == 0 {
		goto v
	}
	d = z
w:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r&128 != 0 {
		goto x
	}
	N = A
y:
	m.StepsLeft = b
	return N
v:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	d = ap
	goto w
x:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r&8 == 0 {
		goto z
	}
	K = B
A:
	L = 1
	N = K<<(uint(L)%32)&126 | L
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = r | 8
	aq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = aq + ar
	C = 86400
	if 86399 < uint32(g) {
		goto B
	}
	D = g
C:
	if g < 0 {
		goto D
	}
	s = D
E:
	E = 3600
	F = base.I32_div_s(s, E)
	G = s - F*E
	H = 60
	I = base.I32_div_s(base.I32_extend16_s(G), H)
	J = B&66977792 | F<<12 | base.I32_extend16_s(G-I*H) | base.I32_extend16_s(I)<<6
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	K = J
	goto A
B:
	D = g - C
	goto C
D:
	s = g + C
	goto E
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25261850)
	a = m.M
	b = m.StepsLeft
	O = 1
	at = m.G1
	if at == O {
		P = k
		Q = l
		R = O
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn610(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, e3, Z, aa, b1, d, e, b2, b3, b4, ab, ac, ad, b5, b6, b7 int32
	var b8, e4, ae, af, b9, f, g, ca, cb, cc, ag, ah, ai, cd, ce, cf int32
	var cg, aj, ak, ch, h, i, ci, cj, ck, al, am, an, cl, cm, cn, co int32
	var e5, ao, ap, cp, j, k, cq, cr, cs, aq, ar, as, ct, cu, cv, cw int32
	var cx, at, au, cy, l, n, cz, cA, cB, av, aw, ax, cC, cD, cE, cF int32
	var ay, az, cG, o, p, cH, cI, cJ, aA, aB, aC, cK, cL, cM, cN, cO int32
	var e6, aD, aE, cP, q, r, cQ, cR, cS, aF, aG, aH, cT, cU, cV, cW int32
	var e7, aI, aJ, cX, s, t, cY, cZ, c0, aK, aL, aM, c1, c2, c3, c4 int32
	var aN, aO, c5, u, v, c6, c7, c8, aP, aQ, aR, c9, da, db, dc, e8 int32
	var aS, aT, dd, w, x, de, df, dg, aU, aV, aW, dh, di, dj, dk, aX int32
	var aY, dl, y, z, dm, dn, do, aZ, a0, a1, dp, dq, dr, ds, e9, a2 int32
	var a3, dt, A, B, du, dv, dw, a4, a5, a6, dx, dy, dz, dA, a7, a8 int32
	var dB, C, D, dC, dD, dE, a9, ba, bb, dF, dG, dH, dI, fa, bc, bd int32
	var dJ, E, F, dK, dL, dM, be, bf, bg, dN, dO, dP, dQ, bh, bi, dR int32
	var G, H, dS, dT, dU, bj, bk, bl, dV, dW, dX, dY, fb, bm, bn, dZ int32
	var I, J, d0, d1, d2, bo, bp, bq, d3, d4, d5, d6, br, bs, d7, K int32
	var L, d8, d9, ea, bt, bu, bv, eb, ec, ed, ee, fc, bw, bx, ef, N int32
	var O, eg, eh, ei, by, bz, bA, ej, ek, el, em, bB, bC, en, P, Q int32
	var eo, ep, eq, bD, bE, bF, er, es, et, eu, fd, bG, bH, ev, R, S int32
	var ew, ex, ey, bI, bJ, bK, ez, eA, eB, eC, bL, bM, eD, T, U, eE int32
	var eF, eG, bN, bO, bP, eH, eI, eJ, eK, fe, bQ, bR, eL, V, W, eM int32
	var eN, eO, bS, bT, bU, eP, eQ, eR, eS, ff, eT, bV, bW, eU, X, Y int32
	var eV, eW, eX, bX, bY, bZ, eY, eZ, e0, e1, e2, b0 int32
	c = l0 + 16
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if e3&32 == 0 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(c)))
	ae = 25612016
	af = e4
	b9 = 3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if g != 0 {
		goto e
	}
	ca = 0
f:
	if ca == 0 {
		goto g
	}
	if uint32((f-65)&255) < 26 {
		goto h
	}
	ag = f
i:
	if uint32((g-65)&255) < 26 {
		goto j
	}
	ah = g
k:
	if ag == ah&255 {
		goto l
	}
	if base.I32_extend8_s(ah) < base.I32_extend8_s(ag) {
		goto m
	}
	ce = -1
n:
	cf = ce
o:
	cg = cf
p:
	if cg != 0 {
		goto q
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return b0
b:
	bV = 25612060
	bW = eT
	eU = 3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if Y != 0 {
		goto s
	}
	eV = 0
t:
	if eV == 0 {
		goto u
	}
	if uint32((X-65)&255) < 26 {
		goto v
	}
	bX = X
w:
	if uint32((Y-65)&255) < 26 {
		goto x
	}
	bY = Y
y:
	if bX == bY&255 {
		goto z
	}
	if base.I32_extend8_s(bY) < base.I32_extend8_s(bX) {
		goto A
	}
	eZ = -1
B:
	e0 = eZ
C:
	e1 = e0
D:
	if e1 != 0 {
		goto E
	}
	e2 = 12
F:
	b0 = e2
	goto a
G:
	fe = *(*int32)(unsafe.Add(b, uint32(c)))
	bQ = 25612056
	bR = fe
	eL = 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(bR))))
	if W != 0 {
		goto I
	}
	eM = 0
J:
	if eM == 0 {
		goto K
	}
	if uint32((V-65)&255) < 26 {
		goto L
	}
	bS = V
M:
	if uint32((W-65)&255) < 26 {
		goto N
	}
	bT = W
O:
	if bS == bT&255 {
		goto P
	}
	if base.I32_extend8_s(bT) < base.I32_extend8_s(bS) {
		goto Q
	}
	eQ = -1
R:
	eR = eQ
S:
	eS = eR
T:
	if eS == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(b, uint32(c)))
	eT = ff
	goto b
V:
	bL = 25612056
	bM = c
	eD = 3
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	if U != 0 {
		goto X
	}
	eE = 0
Y:
	if eE == 0 {
		goto Z
	}
	if uint32((T-65)&255) < 26 {
		goto aa
	}
	bN = T
ab:
	if uint32((U-65)&255) < 26 {
		goto ac
	}
	bO = U
ad:
	if bN == bO&255 {
		goto ae
	}
	if base.I32_extend8_s(bO) < base.I32_extend8_s(bN) {
		goto af
	}
	eI = -1
ag:
	eJ = eI
ah:
	eK = eJ
ai:
	if eK != 0 {
		eT = c
		goto b
	}
	m.StepsLeft = a
	return 11
aj:
	fd = *(*int32)(unsafe.Add(b, uint32(c)))
	bG = 25612052
	bH = fd
	ev = 3
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if S != 0 {
		goto al
	}
	ew = 0
am:
	if ew == 0 {
		goto an
	}
	if uint32((R-65)&255) < 26 {
		goto ao
	}
	bI = R
ap:
	if uint32((S-65)&255) < 26 {
		goto aq
	}
	bJ = S
ar:
	if bI == bJ&255 {
		goto as
	}
	if base.I32_extend8_s(bJ) < base.I32_extend8_s(bI) {
		goto at
	}
	eA = -1
au:
	eB = eA
av:
	eC = eB
aw:
	if eC != 0 {
		goto G
	}
	m.StepsLeft = a
	return 10
ax:
	bB = 25612052
	bC = c
	en = 3
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	if Q != 0 {
		goto az
	}
	eo = 0
aA:
	if eo == 0 {
		goto aB
	}
	if uint32((P-65)&255) < 26 {
		goto aC
	}
	bD = P
aD:
	if uint32((Q-65)&255) < 26 {
		goto aE
	}
	bE = Q
aF:
	if bD == bE&255 {
		goto aG
	}
	if base.I32_extend8_s(bE) < base.I32_extend8_s(bD) {
		goto aH
	}
	es = -1
aI:
	et = es
aJ:
	eu = et
aK:
	if eu != 0 {
		goto V
	}
	m.StepsLeft = a
	return 10
aL:
	fc = *(*int32)(unsafe.Add(b, uint32(c)))
	bw = 25612048
	bx = fc
	ef = 3
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if O != 0 {
		goto aN
	}
	eg = 0
aO:
	if eg == 0 {
		goto aP
	}
	if uint32((N-65)&255) < 26 {
		goto aQ
	}
	by = N
aR:
	if uint32((O-65)&255) < 26 {
		goto aS
	}
	bz = O
aT:
	if by == bz&255 {
		goto aU
	}
	if base.I32_extend8_s(bz) < base.I32_extend8_s(by) {
		goto aV
	}
	ek = -1
aW:
	el = ek
aX:
	em = el
aY:
	if em != 0 {
		goto aj
	}
	m.StepsLeft = a
	return 9
aZ:
	br = 25612048
	bs = c
	d7 = 3
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if L != 0 {
		goto a1
	}
	d8 = 0
a2:
	if d8 == 0 {
		goto a3
	}
	if uint32((K-65)&255) < 26 {
		goto a4
	}
	bt = K
a5:
	if uint32((L-65)&255) < 26 {
		goto a6
	}
	bu = L
a7:
	if bt == bu&255 {
		goto a8
	}
	if base.I32_extend8_s(bu) < base.I32_extend8_s(bt) {
		goto a9
	}
	ec = -1
ba:
	ed = ec
bb:
	ee = ed
bc:
	if ee != 0 {
		goto ax
	}
	m.StepsLeft = a
	return 9
bd:
	fb = *(*int32)(unsafe.Add(b, uint32(c)))
	bm = 25612044
	bn = fb
	dZ = 3
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	if J != 0 {
		goto bf
	}
	d0 = 0
bg:
	if d0 == 0 {
		goto bh
	}
	if uint32((I-65)&255) < 26 {
		goto bi
	}
	bo = I
bj:
	if uint32((J-65)&255) < 26 {
		goto bk
	}
	bp = J
bl:
	if bo == bp&255 {
		goto bm
	}
	if base.I32_extend8_s(bp) < base.I32_extend8_s(bo) {
		goto bn
	}
	d4 = -1
bo:
	d5 = d4
bp:
	d6 = d5
bq:
	if d6 != 0 {
		goto aL
	}
	m.StepsLeft = a
	return 8
br:
	bh = 25612044
	bi = c
	dR = 3
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if H != 0 {
		goto bt
	}
	dS = 0
bu:
	if dS == 0 {
		goto bv
	}
	if uint32((G-65)&255) < 26 {
		goto bw
	}
	bj = G
bx:
	if uint32((H-65)&255) < 26 {
		goto by
	}
	bk = H
bz:
	if bj == bk&255 {
		goto bA
	}
	if base.I32_extend8_s(bk) < base.I32_extend8_s(bj) {
		goto bB
	}
	dW = -1
bC:
	dX = dW
bD:
	dY = dX
bE:
	if dY != 0 {
		goto aZ
	}
	m.StepsLeft = a
	return 8
bF:
	fa = *(*int32)(unsafe.Add(b, uint32(c)))
	bc = 25612040
	bd = fa
	dJ = 3
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if F != 0 {
		goto bH
	}
	dK = 0
bI:
	if dK == 0 {
		goto bJ
	}
	if uint32((E-65)&255) < 26 {
		goto bK
	}
	be = E
bL:
	if uint32((F-65)&255) < 26 {
		goto bM
	}
	bf = F
bN:
	if be == bf&255 {
		goto bO
	}
	if base.I32_extend8_s(bf) < base.I32_extend8_s(be) {
		goto bP
	}
	dO = -1
bQ:
	dP = dO
bR:
	dQ = dP
bS:
	if dQ != 0 {
		goto bd
	}
	m.StepsLeft = a
	return 7
bT:
	a7 = 25612040
	a8 = c
	dB = 3
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if D != 0 {
		goto bV
	}
	dC = 0
bW:
	if dC == 0 {
		goto bX
	}
	if uint32((C-65)&255) < 26 {
		goto bY
	}
	a9 = C
bZ:
	if uint32((D-65)&255) < 26 {
		goto b0
	}
	ba = D
b1:
	if a9 == ba&255 {
		goto b2
	}
	if base.I32_extend8_s(ba) < base.I32_extend8_s(a9) {
		goto b3
	}
	dG = -1
b4:
	dH = dG
b5:
	dI = dH
b6:
	if dI != 0 {
		goto br
	}
	m.StepsLeft = a
	return 7
b7:
	e9 = *(*int32)(unsafe.Add(b, uint32(c)))
	a2 = 25612036
	a3 = e9
	dt = 3
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if B != 0 {
		goto b9
	}
	du = 0
ca:
	if du == 0 {
		goto cb
	}
	if uint32((A-65)&255) < 26 {
		goto cc
	}
	a4 = A
cd:
	if uint32((B-65)&255) < 26 {
		goto ce
	}
	a5 = B
cf:
	if a4 == a5&255 {
		goto cg
	}
	if base.I32_extend8_s(a5) < base.I32_extend8_s(a4) {
		goto ch
	}
	dy = -1
ci:
	dz = dy
cj:
	dA = dz
ck:
	if dA != 0 {
		goto bF
	}
	m.StepsLeft = a
	return 6
cl:
	aX = 25612036
	aY = c
	dl = 3
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if z != 0 {
		goto cn
	}
	dm = 0
co:
	if dm == 0 {
		goto cp
	}
	if uint32((y-65)&255) < 26 {
		goto cq
	}
	aZ = y
cr:
	if uint32((z-65)&255) < 26 {
		goto cs
	}
	a0 = z
ct:
	if aZ == a0&255 {
		goto cu
	}
	if base.I32_extend8_s(a0) < base.I32_extend8_s(aZ) {
		goto cv
	}
	dq = -1
cw:
	dr = dq
cx:
	ds = dr
cy:
	if ds != 0 {
		goto bT
	}
	m.StepsLeft = a
	return 6
cz:
	e8 = *(*int32)(unsafe.Add(b, uint32(c)))
	aS = 25612032
	aT = e8
	dd = 3
cA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if x != 0 {
		goto cB
	}
	de = 0
cC:
	if de == 0 {
		goto cD
	}
	if uint32((w-65)&255) < 26 {
		goto cE
	}
	aU = w
cF:
	if uint32((x-65)&255) < 26 {
		goto cG
	}
	aV = x
cH:
	if aU == aV&255 {
		goto cI
	}
	if base.I32_extend8_s(aV) < base.I32_extend8_s(aU) {
		goto cJ
	}
	di = -1
cK:
	dj = di
cL:
	dk = dj
cM:
	if dk != 0 {
		goto b7
	}
	m.StepsLeft = a
	return 5
cN:
	aN = 25612032
	aO = c
	c5 = 3
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if v != 0 {
		goto cP
	}
	c6 = 0
cQ:
	if c6 == 0 {
		goto cR
	}
	if uint32((u-65)&255) < 26 {
		goto cS
	}
	aP = u
cT:
	if uint32((v-65)&255) < 26 {
		goto cU
	}
	aQ = v
cV:
	if aP == aQ&255 {
		goto cW
	}
	if base.I32_extend8_s(aQ) < base.I32_extend8_s(aP) {
		goto cX
	}
	da = -1
cY:
	db = da
cZ:
	dc = db
c0:
	if dc != 0 {
		goto cl
	}
	m.StepsLeft = a
	return 5
c1:
	cO = 3
	e6 = *(*int32)(unsafe.Add(b, uint32(c)))
	aD = 25612024
	aE = e6
	cP = cO
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if r != 0 {
		goto c3
	}
	cQ = 0
c4:
	if cQ == 0 {
		goto c5
	}
	if uint32((q-65)&255) < 26 {
		goto c6
	}
	aF = q
c7:
	if uint32((r-65)&255) < 26 {
		goto c8
	}
	aG = r
c9:
	if aF == aG&255 {
		goto da
	}
	if base.I32_extend8_s(aG) < base.I32_extend8_s(aF) {
		goto db
	}
	cU = -1
dc:
	cV = cU
dd:
	cW = cV
de:
	if cW == 0 {
		b0 = cO
		goto a
	}
	e7 = *(*int32)(unsafe.Add(b, uint32(c)))
	aI = 25612028
	aJ = e7
	cX = 3
df:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if t != 0 {
		goto dg
	}
	cY = 0
dh:
	if cY == 0 {
		goto di
	}
	if uint32((s-65)&255) < 26 {
		goto dj
	}
	aK = s
dk:
	if uint32((t-65)&255) < 26 {
		goto dl
	}
	aL = t
dm:
	if aK == aL&255 {
		goto dn
	}
	if base.I32_extend8_s(aL) < base.I32_extend8_s(aK) {
		goto do
	}
	c2 = -1
dp:
	c3 = c2
dq:
	c4 = c3
dr:
	if c4 != 0 {
		goto cz
	}
	m.StepsLeft = a
	return 4
ds:
	cx = 3
	at = 25612024
	au = c
	cy = cx
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if n != 0 {
		goto du
	}
	cz = 0
dv:
	if cz == 0 {
		goto dw
	}
	if uint32((l-65)&255) < 26 {
		goto dx
	}
	av = l
dy:
	if uint32((n-65)&255) < 26 {
		goto dz
	}
	aw = n
dA:
	if av == aw&255 {
		goto dB
	}
	if base.I32_extend8_s(aw) < base.I32_extend8_s(av) {
		goto dC
	}
	cD = -1
dD:
	cE = cD
dE:
	cF = cE
dF:
	if cF == 0 {
		b0 = cx
		goto a
	}
	ay = 25612028
	az = c
	cG = 3
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if p != 0 {
		goto dH
	}
	cH = 0
dI:
	if cH == 0 {
		goto dJ
	}
	if uint32((o-65)&255) < 26 {
		goto dK
	}
	aA = o
dL:
	if uint32((p-65)&255) < 26 {
		goto dM
	}
	aB = p
dN:
	if aA == aB&255 {
		goto dO
	}
	if base.I32_extend8_s(aB) < base.I32_extend8_s(aA) {
		goto dP
	}
	cL = -1
dQ:
	cM = cL
dR:
	cN = cM
dS:
	if cN != 0 {
		goto cN
	}
	m.StepsLeft = a
	return 4
q:
	e5 = *(*int32)(unsafe.Add(b, uint32(c)))
	ao = 25612020
	ap = e5
	cp = 3
dT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if k != 0 {
		goto dU
	}
	cq = 0
dV:
	if cq == 0 {
		goto dW
	}
	if uint32((j-65)&255) < 26 {
		goto dX
	}
	aq = j
dY:
	if uint32((k-65)&255) < 26 {
		goto dZ
	}
	ar = k
d0:
	if aq == ar&255 {
		goto d1
	}
	if base.I32_extend8_s(ar) < base.I32_extend8_s(aq) {
		goto d2
	}
	cu = -1
d3:
	cv = cu
d4:
	cw = cv
d5:
	if cw != 0 {
		goto c1
	}
	m.StepsLeft = a
	return 2
d6:
	aj = 25612020
	ak = c
	ch = 3
d7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if i != 0 {
		goto d8
	}
	ci = 0
d9:
	if ci == 0 {
		goto ea
	}
	if uint32((h-65)&255) < 26 {
		goto eb
	}
	al = h
ec:
	if uint32((i-65)&255) < 26 {
		goto ed
	}
	am = i
ee:
	if al == am&255 {
		goto ef
	}
	if base.I32_extend8_s(am) < base.I32_extend8_s(al) {
		goto eg
	}
	cm = -1
eh:
	cn = cm
ei:
	co = cn
ej:
	if co != 0 {
		goto ds
	}
	m.StepsLeft = a
	return 2
c:
	Z = 25612016
	aa = c
	b1 = 3
ek:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if e != 0 {
		goto el
	}
	b2 = 0
em:
	if b2 == 0 {
		goto en
	}
	if uint32((d-65)&255) < 26 {
		goto eo
	}
	ab = d
ep:
	if uint32((e-65)&255) < 26 {
		goto eq
	}
	ac = e
er:
	if ab == ac&255 {
		goto es
	}
	if base.I32_extend8_s(ac) < base.I32_extend8_s(ab) {
		goto et
	}
	b6 = -1
eu:
	b7 = b6
ev:
	b8 = b7
ew:
	if b8 != 0 {
		goto d6
	}
	m.StepsLeft = a
	return 1
el:
	b2 = d
	goto em
en:
	if e&255 != 0 {
		goto ex
	}
	b3 = 0
ey:
	if d != 0 {
		goto ez
	}
	b4 = b3
eA:
	b8 = b4
	goto ew
ex:
	b3 = -1
	goto ey
ez:
	b4 = 1
	goto eA
eo:
	ab = d | 32
	goto ep
eq:
	ac = e | 32
	goto er
es:
	ad = 1
	b5 = b1 - ad
	if b5 == 0 {
		b7 = 0
		goto ev
	}
	Z = Z + ad
	aa = aa + ad
	b1 = b5
	goto ek
et:
	b6 = 1
	goto eu
e:
	ca = f
	goto f
g:
	if g&255 != 0 {
		goto eB
	}
	cb = 0
eC:
	if f != 0 {
		goto eD
	}
	cc = cb
eE:
	cg = cc
	goto p
eB:
	cb = -1
	goto eC
eD:
	cc = 1
	goto eE
h:
	ag = f | 32
	goto i
j:
	ah = g | 32
	goto k
l:
	ai = 1
	cd = b9 - ai
	if cd == 0 {
		cf = 0
		goto o
	}
	ae = ae + ai
	af = af + ai
	b9 = cd
	goto d
m:
	ce = 1
	goto n
d8:
	ci = h
	goto d9
ea:
	if i&255 != 0 {
		goto eF
	}
	cj = 0
eG:
	if h != 0 {
		goto eH
	}
	ck = cj
eI:
	co = ck
	goto ej
eF:
	cj = -1
	goto eG
eH:
	ck = 1
	goto eI
eb:
	al = h | 32
	goto ec
ed:
	am = i | 32
	goto ee
ef:
	an = 1
	cl = ch - an
	if cl == 0 {
		cn = 0
		goto ei
	}
	aj = aj + an
	ak = ak + an
	ch = cl
	goto d7
eg:
	cm = 1
	goto eh
dU:
	cq = j
	goto dV
dW:
	if k&255 != 0 {
		goto eJ
	}
	cr = 0
eK:
	if j != 0 {
		goto eL
	}
	cs = cr
eM:
	cw = cs
	goto d5
eJ:
	cr = -1
	goto eK
eL:
	cs = 1
	goto eM
dX:
	aq = j | 32
	goto dY
dZ:
	ar = k | 32
	goto d0
d1:
	as = 1
	ct = cp - as
	if ct == 0 {
		cv = 0
		goto d4
	}
	ao = ao + as
	ap = ap + as
	cp = ct
	goto dT
d2:
	cu = 1
	goto d3
du:
	cz = l
	goto dv
dw:
	if n&255 != 0 {
		goto eN
	}
	cA = 0
eO:
	if l != 0 {
		goto eP
	}
	cB = cA
eQ:
	cF = cB
	goto dF
eN:
	cA = -1
	goto eO
eP:
	cB = 1
	goto eQ
dx:
	av = l | 32
	goto dy
dz:
	aw = n | 32
	goto dA
dB:
	ax = 1
	cC = cy - ax
	if cC == 0 {
		cE = 0
		goto dE
	}
	at = at + ax
	au = au + ax
	cy = cC
	goto dt
dC:
	cD = 1
	goto dD
dH:
	cH = o
	goto dI
dJ:
	if p&255 != 0 {
		goto eR
	}
	cI = 0
eS:
	if o != 0 {
		goto eT
	}
	cJ = cI
eU:
	cN = cJ
	goto dS
eR:
	cI = -1
	goto eS
eT:
	cJ = 1
	goto eU
dK:
	aA = o | 32
	goto dL
dM:
	aB = p | 32
	goto dN
dO:
	aC = 1
	cK = cG - aC
	if cK == 0 {
		cM = 0
		goto dR
	}
	ay = ay + aC
	az = az + aC
	cG = cK
	goto dG
dP:
	cL = 1
	goto dQ
c3:
	cQ = q
	goto c4
c5:
	if r&255 != 0 {
		goto eV
	}
	cR = 0
eW:
	if q != 0 {
		goto eX
	}
	cS = cR
eY:
	cW = cS
	goto de
eV:
	cR = -1
	goto eW
eX:
	cS = 1
	goto eY
c6:
	aF = q | 32
	goto c7
c8:
	aG = r | 32
	goto c9
da:
	aH = 1
	cT = cP - aH
	if cT == 0 {
		cV = 0
		goto dd
	}
	aD = aD + aH
	aE = aE + aH
	cP = cT
	goto c2
db:
	cU = 1
	goto dc
dg:
	cY = s
	goto dh
di:
	if t&255 != 0 {
		goto eZ
	}
	cZ = 0
e0:
	if s != 0 {
		goto e1
	}
	c0 = cZ
e2:
	c4 = c0
	goto dr
eZ:
	cZ = -1
	goto e0
e1:
	c0 = 1
	goto e2
dj:
	aK = s | 32
	goto dk
dl:
	aL = t | 32
	goto dm
dn:
	aM = 1
	c1 = cX - aM
	if c1 == 0 {
		c3 = 0
		goto dq
	}
	aI = aI + aM
	aJ = aJ + aM
	cX = c1
	goto df
do:
	c2 = 1
	goto dp
cP:
	c6 = u
	goto cQ
cR:
	if v&255 != 0 {
		goto e3
	}
	c7 = 0
e4:
	if u != 0 {
		goto e5
	}
	c8 = c7
e6:
	dc = c8
	goto c0
e3:
	c7 = -1
	goto e4
e5:
	c8 = 1
	goto e6
cS:
	aP = u | 32
	goto cT
cU:
	aQ = v | 32
	goto cV
cW:
	aR = 1
	c9 = c5 - aR
	if c9 == 0 {
		db = 0
		goto cZ
	}
	aN = aN + aR
	aO = aO + aR
	c5 = c9
	goto cO
cX:
	da = 1
	goto cY
cB:
	de = w
	goto cC
cD:
	if x&255 != 0 {
		goto e7
	}
	df = 0
e8:
	if w != 0 {
		goto e9
	}
	dg = df
fa:
	dk = dg
	goto cM
e7:
	df = -1
	goto e8
e9:
	dg = 1
	goto fa
cE:
	aU = w | 32
	goto cF
cG:
	aV = x | 32
	goto cH
cI:
	aW = 1
	dh = dd - aW
	if dh == 0 {
		dj = 0
		goto cL
	}
	aS = aS + aW
	aT = aT + aW
	dd = dh
	goto cA
cJ:
	di = 1
	goto cK
cn:
	dm = y
	goto co
cp:
	if z&255 != 0 {
		goto fb
	}
	dn = 0
fc:
	if y != 0 {
		goto fd
	}
	do = dn
fe:
	ds = do
	goto cy
fb:
	dn = -1
	goto fc
fd:
	do = 1
	goto fe
cq:
	aZ = y | 32
	goto cr
cs:
	a0 = z | 32
	goto ct
cu:
	a1 = 1
	dp = dl - a1
	if dp == 0 {
		dr = 0
		goto cx
	}
	aX = aX + a1
	aY = aY + a1
	dl = dp
	goto cm
cv:
	dq = 1
	goto cw
b9:
	du = A
	goto ca
cb:
	if B&255 != 0 {
		goto ff
	}
	dv = 0
fg:
	if A != 0 {
		goto fh
	}
	dw = dv
fi:
	dA = dw
	goto ck
ff:
	dv = -1
	goto fg
fh:
	dw = 1
	goto fi
cc:
	a4 = A | 32
	goto cd
ce:
	a5 = B | 32
	goto cf
cg:
	a6 = 1
	dx = dt - a6
	if dx == 0 {
		dz = 0
		goto cj
	}
	a2 = a2 + a6
	a3 = a3 + a6
	dt = dx
	goto b8
ch:
	dy = 1
	goto ci
bV:
	dC = C
	goto bW
bX:
	if D&255 != 0 {
		goto fj
	}
	dD = 0
fk:
	if C != 0 {
		goto fl
	}
	dE = dD
fm:
	dI = dE
	goto b6
fj:
	dD = -1
	goto fk
fl:
	dE = 1
	goto fm
bY:
	a9 = C | 32
	goto bZ
b0:
	ba = D | 32
	goto b1
b2:
	bb = 1
	dF = dB - bb
	if dF == 0 {
		dH = 0
		goto b5
	}
	a7 = a7 + bb
	a8 = a8 + bb
	dB = dF
	goto bU
b3:
	dG = 1
	goto b4
bH:
	dK = E
	goto bI
bJ:
	if F&255 != 0 {
		goto fn
	}
	dL = 0
fo:
	if E != 0 {
		goto fp
	}
	dM = dL
fq:
	dQ = dM
	goto bS
fn:
	dL = -1
	goto fo
fp:
	dM = 1
	goto fq
bK:
	be = E | 32
	goto bL
bM:
	bf = F | 32
	goto bN
bO:
	bg = 1
	dN = dJ - bg
	if dN == 0 {
		dP = 0
		goto bR
	}
	bc = bc + bg
	bd = bd + bg
	dJ = dN
	goto bG
bP:
	dO = 1
	goto bQ
bt:
	dS = G
	goto bu
bv:
	if H&255 != 0 {
		goto fr
	}
	dT = 0
fs:
	if G != 0 {
		goto ft
	}
	dU = dT
fu:
	dY = dU
	goto bE
fr:
	dT = -1
	goto fs
ft:
	dU = 1
	goto fu
bw:
	bj = G | 32
	goto bx
by:
	bk = H | 32
	goto bz
bA:
	bl = 1
	dV = dR - bl
	if dV == 0 {
		dX = 0
		goto bD
	}
	bh = bh + bl
	bi = bi + bl
	dR = dV
	goto bs
bB:
	dW = 1
	goto bC
bf:
	d0 = I
	goto bg
bh:
	if J&255 != 0 {
		goto fv
	}
	d1 = 0
fw:
	if I != 0 {
		goto fx
	}
	d2 = d1
fy:
	d6 = d2
	goto bq
fv:
	d1 = -1
	goto fw
fx:
	d2 = 1
	goto fy
bi:
	bo = I | 32
	goto bj
bk:
	bp = J | 32
	goto bl
bm:
	bq = 1
	d3 = dZ - bq
	if d3 == 0 {
		d5 = 0
		goto bp
	}
	bm = bm + bq
	bn = bn + bq
	dZ = d3
	goto be
bn:
	d4 = 1
	goto bo
a1:
	d8 = K
	goto a2
a3:
	if L&255 != 0 {
		goto fz
	}
	d9 = 0
fA:
	if K != 0 {
		goto fB
	}
	ea = d9
fC:
	ee = ea
	goto bc
fz:
	d9 = -1
	goto fA
fB:
	ea = 1
	goto fC
a4:
	bt = K | 32
	goto a5
a6:
	bu = L | 32
	goto a7
a8:
	bv = 1
	eb = d7 - bv
	if eb == 0 {
		ed = 0
		goto bb
	}
	br = br + bv
	bs = bs + bv
	d7 = eb
	goto a0
a9:
	ec = 1
	goto ba
aN:
	eg = N
	goto aO
aP:
	if O&255 != 0 {
		goto fD
	}
	eh = 0
fE:
	if N != 0 {
		goto fF
	}
	ei = eh
fG:
	em = ei
	goto aY
fD:
	eh = -1
	goto fE
fF:
	ei = 1
	goto fG
aQ:
	by = N | 32
	goto aR
aS:
	bz = O | 32
	goto aT
aU:
	bA = 1
	ej = ef - bA
	if ej == 0 {
		el = 0
		goto aX
	}
	bw = bw + bA
	bx = bx + bA
	ef = ej
	goto aM
aV:
	ek = 1
	goto aW
az:
	eo = P
	goto aA
aB:
	if Q&255 != 0 {
		goto fH
	}
	ep = 0
fI:
	if P != 0 {
		goto fJ
	}
	eq = ep
fK:
	eu = eq
	goto aK
fH:
	ep = -1
	goto fI
fJ:
	eq = 1
	goto fK
aC:
	bD = P | 32
	goto aD
aE:
	bE = Q | 32
	goto aF
aG:
	bF = 1
	er = en - bF
	if er == 0 {
		et = 0
		goto aJ
	}
	bB = bB + bF
	bC = bC + bF
	en = er
	goto ay
aH:
	es = 1
	goto aI
al:
	ew = R
	goto am
an:
	if S&255 != 0 {
		goto fL
	}
	ex = 0
fM:
	if R != 0 {
		goto fN
	}
	ey = ex
fO:
	eC = ey
	goto aw
fL:
	ex = -1
	goto fM
fN:
	ey = 1
	goto fO
ao:
	bI = R | 32
	goto ap
aq:
	bJ = S | 32
	goto ar
as:
	bK = 1
	ez = ev - bK
	if ez == 0 {
		eB = 0
		goto av
	}
	bG = bG + bK
	bH = bH + bK
	ev = ez
	goto ak
at:
	eA = 1
	goto au
X:
	eE = T
	goto Y
Z:
	if U&255 != 0 {
		goto fP
	}
	eF = 0
fQ:
	if T != 0 {
		goto fR
	}
	eG = eF
fS:
	eK = eG
	goto ai
fP:
	eF = -1
	goto fQ
fR:
	eG = 1
	goto fS
aa:
	bN = T | 32
	goto ab
ac:
	bO = U | 32
	goto ad
ae:
	bP = 1
	eH = eD - bP
	if eH == 0 {
		eJ = 0
		goto ah
	}
	bL = bL + bP
	bM = bM + bP
	eD = eH
	goto W
af:
	eI = 1
	goto ag
I:
	eM = V
	goto J
K:
	if W&255 != 0 {
		goto fT
	}
	eN = 0
fU:
	if V != 0 {
		goto fV
	}
	eO = eN
fW:
	eS = eO
	goto T
fT:
	eN = -1
	goto fU
fV:
	eO = 1
	goto fW
L:
	bS = V | 32
	goto M
N:
	bT = W | 32
	goto O
P:
	bU = 1
	eP = eL - bU
	if eP == 0 {
		eR = 0
		goto S
	}
	bQ = bQ + bU
	bR = bR + bU
	eL = eP
	goto H
Q:
	eQ = 1
	goto R
U:
	m.StepsLeft = a
	return 11
s:
	eV = X
	goto t
u:
	if Y&255 != 0 {
		goto fX
	}
	eW = 0
fY:
	if X != 0 {
		goto fZ
	}
	eX = eW
f0:
	e1 = eX
	goto D
fX:
	eW = -1
	goto fY
fZ:
	eX = 1
	goto f0
v:
	bX = X | 32
	goto w
x:
	bY = Y | 32
	goto y
z:
	bZ = 1
	eY = eU - bZ
	if eY == 0 {
		e0 = 0
		goto C
	}
	bV = bV + bZ
	bW = bW + bZ
	eU = eY
	goto r
A:
	eZ = 1
	goto B
E:
	e2 = 13
	goto F
}
func Fn693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bV, bW, bX, bY, bZ, H, b0, b1, b2, b3, a2, a3, a4, aB, b4 int32
	var b5, b6, b7, b8, b9, ca, g, cb, cc, aC, a5, cd, aD, a6, ce, cf int32
	var cg, I, J, q, ch, a7, a8, ci, cj, ck, cl, cm, aE, cn, co, cp int32
	var K, L, a9, cq, cr, cs, ct, cu, cv, cw, ba, cx, cy, bb, r, cz int32
	var bc, cA, cB, aF, cC, cD, cE, cF, bd, cG, cH, be, aG, cI, cJ, cK int32
	var cL, cM, cN, aH, cO, cP, cQ, bf, cR, N, cS, O, cT, cU, bg, aI int32
	var bh, cV, cW, cX, P, s, cY, aJ, cZ, c0, c1, c2, c3, t, c4, c5 int32
	var c6, c7, c8, c, u, d, bi, i, c9, da, db, dc, dd, de, df, v int32
	var dg, w, dh, di, aK, aL, dj, bj, dk, dl, j, dm, bk, dn, e, x int32
	var do, dp, dq, bl, dr, ds, bm, dt, aM, du, dv, Q, dw, dx, dy, bn int32
	var bo, dz, y, R, S, dA, dB, dC, T, U, V, W, dD, dE, dF, dG int32
	var dH, dI, z, dJ, dK, dL, X, bp, dM, bq, dN, Y, aN, dO, aO, dP int32
	var dQ, dR, dS, dT, aP, dU, dV, dW, Z, br, bs, dX, dY, dZ, d0, d1 int32
	var d2, d3, aa, d4, d5, aQ, f, ab, d6, bt, d7, d8, k, d9, ea, ac int32
	var eb, ec, ad, ae, ed, bu, ee, ef, A, l, eg, eh, af, ei, ej, ek int32
	var aR, aS, el, aT, aU, aV, aW, em, en, eo, ep, eq, er, aX, es, et int32
	var eu, bv, ev, bw, bx, B, ew, ag, ex, ey, ez, ah, eA, ai, eB, eC int32
	var eD, eE, eF, aj, eG, eH, eI, eJ, h, by, bz, bA, eK, eL, eM, eN int32
	var eO, eP, eQ, C, eR, eS, eT, D, ak, al, eU, bB, am, eV, bC, eW int32
	var eX, bD, eY, an, ao, eZ, e0, bE, e1, ap, e2, aq, e3, e4, e5, ar int32
	var as, e6, e7, e8, bF, e9, at, bG, fa, fb, fc, bH, fd, au, av, aw int32
	var ax, fe, ff, fg, fh, fi, fj, ay, fk, fl, fm, az, fn, bI, fo, fp int32
	var bJ, aY, bK, bL, fq, aZ, fr, fs, ft, fu, fv, bM, fw, fx, E, bN int32
	var fy, fz, fA, fB, fC, fD, fE, a0, fF, fG, bO, F, bP, fH, fI, bQ int32
	var fJ, fK, fL, fM, a1, fN, bR, fO, fP, bS, bT, fQ, fR, fS, fT, fU int32
	var fV, bU, fW, fX, fY, fZ, f0, f1, n, o, p, f2, f3, f4, f5, f6 int32
	var f7, aA, f8, f9, ga int32
	_ = dp
	G = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	a2 = l0
	a3 = G
	a4 = G
	aB = G
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	g = G
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	I = a2
	J = a3
	q = a4
r:
	ch = m.G1
	a7 = 0
	if base.B2i32(ch == a7)|base.B2i32(g == a7) != 0 {
		goto s
	}
	N = I
t:
	cS = m.G1
	if cS != 0 {
		goto u
	}
	O = base.B2i32(N != 2)
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	P = N
	s = O
x:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	bq = P
z:
	dN = m.G1
	if dN == 0 {
		bx = s
		B = 3
		goto A
	}
	Y = bq
	aN = s
B:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	bw = Y
D:
	bx = aN
	B = bw
A:
	ew = m.G1
	if ew != 0 {
		goto E
	}
	ag = q + 12
F:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	ah = ag
H:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	bI = B
J:
	fo = m.G1
	fp = m.G1
	if fp != 0 {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = bJ
	bK = base.B2i32(bJ == 0)
L:
	if bK != 0 {
		goto M
	}
	bL = 1
N:
	if bL != 0 {
		goto O
	}
P:
	f1 = m.G1
	if f1 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a2 = b0
	a3 = b3
	a4 = b1
	aB = b2
	goto n
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = p
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = n
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	m.StepsLeft = b
	return 0
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	g = ca
	goto p
q:
	cc = m.G0
	aC = 16
	a5 = cc - aC
	m.G0 = a5
	cd = m.G0
	aD = cd - aC
	m.G0 = aD
	m.StepsLeft = b - 1
	a6 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a6
	ce = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	m.G0 = aD + aC
	cg = *(*int32)(unsafe.Add(a, _consts[1]))
	I = cf
	J = cg
	q = a5
	goto r
s:
	a8 = 0
	ci = m.G1
	if ci == 2 {
		goto R
	}
	K = I
	L = J
	a9 = a8
S:
	cq = m.G1
	if cq == 2 {
		goto T
	}
	ba = a8
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	r = a9
W:
	cz = m.G1
	bc = 0
	if base.B2i32(cz == bc)|base.B2i32(ba == bc) != 0 {
		goto X
	}
	aF = K
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cR = m.G1
	if cR == 1 {
		n = I
		o = J
		p = 0
		goto a
	}
	N = bf
	goto t
R:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	co = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	K = cn
	L = co
	a9 = cp
	goto S
aa:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = K
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = r
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	bf = 0
	goto h
T:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ba = cw
	goto U
V:
	cy = m.G0
	bb = cy - 16
	m.G0 = bb
	r = bb
	goto W
X:
	m.StepsLeft = b - 1
	cA = Fn5144(m, K, 27882368)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aa
	}
	aF = cA
	goto Y
Z:
	if L == 3249 {
		goto ab
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	bd = *(*int32)(unsafe.Add(a, uint32(cF+48)))
	if bd == 0 {
		aG = 2
		goto i
	}
	m.StepsLeft = b - 1
	cG = Fn10069(m, bd, L, r+12)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cG != 0 {
		goto ac
	}
	be = 2
ad:
	aG = be
i:
	m.G0 = r + 16
	bf = aG
	goto h
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+52)))
	aG = cE
	goto i
ac:
	be = cH
	goto ad
u:
	O = J
	goto v
w:
	if O != 0 {
		Y = N
		aN = O
		goto B
	}
	cU = m.G0
	bg = 16
	aI = cU - bg
	m.G0 = aI
	m.StepsLeft = b - 1
	bh = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bh
	cV = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	m.G0 = aI + bg
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	P = cW
	s = cX
	goto x
y:
	aJ = 0
	cZ = m.G1
	if cZ == 2 {
		goto ae
	}
	c = P
	u = s
	d = 7
	bi = aJ
	i = aJ
af:
	c9 = m.G1
	if c9 == 2 {
		goto ag
	}
	v = aJ
ah:
	dg = m.G1
	if dg != 0 {
		goto ai
	}
	w = base.B2i32(c == 0)
aj:
	dh = m.G1
	if dh == 0 {
		goto ak
	}
	aL = w
al:
	dj = m.G1
	bj = 0
	if base.B2i32(dj == bj)|base.B2i32(v == bj) != 0 {
		goto am
	}
	j = aL
an:
	dm = m.G1
	if dm == 0 {
		goto ao
	}
	e = c
	x = i
ap:
	do = m.G1
	if do|x == 0 {
		goto aq
	}
	dq = m.G1
	if e != 0 {
		goto ar
	}
	bl = 1
as:
	if bl != 0 {
		goto at
	}
	Q = e
au:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(v == 2) != 0 {
		goto av
	}
	bn = Q
aw:
	bo = bn
ax:
	dz = m.G1
	if dz == 0 {
		goto ay
	}
	y = bo
	R = j
	S = x
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(v == 3) != 0 {
		goto az
	}
aA:
	dC = m.G1
	if dC == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bp = 1
	dM = m.G1
	if dM == bp {
		n = P
		o = s
		p = bp
		goto a
	}
	bq = X
	goto z
ae:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = c4
	u = c8
	d = c5
	bi = c6
	i = c7
	goto af
c:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = W
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = V
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	X = 0
	goto b
ag:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	v = df
	goto ah
ai:
	w = bi
	goto aj
ak:
	if w != 0 {
		y = c
		R = w
		S = i
		goto f
	}
	if c&3 != 0 {
		y = c
		R = w
		S = i
		goto f
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aK = di & 8
	if aK != 0 {
		y = c
		R = aK
		S = i
		goto f
	}
	aL = aK
	goto al
am:
	m.StepsLeft = b - 1
	dk = Fn5144(m, c, 27882368)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		T = c
		U = aL
		V = i
		W = 0
		goto c
	}
	j = dk
	goto an
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if u != 3249 {
		dn = *(*int32)(unsafe.Add(a, uint32(bk+48)))
		e = dn
		x = base.B2i32(d != 2)
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bk+52))) = d
	X = d
	goto b
aq:
	if e == 0 {
		bo = e
		goto ax
	}
	m.StepsLeft = b - 1
	dp = Fn10072(m, e, u)
	a = m.M
	b = m.StepsLeft
	X = d
	goto b
ar:
	bl = dq
	goto as
at:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 1) != 0 {
		goto aC
	}
	aM = e
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
aF:
	Q = aM
	goto au
aC:
	m.StepsLeft = b - 1
	ds = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dt = m.G1
	if dt == bm {
		T = e
		U = j
		V = x
		W = bm
		goto c
	}
	aM = ds
	goto aD
aE:
	dv = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(dv+48))) = aM
	goto aF
av:
	m.StepsLeft = b - 1
	dx = Fn10070(m, Q, u, d)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		T = Q
		U = j
		V = x
		W = 2
		goto c
	}
	bn = dx
	goto aw
ay:
	X = d
	goto b
az:
	m.StepsLeft = b - 1
	Fn5242(m, y, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		T = y
		U = R
		V = S
		W = 3
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aO = 0
	dP = m.G1
	if dP == 2 {
		goto aG
	}
	Z = Y
	br = aO
	bs = aO
aH:
	dX = m.G1
	if dX == 2 {
		goto aI
	}
	aa = aO
aJ:
	d4 = m.G1
	if d4 == 0 {
		goto aK
	}
	f = br
	ab = bs
aL:
	d6 = m.G1
	bt = 0
	if base.B2i32(d6 == bt)|base.B2i32(aa == bt) != 0 {
		goto aM
	}
	k = Z
aN:
	d9 = m.G1
	if d9 == 0 {
		goto aO
	}
	ac = ab
aP:
	eb = m.G1
	if eb == 0 {
		goto aQ
	}
	ad = k
	ae = f
aR:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aa == 1) != 0 {
		goto aS
	}
aT:
	ef = m.G1
	if ef == 0 {
		goto aU
	}
	A = ad
	l = ae
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	af = A
aX:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aa == 2) != 0 {
		goto aY
	}
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	aR = af
	aS = l
j:
	el = m.G1
	if el == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ev = m.G1
	if ev == 1 {
		n = Y
		o = aN
		p = 2
		goto a
	}
	bw = bv
	goto D
aG:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Z = dU
	br = dW
	bs = dV
	goto aH
g:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = aW
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aT
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aV
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 12
	bv = 0
	goto k
aI:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aa = d3
	goto aJ
aK:
	d5 = m.G0
	aQ = d5 - 32
	m.G0 = aQ
	f = aQ
	ab = aQ + 28
	goto aL
aM:
	m.StepsLeft = b - 1
	d7 = Fn7510(m, Z, ab)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aT = Z
		aU = f
		aV = ab
		aW = 0
		goto g
	}
	k = d7
	goto aN
aO:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ac = base.B2i32(ea == 0)
	goto aP
aQ:
	if ac != 0 {
		A = k
		l = f
		goto aV
	}
	if 4294934527 < uint32(k) {
		aR = k
		aS = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = ec
	ae = f + 16
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25368259, ae)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ee = m.G1
	if ee == bu {
		aT = ad
		aU = ae
		aV = ac
		aW = bu
		goto g
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	if uint32(A) < 65536 {
		aR = A
		aS = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	eh = *(*int32)(unsafe.Add(a, _consts[2]))
	af = eh
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5099(m, af, 25368312, l)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		aT = af
		aU = l
		aV = ac
		aW = 2
		goto g
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = aS + 32
	bv = aR & 65535
	goto k
E:
	ag = bx
	goto F
G:
	m.StepsLeft = b - 1
	ey = Fn5315(m, 474, 2, ag)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		n = B
		o = ag
		p = 3
		goto a
	}
	ah = ey
	goto H
I:
	ai = 0
	eB = m.G1
	if eB == 2 {
		goto a2
	}
	h = B
	by = ai
	bz = ai
	bA = ai
a3:
	eK = m.G1
	if eK == 2 {
		goto a4
	}
	C = ai
a5:
	eR = m.G1
	if eR == 0 {
		goto a6
	}
	D = by
	ak = bz
	al = bA
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	am = ak
a9:
	eV = m.G1
	bC = 0
	if base.B2i32(eV == bC)|base.B2i32(C == bC) != 0 {
		goto ba
	}
	bD = D
bb:
	eY = m.G1
	if eY == 0 {
		goto bc
	}
	an = bD
	ao = am
bd:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(C == 1) != 0 {
		goto be
	}
	ap = h
bf:
	e2 = m.G1
	if e2 != 0 {
		goto bg
	}
	aq = base.B2i32(ap != 2)
bh:
	e3 = m.G1
	if e3 == 0 {
		goto bi
	}
	ar = ap
	as = aq
bj:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(C == 2) != 0 {
		goto bk
	}
	bF = ar
bl:
	e9 = m.G1
	if e9 == 0 {
		goto bm
	}
	at = bF
	bG = as
bn:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(C == 3) != 0 {
		goto bo
	}
	bH = at
bp:
	fd = m.G1
	if fd == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fn = m.G1
	if fn == 1 {
		n = B
		o = ah
		p = 4
		goto a
	}
	bI = az
	goto J
a2:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aj)))
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = eG
	by = eJ
	bz = eH
	bA = eI
	goto a3
e:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ax
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = al
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	az = 0
	goto d
a4:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	C = eQ
	goto a5
a6:
	m.StepsLeft = b - 1
	eS = Fn10266(m)
	a = m.M
	b = m.StepsLeft
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	D = eS
	ak = base.B2i32(uint32((h-8)&65535) < 65529)
	al = eT
	goto a7
a8:
	if ak != 0 {
		an = D
		ao = ak
		goto bd
	}
	bB = 1
	am = (h<<(uint(bB)%32) | bB) & 65535
	goto a9
ba:
	m.StepsLeft = b - 1
	eW = Fn10269(m, D, al, am)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		au = h
		av = D
		aw = am
		ax = 0
		goto e
	}
	bD = eW
	goto bb
bc:
	az = h
	goto d
be:
	m.StepsLeft = b - 1
	e0 = Fn10268(m, an, al)
	a = m.M
	b = m.StepsLeft
	bE = 1
	e1 = m.G1
	if e1 == bE {
		au = h
		av = an
		aw = ao
		ax = bE
		goto e
	}
	ap = e0
	goto bf
bg:
	aq = an
	goto bh
bi:
	if aq != 0 {
		at = ap
		bG = aq
		goto bn
	}
	m.StepsLeft = b - 1
	e4 = Fn10266(m)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = e4
	as = e5
	goto bj
bk:
	m.StepsLeft = b - 1
	e7 = Fn10269(m, ar, as, 7)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		au = ar
		av = as
		aw = ao
		ax = 2
		goto e
	}
	bF = e7
	goto bl
bm:
	az = 3
	goto d
bo:
	m.StepsLeft = b - 1
	fb = Fn7511(m, at)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		au = at
		av = bG
		aw = ao
		ax = 3
		goto e
	}
	bH = fb
	goto bp
bq:
	az = bH
	goto d
K:
	aY = bI
	bK = aB
	goto L
M:
	bL = fo
	goto N
O:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 5) != 0 {
		goto br
	}
bs:
	f0 = m.G1
	if f0 == 0 {
		goto bt
	}
	goto P
br:
	aZ = 0
	fr = m.G1
	if fr == 2 {
		goto bu
	}
	E = aY
	bN = aZ
bv:
	fy = m.G1
	if fy == 2 {
		goto bw
	}
	a0 = aZ
bx:
	fF = m.G1
	if fF == 0 {
		goto by
	}
	F = bN
	bP = aZ
bz:
	fH = m.G1
	if fH == 0 {
		goto bA
	}
bB:
	fI = m.G1
	bQ = 0
	if base.B2i32(fI == bQ)|base.B2i32(a0 == bQ) != 0 {
		goto bC
	}
bD:
	fK = m.G1
	if fK == 0 {
		goto bE
	}
bF:
	fL = m.G1
	if fL == 0 {
		goto bG
	}
	a1 = F
bH:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(a0 == 1) != 0 {
		goto bI
	}
bJ:
	fP = m.G1
	if fP == 0 {
		goto bK
	}
bL:
	fZ = m.G1
	if fZ == 1 {
		n = aY
		o = ah
		p = 5
		goto a
	}
	goto bs
bu:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(bM)))
	fx = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	E = fw
	bN = fx
	goto bv
l:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bT
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = E
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	goto bL
bw:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	a0 = fE
	goto bx
by:
	fG = m.G0
	bO = fG - 16
	m.G0 = bO
	F = bO
	bP = base.B2i32(4294967287 < uint32(E-9))
	goto bz
bA:
	if bP != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, F)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bS = F
		bT = 0
		goto l
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	m.StepsLeft = b - 1
	fM = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	a1 = fM
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5308(m, a1, E)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fO = m.G1
	if fO == bR {
		bS = a1
		bT = bR
		goto l
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = q + 16
	m.StepsLeft = b
	return ah
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, y, z, A, B, C, c, D, E, F, G, H, I, J, K, L int32
	var N, O, f, g, n, o, p, q, h, i, j, k, s, P, Q, R int32
	var S, T, U, V, t, W, X, l, Y, u, Z, aa, b, ab, v, ac int32
	var w, ad, ae, af, ag, ah, ai, aj, ak, d, al, am, an int32
	var x, ao, ap, aq, ar, as, at, au, av int64
	r = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	f = l0
	g = l1
	n = l2
	o = l3
	p = l4
	q = l5
	h = l6
	i = l7
	j = l8
	k = l9
	s = r
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	t = r
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	l = s
f:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(t == u) != 0 {
		goto g
	}
	b = l
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 44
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
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f = D
	g = E
	n = F
	o = G
	p = H
	q = I
	h = J
	i = K
	j = L
	k = N
	s = O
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
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 44
	m.StepsLeft = e
	return 0
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = V
	goto d
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)+204))
	l = X
	goto f
g:
	m.StepsLeft = e - 1
	Z = Fn7443(m, l, 32, 92, 4)
	a = m.M
	e = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto j
	}
	b = Z
	goto h
i:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = x
	*(*int64)(unsafe.Add(a, uint32(b+12))) = x
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(base.B2i32(n == 150))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	v = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = v + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	w = ac & 32767
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w | ad<<15
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = av
	if g != 0 {
		goto k
	}
l:
	m.StepsLeft = e
	return b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae&-32768 | w
	goto l
}
func Fn1468(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var O, b, r, x, P, Q, y, R, S, z, k, T, A, U, B, C int32
	var l, D, n, V, W, c, E, X, f, i, o, s, p, j, Y, t int32
	var F, u, Z, aa, g, ab, ac, ad, ae, af, ag, ah, ai, h, q, v int32
	var w, G, aj, ak, al, H, I, J, am, K, an, d, ao, L int32
	var ap, aq, ar, N, as, at, au, av, aw, ax int64
	O = m.G0
	b = O - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	x = r - 24
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r-20)))
	if Q == 0 {
		goto b
	}
	y = r - 12
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25169329
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25370389
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aq
	S = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
d:
	L = 0
e:
	m.G0 = b + 80
	m.StepsLeft = e
	return L
b:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = z
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = k
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = T + k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = A + k
	U = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = U - k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = l0 + 112
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if z <= base.I32_extend8_s(l) {
		n = k
		goto a
	}
	if l&224 == 192 {
		n = 2
		goto a
	}
	if l&240 == 224 {
		n = 3
		goto a
	}
	if l&248 == 240 {
		goto f
	}
	D = 0
g:
	n = D
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n + C
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	as = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = at
	c = l0 + 148
	E = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if E == X {
		goto h
	}
	d = E
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = 15
	au = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ax
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	L = 1
	goto e
f:
	D = 4
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
h:
	f = l0 + 136
	i = l0 + 144
	o = l0 + 140
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != Y {
		h = s
		q = j
		v = p
		goto c
	}
	if s != p {
		h = s
		q = j
		v = p
		goto c
	}
	t = 1
	F = (p - j) << (uint(t) % 32)
	if uint32(F) <= uint32(t) {
		goto k
	}
	u = F
l:
	if j != 0 {
		goto m
	}
	m.StepsLeft = e - 1
	aa = Fn12767(m, u)
	a = m.M
	e = m.StepsLeft
	g = aa
n:
	if g == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g + (ab - ac)
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + (ad - ae)
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g + (af-ag)<<1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	h = ah
	q = g
	v = ai
c:
	if h == v {
		goto p
	}
q:
	K = 1
r:
	if K == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = an
	goto i
k:
	u = t
	goto l
m:
	m.StepsLeft = e - 1
	Z = Fn12773(m, j, u)
	a = m.M
	e = m.StepsLeft
	g = Z
	goto n
o:
	K = 0
	goto r
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == w {
		goto s
	}
	G = h - w
	if G != 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ak
	I = aj
	J = al
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = J - H + I
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	goto q
s:
	H = h
	I = q
	J = h
	goto v
t:
	base.MemoryCopy(m, q, w, G)
	goto u
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var o, c, j, e, E, F, p, G, l, k, q, r, H, n, f, I int32
	var s, t, J, u, v, w, K, L, x, y, a, z, A, g, B, h int32
	var i, C, D int32
	o = 0
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	j = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[3]))))
	if o <= j {
		goto g
	}
	if base.I32_extend8_s(c) < 0 {
		goto h
	}
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((s-65)&255) < 26 {
		goto j
	}
	if 25 < uint32((s-97)&255) {
		u = 0
		goto k
	}
	t = -32
l:
	*(*int64)(unsafe.Add(b, uint32(l3))) = 4294967297
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(l3+8))) = t + J
	u = 1
k:
	m.StepsLeft = d
	return u
d:
	if uint32(a-33376) <= 25 {
		goto m
	}
	if uint32(a-33695) <= 23 {
		goto n
	}
	if uint32(a-33856) <= 32 {
		goto o
	}
	if uint32(a-33409) <= 25 {
		goto p
	}
	if 23 < uint32(a-33727) {
		g = a
		goto a
	}
	h = a
	i = a - 32
b:
	if a != h {
		goto q
	}
	if a == i {
		D = 0
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = i
s:
	C = 1
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	D = C
r:
	m.StepsLeft = d
	return D
e:
	a = f
	z = y
	goto d
t:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K|j<<8)+uint32(_consts[3]))))
	if L == 255 {
		goto u
	}
	x = -1
v:
	y = x
	goto e
h:
	v = -1
	if j == v {
		goto w
	}
	w = v
x:
	a = c
	z = w
	goto d
g:
	e = l1 + 1
	if l2 != e {
		goto y
	}
	G = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[4])))
	l = 0 - G
z:
	if l < 2 {
		f = c
		goto c
	}
	if uint32(l2) <= uint32(e) {
		f = c
		goto c
	}
	k = o
	q = c
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = l1 + k
	H = int32(*(*uint8)(unsafe.Add(b, uint32(r+1))))
	n = H | q<<8
	if l <= k+2 {
		f = n
		goto c
	}
	if uint32(r+2) < uint32(l2) {
		k = k + 1
		q = n
		goto A
	}
	f = n
c:
	if uint32(f) < 128 {
		goto i
	}
	if l2 != e {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[4])))
	y = 0 - I
	goto e
y:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E|j<<8)+uint32(_consts[3]))))
	if F == 255 {
		goto B
	}
	p = -1
C:
	l = p
	goto z
B:
	p = 2
	goto C
j:
	t = 32
	goto l
w:
	w = 1
	goto x
u:
	x = 2
	goto v
a:
	if uint32(a-33904) < 15 {
		goto f
	}
	if uint32(a-33920) <= 17 {
		goto f
	}
	h = g
	i = a
	goto b
m:
	g = a + 33
	goto a
n:
	g = a + 32
	goto a
o:
	if 33870 < uint32(a) {
		goto D
	}
	A = 48
E:
	g = A + a
	goto a
D:
	A = 49
	goto E
p:
	h = a
	i = a - 33
	goto b
f:
	if 33919 < uint32(a) {
		goto F
	}
	B = -48
G:
	h = g
	i = B + a
	goto b
F:
	B = -47
	goto G
q:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = h
	goto s
}
func Fn1536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, av, aw, ax, ay, az, u, aA, aB, aC, aD, c, g, R, I, aE int32
	var aF, aG, aH, aI, aJ, aK, f, aL, v, aM, aN, S, aO, aP, T, d int32
	var aQ, h, aR, aS, w, i, U, V, aT, W, aU, aV, x, aW, aX, aY int32
	var aZ, a0, y, a1, a2, a3, a4, e, j, s, X, a5, a6, a7, a8, a9 int32
	var ba, bb, J, bc, k, bd, be, Y, Z, aa, z, A, bf, K, ab, bg int32
	var ac, bh, bi, bj, ad, bk, ae, B, C, bl, bm, L, bn, af, bo, bp int32
	var ag, ah, ai, aj, bq, br, bs, bt, bu, bv, D, bw, bx, by, ak, bz int32
	var l, bA, n, t, bB, bC, bD, al, N, bE, bF, E, bG, bH, bI, am int32
	var an, bJ, ao, bK, bL, bM, bN, bO, ap, bP, bQ, F, O, bR, bS, bT int32
	var bU, bV, bW, bX, P, bY, aq, bZ, b0, Q, b1, ar, b2, b3, as, at int32
	var b4, b5, b6, b7, b8, b9, au, ca, cb, cc, cd, ce, o, p, q, r int32
	var cf, cg, ch, ci, cj, ck, G, cl, cm, cn int32
	H = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	c = l0
	g = l1
	R = H
	I = H
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	f = H
j:
	aL = m.G1
	if aL != 0 {
		goto k
	}
	v = base.B2i32(g&1 == 0)
l:
	aM = m.G1
	if v|aM != 0 {
		goto m
	}
	d = g >> 1
n:
	aQ = m.G1
	if aQ != 0 {
		goto o
	}
	h = base.B2i32(c == 0)
p:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto q
	}
	if h != 0 {
		n = c
		t = h
		goto b
	}
	if c&3 != 0 {
		n = c
		t = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&2048 != 0 {
		n = c
		t = w
		goto b
	}
	i = w
	U = base.B2i32(w&16415 != 16389)
r:
	if U != 0 {
		goto s
	}
	V = 1
t:
	if V != 0 {
		goto u
	}
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	l = c
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	n = l
	t = i
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	bD = m.G1
	if bD == 0 {
		goto B
	}
	al = n
	N = t
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	E = al
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	am = E
	an = N
I:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
K:
	ce = m.G1
	if ce == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aA
	g = aD
	R = aB
	I = aC
	goto h
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = r
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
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
	f = aK
	goto j
k:
	v = R
	goto l
m:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(f == S) != 0 {
		goto M
	}
	T = v
N:
	d = T
	goto n
M:
	m.StepsLeft = b - 1
	aO = Fn7484(m, g)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		o = c
		p = v
		q = I
		r = 0
		goto a
	}
	T = aO
	goto N
o:
	h = I
	goto p
q:
	i = h
	U = h
	goto r
s:
	V = aR
	goto t
u:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
P:
	goto v
O:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		o = c
		p = d
		q = i
		r = W
		goto a
	}
	goto P
w:
	x = 0
	aW = m.G1
	if aW == 2 {
		goto Q
	}
	e = c
	j = 25746492
	s = x
	X = x
R:
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	J = x
T:
	bc = m.G1
	if bc != 0 {
		goto U
	}
	k = base.B2i32(e == 0)
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
	aa = x
	z = s
	A = k
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
Z:
	bg = m.G1
	ac = 0
	if base.B2i32(bg == ac)|base.B2i32(J == ac) != 0 {
		goto aa
	}
ab:
	bi = m.G1
	if bi == 0 {
		goto ac
	}
ad:
	bj = m.G1
	if bj == 0 {
		goto ae
	}
	B = z
	C = A
c:
	bl = m.G1
	if bl == 0 {
		goto af
	}
	L = j
ag:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(J == 1) != 0 {
		goto ah
	}
ai:
	bp = m.G1
	if bp == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		o = c
		p = d
		q = i
		r = 2
		goto a
	}
	l = ak
	goto x
Q:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = a1
	j = a2
	s = a4
	X = a3
	goto R
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aj
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ah
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	ak = 0
	goto d
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	J = bb
	goto T
U:
	k = X
	goto V
W:
	if k != 0 {
		B = s
		C = k
		goto c
	}
	if e&3 != 0 {
		B = s
		C = k
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be&31 != 12 {
		B = s
		C = k
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Z = Y & -2
	aa = Z
	z = Y
	A = Z
	goto X
Y:
	K = aa
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == K {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ab != 0 {
		K = ab
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5139(m, A, j)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ag = j
		ah = z
		ai = A
		aj = 0
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ad = e + 20
	if z&1 != 0 {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bk
am:
	ak = ae
	goto d
al:
	ae = ad
	goto am
af:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	L = bm
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5140(m, e, L)
	a = m.M
	b = m.StepsLeft
	af = 1
	bo = m.G1
	if bo == af {
		ag = L
		ah = B
		ai = C
		aj = af
		goto e
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if l == 0 {
		al = l
		N = i
		goto C
	}
	if d < 0 {
		am = l
		an = i
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	m.StepsLeft = b
	return g
z:
	m.StepsLeft = b - 1
	Fn5243(m, n)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = n
		p = d
		q = t
		r = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	E = bF
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		o = E
		p = d
		q = N
		r = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ao = 0
	bK = m.G1
	if bK == 2 {
		goto an
	}
	F = 28
	O = ao
ao:
	bR = m.G1
	if bR == 2 {
		goto ap
	}
	P = ao
aq:
	bY = m.G1
	aq = 0
	if base.B2i32(bY == aq)|base.B2i32(P == aq) != 0 {
		goto ar
	}
	Q = F
as:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(P == 1) != 0 {
		goto at
	}
au:
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
aw:
	cd = m.G1
	if cd == 1 {
		o = am
		p = d
		q = an
		r = 5
		goto a
	}
	goto K
an:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	F = bP
	O = bQ
	goto ao
f:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = at
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(au))) = as
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = O
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	goto aw
ap:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto aq
ar:
	m.StepsLeft = b - 1
	bZ = Fn5225(m, F, O)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		as = F
		at = 0
		goto f
	}
	Q = bZ
	goto as
at:
	m.StepsLeft = b - 1
	Fn5273(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b2 = m.G1
	if b2 == ar {
		as = Q
		at = ar
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1597(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, a3, a4, a5, a6, a7, J, a8, a9, ba, t, K, L, bb, bc, bd int32
	var be, bf, bg, bh, f, bi, ag, u, bj, bk, bl, bm, bn, v, bo, bp int32
	var bq, br, d, g, l, ah, bs, bt, bu, bv, bw, bx, by, N, bz, h int32
	var bA, bB, ai, aj, ak, w, x, bC, O, al, bD, am, bE, bF, bG, an int32
	var bH, ao, y, z, bI, bJ, P, bK, ap, bL, bM, aq, ar, as, at, bN int32
	var bO, bP, bQ, bR, bS, A, bT, bU, bV, au, bW, n, bX, av, c, B int32
	var bY, C, bZ, Q, aw, ax, b0, ay, b1, az, aA, aB, b2, aC, i, j int32
	var b3, aD, b4, b5, b6, b7, b8, aE, b9, ca, D, aF, cb, R, cc, cd int32
	var ce, cf, cg, ch, ci, cj, aG, ck, cl, S, cm, aH, cn, co, T, cp int32
	var cq, cr, cs, ct, cu, aI, cv, cw, cx, aJ, aK, cy, E, cz, cA, cB int32
	var cC, cD, cE, U, cF, cG, cH, F, V, W, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, aL, aM, cQ, cR, aN, cS, cT, cU, cV, cW, cX, cY, X, cZ int32
	var c0, c1, aO, c2, k, c3, aP, aQ, c4, Y, c5, c6, c7, c8, c9, Z int32
	var da, db, dc, o, aR, aS, dd, de, df, dg, dh, di, dj, aT, dk, aU int32
	var dl, G, H, dm, aV, aa, dn, do, e, dp, ab, aW, dq, aX, aY, dr int32
	var ds, dt, du, dv, dw, ac, dx, dy, dz, aZ, dA, ad, dB, a0, a1, a2 int32
	var dC, dD, ae, dE, dF, dG, p, q, r, s, dH, dI, dJ, dK, dL, dM int32
	var af, dN, dO, dP int32
	I = 0
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	t = l0
	K = I
	L = I
j:
	bb = m.G1
	if bb == 2 {
		goto k
	}
	f = I
l:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(f == ag) != 0 {
		goto m
	}
	n = L
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	c = t
	B = K
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	i = B
	j = n
r:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	E = c
t:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	k = E
v:
	c3 = m.G1
	aP = 0
	if base.B2i32(c3 == aP)&base.B2i32(aP <= k+1073741824) != 0 {
		goto w
	}
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	ad = k
y:
	dB = m.G1
	if dB == 0 {
		goto z
	}
	a0 = ad
	a1 = i
	a2 = j
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	ae = a0
C:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+4))
	t = a8
	K = ba
	L = a9
	goto j
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = s
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = r
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	m.StepsLeft = b
	return 0
k:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	f = bh
	goto l
m:
	u = 0
	bj = m.G1
	if bj == 2 {
		goto G
	}
	d = t
	g = 25746556
	l = u
	ah = u
H:
	bs = m.G1
	if bs == 2 {
		goto I
	}
	N = u
J:
	bz = m.G1
	if bz != 0 {
		goto K
	}
	h = base.B2i32(d == 0)
L:
	bA = m.G1
	if bA == 0 {
		goto M
	}
	ak = u
	w = l
	x = h
N:
	bC = m.G1
	if bC == 0 {
		goto O
	}
P:
	bD = m.G1
	am = 0
	if base.B2i32(bD == am)|base.B2i32(N == am) != 0 {
		goto Q
	}
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	y = w
	z = x
b:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	P = g
W:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(N == 1) != 0 {
		goto X
	}
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		p = t
		q = K
		r = L
		s = 0
		goto a
	}
	n = au
	goto n
G:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = bo
	g = bp
	l = br
	ah = bq
	goto H
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = at
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	au = 0
	goto c
I:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto J
K:
	h = ah
	goto L
M:
	if h != 0 {
		y = l
		z = h
		goto b
	}
	if d&3 != 0 {
		y = l
		z = h
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if bB&31 != 12 {
		y = l
		z = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = ai & -2
	ak = aj
	w = ai
	x = aj
	goto N
O:
	O = ak
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == O {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if al != 0 {
		O = al
		goto aa
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5139(m, x, g)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		aq = g
		ar = w
		as = x
		at = 0
		goto d
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	an = d + 20
	if w&1 != 0 {
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bH
ac:
	au = ao
	goto c
ab:
	ao = an
	goto ac
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	P = bJ
	goto W
X:
	m.StepsLeft = b - 1
	Fn5140(m, d, P)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bL = m.G1
	if bL == ap {
		aq = P
		ar = y
		as = z
		at = ap
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = av
	B = base.B2i32(av == 2)
	goto p
q:
	if B != 0 {
		a0 = c
		a1 = B
		a2 = n
		goto A
	}
	C = c + 16
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bZ & 8192
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax <= aw {
		goto ad
	}
	if Q != 0 {
		goto ae
	}
	az = C
af:
	aA = az + aw
ag:
	aB = c + 16
	if Q != 0 {
		goto ah
	}
	aC = aB
ai:
	i = aC
	j = aA
	goto r
ad:
	if Q != 0 {
		goto aj
	}
	ay = C
ak:
	aA = ay + ax
	goto ag
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = b0
	goto ak
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(C)))
	az = b1
	goto af
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = b2
	goto ai
s:
	aD = 0
	b4 = m.G1
	if b4 == 2 {
		goto al
	}
	D = c
	aF = aD
am:
	cb = m.G1
	if cb != 0 {
		goto an
	}
	R = 0
ao:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto ap
	}
	aG = aD
aq:
	if base.B2i32(cc == 0)|base.B2i32(aG == 0) != 0 {
		goto ar
	}
	S = D
as:
	cm = m.G1
	if cm == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	cy = m.G1
	if cy == aK {
		p = c
		q = i
		r = j
		s = aK
		goto a
	}
	E = aJ
	goto t
au:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = R
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	aJ = 0
	goto e
al:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	D = b9
	aF = ca
	goto am
an:
	R = aF
	goto ao
ap:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aG = cj
	goto aq
ar:
	m.StepsLeft = b - 1
	ck = Fn4623(m, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto au
	}
	S = ck
	goto as
at:
	if S < 0 {
		T = R
		goto f
	}
	aH = S & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	if cn <= aH {
		T = 0
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(aH<<4)+uint32(_consts[7])))
	T = co
f:
	aJ = T
	goto e
u:
	cA = m.G1
	if cA == 2 {
		goto av
	}
	F = i
	V = j
	W = E
aw:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto ax
	}
	aL = 0
ay:
	if base.B2i32(cI == 0)|base.B2i32(aL == 0) != 0 {
		goto az
	}
	aN = F
aA:
	cS = m.G1
	if cS == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		p = E
		q = i
		r = j
		s = 2
		goto a
	}
	k = aO
	goto v
av:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	cG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	F = cF
	V = cG
	W = cH
	goto aw
aC:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(X))) = F
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aO = 0
	goto g
ax:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aL = cP
	goto ay
az:
	aM = 0
	m.StepsLeft = b - 1
	cQ = Fn9642(m, F, V, W, aM)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aC
	}
	aN = cQ
	goto aA
aB:
	aO = aN
	goto g
w:
	aQ = 1
	m.StepsLeft = b
	return k<<(uint(aQ)%32) | aQ
x:
	Y = 0
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	o = k
	aR = Y
	aS = Y
aE:
	dd = m.G1
	if dd == 2 {
		goto aF
	}
	aT = Y
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	G = aR
	H = aS
aI:
	dm = m.G1
	aV = 0
	if base.B2i32(dm == aV)|base.B2i32(aT == aV) != 0 {
		goto aJ
	}
	e = G
aK:
	dp = m.G1
	if dp == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dA = m.G1
	if dA == 1 {
		p = k
		q = i
		r = j
		s = 3
		goto a
	}
	ad = aZ
	goto y
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	db = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	o = da
	aR = db
	aS = dc
	goto aE
aM:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = H
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	aZ = 0
	goto h
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	aT = dj
	goto aG
aH:
	aU = o >> 31
	dl = *(*int32)(unsafe.Add(a, _consts[8]))
	G = dl
	H = aU ^ o - aU
	goto aI
aJ:
	aa = 1
	m.StepsLeft = b - 1
	dn = Fn4236(m, G, aa, aa)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == aa {
		goto aM
	}
	e = dn
	goto aK
aL:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab&16384 != 0 {
		goto aN
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = H
	aX = ab
	aY = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aY
	if o < 0 {
		goto aP
	}
aQ:
	aZ = e
	goto h
aN:
	aW = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	aX = aW
	aY = H
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(e))) = aX & -8193
	goto aQ
z:
	m.StepsLeft = b
	return ad
B:
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = dD
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, ae, 25186807, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		p = ae
		q = a1
		r = a2
		s = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, c, e, A int32
	var N, Z, O, aU, g, aV, aW, aX, aY, aZ, a0, a1, h, a2, aa, B int32
	var a3, a4, a5, a6, a7, C, a8, a9, ba, bb, d, i, p, ab, bc, bd int32
	var be, bf, bg, bh, bi, P, bj, j, bk, bl, ac, ad, ae, D, E, bm int32
	var Q, af, bn, ag, bo, bp, bq, ah, br, ai, F, G, bs, bt, R, bu int32
	var aj, bv, bw, ak, al, am, an, bx, by, bz, bA, bB, bC, H, bD, bE int32
	var bF, ao, bG, q, bH, bI, k, bJ, bK, r, bL, ap, bM, aq, bN, bO int32
	var bP, bQ, bR, ar, bS, bT, I, as, bU, bV, bW, bX, bY, bZ, b0, at int32
	var b1, b2, S, b3, au, b4, b5, av, b6, b7, b8, b9, ca, cb, cc, aw int32
	var cd, ce, cf, ax, ay, cg, l, ch, az, aA, s, n, aB, ci, cj, J int32
	var ck, cl, cm, K, cn, co, cp, T, cq, aC, U, aD, aE, V, W, X int32
	var L, cr, aF, aG, aH, aI, cs, ct, Y, cu, cv, cw, t, u, v, w int32
	var x, y, cx, cy, cz, cA, cB, cC, o, cD, cE, cF int32
	z = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	c = l0
	e = l1
	A = l2
	N = z
	Z = z
	O = z
h:
	aU = m.G1
	if aU != 0 {
		goto i
	}
	g = 2
j:
	aV = m.G1
	if aV == 2 {
		goto k
	}
	h = z
l:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(h == aa) != 0 {
		goto m
	}
	q = N
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	k = O
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	r = q
r:
	bL = m.G1
	if r != 0 {
		goto s
	}
	ap = 1
t:
	if ap == 0 {
		V = c
		W = e
		X = r
		L = g
		goto c
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	l = g
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	aA = r
x:
	s = c
	n = e
	aB = aA
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto z
	}
	J = aB
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	K = J
C:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	T = K
E:
	cq = m.G1
	if cq == 0 {
		goto F
	}
	aD = s
	aE = n
G:
	V = aD
	W = aE
	X = T
	L = l
c:
	cr = m.G1
	if cr == 0 {
		goto H
	}
	aF = V
	aG = W
	aH = X
	aI = L
I:
	cs = m.G1
	if cs == 0 {
		goto J
	}
	Y = aF
K:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
M:
	cw = m.G1
	if cw == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aO
	e = aT
	A = aP
	N = aQ
	Z = aR
	O = aS
	goto h
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = y
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	m.StepsLeft = b
	return 0
i:
	g = Z
	goto j
k:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h = a1
	goto l
m:
	B = 0
	a3 = m.G1
	if a3 == 2 {
		goto O
	}
	d = A
	i = 25746556
	p = B
	ab = B
P:
	bc = m.G1
	if bc == 2 {
		goto Q
	}
	P = B
R:
	bj = m.G1
	if bj != 0 {
		goto S
	}
	j = base.B2i32(d == 0)
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
	ae = B
	D = p
	E = j
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
X:
	bn = m.G1
	ag = 0
	if base.B2i32(bn == ag)|base.B2i32(P == ag) != 0 {
		goto Y
	}
Z:
	bp = m.G1
	if bp == 0 {
		goto aa
	}
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	F = D
	G = E
b:
	bs = m.G1
	if bs == 0 {
		goto ad
	}
	R = i
ae:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(P == 1) != 0 {
		goto af
	}
ag:
	bw = m.G1
	if bw == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		t = c
		u = e
		v = N
		w = g
		x = O
		y = 0
		goto a
	}
	q = ao
	goto n
O:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = a8
	i = a9
	p = bb
	ab = ba
	goto P
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = an
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = al
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	ao = 0
	goto d
Q:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	P = bi
	goto R
S:
	j = ab
	goto T
U:
	if j != 0 {
		F = p
		G = j
		goto b
	}
	if d&3 != 0 {
		F = p
		G = j
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&31 != 12 {
		F = p
		G = j
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = ac & -2
	ae = ad
	D = ac
	E = ad
	goto V
W:
	Q = ae
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == Q {
		goto ab
	}
	af = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if af != 0 {
		Q = af
		goto ai
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5139(m, E, i)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = i
		al = D
		am = E
		an = 0
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ah = d + 20
	if D&1 != 0 {
		goto aj
	}
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = br
ak:
	ao = ai
	goto d
aj:
	ai = ah
	goto ak
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	R = bt
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5140(m, d, R)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bv = m.G1
	if bv == aj {
		ak = R
		al = F
		am = G
		an = aj
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = base.B2i32(bI == 2)
	goto p
q:
	if k != 0 {
		aF = c
		aG = e
		aH = q
		aI = g
		goto I
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = base.B2i32(bK&1 == 0)
	goto r
s:
	ap = bL
	goto t
u:
	aq = 0
	bN = m.G1
	if bN == 2 {
		goto al
	}
	I = c
	as = aq
am:
	bU = m.G1
	if bU == 2 {
		goto an
	}
	at = aq
ao:
	b1 = m.G1
	if b1 == 0 {
		goto ap
	}
	S = as
aq:
	b3 = m.G1
	au = 0
	if base.B2i32(b3 == au)|base.B2i32(at == au) != 0 {
		goto ar
	}
	av = I
as:
	b6 = m.G1
	if b6 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 1
	cg = m.G1
	if cg == ay {
		t = c
		u = e
		v = r
		w = g
		x = k
		y = ay
		goto a
	}
	l = ax
	goto v
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	I = bS
	as = bT
	goto am
au:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = S
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	ax = 0
	goto f
an:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto ao
ap:
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	S = b2
	goto aq
ar:
	m.StepsLeft = b - 1
	b4 = Fn4026(m, S, I)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto au
	}
	av = b4
	goto as
at:
	ax = av
	goto f
w:
	az = base.B2i32(c <= 0)
	if c <= 0 {
		V = c
		W = e
		X = az
		L = l
		goto c
	}
	aA = az
	goto x
z:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	J = cj
	goto A
B:
	m.StepsLeft = b - 1
	cl = Fn1622(m, A, J)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		t = s
		u = n
		v = J
		w = l
		x = k
		y = 2
		goto a
	}
	K = cl
	goto C
D:
	m.StepsLeft = b - 1
	co = Fn4046(m, l, K)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		t = s
		u = n
		v = K
		w = l
		x = k
		y = 3
		goto a
	}
	T = co
	goto E
F:
	aC = n + 4
	U = s - 1
	if U != 0 {
		s = U
		n = aC
		aB = T
		goto y
	}
	aD = U
	aE = aC
	goto G
H:
	m.StepsLeft = b
	return L
J:
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = ct
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, Y, 25186807, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = Y
		u = aG
		v = aH
		w = aI
		x = k
		y = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aM, aN, aO, aP, aQ, c, aR, aS, aT, aU, aV, aW, aX, aY, i int32
	var N, j, t, u, v, O, w, aZ, k, a0, a1, a2, a3, a4, a5, a6 int32
	var l, a7, ad, P, a8, a9, ba, bb, bc, x, bd, be, bf, bg, y, Q int32
	var ae, af, bh, bi, bj, bk, bl, bm, bn, ag, bo, bp, bq, R, S, br int32
	var ah, bs, bt, ai, bu, bv, bw, bx, by, bz, bA, z, bB, bC, bD, aj int32
	var bE, n, bF, T, bG, ak, o, al, p, f, am, an, bH, ao, bI, q int32
	var r, g, bJ, bK, U, bL, bM, bN, bO, bP, V, bQ, bR, bS, s, ap int32
	var aq, bT, bU, bV, bW, bX, bY, bZ, ar, b0, as, b1, A, B, b2, at int32
	var W, b3, b4, e, b5, X, au, b6, av, aw, b7, b8, b9, ca, cb, cc int32
	var Y, cd, ce, cf, ax, ay, cg, az, aA, C, ch, ci, cj, h, ck, aB int32
	var Z, aC, aa, aD, aE, aF, aG, ab, aH, aI, aJ, aK, aL, cl, cm, ac int32
	var cn, co, cp, cq, D, E, F, G, H, I, J, K, cr, cs, ct, cu int32
	var cv, cw, d, cx, cy, cz int32
	_ = co
	L = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	i = l0
	N = l1
	j = l2
	t = l3
	u = l4
	v = l5
	O = L
	w = L
e:
	aZ = m.G1
	if aZ != 0 {
		goto f
	}
	k = N - i
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	l = L
i:
	a7 = m.G1
	ad = 0
	if base.B2i32(a7 == ad)|base.B2i32(l == ad) != 0 {
		goto j
	}
	n = O
k:
	bF = m.G1
	if bF != 0 {
		goto l
	}
	T = base.B2i32(0 < j)
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	ak = T
o:
	o = ak
	al = k
	p = j
	f = t
	am = u
	an = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto q
	}
	q = al
	r = am
	g = an
r:
	bJ = m.G1
	if bJ|g != 0 {
		goto s
	}
	aA = 1
	C = r<<(uint(aA)%32) | aA
t:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
	h = q
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	aD = o
	aE = p
	aF = f
	aG = C
x:
	ab = aD
	aH = h
	aI = aE
	aJ = aF
	aK = aG
	aL = g
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	ac = aH
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = K
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 32
	m.StepsLeft = b
	return 0
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 32
	aQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aR
	N = aY
	j = aS
	t = aT
	u = aU
	v = aV
	O = aW
	w = aX
	goto e
f:
	k = N
	goto g
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto i
j:
	P = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	y = i
	Q = k
	ae = P
	af = P
F:
	bh = m.G1
	if bh == 2 {
		goto G
	}
	ag = P
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	R = ae
	S = af
J:
	br = m.G1
	ah = 0
	if base.B2i32(br == ah)|base.B2i32(ag == ah) != 0 {
		goto K
	}
	ai = y
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		D = i
		E = k
		F = j
		G = t
		H = u
		I = O
		J = w
		K = 0
		goto a
	}
	n = aj
	goto k
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bd
	Q = be
	ae = bg
	af = bf
	goto F
N:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	aj = 0
	goto b
G:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = bn
	goto H
I:
	bp = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bq = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	R = bp
	S = bq
	goto J
K:
	m.StepsLeft = b - 1
	bs = Fn9554(m, R, y, Q, S)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto N
	}
	ai = bs
	goto L
M:
	aj = ai
	goto b
l:
	T = i
	goto m
n:
	if T != 0 {
		ak = 2
		goto o
	}
	ab = 2
	aH = k
	aI = j
	aJ = t
	aK = u
	aL = w
	goto y
q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	q = bI
	r = ao
	g = base.B2i32(ao+1073741824 < 0)
	goto r
s:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
	az = r
P:
	C = az
	goto t
O:
	U = 0
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	s = r
	ap = U
	aq = U
R:
	bT = m.G1
	if bT == 2 {
		goto S
	}
	ar = U
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	A = ap
	B = aq
V:
	b2 = m.G1
	at = 0
	if base.B2i32(b2 == at)|base.B2i32(ar == at) != 0 {
		goto W
	}
	e = A
X:
	b5 = m.G1
	if b5 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = 1
	cg = m.G1
	if cg == ay {
		D = o
		E = q
		F = p
		G = f
		H = r
		I = n
		J = g
		K = ay
		goto a
	}
	az = ax
	goto P
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	bR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	s = bQ
	ap = bR
	aq = bS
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
	Y = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	ax = 0
	goto c
S:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ar = bZ
	goto T
U:
	as = s >> 31
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	A = b1
	B = as ^ s - as
	goto V
W:
	W = 1
	m.StepsLeft = b - 1
	b3 = Fn4236(m, A, W, W)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == W {
		goto Z
	}
	e = b3
	goto X
Y:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&16384 != 0 {
		goto aa
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = B
	av = X
	aw = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aw
	if s < 0 {
		goto ac
	}
ad:
	ax = e
	goto c
aa:
	au = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = au
	aw = B
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = av & -8193
	goto ad
u:
	m.StepsLeft = b - 1
	ci = Fn1622(m, q, C)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		D = o
		E = q
		F = p
		G = f
		H = C
		I = n
		J = g
		K = 2
		goto a
	}
	h = ci
	goto v
w:
	aB = base.B2i32(h == 2)
	if h == 2 {
		goto ae
	}
	Z = h
af:
	aC = f + 4
	aa = p - 1
	if aa != 0 {
		o = Z
		al = h
		p = aa
		f = aC
		am = aB
		an = g
		goto p
	}
	aD = Z
	aE = aa
	aF = aC
	aG = aB
	goto x
ae:
	Z = o
	goto af
z:
	cm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ac = cm
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn6067(m, ac, n, ab)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		D = ab
		E = ac
		F = aI
		G = aJ
		H = aK
		I = n
		J = aL
		K = 3
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 0
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var o, c, j, e, E, F, p, G, l, k, q, r, H, n, f, I int32
	var s, t, J, u, v, w, K, L, x, y, a, z, A, g, B, h int32
	var i, C, D int32
	o = 0
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	j = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[11]))))
	if o <= j {
		goto g
	}
	if base.I32_extend8_s(c) < 0 {
		goto h
	}
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((s-65)&255) < 26 {
		goto j
	}
	if 25 < uint32((s-97)&255) {
		u = 0
		goto k
	}
	t = -32
l:
	*(*int64)(unsafe.Add(b, uint32(l3))) = 4294967297
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(l3+8))) = t + J
	u = 1
k:
	m.StepsLeft = d
	return u
d:
	if uint32(a-33376) <= 25 {
		goto m
	}
	if uint32(a-33695) <= 23 {
		goto n
	}
	if uint32(a-33856) <= 32 {
		goto o
	}
	if uint32(a-33409) <= 25 {
		goto p
	}
	if 23 < uint32(a-33727) {
		g = a
		goto a
	}
	h = a
	i = a - 32
b:
	if a != h {
		goto q
	}
	if a == i {
		D = 0
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = i
s:
	C = 1
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	D = C
r:
	m.StepsLeft = d
	return D
e:
	a = f
	z = y
	goto d
t:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K|j<<8)+uint32(_consts[11]))))
	if L == 255 {
		goto u
	}
	x = -1
v:
	y = x
	goto e
h:
	v = -1
	if j == v {
		goto w
	}
	w = v
x:
	a = c
	z = w
	goto d
g:
	e = l1 + 1
	if l2 != e {
		goto y
	}
	G = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[12])))
	l = 0 - G
z:
	if l < 2 {
		f = c
		goto c
	}
	if uint32(l2) <= uint32(e) {
		f = c
		goto c
	}
	k = o
	q = c
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = l1 + k
	H = int32(*(*uint8)(unsafe.Add(b, uint32(r+1))))
	n = H | q<<8
	if l <= k+2 {
		f = n
		goto c
	}
	if uint32(r+2) < uint32(l2) {
		k = k + 1
		q = n
		goto A
	}
	f = n
c:
	if uint32(f) < 128 {
		goto i
	}
	if l2 != e {
		goto t
	}
	I = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[12])))
	y = 0 - I
	goto e
y:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E|j<<8)+uint32(_consts[11]))))
	if F == 255 {
		goto B
	}
	p = -1
C:
	l = p
	goto z
B:
	p = 2
	goto C
j:
	t = 32
	goto l
w:
	w = 1
	goto x
u:
	x = 2
	goto v
a:
	if uint32(a-33904) < 15 {
		goto f
	}
	if uint32(a-33920) <= 17 {
		goto f
	}
	h = g
	i = a
	goto b
m:
	g = a + 33
	goto a
n:
	g = a + 32
	goto a
o:
	if 33870 < uint32(a) {
		goto D
	}
	A = 48
E:
	g = A + a
	goto a
D:
	A = 49
	goto E
p:
	h = a
	i = a - 33
	goto b
f:
	if 33919 < uint32(a) {
		goto F
	}
	B = -48
G:
	h = g
	i = B + a
	goto b
F:
	B = -47
	goto G
q:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = h
	goto s
}
func Fn1855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, P, Q, R, S, u, T, U, V, c, i, A, W, X, Y int32
	var Z, aa, ab, ac, f, ad, g, ae, af, B, C, d, e, D, ag, v int32
	var E, ah, F, ai, aj, ak, G, al, j, H, s, am, I, an, ao, h int32
	var k, l, ap, aq, ar, J, w, x, as, at, t, au, av, aw, K, L int32
	var N, ax, ay, y, az, aA, aB, n, o, p, q, aC, aD, aE, aF, aG int32
	var aH, z, aI, aJ, aK int32
	r = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	i = r
	A = r
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	f = r
f:
	ad = m.G1
	if ad != 0 {
		goto g
	}
	g = base.B2i32(c == 0)
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	d = i
	e = g
	D = r
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(f == F) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	s = c
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	h = s
	k = d
	l = e
b:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	J = h
	w = k
	x = l
y:
	as = m.G1
	if as == 0 {
		goto z
	}
	t = J
A:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aw = m.G1
	if aw == 0 {
		goto D
	}
	K = t
	L = w
	N = x
E:
	ax = m.G1
	if ax == 0 {
		goto F
	}
	y = K
G:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	aB = m.G1
	if aB == 0 {
		goto J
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
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = T
	i = V
	A = U
	goto d
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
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
	f = ac
	goto f
g:
	g = A
	goto h
i:
	if g != 0 {
		h = c
		k = i
		l = g
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		h = c
		k = i
		l = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = B & -2
	d = B
	e = C
	D = C
	goto j
k:
	v = D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27717544 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if E != 0 {
		v = E
		goto K
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27717544)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		n = c
		o = d
		p = e
		q = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = c + 20
	if d&1 == 0 {
		goto L
	}
	j = G
M:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H&1 == 0 {
		J = j
		w = d
		x = e
		goto y
	}
	if H&64 != 0 {
		K = j
		L = d
		N = e
		goto E
	}
	s = j
	goto r
L:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	j = al
	goto M
s:
	m.StepsLeft = b - 1
	Fn1929(m, s)
	a = m.M
	b = m.StepsLeft
	I = 1
	an = m.G1
	if an == I {
		n = s
		o = d
		p = e
		q = I
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25238580)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		n = h
		o = k
		p = l
		q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	t = at
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, t, 25169712, 0)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		n = t
		o = w
		p = x
		q = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	y = ay
	goto G
H:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		n = y
		o = L
		p = N
		q = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1958(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, aP, aQ, aR, aS, aT, T, aU, aV, aW, c, w, ap, aX, aY, aZ int32
	var a0, a1, a2, a3, g, a4, a5, aq, x, a6, ar, a7, a8, U, a9, y int32
	var ba, as, at, bb, bc, V, bd, be, bf, h, e, bg, W, bh, bi, bj int32
	var bk, bl, z, bm, bn, bo, bp, d, n, au, av, bq, br, bs, bt, bu int32
	var bv, bw, A, bx, X, by, B, f, bz, aw, bA, bB, Y, bC, i, bD int32
	var ax, Z, bE, ay, o, j, C, bF, az, bG, bH, aa, bI, bJ, D, bK int32
	var aA, bL, bM, E, k, aB, F, bN, aC, ab, bO, bP, bQ, aD, bR, ac int32
	var ad, ae, af, ag, bS, bT, bU, bV, bW, bX, G, bY, bZ, b0, aE, b1 int32
	var b2, b3, aF, b4, aG, ah, b5, b6, H, b7, b8, b9, ca, cb, cc, ai int32
	var cd, ce, cf, I, J, K, cg, ch, ci, cj, ck, cl, cm, p, cn, aH int32
	var co, cp, l, cq, aI, q, L, cr, cs, r, ct, cu, aJ, cv, N, cw int32
	var cx, cy, aK, aL, cz, cA, cB, O, P, Q, R, cC, cD, cE, cF, cG int32
	var cH, aj, cI, cJ, cK, cL, cM, ak, al, cN, cO, S, cP, cQ, cR, aM int32
	var aN, aO, cS, cT, am, cU, cV, cW, s, t, u, v, cX, cY, cZ, c0 int32
	var c1, c2, an, c3, c4, c5 int32
	_ = cx
	ao = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	c = l0
	w = l1
	ap = ao
f:
	aX = m.G1
	if aX == 2 {
		goto g
	}
	g = ao
h:
	a4 = m.G1
	if a4 == 0 {
		goto i
	}
	x = ap
j:
	a6 = m.G1
	ar = 0
	if base.B2i32(a6 == ar)|base.B2i32(g == ar) != 0 {
		goto k
	}
	U = w
l:
	a9 = m.G1
	if a9 != 0 {
		goto m
	}
	y = base.B2i32(U == 0)
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	h = y
	e = x
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	aG = h
	ah = e
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	H = aG
v:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	ak = H
	al = ah
z:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	S = c
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	aM = S
	aN = ak
	aO = al
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	am = aM
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cW = m.G1
	if cW == 0 {
		goto K
	}
	m.StepsLeft = b
	return
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 12
	aT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	aV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c = aU
	w = aW
	ap = aV
	goto f
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = s
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = u
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	g = a3
	goto h
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a5 | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	x = aq
	goto j
k:
	m.StepsLeft = b - 1
	a7 = Fn1987(m, c, 8, w)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		s = c
		t = w
		u = x
		v = 0
		goto b
	}
	U = a7
	goto l
m:
	y = U
	goto n
o:
	if y != 0 {
		aG = y
		ah = x
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = as + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if bb&32 != 0 {
		goto L
	}
	V = at
M:
	bd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf + 8
	h = be
	e = bd
	goto p
L:
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	V = bc
	goto M
q:
	W = 0
	bh = m.G1
	if bh == 2 {
		goto N
	}
	d = c
	n = 8
	au = W
	av = W
O:
	bq = m.G1
	if bq == 2 {
		goto P
	}
	A = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	B = au
	f = av
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	o = n
	j = B
	C = f
U:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(A == az) != 0 {
		goto V
	}
	aa = C
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	D = d
Y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
aa:
	bM = m.G1
	if bM == 0 {
		goto a
	}
	E = D
	k = o
	aB = j
	F = aa
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	ab = aB
ad:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(A == 2) != 0 {
		goto ae
	}
	aD = k
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
a:
	aE = 1
	b1 = m.G1
	if b1 == aE {
		s = c
		t = h
		u = e
		v = aE
		goto b
	}
	goto r
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = bm
	n = bp
	au = bn
	av = bo
	goto O
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ag
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = af
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	goto a
P:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	A = bw
	goto Q
R:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 2 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(X)+4))
	B = by
	f = X
	goto S
T:
	if B != 0 {
		E = d
		k = n
		aB = B
		F = f
		goto ab
	}
	aw = f + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bA&32 != 0 {
		goto ah
	}
	Y = aw
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = bC - n
	if 0 < i {
		goto aj
	}
	ax = f
ak:
	Z = 0
	bE = base.B2i32(Z < i)
	if Z < i {
		goto al
	}
	ay = Z
am:
	o = bE
	j = ay
	C = ax
	goto U
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	Y = bB
	goto ai
aj:
	if i != 0 {
		goto an
	}
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = bD
	goto ak
an:
	base.MemoryCopy(m, Y, n+Y, i)
	goto ao
al:
	ay = i
	goto am
V:
	m.StepsLeft = b - 1
	bG = Fn9557(m, C, j)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ac = d
		ad = o
		ae = j
		af = C
		ag = 0
		goto d
	}
	aa = bG
	goto W
X:
	if o != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		D = bJ
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	goto a
Z:
	m.StepsLeft = b - 1
	Fn9595(m, D, j)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bL = m.G1
	if bL == aA {
		ac = D
		ad = o
		ae = j
		af = aa
		ag = aA
		goto d
	}
	goto aa
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if !(aC <= k) {
		ab = aC - k
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 2
	goto a
ae:
	m.StepsLeft = b - 1
	bP = Fn9671(m, F, k, ab)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		ac = E
		ad = k
		ae = ab
		af = F
		ag = 2
		goto d
	}
	aD = bP
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aD
	goto a
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if b3 != h {
		ak = h
		al = e
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = base.B2i32(e != aF)
	if e != aF {
		aM = b4
		aN = h
		aO = e
		goto F
	}
	m.StepsLeft = b
	return
u:
	b6 = *(*int32)(unsafe.Add(a, _consts[15]))
	H = b6
	goto v
w:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	I = c
	J = H
	K = 25282792
aq:
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	p = 0
as:
	cn = m.G1
	aH = 0
	if base.B2i32(cn == aH)|base.B2i32(p == aH) != 0 {
		goto at
	}
	l = K
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	q = I
	L = J
aw:
	cr = m.G1
	if cr == 0 {
		goto ax
	}
	r = L
ay:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 1) != 0 {
		goto az
	}
	N = q
aA:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(p == 2) != 0 {
		goto aB
	}
aC:
	aK = N
	aL = r
aD:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(p == 3) != 0 {
		goto aE
	}
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
aH:
	cL = m.G1
	if cL == 1 {
		s = c
		t = H
		u = ah
		v = 2
		goto b
	}
	goto x
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	I = cd
	J = ce
	K = cf
	goto aq
c:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = R
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = O
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = Q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	goto aH
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	p = cm
	goto as
at:
	m.StepsLeft = b - 1
	co = Fn5146(m, J, K)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		O = I
		P = J
		Q = K
		R = 0
		goto c
	}
	l = co
	goto au
av:
	aI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = aI
	L = base.B2i32(aI == 2)
	goto aw
ax:
	if L != 0 {
		aK = q
		aL = L
		goto aD
	}
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	r = cs
	goto ay
az:
	m.StepsLeft = b - 1
	cu = Fn9631(m, q)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cv = m.G1
	if cv == aJ {
		O = q
		P = r
		Q = l
		R = aJ
		goto c
	}
	N = cu
	goto aA
aB:
	m.StepsLeft = b - 1
	cx = Fn10742(m, l, r, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		O = N
		P = r
		Q = l
		R = 2
		goto c
	}
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn5273(m, l)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		O = aK
		P = aL
		Q = l
		R = 3
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cO = *(*int32)(unsafe.Add(a, _consts[17]))
	S = cO
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25213749, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		s = S
		t = ak
		u = al
		v = 3
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cT = *(*int32)(unsafe.Add(a, _consts[18]))
	am = cT
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, am, 25213636, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		s = am
		t = aN
		u = aO
		v = 4
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, an, ao, ap, aq, ar, g, as, at, au, av, aw, c, e, x, N int32
	var O, ax, ay, az, aA, aB, aC, aD, h, aE, aF, P, y, i, aG, l int32
	var aH, z, Q, A, aI, R, S, aJ, aK, aL, aM, aN, B, aO, aP, aQ int32
	var n, C, D, aR, aS, aT, aU, aV, aW, aX, E, aY, T, aZ, a0, F int32
	var a1, U, a2, a3, V, W, a4, a5, a6, a7, a8, a9, G, ba, bb, bc int32
	var bd, be, H, bf, o, X, Y, Z, aa, I, j, bg, p, bh, ab, bi int32
	var bj, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, ac, bw int32
	var ad, bx, by, bz, ae, bA, bB, af, ag, bC, bD, bE, bF, bG, bH, ah int32
	var bI, bJ, bK, bL, bM, ai, aj, bN, q, bO, bP, ak, f, r, J, bQ int32
	var bR, al, bS, bT, bU, am, K, bV, bW, L, bX, bY, bZ, b0, s, t int32
	var u, v, b1, b2, b3, b4, b5, b6, k, b7, b8, b9 int32
	w = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	e = l1
	x = l2
	N = w
	O = w
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	h = w
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	y = N
	i = O
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	l = y
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	A = l
o:
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(h == R) != 0 {
		goto p
	}
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	H = A
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	Y = c
	Z = e
u:
	aa = Y
	I = Z
	j = H
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	p = aa
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	q = I
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	ak = q
B:
	f = p
	r = ak
	J = j
C:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto D
	}
	al = base.B2i32(f&1 == 0)
E:
	if bQ|al != 0 {
		goto F
	}
	K = f >> 1
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	L = K
I:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
a:
	b0 = m.G1
	if b0 == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = as
	e = aw
	x = at
	N = au
	O = av
	goto g
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = v
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	m.StepsLeft = b
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto i
j:
	aF = m.G0
	P = aF - 16
	m.G0 = P
	y = base.B2i32(c == 0)
	i = P
	goto k
l:
	if y != 0 {
		goto a
	}
	l = base.B2i32(c <= 0)
	goto m
n:
	if l != 0 {
		Q = l
		goto O
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	switch c - 1 {
	case 0:
		aa = c
		I = e
		j = z
		goto v
	case 1:
		H = z
		goto s
	default:
		Q = z
	}
O:
	A = Q
	goto o
p:
	S = 2
	aJ = m.G1
	if aJ == S {
		goto P
	}
	n = c
	C = 1
	D = S
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	E = 0
S:
	aY = m.G1
	T = 0
	if base.B2i32(aY == T)|base.B2i32(E == T) != 0 {
		goto T
	}
	F = n
U:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
Y:
	bd = m.G1
	if bd == 1 {
		s = c
		t = e
		u = A
		v = 0
		goto b
	}
	goto q
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = aO
	C = aP
	D = aQ
	goto Q
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = V
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto Y
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto S
T:
	m.StepsLeft = b - 1
	aZ = Fn10881(m, n, C, D)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		V = n
		W = 0
		goto c
	}
	F = aZ
	goto U
V:
	m.StepsLeft = b - 1
	Fn5273(m, F)
	a = m.M
	b = m.StepsLeft
	U = 1
	a2 = m.G1
	if a2 == U {
		V = F
		W = U
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = base.B2i32(o != 2)
	if o != 2 {
		f = o
		r = X
		J = H
		goto C
	}
	Y = o
	Z = X
	goto u
w:
	if j == 2 {
		goto a
	}
	p = j
	goto x
y:
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto Z
	}
	d = p
aa:
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	ac = ab
ac:
	bw = m.G1
	if bw != 0 {
		goto ad
	}
	ad = base.B2i32(d == 0)
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
ag:
	bz = m.G1
	ae = 0
	if base.B2i32(bz == ae)|base.B2i32(ac == ae) != 0 {
		goto ah
	}
	af = d
ai:
	ag = af
aj:
	bC = m.G1
	if bC == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 1
	bN = m.G1
	if bN == aj {
		s = p
		t = I
		u = j
		v = aj
		goto b
	}
	q = ai
	goto z
Z:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	d = bo
	goto aa
al:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ah
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ah
	ai = 0
	goto d
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ac = bv
	goto ac
ad:
	ad = ab
	goto ae
af:
	if ad != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by&31 == 5 {
		ag = d
		goto aj
	}
e:
	goto ag
ah:
	m.StepsLeft = b - 1
	bA = Fn7702(m, d, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto al
	}
	af = bA
	goto ai
ak:
	ai = ag
	goto d
A:
	bP = base.B2i32(q != 2)
	if q != 2 {
		goto a
	}
	ak = bP
	goto B
D:
	al = r
	goto E
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	am = f
an:
	K = am
	goto G
am:
	m.StepsLeft = b - 1
	bT = Fn7484(m, f)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		s = f
		t = r
		u = J
		v = 2
		goto b
	}
	am = bT
	goto an
H:
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bW
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, L, 25202515, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		s = L
		t = r
		u = J
		v = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = i + 16
	goto N
}
func Fn2073(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, c, g, G, h, ad int32
	var ae, af, ag, ah, ai, aj, i, ak, e, al, am, H, I, B, d, j int32
	var an, q, C, D, ao, J, ap, aq, K, ar, as, L, E, r, N, at int32
	var f, s, O, P, au, t, av, aw, ax, Q, u, ay, az, k, l, n int32
	var aA, aB, aC, R, S, T, aD, aE, F, aF, aG, aH, v, w, x, y int32
	var z, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	o = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	g = o
	G = o
	h = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = o
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = g
	d = e
	j = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	D = B
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(i == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = D
p:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto q
	}
	L = c + 20
	if j&1 == 0 {
		goto r
	}
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	s = N
	O = base.B2i32(N != at)
t:
	if O != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	u = s
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	k = f
	l = d
	n = u
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	R = k
	S = l
	T = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	F = c
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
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
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Z
	g = aa
	G = ac
	h = ab
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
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
	i = aj
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	if c&3 != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		k = g
		l = e
		n = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	B = I
	d = I
	j = H
	goto j
k:
	q = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27717892 {
		K = q
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, d, 27717892)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = c
		w = D
		x = d
		y = j
		z = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = K
	s = j
	O = d
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(L)))
	if E == 0 {
		R = E
		S = d
		T = j
		goto C
	}
	r = E
	goto s
u:
	P = ar
	goto v
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	aw = m.G1
	if aw != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = ax
M:
	u = Q
	goto x
J:
	t = 1
	m.StepsLeft = b - 1
	Fn2010(m, f, 0, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == t {
		v = c
		w = f
		x = d
		y = s
		z = t
		goto a
	}
	goto K
L:
	Q = s
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
	az = 192
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = F
		w = R
		x = S
		y = T
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, c, g, G, h, ad int32
	var ae, af, ag, ah, ai, aj, i, ak, e, al, am, H, I, B, d, j int32
	var an, q, C, D, ao, J, ap, aq, K, ar, as, L, E, r, N, at int32
	var f, s, O, P, au, t, av, aw, ax, Q, u, ay, az, k, l, n int32
	var aA, aB, aC, R, S, T, aD, aE, F, aF, aG, aH, v, w, x, y int32
	var z, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	o = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	g = o
	G = o
	h = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = o
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = g
	d = e
	j = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	D = B
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(i == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = D
p:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto q
	}
	L = c + 20
	if j&1 == 0 {
		goto r
	}
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	s = N
	O = base.B2i32(N != at)
t:
	if O != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	u = s
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	k = f
	l = d
	n = u
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	R = k
	S = l
	T = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	F = c
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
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
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Z
	g = aa
	G = ac
	h = ab
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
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
	i = aj
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	if c&3 != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		k = g
		l = e
		n = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	B = I
	d = I
	j = H
	goto j
k:
	q = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27717892 {
		K = q
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, d, 27717892)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = c
		w = D
		x = d
		y = j
		z = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = K
	s = j
	O = d
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(L)))
	if E == 0 {
		R = E
		S = d
		T = j
		goto C
	}
	r = E
	goto s
u:
	P = ar
	goto v
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	aw = m.G1
	if aw != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = ax
M:
	u = Q
	goto x
J:
	t = 1
	m.StepsLeft = b - 1
	Fn2010(m, f, 0, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == t {
		v = c
		w = f
		x = d
		y = s
		z = t
		goto a
	}
	goto K
L:
	Q = s
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = F
		w = R
		x = S
		y = T
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, ac, c, g, G, h, ad int32
	var ae, af, ag, ah, ai, aj, i, ak, e, al, am, H, I, B, d, j int32
	var an, q, C, D, ao, J, ap, aq, K, ar, as, L, E, r, N, at int32
	var f, s, O, P, au, t, av, aw, ax, Q, u, ay, az, k, l, n int32
	var aA, aB, aC, R, S, T, aD, aE, F, aF, aG, aH, v, w, x, y int32
	var z, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	o = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	g = o
	G = o
	h = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	i = o
f:
	ak = m.G1
	if ak != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = g
	d = e
	j = h
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	D = B
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(i == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = D
p:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto q
	}
	L = c + 20
	if j&1 == 0 {
		goto r
	}
	r = L
s:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = r
	s = N
	O = base.B2i32(N != at)
t:
	if O != 0 {
		goto u
	}
	P = 1
v:
	if P != 0 {
		goto w
	}
	u = s
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	k = f
	l = d
	n = u
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	R = k
	S = l
	T = n
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	F = c
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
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
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Z
	g = aa
	G = ac
	h = ab
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = v
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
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
	i = aj
	goto f
g:
	e = G
	goto h
i:
	if e != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	if c&3 != 0 {
		k = g
		l = e
		n = h
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		k = g
		l = e
		n = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	B = I
	d = I
	j = H
	goto j
k:
	q = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27717892 {
		K = q
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if C != 0 {
		q = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, d, 27717892)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = c
		w = D
		x = d
		y = j
		z = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = K
	s = j
	O = d
	goto t
r:
	E = *(*int32)(unsafe.Add(a, uint32(L)))
	if E == 0 {
		R = E
		S = d
		T = j
		goto C
	}
	r = E
	goto s
u:
	P = ar
	goto v
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
K:
	aw = m.G1
	if aw != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = ax
M:
	u = Q
	goto x
J:
	t = 1
	m.StepsLeft = b - 1
	Fn2010(m, f, 0, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == t {
		v = c
		w = f
		x = d
		y = s
		z = t
		goto a
	}
	goto K
L:
	Q = s
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u + 1
	az = 194
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(az)
	m.StepsLeft = b
	return c
z:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25218153)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = c
		w = k
		x = l
		y = n
		z = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, F, 25186872, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = F
		w = R
		x = S
		y = T
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2148(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, W, X, Y, Z, v, aa, ab, ac, ad, c, j, K, k, ae int32
	var af, ag, ah, ai, aj, ak, f, al, g, am, an, L, N, B, d, e int32
	var ao, w, C, D, ap, O, aq, ar, x, as, P, E, Q, h, at, au int32
	var R, av, y, aw, ax, i, l, n, o, ay, az, aA, S, F, G, H int32
	var aB, aC, z, aD, aE, aF, I, J, T, U, aG, aH, aI, p, q, r int32
	var s, t, aJ, aK, aL, aM, aN, aO, A, aP, aQ, aR int32
	u = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	j = u
	K = u
	k = u
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	f = u
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	g = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	B = j
	d = g
	e = k
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	D = B
l:
	ap = m.G1
	O = 0
	if base.B2i32(ap == O)|base.B2i32(f == O) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	x = D
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	h = c
r:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	y = x
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	i = h
	l = y
	n = d
	o = e
b:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	S = i
	F = l
	G = n
	H = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	z = S
A:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
	I = z
	J = F
	T = G
	U = H
E:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aa
	j = ad
	K = ab
	k = ac
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	m.StepsLeft = b
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto f
g:
	g = K
	goto h
i:
	if g != 0 {
		i = c
		l = j
		n = g
		o = k
		goto b
	}
	if c&3 != 0 {
		i = c
		l = j
		n = g
		o = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		i = c
		l = j
		n = g
		o = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = L & -2
	B = N
	d = N
	e = L
	goto j
k:
	w = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27718020 {
		x = w
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if C != 0 {
		w = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, d, 27718020)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		p = c
		q = D
		r = d
		s = e
		t = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = c + 20
	if e&1 == 0 {
		goto J
	}
	Q = P
K:
	h = Q
	goto r
J:
	E = *(*int32)(unsafe.Add(a, uint32(P)))
	if E == 0 {
		S = E
		F = x
		G = d
		H = e
		goto y
	}
	Q = E
	goto K
s:
	m.StepsLeft = b - 1
	au = Fn2129(m, h, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	av = m.G1
	if av == R {
		p = h
		q = x
		r = d
		s = e
		t = R
		goto a
	}
	y = au
	goto t
u:
	if y < 0 {
		I = h
		J = y
		T = d
		U = e
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+356))
	m.StepsLeft = b
	return ax
v:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25218094)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = i
		q = l
		r = n
		s = o
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aC
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, z, 25186842, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		p = z
		q = F
		r = G
		s = H
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2160(m, I, J)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = I
		q = J
		r = T
		s = U
		t = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2149(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, W, X, Y, Z, v, aa, ab, ac, ad, c, i, K, j, ae int32
	var af, ag, ah, ai, aj, ak, f, al, g, am, an, L, N, B, d, e int32
	var ao, w, C, D, ap, O, aq, ar, x, as, P, E, Q, k, at, au int32
	var R, av, y, aw, h, l, n, o, ax, ay, az, S, F, G, H, aA int32
	var aB, z, aC, aD, aE, I, J, T, U, aF, aG, aH, p, q, r, s int32
	var t, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ int32
	u = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	i = u
	K = u
	j = u
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	f = u
f:
	al = m.G1
	if al != 0 {
		goto g
	}
	g = base.B2i32(c == 0)
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	B = i
	d = g
	e = j
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	D = B
l:
	ap = m.G1
	O = 0
	if base.B2i32(ap == O)|base.B2i32(f == O) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	x = D
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	k = c
r:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	y = x
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	h = k
	l = y
	n = d
	o = e
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	S = h
	F = l
	G = n
	H = o
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	z = S
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	I = z
	J = F
	T = G
	U = H
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aa
	i = ad
	K = ab
	j = ac
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = t
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = b
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto f
g:
	g = K
	goto h
i:
	if g != 0 {
		h = c
		l = i
		n = g
		o = j
		goto b
	}
	if c&3 != 0 {
		h = c
		l = i
		n = g
		o = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		h = c
		l = i
		n = g
		o = j
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = L & -2
	B = N
	d = N
	e = L
	goto j
k:
	w = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27718020 {
		x = w
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if C != 0 {
		w = C
		goto I
	}
	D = C
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, d, 27718020)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		p = c
		q = D
		r = d
		s = e
		t = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = c + 20
	if e&1 == 0 {
		goto J
	}
	Q = P
K:
	k = Q
	goto r
J:
	E = *(*int32)(unsafe.Add(a, uint32(P)))
	if E == 0 {
		S = E
		F = x
		G = d
		H = e
		goto y
	}
	Q = E
	goto K
s:
	m.StepsLeft = b - 1
	au = Fn2134(m, k, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	av = m.G1
	if av == R {
		p = k
		q = x
		r = d
		s = e
		t = R
		goto a
	}
	y = au
	goto t
u:
	if y < 0 {
		I = k
		J = y
		T = d
		U = e
		goto E
	}
	m.StepsLeft = b
	return 2
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25218094)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		p = h
		q = l
		r = n
		s = o
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aB
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, z, 25186842, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = z
		q = F
		r = G
		s = H
		t = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2160(m, I, J)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		p = I
		q = J
		r = T
		s = U
		t = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2150(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, z, aS, aT, aU, aV, d, j, ad, k, aW int32
	var aX, aY, aZ, a0, a1, a2, g, a3, h, a4, a5, ae, af, N, e, f int32
	var a6, A, O, P, a7, ag, a8, a9, B, ba, ah, Q, ai, l, bb, C int32
	var bc, bd, be, bf, bg, D, bh, bi, bj, bk, c, aj, ak, al, bl, bm int32
	var bn, bo, bp, bq, br, R, bs, am, S, T, bt, an, bu, ao, E, F int32
	var G, bv, bw, ap, U, bx, aq, by, bz, ar, bA, as, bB, bC, at, au int32
	var av, aw, n, V, bD, bE, bF, W, o, ax, ay, az, bG, bH, aA, bI int32
	var bJ, H, bK, aB, X, bL, aC, aD, bM, aE, aF, aG, aH, bN, bO, bP int32
	var bQ, bR, bS, I, bT, bU, bV, J, aI, bW, p, bX, aJ, i, q, r int32
	var s, bY, bZ, b0, aK, Y, Z, aa, b1, b2, K, b3, b4, b5, ab, ac int32
	var aL, aM, b6, b7, b8, t, u, v, w, x, b9, ca, cb, cc, cd, ce int32
	var L, cf, cg, ch int32
	_ = bH
	y = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	d = l0
	j = y
	ad = y
	k = y
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	g = y
h:
	a3 = m.G1
	if a3 != 0 {
		goto i
	}
	h = base.B2i32(d == 0)
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	N = j
	e = h
	f = k
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	P = N
n:
	a7 = m.G1
	ag = 0
	if base.B2i32(a7 == ag)|base.B2i32(g == ag) != 0 {
		goto o
	}
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	B = P
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
	l = d
t:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	p = B
v:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	i = l
	q = p
	r = e
	s = f
c:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	aK = i
	Y = q
	Z = r
	aa = s
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	K = aK
C:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	ab = K
	ac = Y
	aL = Z
	aM = aa
G:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	b8 = m.G1
	if b8 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = aS
	j = aV
	ad = aT
	k = aU
	goto f
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = x
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = w
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = a2
	goto h
i:
	h = ad
	goto j
k:
	if h != 0 {
		i = d
		q = j
		r = h
		s = k
		goto c
	}
	if d&3 != 0 {
		i = d
		q = j
		r = h
		s = k
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5&31 != 12 {
		i = d
		q = j
		r = h
		s = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = ae & -2
	N = af
	e = af
	f = ae
	goto l
m:
	A = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27718020 {
		B = A
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if O != 0 {
		A = O
		goto K
	}
	P = O
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27718020)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = d
		u = P
		v = e
		w = f
		x = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = d + 20
	if f&1 == 0 {
		goto L
	}
	ai = ah
M:
	l = ai
	goto t
L:
	Q = *(*int32)(unsafe.Add(a, uint32(ah)))
	if Q == 0 {
		aK = Q
		Y = B
		Z = e
		aa = f
		goto A
	}
	ai = Q
	goto M
u:
	C = 0
	bc = m.G1
	if bc == 2 {
		goto N
	}
	c = l
	aj = C
	ak = C
	al = C
O:
	bl = m.G1
	if bl == 2 {
		goto P
	}
	R = C
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	S = aj
	T = ak
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	E = S
	F = T
	G = al
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
	U = E
W:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(R == aq) != 0 {
		goto X
	}
	ar = U
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	at = ar
	au = F
	av = G
aa:
	aw = at
	n = au
	V = av
ab:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto ac
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	W = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	o = bF
	ax = W
	ay = base.B2i32(uint32(W) < uint32(V))
ad:
	if ay != 0 {
		goto ae
	}
	az = 1
af:
	if az != 0 {
		goto ag
	}
ah:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	H = o
aj:
	bK = m.G1
	aB = 0
	if base.B2i32(bK == aB)&base.B2i32(H < aB) != 0 {
		aD = H
		goto ak
	}
	X = H
al:
	bL = m.G1
	if bL == 0 {
		goto am
	}
	aC = X
an:
	aD = aC
ak:
	bM = m.G1
	if bM == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = 1
	bW = m.G1
	if bW == aI {
		t = l
		u = B
		v = e
		w = f
		x = aI
		goto a
	}
	p = J
	goto v
N:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = bh
	aj = bk
	ak = bi
	al = bj
	goto O
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aH
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aG
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	J = 0
	goto b
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	R = br
	goto Q
R:
	am = *(*int32)(unsafe.Add(a, uint32(c)+380))
	S = am
	T = base.B2i32(am != 256)
	goto S
T:
	if T != 0 {
		H = S
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	E = base.B2i32(an != ao)
	F = an
	G = ao
	goto U
V:
	if E != 0 {
		aw = E
		n = F
		V = G
		goto ab
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ap = base.B2i32(bw != 2)
	if ap != 0 {
		U = ap
		goto W
	}
	J = -1
	goto b
X:
	m.StepsLeft = b - 1
	by = Fn2007(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		aE = U
		aF = F
		aG = G
		aH = 0
		goto d
	}
	ar = by
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	at = as
	au = bC
	av = bB
	goto aa
ac:
	o = aw
	ax = n
	ay = n
	goto ad
ae:
	az = bD
	goto af
ag:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(R == 1) != 0 {
		goto ap
	}
aq:
	goto ah
ap:
	m.StepsLeft = b - 1
	bH = Fn2001(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bI = m.G1
	if bI == aA {
		aE = o
		aF = ax
		aG = V
		aH = aA
		goto d
	}
	goto aq
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = o
	X = o
	goto al
am:
	if X == 192 {
		*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
		aC = 1
		goto an
	}
	J = 0
	goto b
ao:
	J = aD
	goto b
w:
	if p < 0 {
		ab = l
		ac = p
		aL = e
		aM = f
		goto G
	}
	if p != 0 {
		goto ar
	}
	aJ = 0
as:
	m.StepsLeft = b
	return aJ
ar:
	aJ = 6
	goto as
x:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25218094)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		t = i
		u = q
		v = r
		w = s
		x = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = b2
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25186842, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		t = K
		u = Y
		v = Z
		w = aa
		x = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn2160(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		t = ab
		u = ac
		v = aL
		w = aM
		x = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ae, af, ag, ah, ai, i, aj, ak, al, am, an, c, d, j, O int32
	var k, ao, ap, aq, ar, as, at, au, e, av, f, aw, ax, P, Q, E int32
	var g, h, ay, y, F, G, az, R, aA, aB, S, aC, T, aD, U, z int32
	var V, A, B, aE, W, aF, aG, l, n, o, p, aH, aI, aJ, H, I int32
	var J, K, aK, aL, aM, aN, aO, aP, aQ, aR, C, aS, aT, aU, aV, aW int32
	var aX, aY, L, aZ, X, a0, a1, D, a2, a3, Y, a4, Z, a5, aa, ab int32
	var a6, a7, a8, a9, ba, ac, bb, bc, bd, be, bf, ad, bg, N, bh, bi int32
	var bj, q, r, s, t, u, v, bk, bl, bm, bn, bo, bp, w, bq, br int32
	var bs int32
	x = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	c = l0
	d = l1
	j = x
	O = x
	k = x
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	e = x
h:
	av = m.G1
	if av != 0 {
		goto i
	}
	f = base.B2i32(c == 0)
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	E = j
	g = f
	h = k
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	G = E
n:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(e == R) != 0 {
		goto o
	}
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	S = G
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	A = d
	B = S
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	l = A
	n = B
	o = g
	p = h
b:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	H = l
	I = n
	J = o
	K = p
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	N = c
C:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aj
	d = an
	j = ak
	O = al
	k = am
	goto f
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = v
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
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
	e = au
	goto h
i:
	f = O
	goto j
k:
	if f != 0 {
		l = d
		n = j
		o = f
		p = k
		goto b
	}
	if c&3 != 0 {
		l = d
		n = j
		o = f
		p = k
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		l = d
		n = j
		o = f
		p = k
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = P & -2
	E = Q
	g = Q
	h = P
	goto l
m:
	y = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27718212 {
		S = y
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if F != 0 {
		y = F
		goto G
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27718212)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		q = c
		r = d
		s = G
		t = g
		u = h
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	T = c + 20
	if h&1 != 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aD
I:
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if z == 0 {
		H = d
		I = z
		J = g
		K = h
		goto A
	}
	if d&-3 != 0 {
		goto J
	}
	V = 255
K:
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = V
	A = 0
	B = z
	goto t
H:
	U = T
	goto I
J:
	V = -1
	goto K
u:
	m.StepsLeft = b - 1
	Fn2166(m, B, A)
	a = m.M
	b = m.StepsLeft
	W = 1
	aF = m.G1
	if aF == W {
		q = c
		r = A
		s = B
		t = g
		u = h
		v = W
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25264167)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		q = c
		r = l
		s = n
		t = o
		u = p
		v = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aL = m.G1
	if aL == 2 {
		goto L
	}
	C = 25229473
M:
	aS = m.G1
	if aS == 2 {
		goto N
	}
	L = 0
O:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(L == X) != 0 {
		goto P
	}
	D = C
Q:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(L == 1) != 0 {
		goto R
	}
	Z = D
S:
	a5 = m.G1
	if a5 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		q = c
		r = H
		s = I
		t = J
		u = K
		v = 3
		goto a
	}
	N = ad
	goto C
L:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	C = aR
	goto M
d:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + ac
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + ac
	ad = 0
	goto c
N:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	L = aY
	goto O
P:
	m.StepsLeft = b - 1
	a0 = Fn9580(m, C)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		aa = C
		ab = 0
		goto d
	}
	D = a0
	goto Q
R:
	m.StepsLeft = b - 1
	a3 = Fn10647(m, D)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a4 = m.G1
	if a4 == Y {
		aa = D
		ab = Y
		goto d
	}
	Z = a3
	goto S
T:
	ad = Z
	goto c
D:
	m.StepsLeft = b - 1
	Fn5099(m, N, 25264055, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		q = N
		r = H
		s = I
		t = J
		u = K
		v = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a0, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, ba, c, Q, v int32
	var w, R, x, bb, bc, bd, be, bf, bg, bh, h, bi, ai, aj, bj, bk int32
	var bl, bm, bn, bo, bp, ak, bq, br, bs, bt, bu, bv, bw, al, bx, by int32
	var y, bz, am, bA, bB, S, bC, bD, bE, bF, bG, bH, an, bI, bJ, bK int32
	var bL, bM, ao, bN, e, bO, bP, z, bQ, ap, aq, ar, d, as, at, i int32
	var bR, bS, bT, bU, bV, A, B, bW, C, bX, bY, bZ, b0, b1, D, b2 int32
	var b3, b4, b5, E, T, U, V, b6, b7, b8, b9, ca, cb, cc, W, cd int32
	var ce, F, cf, au, av, cg, ch, l, ci, cj, ck, cl, X, Y, Z, cm int32
	var cn, aw, co, ax, cp, ay, az, aA, aB, aC, cq, cr, cs, ct, cu, cv int32
	var G, cw, cx, cy, aD, aE, cz, j, cA, cB, cC, H, cD, I, cE, cF int32
	var cG, cH, cI, J, cJ, cK, cL, cM, K, aa, ab, ac, cN, cO, cP, cQ int32
	var cR, cS, cT, ad, cU, cV, L, cW, aF, aG, cX, cY, n, cZ, c0, c1 int32
	var c2, ae, af, ag, c3, c4, aH, c5, aI, c6, aJ, aK, aL, aM, aN, c7 int32
	var c8, c9, da, db, dc, N, dd, de, df, aO, dg, aP, O, dh, di, dj int32
	var dk, aQ, P, aR, aS, aT, aU, aV, aW, aX, aY, aZ, dl, dm, ah, dn int32
	var do, dp, dq, o, p, q, r, s, t, u, dr, ds, dt, du, dv, dw int32
	var k, dx, dy, dz int32
	_, _ = di, do
	f = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	c = l0
	Q = f
	v = f
	w = f
	R = f
	x = f
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	h = f
j:
	bi = m.G1
	ai = 0
	if base.B2i32(bi == ai)|base.B2i32(h == ai) != 0 {
		goto k
	}
	e = R
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	z = Q
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	aq = z
	ar = x
p:
	d = aq
	as = v
	at = w
	i = ar
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = m.G1
	if bR == 0 {
		goto r
	}
	A = as
	B = at
s:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	j = B
u:
	cA = m.G1
	if cA == 0 {
		goto v
	}
	H = A
w:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aP = H
y:
	O = aP
z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	aT = d
	aU = O
	aV = i
D:
	aW = aT
	aX = aU
	aY = j
	aZ = aV
E:
	dl = m.G1
	if dl == 0 {
		goto F
	}
	ah = c
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a5
	Q = ba
	v = a9
	w = a6
	R = a7
	x = a8
	goto h
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = u
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	m.StepsLeft = b
	return 0
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	h = bh
	goto j
k:
	aj = 0
	bj = m.G1
	if bj == 2 {
		goto K
	}
	ak = aj
L:
	bq = m.G1
	if bq == 2 {
		goto M
	}
	al = aj
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	y = ak
P:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(al == am) != 0 {
		goto Q
	}
	S = y
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bN = m.G1
	if bN == 1 {
		o = c
		p = Q
		q = v
		r = w
		s = R
		t = x
		u = 0
		goto a
	}
	e = ao
	goto l
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ak = bp
	goto L
T:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + an
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + an
	ao = 0
	goto b
M:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	al = bw
	goto N
O:
	by = *(*int32)(unsafe.Add(a, _consts[19]))
	y = by
	goto P
Q:
	m.StepsLeft = b - 1
	bA = Fn5665(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto T
	}
	S = bA
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(S+12))) = 2
	ao = S
	goto b
m:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = base.B2i32(bP <= 0)
	goto n
o:
	if z != 0 {
		aW = z
		aX = v
		aY = w
		aZ = x
		goto E
	}
	ap = 0
	aq = ap
	ar = ap
	goto p
r:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+d)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d+bU)))
	A = bV
	B = bT
	goto s
t:
	C = 0
	bX = m.G1
	if bX == 2 {
		goto U
	}
	E = B
	T = C
	U = C
	V = C
V:
	b6 = m.G1
	if b6 == 2 {
		goto W
	}
	W = C
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
	F = E
Z:
	cf = m.G1
	au = 0
	if base.B2i32(cf == au)|base.B2i32(W == au) != 0 {
		goto aa
	}
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	l = F
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	X = T
	Y = U
	Z = V
af:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(W == 1) != 0 {
		goto ag
	}
	ax = l
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	cz = m.G1
	if cz == aE {
		o = c
		p = d
		q = A
		r = B
		s = e
		t = i
		u = aE
		goto a
	}
	j = aD
	goto u
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = b2
	T = b5
	U = b3
	V = b4
	goto V
d:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aC
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = az
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	aD = 0
	goto c
W:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	W = cc
	goto X
Y:
	if E != 0 {
		l = E
		goto ad
	}
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ce
	goto Z
aa:
	av = 0
	m.StepsLeft = b - 1
	Fn5099(m, F, 25235615, av)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ay = F
		az = T
		aA = U
		aB = V
		aC = av
		goto d
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	ck = Fn12754(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cl = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	X = ck
	Y = cl
	Z = cj
	goto af
ag:
	m.StepsLeft = b - 1
	cn = Fn9554(m, Z, l, X, Y)
	a = m.M
	b = m.StepsLeft
	aw = 1
	co = m.G1
	if co == aw {
		ay = l
		az = X
		aA = Y
		aB = Z
		aC = aw
		goto d
	}
	ax = cn
	goto ah
ai:
	aD = ax
	goto c
v:
	if A == 0 {
		O = 2
		goto z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(d+cB)))
	H = cC
	goto w
x:
	I = 0
	cE = m.G1
	if cE == 2 {
		goto aj
	}
	K = H
	aa = I
	ab = I
	ac = I
ak:
	cN = m.G1
	if cN == 2 {
		goto al
	}
	ad = I
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	L = K
ao:
	cW = m.G1
	aF = 0
	if base.B2i32(cW == aF)|base.B2i32(ad == aF) != 0 {
		goto ap
	}
aq:
	cY = m.G1
	if cY == 0 {
		goto ar
	}
	n = L
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	ae = aa
	af = ab
	ag = ac
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ad == 1) != 0 {
		goto av
	}
	aI = n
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
		o = c
		p = d
		q = H
		r = j
		s = e
		t = i
		u = 2
		goto a
	}
	aP = aO
	goto y
aj:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cJ
	aa = cM
	ab = cK
	ac = cL
	goto ak
f:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aN
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	aO = 0
	goto e
al:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ad = cT
	goto am
an:
	if K != 0 {
		n = K
		goto as
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	L = cV
	goto ao
ap:
	aG = 0
	m.StepsLeft = b - 1
	Fn5099(m, L, 25235615, aG)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aJ = L
		aK = aa
		aL = ab
		aM = ac
		aN = aG
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	c1 = Fn12754(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c2 = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	ae = c1
	af = c2
	ag = c0
	goto au
av:
	m.StepsLeft = b - 1
	c4 = Fn9554(m, ag, n, ae, af)
	a = m.M
	b = m.StepsLeft
	aH = 1
	c5 = m.G1
	if c5 == aH {
		aJ = n
		aK = ae
		aL = af
		aM = ag
		aN = aH
		goto f
	}
	aI = c4
	goto aw
ax:
	aO = aI
	goto e
A:
	m.StepsLeft = b - 1
	di = Fn6067(m, e, j, O)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		o = c
		p = d
		q = O
		r = j
		s = e
		t = i
		u = 3
		goto a
	}
	goto B
C:
	aQ = d + 4
	P = i + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = base.B2i32(P < aR)
	if P < aR {
		d = aQ
		as = aS
		at = j
		i = P
		goto q
	}
	aT = aQ
	aU = aS
	aV = P
	goto D
F:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = dm
	goto G
H:
	m.StepsLeft = b - 1
	do = Fn4046(m, ah, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = ah
		p = aW
		q = aX
		r = aY
		s = e
		t = aZ
		u = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return 2
}
func Fn2518(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ag, ah, ai, aj, ak, o, al, am, an, f, E, F, ao, ap, aq int32
	var ar, as, at, au, p, av, G, aw, q, b, ax, ay, az, H, I, J int32
	var r, aA, s, aB, aC, K, t, u, aD, L, v, aE, aF, aG, aH, aI int32
	var h, aJ, aK, aL, d, w, x, aM, aN, aO, aP, aQ, aR, aS, y, aT int32
	var N, aU, aV, i, aW, aX, aY, aZ, a0, O, a1, P, z, a2, Q, a3 int32
	var a4, R, S, g, a5, T, a6, U, V, W, a7, a8, a9, ba, bb, bc int32
	var j, bd, be, bf, X, bg, k, bh, Y, Z, bi, A, bj, bk, e, bl int32
	var aa, l, ab, bm, ac, B, bn, bo, bp, ad, ae, af, bq, br, bs, bt int32
	var bu, bv, C, bw, bx, by int32
	var bz, D int64
	_ = bn
	n = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	f = l0
	E = n
	F = n
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	p = n
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	q = E
	b = F
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	u = q
n:
	aD = m.G1
	L = 0
	if base.B2i32(aD == L)|base.B2i32(p == L) != 0 {
		goto o
	}
	k = u
p:
	bh = m.G1
	if k != 0 {
		goto q
	}
	Y = 1
r:
	if Y == 0 {
		e = k
		goto s
	}
	Z = k
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	A = Z
b:
	bj = m.G1
	if bj == 0 {
		goto v
	}
w:
	e = A
s:
	bl = m.G1
	if bl == 0 {
		goto x
	}
	ab = b
y:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	bp = m.G1
	if bp == 0 {
		goto B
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
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = al
	E = an
	F = am
	goto h
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = af
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ae
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	m.StepsLeft = c
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(G)+332)))
	q = base.B2i32(239 < uint32(aw))
	b = G
	goto l
m:
	if q == 0 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if r != 0 {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if s != 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+352))
	K = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = K
	t = K
d:
	u = t
	goto n
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ay == 0 {
		goto F
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	J = base.B2i32(I == 0)
	if I == 0 {
		t = J
		goto d
	}
	Z = J
	goto t
F:
	az = *(*int32)(unsafe.Add(a, uint32(b)+348))
	H = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = H
	t = H
	goto d
D:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aA
	A = r
	goto b
E:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aB
	A = s
	goto b
o:
	v = 0
	aE = m.G1
	if aE == 2 {
		goto G
	}
	d = b
	D = 240
	w = v
	x = v
H:
	aM = m.G1
	if aM == 2 {
		goto I
	}
	y = v
J:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(y == N) != 0 {
		goto K
	}
	i = w
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	z = x
N:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
P:
	a4 = m.G1
	if a4 == 0 {
		goto Q
	}
a:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G1
	if bg == 1 {
		ad = u
		ae = b
		af = 0
		goto c
	}
	k = X
	goto p
G:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bz = *(*int64)(unsafe.Add(a, uint32(h)+4))
	d = aJ
	D = bz
	w = aK
	x = aL
	goto H
f:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = W
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	X = 0
	goto e
I:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto J
K:
	m.StepsLeft = c - 1
	aU = Fn2302(m, D)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = w
		V = x
		W = 0
		goto f
	}
	i = aU
	goto L
M:
	if i != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aY != 0 {
		goto a
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < a0 {
		goto S
	}
T:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(O)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a1 + 1
	P = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if P == O {
		goto a
	}
	z = P
	goto N
S:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto T
O:
	m.StepsLeft = c - 1
	Fn2362(m, z, 25167818, 0)
	a = m.M
	c = m.StepsLeft
	Q = 1
	a3 = m.G1
	if a3 == Q {
		U = i
		V = z
		W = Q
		goto f
	}
	goto P
Q:
	R = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 7
	S = *(*int32)(unsafe.Add(a, uint32(R)+164))
	if S == 0 {
		goto a
	}
	g = S
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = a5 + 1
	T = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if T != 0 {
		g = T
		goto U
	}
	goto a
R:
	X = i
	goto e
q:
	Y = bh
	goto r
u:
	m.StepsLeft = c
	return 0
v:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bk + 1
	goto w
x:
	base.MemoryFill(m, e+104, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	aa = b + 4
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	ab = l
	goto y
V:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e + 8
	goto W
z:
	ac = 0
	B = 1
	m.StepsLeft = c - 1
	bn = Fn2533(m, e, 8, ac, B, ac)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == B {
		ad = e
		ae = ab
		af = B
		goto c
	}
	goto A
B:
	m.StepsLeft = c
	return e
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, s, S, c, t, u, d, T, g, h, i, v, U, V, w, e int32
	var j, x, W, X, y, z, k, A, B, C, l, D, Y, Z, E, F int32
	var G, H, I, J, K, f, aa, ab, n, o, p, L, ac, ad, N, O int32
	var q, P, Q, R int32
	r = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r < s {
		goto e
	}
f:
	R = 0
g:
	m.StepsLeft = a
	return R
e:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = base.B2i32(uint32(c) < 2)
	u = S + (c^t)<<4
	d = *(*int32)(unsafe.Add(b, uint32(u)+12))
	if l2 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(u)))
	g = T
	h = l2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if i == v {
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[20]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[20]))))
	if U != V {
		goto k
	}
l:
	w = 1
	g = g + w
	h = h + w
	goto i
b:
	Q = c + 1
	if Q != s {
		c = Q
		goto h
	}
	goto f
a:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if y == 0 {
		goto m
	}
	z = y
	k = l1 + 1
	A = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = (A + z&223) * -1640531535
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if C != 0 {
		z = C
		k = k + 1
		A = B
		goto n
	}
	l = B
o:
	D = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if D != 0 {
		goto p
	}
	F = d + 28
	G = d + 32
q:
	H = 28492964
	I = *(*int32)(unsafe.Add(b, uint32(F)))
	if I == 0 {
		q = H
		goto c
	}
	J = G
	K = I
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(J)))
	aa = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if l != aa {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)+12))
	n = ab
	o = l1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if p == L {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[20]))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[20]))))
	if ac != ad {
		goto d
	}
u:
	N = 1
	n = n + N
	o = o + N
	goto s
k:
	if t != c {
		goto b
	}
	e = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[21]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e+l2))))
	if j == x {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[20]))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[20]))))
	if W != X {
		goto b
	}
x:
	e = e + 1
	goto v
j:
	if i != 0 {
		goto l
	}
	goto a
w:
	if j != 0 {
		goto x
	}
	goto a
m:
	l = 0
	goto o
p:
	Y = *(*int32)(unsafe.Add(b, uint32(d)+24))
	Z = base.I32_rem_u_s(l, Y)
	E = D + Z<<3
	F = E
	G = E + 4
	goto q
c:
	P = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if P != 0 {
		R = P
		goto g
	}
	goto b
y:
	q = H
	goto c
d:
	O = K - 1
	if O != 0 {
		J = f
		K = O
		goto r
	}
	goto y
t:
	if p != 0 {
		goto u
	}
	q = f
	goto c
}
func Fn3002(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, U, V, W, X, Y, f, Z, aa, ab, ac, b, r, B, C, ad int32
	var ae, af, ag, ah, ai, aj, g, ak, D, al, h, e, i, am, E, F int32
	var j, an, G, s, ao, ap, t, aq, H, u, ar, as, k, at, I, au int32
	var J, K, v, av, aw, L, ax, l, ay, az, N, O, d, aA, aB, P int32
	var aC, n, Q, R, aD, w, aE, aF, S, aG, x, aH, aI, o, T, y int32
	var z, A, aJ, aK, aL, aM, aN, aO, p, aP, aQ, aR int32
	q = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	r = l1
	B = q
	C = q
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	g = q
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	h = r
	e = B
	i = C
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	j = h
k:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(g == G) != 0 {
		goto l
	}
	t = j
m:
	aq = m.G1
	if t != 0 {
		goto n
	}
	H = 1
o:
	if H == 0 {
		goto a
	}
	u = t
c:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	k = u
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	v = k
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	l = v
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	N = b
w:
	O = N
	d = l
x:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	n = P
	Q = base.B2i32(P < aC)
z:
	if Q != 0 {
		goto A
	}
	R = 1
B:
	if R != 0 {
		goto C
	}
	x = n
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
a:
	m.StepsLeft = c
	return
d:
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
	b = Z
	r = ac
	B = aa
	C = ab
	goto e
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = A
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	m.StepsLeft = c
	return
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = aj
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(D)+388))
	h = D
	e = base.B2i32(r == 12)
	i = base.B2i32(al == 0)
	goto i
j:
	if i != 0 {
		u = h
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+201)))
	if E != 0 {
		u = E
		goto c
	}
	if e != 0 {
		goto F
	}
	F = 25307816
G:
	j = F
	goto k
F:
	F = 25317905
	goto G
l:
	s = 0
	m.StepsLeft = c - 1
	ao = Fn3099(m, b, 22, j, s, s)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = b
		z = j
		A = s
		goto b
	}
	t = ao
	goto m
n:
	H = aq
	goto o
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = as
	goto q
r:
	if k != 0 {
		O = b
		d = k
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto H
	}
	K = I
I:
	v = K
	goto s
H:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	J = au | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(J)
	K = J
	goto I
t:
	m.StepsLeft = c - 1
	aw = Fn2518(m, b)
	a = m.M
	c = m.StepsLeft
	L = 1
	ax = m.G1
	if ax == L {
		y = b
		z = v
		A = L
		goto b
	}
	l = aw
	goto u
v:
	az = base.B2i32(l == 0)
	if l == 0 {
		goto a
	}
	N = az
	goto w
y:
	n = O
	Q = i
	goto z
A:
	R = aA
	goto B
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	S = n
K:
	aG = m.G1
	if aG == 0 {
		goto L
	}
	x = S
	goto D
J:
	w = 1
	m.StepsLeft = c - 1
	aE = Fn2533(m, d, w, w, e, 0)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == w {
		y = n
		z = d
		A = 2
		goto b
	}
	S = aE
	goto K
L:
	m.StepsLeft = c
	return
E:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = x + 1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	o = aI + x*20
	T = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	goto a
}
func Fn3054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, G, H, I, J, K, l, L, N, O, P, e, f, d, A, Q int32
	var R, S, T, U, V, W, i, X, w, Y, Z, aa, j, ab, ac, ad int32
	var g, ae, B, af, ag, n, ah, ai, C, aj, x, ak, al, am, b, an int32
	var ao, ap, D, o, p, k, y, aq, ar, as, E, F, at, q, r, s int32
	var t, u, au, av, aw, ax, ay, az, v, aA, aB, aC int32
	var h int64
	z = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	e = l0
	f = l1
	d = l2
	A = z
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	i = z
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	w = base.B2i32(f == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = w
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	g = j
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(i == B) != 0 {
		goto m
	}
	n = f
n:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	x = e
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	b = d
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	o = x
	p = n
	k = b
	y = g
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	E = k
u:
	F = E
v:
	at = m.G1
	if at == 0 {
		goto w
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
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = L
	f = P
	d = N
	A = O
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	i = W
	goto f
g:
	w = A
	goto h
i:
	if w != 0 {
		F = d
		goto v
	}
	if d != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
		j = base.B2i32((Z|aa)&536870923 != 536870912)
		goto j
	}
	m.StepsLeft = c
	return f
k:
	if j != 0 {
		o = e
		p = f
		k = d
		y = j
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	if 1 < uint32(ac) {
		o = e
		p = f
		k = d
		y = j
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	g = ad
	goto l
m:
	m.StepsLeft = c - 1
	af = Fn3150(m, e, 1512, f)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		q = e
		r = f
		s = d
		t = g
		u = 0
		goto a
	}
	n = af
	goto n
o:
	m.StepsLeft = c - 1
	ai = Fn3150(m, e, 1512, d)
	a = m.M
	c = m.StepsLeft
	C = 1
	aj = m.G1
	if aj == C {
		q = e
		r = n
		s = d
		t = g
		u = C
		goto a
	}
	x = ai
	goto p
q:
	m.StepsLeft = c - 1
	al = Fn2318(m, g, 52)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		q = x
		r = n
		s = d
		t = g
		u = 2
		goto a
	}
	b = al
	goto r
s:
	if b != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
		ao = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(ao)
		ap = 156
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
		D = 1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 545261568
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
		m.StepsLeft = c
		return b
	}
	m.StepsLeft = c
	return 0
t:
	m.StepsLeft = c - 1
	ar = Fn3008(m, o, 44, p, k)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		q = o
		r = p
		s = k
		t = y
		u = 3
		goto a
	}
	E = ar
	goto u
w:
	m.StepsLeft = c
	return F
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, d, S, T, U, V, W, X, e, f, g int32
	var x, q, r, Y, Z, aa, ab, ac, ad, ae, s, af, y, ag, t, ah int32
	var z, ai, aj, j, ak, al, h, u, am, an, A, B, C, ao, v, w int32
	var ap, D, k, n, o, E, F, aq, ar, G, as, at, au, av, c, p int32
	var H, I, J, K, L, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	_ = ar
	l = 0
	N = m.G1
	if N == 2 {
		goto f
	}
	e = l0
	f = l1
	g = l2
	x = l
	q = l
	r = l
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	s = l
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	t = x
k:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(s == z) != 0 {
		goto l
	}
	j = q
m:
	ak = m.G1
	al = m.G1
	if al != 0 {
		goto n
	}
	if g == j {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&532480 == 0 {
		goto c
	}
	if u&524288 != 0 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if an != 114 {
		goto c
	}
	A = h + 12
q:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		h = B
		goto o
	}
b:
	v = 82
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+112))
	D = *(*int32)(unsafe.Add(a, uint32(w)+108))
	k = w
	n = D
	o = v
	E = base.B2i32(D < ap)
r:
	if E != 0 {
		goto s
	}
	F = 1
t:
	if F != 0 {
		goto u
	}
v:
	au = m.G1
	if au == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = S
	f = X
	g = T
	x = U
	q = V
	r = W
	goto g
e:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = L
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 24
	m.StepsLeft = b
	return
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = ae
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = base.B2i32(y == 0)
	if y == 0 {
		goto a
	}
	t = ag
	goto k
l:
	m.StepsLeft = b - 1
	ai = Fn3267(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		H = f
		I = t
		J = q
		K = r
		L = 0
		goto e
	}
	j = ai
	goto m
n:
	k = f
	n = t
	o = r
	E = e
	goto r
c:
	C = 81
	if u&4194304 != 0 {
		v = C
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao == 176 {
		v = C
		goto d
	}
	goto b
p:
	am = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = am + 8
	goto q
s:
	F = ak
	goto t
u:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	goto v
x:
	m.StepsLeft = b - 1
	ar = Fn2533(m, k, o, j, g, 0)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		H = k
		I = n
		J = j
		K = o
		L = G
		goto e
	}
	goto y
z:
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = n + 1
	av = *(*int32)(unsafe.Add(a, uint32(k)+104))
	c = av + n*20
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(p)
	goto a
}
func Fn3105(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, an, ao, ap, aq, ar, j, as, at, au, av, aw, b, e, R, C int32
	var n, ax, ay, az, aA, aB, aC, aD, o, aE, aF, p, aG, S, aH, T int32
	var U, D, aI, V, aJ, aK, W, f, aL, q, aM, E, aN, aO, aP, X int32
	var Y, F, G, aQ, r, aR, H, s, aS, aT, Z, aU, t, aa, ab, aV int32
	var u, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, d, v int32
	var w, x, y, I, ac, a8, a9, ba, bb, bc, bd, be, ad, bf, bg, ae int32
	var bh, z, af, ag, bi, ah, bj, bk, J, bl, A, bm, bn, h, K, L int32
	var bo, bp, bq, br, ai, bs, bt, bu, bv, bw, bx, by, i, bz, bA, bB int32
	var aj, bC, ak, bD, al, bE, am, bF, B, bG, bH, N, O, P, Q, bI int32
	var bJ, bK, bL, bM, bN, k, bO, bP, bQ int32
	l = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	b = l0
	e = l1
	R = l
	C = l
	n = l
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	o = l
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	p = R
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	D = p
l:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(o == V) != 0 {
		goto m
	}
	W = D
n:
	f = W
o:
	aL = m.G1
	if aL != 0 {
		goto p
	}
	q = base.B2i32(e == 1)
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	F = q
	G = n
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	H = F
	s = G
b:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+112))
	t = Z
	aa = base.B2i32(Z < aU)
w:
	if aa != 0 {
		goto x
	}
	ab = 1
y:
	if ab != 0 {
		goto z
	}
	al = e
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
c:
	bG = m.G1
	if bG == 0 {
		goto C
	}
D:
	m.StepsLeft = c
	return
e:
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
	b = as
	e = aw
	R = at
	C = au
	n = av
	goto f
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	m.StepsLeft = c
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto h
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = aF
	goto j
k:
	if p != 0 {
		f = p
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S == 0 {
		goto E
	}
	U = S
F:
	D = U
	goto l
E:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	T = aH | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(T)
	U = T
	goto F
m:
	m.StepsLeft = c - 1
	aJ = Fn2518(m, b)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		N = D
		O = C
		P = n
		Q = 0
		goto a
	}
	W = aJ
	goto n
p:
	q = C
	goto q
r:
	if q != 0 {
		H = q
		s = n
		goto b
	}
	E = e << 4
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(E+aO)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+9)))
	Y = base.B2i32(X == 0)
	if X == 0 {
		H = Y
		s = E
		goto b
	}
	F = Y
	G = E
	goto s
t:
	r = 1
	m.StepsLeft = c - 1
	Fn3312(m, b, e, r, r, 25215547)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == r {
		N = f
		O = F
		P = G
		Q = r
		goto a
	}
	goto u
v:
	t = H
	aa = s
	goto w
x:
	ab = aS
	goto y
z:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	ak = e
H:
	bD = m.G1
	if bD == 0 {
		goto c
	}
	al = ak
	goto A
G:
	u = 0
	aW = m.G1
	if aW == 2 {
		goto I
	}
	d = f
	v = 114
	w = u
	x = 1
	y = e
	I = 5
	ac = u
J:
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	ad = u
L:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+112))
	z = ae
	af = base.B2i32(ae < bh)
N:
	if af != 0 {
		goto O
	}
	ag = 1
P:
	if ag != 0 {
		goto Q
	}
	A = z
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
T:
	L = A
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		N = f
		O = t
		P = s
		Q = 2
		goto a
	}
	ak = aj
	goto H
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = a1
	v = a2
	w = a3
	x = a4
	y = a5
	I = a6
	ac = a7
	goto J
W:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = z
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 28
	aj = 0
	goto d
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ad = be
	goto L
M:
	z = ac
	af = u
	goto N
O:
	ag = bf
	goto P
Q:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(ad == ah) != 0 {
		goto X
	}
	J = z
Y:
	bl = m.G1
	if bl == 0 {
		L = J
		goto U
	}
	A = J
	goto R
X:
	m.StepsLeft = c - 1
	bj = Fn2533(m, d, v, w, x, y)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto W
	}
	J = bj
	goto Y
S:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = A + 1
	bn = *(*int32)(unsafe.Add(a, uint32(d)+104))
	h = bn + A*20
	K = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(K)
	goto T
V:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+83)))
	if bq == 0 {
		goto Z
	}
aa:
	aj = L
	goto d
Z:
	br = *(*int32)(unsafe.Add(a, uint32(d)+104))
	ai = br + L*20
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = I
	bs = 253
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(bs)
	goto aa
B:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = t + am
	bF = *(*int32)(unsafe.Add(a, uint32(f)+104))
	B = bF + t*20
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(B))) = 64882
	goto c
C:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bH == 0 {
		goto ab
	}
ac:
	goto D
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	goto ac
}
func Fn3216(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, A, B, C, D, E, g, F, G, H, I, b, e, r, s, J int32
	var K, L, N, O, P, Q, h, R, t, S, c, u, l, T, U, V int32
	var W, X, Y, Z, aa, v, ab, ac, ad, ae, i, af, ag, j, ah, ai int32
	var w, aj, n, ak, al, am, an, ao, x, y, z, ap, aq, o, ar, as int32
	var at, au, av, p, q, aw, ax, ay, az, aA, aB, k, aC, aD, aE int32
	_, _ = al, an
	f = 0
	A = m.G1
	if A == 2 {
		goto d
	}
	b = l0
	e = l1
	r = f
	s = f
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	h = f
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	c = r
	u = f
	l = s
i:
	T = m.G1
	if T == 0 {
		goto j
	}
k:
	aa = m.G1
	v = 0
	if base.B2i32(aa == v)|base.B2i32(h == v) != 0 {
		goto l
	}
m:
	ac = m.G1
	if ac == 0 {
		goto a
	}
c:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	i = b
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	j = i
q:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	n = j
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	y = n
u:
	z = y
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	o = z
x:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
a:
	at = m.G1
	if at == 0 {
		goto z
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
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = F
	e = G
	r = H
	s = I
	goto e
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = d
	return 0
f:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	h = Q
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(e)+44))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	c = t
	u = base.B2i32(b == 0)
	l = S
	goto i
j:
	if u != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(U) <= uint32(c) {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(V) <= uint32(c) {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(c) < uint32(X)) {
		Y = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
		goto a
	}
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Z == 0 {
		goto c
	}
	goto k
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c
	goto a
l:
	m.StepsLeft = d - 1
	Fn2290(m, b, c)
	a = m.M
	d = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		p = b
		q = 0
		goto b
	}
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, _consts[22]))
	i = base.B2i32(ae == 0)
	goto o
p:
	if i != 0 {
		z = i
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, _consts[24]))
	j = ag
	goto q
r:
	m.StepsLeft = d - 1
	ai = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	w = 1
	aj = m.G1
	if aj == w {
		p = j
		q = w
		goto b
	}
	n = ai
	goto s
t:
	al = 28492568
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = am - n
	an = 28492604
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
	x = ao - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = x
	y = x
	goto u
w:
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	o = aq
	goto x
y:
	m.StepsLeft = d - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = o
		q = 2
		goto b
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	av = au & 65531
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(av)
	m.StepsLeft = d
	return l
}
func Fn3273(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, Q, R, S, T, U, g, V, W, X, Y, b, d, B, C, Z int32
	var aa, ab, ac, ad, ae, af, h, ag, D, ah, i, e, ai, E, aj, F int32
	var r, G, ak, al, s, am, j, an, ao, k, H, f, I, ap, aq, ar int32
	var l, as, at, au, J, n, av, K, aw, t, ax, ay, L, az, o, N int32
	var O, aA, u, aB, aC, P, aD, v, aE, aF, w, x, y, z, A, aG int32
	var aH, aI, aJ, aK, aL, p, aM, aN, aO int32
	q = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	b = l0
	d = l1
	B = q
	C = q
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = q
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	i = B
	e = C
h:
	ai = m.G1
	if e != 0 {
		goto i
	}
	E = 1
j:
	if E != 0 {
		goto k
	}
	j = i
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	H = e
n:
	f = j
	I = H
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	l = I
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	n = f
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	t = n
v:
	ax = m.G1
	ay = m.G1
	if ay != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = L
	N = base.B2i32(L < az)
x:
	if N != 0 {
		goto y
	}
	O = 1
z:
	if O != 0 {
		goto A
	}
	v = b
B:
	aE = m.G1
	if aE == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = V
	d = Y
	B = W
	C = X
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = A
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	m.StepsLeft = c
	return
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
	if d == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = D
	e = base.B2i32(D < ah)
	goto h
i:
	E = ai
	goto j
k:
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(h == F) != 0 {
		goto D
	}
	s = i
E:
	am = m.G1
	if am == 0 {
		f = s
		I = e
		goto o
	}
	j = s
	goto l
D:
	r = 0
	G = 1
	m.StepsLeft = c - 1
	ak = Fn2533(m, b, 118, r, G, r)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == G {
		x = d
		y = i
		z = e
		A = r
		goto a
	}
	s = ak
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = ao + j*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = 118
	H = k
	goto n
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+83)))
	l = ar
	goto q
r:
	if l != 0 {
		t = f
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f < 0 {
		goto F
	}
	J = f
G:
	n = at + J*20
	goto s
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = au - 1
	goto G
t:
	m.StepsLeft = c - 1
	Fn2521(m, b, n, d, 0)
	a = m.M
	c = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		x = d
		y = n
		z = l
		A = K
		goto a
	}
	goto u
w:
	o = d
	N = t
	goto x
y:
	O = ax
	goto z
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	P = b
I:
	aD = m.G1
	if aD == 0 {
		goto J
	}
	v = P
	goto B
H:
	u = 1
	m.StepsLeft = c - 1
	aB = Fn2533(m, b, 85, u, u, 0)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == u {
		x = o
		y = t
		z = l
		A = 2
		goto a
	}
	P = aB
	goto I
J:
	m.StepsLeft = c
	return
C:
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = o + 1
	aF = *(*int32)(unsafe.Add(a, uint32(v)+104))
	w = aF + o*20
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967381
	goto b
}
func Fn3291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, d, Q, R, S, T, U, V, W, X, Y int32
	var k, l, n, h, u, v, w, x, y, Z, aa, ab, ac, ad, ae, af int32
	var z, ag, ah, A, o, c, ai, B, p, q, r, e, C, aj, ak, i int32
	var al, j, D, am, an, E, F, ao, ap, G, s, aq, H, I, ar, t int32
	var as, J, at, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	g = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	k = l0
	l = l1
	n = l2
	h = l3
	u = g
	v = g
	w = g
	x = g
	y = g
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	z = g
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	o = u
	c = v
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	p = w
	q = x
	r = y
j:
	e = l
	C = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto l
	}
	i = C
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	s = i
o:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(z == H) != 0 {
		goto p
	}
q:
	t = s
a:
	as = m.G1
	if as == 0 {
		goto r
	}
b:
	at = m.G1
	if at == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 36
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = Q
	l = Y
	n = R
	h = S
	u = T
	v = U
	w = V
	x = W
	y = X
	goto d
u:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 36
	m.StepsLeft = b
	return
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
	ah = m.G0
	A = ah - 32
	m.G0 = A
	o = base.B2i32(l == 0)
	c = A
	goto h
i:
	if o != 0 {
		goto b
	}
	if h != 0 {
		goto v
	}
	B = 3934208
w:
	p = B
	q = c + 16
	r = c + 20
	goto j
v:
	B = -1
	goto w
l:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = base.B2i32(ak == 0)
	goto m
n:
	if i != 0 {
		t = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&262144 != 0 {
		goto x
	}
	D = 1
y:
	if D == 0 {
		t = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if am == 0 {
		goto z
	}
	F = 25172688
A:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	*(*int32)(unsafe.Add(a, uint32(r))) = j&p ^ 2097152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	G = *(*int32)(unsafe.Add(a, uint32(j&3<<2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	s = G
	goto o
x:
	D = h
	goto y
z:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if an != 0 {
		goto B
	}
	E = 25209643
C:
	F = E
	goto A
B:
	E = 25301499
	goto C
p:
	I = 1
	m.StepsLeft = b - 1
	Fn3281(m, k, I, 25246049, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == I {
		goto u
	}
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		e = J
		C = t
		goto k
	}
	goto b
s:
	m.G0 = c + 32
	goto t
}
func Fn3853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, I, J, K, L, d, N, O, P, Q, g, c, s, t, R int32
	var S, T, U, V, W, X, n, Y, Z, aa, u, v, w, ab, x, o int32
	var h, ac, p, y, ad, ae, e, i, af, z, ag, A, ah, ai, q, aj int32
	var B, C, ak, al, D, am, r, an, ao, ap, E, F, aq, ar, as, at int32
	var au, av, f, aw, ax, ay int32
	var az, G, j, k int64
	l = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	g = l0
	c = l1
	s = l
	t = l
	G = 0
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	n = l
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	o = s
	h = t
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	e = o
	i = h
	k = G
k:
	af = m.G1
	if e != 0 {
		goto l
	}
	z = 1
m:
	if z != 0 {
		goto n
	}
	C = e
o:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	r = i
q:
	an = m.G1
	if an == 0 {
		goto r
	}
b:
	ao = m.G1
	if ao == 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int64)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = N
	c = Q
	s = O
	t = P
	G = az
	goto e
c:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 24
	m.StepsLeft = b
	return
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if v == 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if w == 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab == 0 {
		goto x
	}
	if v == 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(u)+16))
	o = base.B2i32(100 < x)
	h = x
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1599
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1600
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1601
	m.StepsLeft = b
	return
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1602
	m.StepsLeft = b
	return
j:
	if o != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1603
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(h) <= uint32(p) {
		goto a
	}
	if p != 0 {
		goto z
	}
	y = 64
A:
	j = base.I64_extend_i32_s(y)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(j) < uint64(base.I64_extend_i32_u(h)) {
		j = j << 1
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	e = ae
	i = ad
	k = j
	goto k
z:
	y = p
	goto A
l:
	z = af
	goto m
n:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(n == A) != 0 {
		goto C
	}
	q = e
D:
	aj = m.G1
	if q != 0 {
		goto E
	}
	B = 1
F:
	if B == 0 {
		goto b
	}
	C = q
	goto o
C:
	m.StepsLeft = b - 1
	ah = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		E = e
		F = 0
		goto c
	}
	q = ah
	goto D
E:
	B = aj
	goto F
p:
	m.StepsLeft = b - 1
	al = Fn2305(m, i, k)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		E = C
		F = D
		goto c
	}
	r = al
	goto q
r:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(k)
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1604
	goto a
}
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	p := m.StepsLeft
	a := m.M
	var aU, k, aV, aW, aX, Q, R, b, S, aY, aZ, d, A, T, U, V int32
	var B, W, l, X, q, Y, C, Z, aa, D, r, ab, ac, ad, ae, af int32
	var ag, a0, ah, e, s, E, ai, F, aj, ak, al, f, g, G, am, an int32
	var ao, H, ap, n, aq, t, ar, I, as, at, J, u, au, av, aw, ax int32
	var ay, az, a1, aA, h, a2, v, c, a3, aB, K, aC, aD, aE, i, L int32
	var aF, aG, aH, N, aI, o, aJ, w, aK, O, aL, aM, P, x, aN, aO int32
	var aP, aQ, aR, aS, a4, aT, j, a5, y, z, a6 int32
	aU = m.G0
	k = aU - 16
	m.G0 = k
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	if aX != 2 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a3) <= uint32(c) {
		goto i
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	K = aB & 255
	if 0 <= aB {
		y = K
		z = 1
		goto d
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aD = aC & 255
	if 0 <= aC {
		goto j
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aE {
		goto k
	}
	i = k + 8
	L = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= L {
		goto l
	}
	aF = 255
	aG = L & aF
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	N = aH & aF
	if 0 <= aH {
		goto m
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (aI&127 | aG<<14) & 2080895
	if 0 <= aI {
		goto n
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	w = (N<<14 | aJ&127) & 2080895
	if 0 <= aJ {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	O = aK | o<<14
	aL = base.I32_extend8_s(aK)
	if 0 <= aL {
		goto p
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	P = aM&255 | w<<14
	x = w | o<<7
	if 0 <= aM {
		goto q
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aO = aN&255 | O<<14
	if 0 <= aN {
		goto r
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aR = aQ&255 | P<<14
	aS = aO & 2080895
	if 0 <= aQ {
		goto s
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aT = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aR<<8&532709120|(a4|aS<<(uint(aT)%32))) | base.I64_extend_i32_u(int32(uint32(aL)>>3)&aT|x<<4)<<32
	j = 9
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = a5 & 2147483647
	z = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + z
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + a6 - 2
e:
	m.G0 = k + 16
	m.StepsLeft = p
	return
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Q) < uint32(R) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
v:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = ai & 255
	if 0 <= ai {
		goto w
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	ak = aj & 255
	if 0 <= aj {
		goto x
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 0 <= al {
		goto y
	}
	f = b + 1
	g = k + 8
	G = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= G {
		goto z
	}
	am = 255
	an = G & am
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	H = ao & am
	if 0 <= ao {
		goto A
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	n = (ap&127 | an<<14) & 2080895
	if 0 <= ap {
		goto B
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	t = (H<<14 | aq&127) & 2080895
	if 0 <= aq {
		goto C
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	I = ar | n<<14
	as = base.I32_extend8_s(ar)
	if 0 <= as {
		goto D
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	J = at&255 | t<<14
	u = t | n<<7
	if 0 <= at {
		goto E
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	av = au&255 | I<<14
	if 0 <= au {
		goto F
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ay = ax&255 | J<<14
	az = av & 2080895
	if 0 <= ax {
		goto G
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aA = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay<<8&532709120|(a1|az<<(uint(aA)%32))) | base.I64_extend_i32_u(int32(uint32(as)>>3)&aA|u<<4)<<32
	h = 9
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2 & 2147483647
	v = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + v + 1
	goto e
t:
	b = Q
H:
	p--
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if S == 1 {
		goto v
	}
	if 0 <= S {
		s = 1
		goto g
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= aY {
		s = 2
		goto g
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= aZ {
		s = 3
		goto g
	}
	d = k + 8
	A = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= A {
		goto I
	}
	T = 255
	U = A & T
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	B = V & T
	if 0 <= V {
		goto J
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	l = (W&127 | U<<14) & 2080895
	if 0 <= W {
		goto K
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	q = (B<<14 | X&127) & 2080895
	if 0 <= X {
		goto L
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	C = Y | l<<14
	Z = base.I32_extend8_s(Y)
	if 0 <= Z {
		goto M
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	D = aa&255 | q<<14
	r = q | l<<7
	if 0 <= aa {
		goto N
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ac = ab&255 | C<<14
	if 0 <= ab {
		goto O
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	af = ae&255 | D<<14
	ag = ac & 2080895
	if 0 <= ae {
		goto P
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ah = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af<<8&532709120|(a0|ag<<(uint(ah)%32))) | base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|r<<4)<<32
	e = 9
c:
	s = e
g:
	E = s + b
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	if uint32(E) < uint32(R) {
		b = E
		goto H
	}
	goto u
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A) & 255
	e = 1
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(U<<7&16256 | B)
	e = 2
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(l | B<<7&16256)
	e = 3
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(q | l<<7)
	e = 4
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C|q<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	e = 5
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(D|C<<7&266354560) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	e = 6
	goto c
O:
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ac&-266354561|D<<(uint(ad)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(r)>>11))<<32
	e = ad
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af&-266354561|ag<<7) | base.I64_extend_i32_u(int32(uint32(r)>>4))<<32
	e = 8
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	v = 1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F<<7&16256 | ak
	v = 2
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak<<7&16256 | F<<14&2080768 | al
	v = 3
	goto f
z:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(G) & 255
	h = 1
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(an<<7&16256 | H)
	h = 2
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(n | H<<7&16256)
	h = 3
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(t | n<<7)
	h = 4
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|t<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	h = 5
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|I<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	h = 6
	goto b
F:
	aw = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(av&-266354561|J<<(uint(aw)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	h = aw
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ay&-266354561|az<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	h = 8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
j:
	y = K<<7&16256 | aD
	z = 2
	goto d
k:
	y = aD<<7&16256 | K<<14&2080768 | aE
	z = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(L) & 255
	j = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aG<<7&16256 | N)
	j = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(o | N<<7&16256)
	j = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(w | o<<7)
	j = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O|w<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	j = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(P|O<<7&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	j = 6
	goto a
r:
	aP = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aO&-266354561|P<<(uint(aP)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>11))<<32
	j = aP
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aR&-266354561|aS<<7) | base.I64_extend_i32_u(int32(uint32(x)>>4))<<32
	j = 8
	goto a
}
func Fn4133(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, i, Q, s int32
	var t, u, v, aG, aH, aI, aJ, aK, aL, aM, w, aN, aO, R, x, S int32
	var aP, aQ, j, aR, aS, y, T, aT, U, aU, aV, k, V, W, X, aW int32
	var Y, Z, z, l, aX, aa, n, aY, aZ, a0, a1, a2, f, a3, a4, a5 int32
	var a6, a7, a8, o, A, B, C, D, ab, a9, ba, bb, bc, bd, be, bf int32
	var ac, bg, bh, E, bi, ad, bj, bk, ae, bl, bm, bn, bo, bp, bq, br int32
	var g, bs, bt, bu, af, bv, F, bw, c, ag, ah, bx, G, by, H, I int32
	var ai, aj, bz, p, J, ak, K, L, bA, bB, al, am, bC, N, q, bD int32
	var bE, an, bF, bG, O, bH, r, P, bI, ao, ap, aq, ar, as, at, au int32
	var bJ, bK, bL, bM, bN, bO, h, bP, bQ, bR int32
	_ = bE
	d = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	i = l0
	Q = d
	s = d
	t = d
	u = d
	v = d
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	w = d
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	j = Q
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	z = j
	l = s
k:
	aX = m.G1
	aa = 0
	if base.B2i32(aX == aa)|base.B2i32(w == aa) != 0 {
		goto l
	}
	F = i
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	c = F
	ag = z
	ah = l
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	I = ag
	ai = ah
	aj = t
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	p = u
	J = v
s:
	ak = I
	K = ai
	L = aj
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto u
	}
	N = ak
	q = K
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(w == 1) != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
a:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aA
	Q = aF
	s = aB
	t = aC
	u = aD
	v = aE
	goto e
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = au
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = at
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	w = aM
	goto g
h:
	aO = m.G0
	R = 16
	x = aO - R
	m.G0 = x
	m.StepsLeft = b - 1
	S = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	aP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aQ = Fn10862(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + R
	j = base.B2i32(aQ != 0)
	goto i
j:
	if j != 0 {
		c = i
		ag = j
		ah = s
		goto o
	}
	aS = m.G0
	y = aS - 16
	m.G0 = y
	m.StepsLeft = b - 1
	T = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	aT = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn10886(m, aT)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto A
	}
	k = 0
B:
	m.G0 = y + 16
	V = 0
	W = base.B2i32(k&1 == V)
	if W == V {
		goto C
	}
	m.StepsLeft = b - 1
	aW = Fn10035(m, k)
	a = m.M
	b = m.StepsLeft
	Y = W
	Z = aW
D:
	z = Y
	l = Z
	goto k
A:
	aU = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	k = aV
	goto B
C:
	X = k << 8
	Y = X
	Z = X | 14
	goto D
l:
	n = 0
	aY = m.G1
	if aY == 2 {
		goto E
	}
	o = i
	A = l
	B = n
	C = n
	D = 1948
	ab = n
F:
	a9 = m.G1
	if a9 == 2 {
		goto G
	}
	ac = n
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	E = ab
J:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(ac == ad) != 0 {
		goto K
	}
	ae = o
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		ao = i
		ap = z
		aq = l
		ar = t
		as = u
		at = v
		au = 0
		goto b
	}
	F = af
	goto m
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o = a3
	A = a4
	B = a5
	C = a6
	D = a7
	ab = a8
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
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	af = 0
	goto c
G:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = bf
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	bj = Fn4933(m, o, A, B, C, D, E)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto N
	}
	ae = bj
	goto L
M:
	af = ae
	goto c
n:
	m.StepsLeft = b
	return F
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&8192 != 0 {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = by
P:
	I = base.B2i32(H == 0)
	ai = H
	aj = G
	goto q
O:
	H = int32(uint32(G)>>15) & 127
	goto P
r:
	if I != 0 {
		goto a
	}
	p = c + 12
	J = c + 20
	goto s
u:
	if L&8192 != 0 {
		goto Q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	al = bB
R:
	am = K - 1
	bC = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	N = bC
	q = am
	goto v
Q:
	al = p
	goto R
w:
	m.StepsLeft = b - 1
	bE = Fn11114(m, N)
	a = m.M
	b = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		ao = c
		ap = N
		aq = q
		ar = L
		as = p
		at = J
		au = an
		goto b
	}
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&8192 != 0 {
		goto S
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	r = bH
T:
	if r < q {
		goto U
	}
	P = q
V:
	if P != 0 {
		ak = r
		K = P
		L = O
		goto t
	}
	goto a
S:
	r = int32(uint32(O)>>15) & 127
	goto T
U:
	P = r
	goto V
z:
	m.StepsLeft = b
	return c
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, L, g int32
	var n, N, af, o, p, aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, q int32
	var r, d, a1, ag, O, a2, a3, a4, a5, a6, ah, a7, a8, s, ai, a9 int32
	var ba, bb, bc, bd, be, bf, aj, bg, ak, e, al, bh, bi, bj, am, bk int32
	var bl, P, bm, an, bn, bo, bp, bq, br, bs, bt, ao, bu, bv, bw, ap int32
	var bx, aq, by, bz, t, bA, Q, bB, bC, bD, bE, bF, R, bG, bH, bI int32
	var u, ar, S, bJ, bK, bL, bM, bN, bO, bP, v, bQ, bR, as, i, bS int32
	var at, bT, bU, j, bV, w, bW, x, bX, bY, bZ, y, b0, au, b1, b2 int32
	var z, b3, b4, b5, T, b6, b7, b8, U, V, W, b9, ca, cb, cc, cd int32
	var ce, X, cf, cg, ch, av, ci, cj, Y, aw, ck, cl, ax, ay, cm, A int32
	var B, C, cn, co, cp, k, cq, cr, az, D, Z, aa, cs, ct, E, cu int32
	var aA, cv, cw, cx, cy, cz, aB, cA, cB, ab, aC, cC, cD, cE, cF, cG int32
	var cH, cI, aD, cJ, cK, ac, cL, ad, ae, cM, aE, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aF, cV, cW, cX, cY, cZ, F, c0, G, H, I, J, K int32
	var c1, c2, c3, c4, c5, c6, f, c7, c8, c9 int32
	l = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	L = l0
	g = l1
	n = l2
	N = l3
	af = l
	o = l
	p = l
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	h = l
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	r = L
	d = af
m:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(h == ag) != 0 {
		goto n
	}
	aq = r
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	t = aq
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	A = t
	B = o
	C = p
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	k = A
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	D = k
	Z = g
	aa = B
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	E = D
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	F = E
b:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 28
	aK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = aL
	g = aR
	n = aM
	N = aN
	af = aO
	o = aP
	p = aQ
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = K
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 28
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	h = aY
	goto k
l:
	a0 = m.G0
	q = a0 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	r = q + 12
	d = q
	goto m
n:
	O = 0
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	s = r
	ai = O
G:
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	aj = O
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	e = ai
	al = O
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
M:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(aj == am) != 0 {
		goto N
	}
	P = e
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
Q:
	an = P
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		G = r
		H = g
		I = o
		J = p
		K = 0
		goto a
	}
	aq = ap
	goto o
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	s = a7
	ai = a8
	goto G
T:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	ap = 0
	goto d
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aj = bf
	goto I
J:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	e = ak
	al = base.B2i32(ak == 0)
	goto K
L:
	if al != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi&31 == 5 {
		an = e
		goto R
	}
e:
	goto M
N:
	m.StepsLeft = b - 1
	bk = Fn7699(m, e, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto T
	}
	P = bk
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	goto Q
S:
	ap = an
	goto d
p:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = bz
	goto q
r:
	Q = 0
	bB = m.G1
	if bB == 2 {
		goto U
	}
	u = t
	ar = Q
	S = Q
V:
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	v = Q
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	i = ar
Z:
	bS = m.G1
	at = 0
	if base.B2i32(bS == at)|base.B2i32(v == at) != 0 {
		goto aa
	}
	j = u
ab:
	bV = m.G1
	if bV != 0 {
		goto ac
	}
	w = base.B2i32(j == -1)
ad:
	bW = m.G1
	if bW == 0 {
		goto ae
	}
	y = j
af:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	z = y
f:
	b3 = m.G1
	if b3 == 0 {
		goto aj
	}
	T = z
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
g:
	av = 1
	ci = m.G1
	if ci == av {
		G = t
		H = g
		I = o
		J = p
		K = av
		goto a
	}
	goto s
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = bG
	ar = bI
	S = bH
	goto V
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = W
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto g
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	v = bP
	goto X
Y:
	bR = m.G0
	as = bR - 16
	m.G0 = as
	i = as
	goto Z
aa:
	m.StepsLeft = b - 1
	bT = Fn4623(m, u)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		U = u
		V = S
		W = 0
		goto c
	}
	j = bT
	goto ab
ac:
	w = S
	goto ad
ae:
	if w != 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[29]))
		y = bZ
		goto af
	}
	if 3 <= uint32(j) {
		goto ao
	}
ap:
	m.G0 = i + 16
	goto g
ao:
	m.StepsLeft = b - 1
	x = Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bX != 1 {
		z = x
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn4620(m, x)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		z = x
		goto f
	}
	goto ap
ag:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25187130, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	b1 = m.G1
	if b1 == au {
		U = y
		V = w
		W = au
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[30]))
	T = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25206289, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		U = T
		V = w
		W = 2
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = Y + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if ck&32 != 0 {
		goto aq
	}
	ax = aw
ar:
	if n != 0 {
		goto as
	}
	ay = d + 8
at:
	cm = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	A = cm
	B = ax
	C = ay
	goto u
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = cl
	goto ar
as:
	ay = 0
	goto at
v:
	m.StepsLeft = b - 1
	co = Fn4270(m, B, A, C, 0, g, 7)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		G = A
		H = g
		I = B
		J = C
		K = 2
		goto a
	}
	k = co
	goto w
x:
	cr = base.B2i32(k != 2)
	if k != 2 {
		goto au
	}
	az = 1
av:
	D = az
	Z = base.B2i32(n == 0)
	aa = cr
	goto y
au:
	az = k
	goto av
z:
	if Z != 0 {
		F = D
		goto b
	}
	if aa != 0 {
		F = D
		goto b
	}
	if N == 0 {
		F = 2
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = ct
	goto A
B:
	aA = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	ab = E
	aC = aA
ax:
	cC = m.G1
	if cC == 2 {
		goto ay
	}
	aD = aA
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
	ad = ab
	ae = aC
aB:
	cM = m.G1
	aE = 0
	if base.B2i32(cM == aE)|base.B2i32(aD == aE) != 0 {
		goto aC
	}
aD:
	cO = m.G1
	if cO == 0 {
		goto aE
	}
aF:
	cY = m.G1
	if cY == 1 {
		G = E
		H = Z
		I = aa
		J = C
		K = 3
		goto a
	}
	goto C
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aB)))
	cB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ab = cA
	aC = cB
	goto ax
aG:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ad
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ae
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	goto aF
ay:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aD = cI
	goto az
aA:
	cK = m.G0
	ac = cK - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cL
	ae = ac
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25385716, ae)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
}
func Fn4370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, k, ad, ae, af, ag, f, F, G, d, ah int32
	var ai, aj, ak, al, am, an, h, ao, H, I, J, ap, i, l, aq, K int32
	var ar, L, as, at, A, au, e, av, aw, ax, ay, az, aA, N, aB, aC int32
	var n, B, aD, aE, aF, aG, aH, aI, aJ, aK, O, aL, aM, P, aN, aO int32
	var aP, aQ, aR, aS, aT, Q, aU, aV, aW, R, S, aX, c, aY, g, aZ int32
	var a0, T, U, C, o, p, a1, q, D, E, a2, a3, a4, V, a5, W int32
	var a6, X, r, s, t, a7, a8, a9, u, v, w, x, y, ba, bb, bc int32
	var bd, be, bf, z, bg, bh, bi int32
	j = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	f = l0
	F = j
	G = j
	d = j
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	h = j
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	i = F
	l = G
i:
	aq = m.G1
	if i != 0 {
		goto j
	}
	K = 1
k:
	if K != 0 {
		goto l
	}
	e = i
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	c = f
o:
	aY = m.G1
	if aY != 0 {
		goto p
	}
	g = base.B2i32(c == 0)
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	C = e
	o = g
	p = d
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	E = C
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	V = E
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	r = V
	s = o
	t = p
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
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
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = ad
	F = ag
	G = ae
	d = af
	goto e
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = y
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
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
	h = an
	goto g
h:
	H = base.B2i32(f != 2)
	if H != 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[31]))
		i = ap
		l = H
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if I != 0 {
		goto D
	}
	J = 28502544
E:
	m.StepsLeft = b
	return J
D:
	J = I
	goto E
j:
	K = aq
	goto k
l:
	ar = m.G1
	L = 0
	if base.B2i32(ar == L)|base.B2i32(h == L) != 0 {
		goto F
	}
	A = i
G:
	au = m.G1
	if au == 0 {
		goto H
	}
I:
	e = A
	goto m
F:
	m.StepsLeft = b - 1
	as = Fn10027(m, 25303099, 13)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		u = f
		v = i
		w = l
		x = d
		y = 0
		goto a
	}
	A = as
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[31])) = A
	goto I
n:
	aw = m.G1
	if aw == 2 {
		goto J
	}
	n = f
	B = e
K:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto L
	}
	O = 0
M:
	if base.B2i32(aD == 0)|base.B2i32(O == 0) != 0 {
		goto N
	}
	P = n
O:
	aN = m.G1
	if aN == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	aX = m.G1
	if aX == S {
		u = f
		v = e
		w = l
		x = d
		y = S
		goto a
	}
	c = R
	goto o
J:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = aB
	B = aC
	goto K
Q:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	R = 0
	goto c
L:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto M
N:
	m.StepsLeft = b - 1
	aL = Fn10723(m, n, B, 2)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto Q
	}
	P = aL
	goto O
P:
	R = P
	goto c
p:
	g = l
	goto q
r:
	if g != 0 {
		r = e
		s = g
		t = d
		goto b
	}
	if c&3 != 0 {
		r = e
		s = g
		t = d
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 12 {
		r = e
		s = g
		t = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	C = U
	o = U
	p = T
	goto s
t:
	q = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27758636 {
		V = q
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if D != 0 {
		q = D
		goto R
	}
	E = D
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, o, 27758636)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		u = c
		v = E
		w = o
		x = p
		y = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	W = c + 20
	if p&1 != 0 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a6
T:
	m.StepsLeft = b
	return X
S:
	X = W
	goto T
A:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25167138)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		u = c
		v = r
		w = s
		x = t
		y = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4560(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aa, ab, ac, ad, ae, C, af, ag, b, D, ah, ai, aj, ak, al int32
	var am, an, o, ao, p, ap, q, aq, E, ar, as, g, at, au, F, f int32
	var G, r, H, I, av, s, t, h, aw, J, ax, ay, i, az, u, K int32
	var aA, L, v, j, aB, d, e, aC, aD, aE, k, w, aF, aG, aH, aI int32
	var aJ, aK, N, aL, aM, l, x, aN, aO, aP, aQ, aR, aS, aT, aU, O int32
	var y, P, aV, aW, Q, aX, aY, aZ, a0, a1, a2, a3, R, a4, a5, a6 int32
	var S, T, a7, U, V, a8, W, X, Y, a9, ba, bb, bc, bd, be, Z int32
	var bf, bg, bh int32
	var z, A float64
	var n int64
	B = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	b = l0
	D = B
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	o = B
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	p = D
	A = float64(0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	q = p
	n = 0
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	g = q
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	h = g
q:
	aw = m.G1
	J = 0
	if base.B2i32(aw == J)|base.B2i32(o == J) != 0 {
		goto r
	}
	i = b
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	u = i
	K = h
u:
	aA = m.G1
	if aA != 0 {
		goto v
	}
	L = int32(uint32(u) >> 31)
w:
	v = K
	j = L
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	d = j
	e = v
a:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	k = d
	w = e
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	U = k
C:
	V = U
D:
	a8 = m.G1
	if a8 == 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b = af
	D = ag
	goto g
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	m.StepsLeft = c
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto i
j:
	z = *(*float64)(unsafe.Add(a, uint32(b+12)))
	p = base.F64_ne(z, z)
	A = z
	goto k
l:
	if p != 0 {
		V = b
		goto D
	}
	q = base.B2i32(b == 0)
	n = base.I64_reinterpret_f64(A)
	goto m
n:
	if q != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = base.B2i32(E&31 != 4)
	if E&31 != 4 {
		goto b
	}
	as = base.B2i32(n < 0)
	if n < 0 {
		d = as
		e = ar
		goto a
	}
	m.StepsLeft = c
	return 1
b:
	g = b & 1
	goto o
p:
	if g != 0 {
		u = b
		K = g
		goto u
	}
	au = base.B2i32(b == 0)
	if b == 0 {
		t = au
		goto d
	}
	F = b & 2
	if F != 0 {
		t = F
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f&31 - 4 {
	case 0:
		goto F
	default:
		t = f
	case 6:
		goto G
	case 11:
		goto H
	}
d:
	h = t
	goto q
H:
	r = base.I32_wrap_i64(n)
	H = 0
	I = base.B2i32(r&1 == H)
	if I == H {
		goto I
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	s = base.B2i32(av&32 == 0)
J:
	if s != 0 {
		d = s
		e = I
		goto a
	}
	m.StepsLeft = c
	return 1
F:
	G = base.F64_lt(A, float64(0))
	if G != 0 {
		d = G
		e = f
		goto a
	}
	m.StepsLeft = c
	return 1
G:
	v = f
	j = base.B2i32(f&8192 == 0)
	goto x
I:
	s = int32(uint32(r) >> 31)
	goto J
r:
	m.StepsLeft = c - 1
	ax = Fn7461(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		W = b
		X = h
		Y = 0
		goto c
	}
	i = ax
	goto s
t:
	if i != 0 {
		d = i
		e = h
		goto a
	}
	m.StepsLeft = c
	return 1
v:
	L = u
	goto w
y:
	if j != 0 {
		d = j
		e = v
		goto a
	}
	m.StepsLeft = c
	return 1
z:
	aD = *(*int32)(unsafe.Add(a, _consts[33]))
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	k = aE
	w = aD
	goto A
B:
	aG = m.G1
	if aG == 2 {
		goto K
	}
	l = k
	x = w
L:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto M
	}
	O = 0
N:
	if base.B2i32(aN == 0)|base.B2i32(O == 0) != 0 {
		goto O
	}
	Q = l
P:
	aX = m.G1
	if aX == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = 1
	a7 = m.G1
	if a7 == T {
		W = k
		X = w
		Y = T
		goto c
	}
	U = S
	goto C
K:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	aM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = aL
	x = aM
	goto L
R:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = y
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	S = 0
	goto e
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	O = aU
	goto N
O:
	y = 0
	P = 1
	m.StepsLeft = c - 1
	aV = Fn10792(m, l, x, y, P, y)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == P {
		goto R
	}
	Q = aV
	goto P
Q:
	S = Q
	goto e
E:
	m.StepsLeft = c
	return V
}
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, g, bk, bl, bm, bn, bo, bp, h, J, u int32
	var K, L, N, bq, br, bs, bt, bu, bv, bw, p, bx, au, O, by, bz int32
	var bA, bB, bC, P, bD, bE, bF, c, Q, av, bG, bH, bI, bJ, bK, bL int32
	var bM, aw, bN, bO, ax, i, bP, ay, az, bQ, bR, e, bS, bT, bU, R int32
	var aA, S, aB, aC, aD, aE, aF, j, aG, aH, aI, aJ, bV, bW, bX, bY int32
	var bZ, b0, T, b1, b2, b3, aK, b4, d, b5, aL, U, b6, V, aM, W int32
	var aN, b7, v, b8, X, b9, ca, aO, cb, aP, cc, aQ, k, q, cd, w int32
	var ce, Y, x, cf, Z, cg, aR, ch, aa, ci, ab, cj, ck, aS, ac, aT int32
	var cl, cm, aU, y, cn, z, co, cp, cq, cr, cs, l, ct, cu, cv, cw int32
	var cx, cy, ad, A, ae, r, af, aV, cz, cA, cB, cC, cD, cE, cF, ag int32
	var cG, cH, f, ah, B, ai, s, cI, aW, aj, cJ, aX, aY, cK, cL, ak int32
	var cM, aZ, al, am, cN, cO, a0, cP, a1, cQ, a2, a3, a4, a5, cR, cS int32
	var cT, cU, cV, cW, n, cX, cY, cZ, a6, c0, a7, c1, a8, a9, an, c2 int32
	var ba, c3, c4, c5, c6, c7, ao, c8, c9, da, C, ap, aq, db, dc, dd int32
	var de, df, dg, dh, ar, di, bb, dj, dk, as, dl, bc, dm, dn, bd, be int32
	var do, dp, dq, dr, ds, dt, at, du, dv, dw, dx, dy, D, E, F, G int32
	var H, dz, dA, dB, dC, dD, dE, o, dF, dG, dH int32
	var I int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	h = l0
	J = l1
	u = l2
	K = t
	L = t
	N = t
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	p = t
l:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(p == au) != 0 {
		goto m
	}
	d = K
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	k = L
	q = N
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	w = h
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	x = w
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	aa = x
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	ab = aa
b:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	y = ab
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	a7 = y
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	an = a7
C:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
E:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bk
	J = bp
	u = bl
	K = bm
	L = bn
	N = bo
	goto j
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = H
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = G
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	p = bw
	goto l
m:
	O = 0
	by = m.G1
	if by == 2 {
		goto G
	}
	c = 1
	Q = O
	av = O
H:
	bG = m.G1
	if bG == 2 {
		goto I
	}
	aw = O
J:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	i = av
L:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(aw == ay) != 0 {
		goto M
	}
	e = Q
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		D = h
		E = K
		F = L
		G = N
		H = 0
		goto a
	}
	d = aK
	goto n
G:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = bD
	Q = bF
	av = bE
	goto H
P:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = az
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	aK = 0
	goto c
I:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = bM
	goto J
K:
	bO = m.G0
	ax = bO - 16
	m.G0 = ax
	i = ax
	goto L
M:
	az = 0
	m.StepsLeft = b - 1
	bQ = Fn4026(m, az, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto P
	}
	e = bQ
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bT&32 != 0 {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	R = bU
R:
	if c == 0 {
		goto d
	}
	aA = c & 7
	if aA == 0 {
		goto S
	}
	S = R
	aB = aA
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	aC = S + 4
	aD = aB - 1
	if aD != 0 {
		S = aC
		aB = aD
		goto T
	}
	aE = aC
	aF = c & -8
U:
	if uint32(c) < 8 {
		goto d
	}
	j = aE
	aG = aF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = I
	*(*int64)(unsafe.Add(a, uint32(j+24))) = I
	*(*int64)(unsafe.Add(a, uint32(j+16))) = I
	aH = 8
	*(*int64)(unsafe.Add(a, uint32(j+aH))) = I
	aI = aG - aH
	if aI != 0 {
		j = j + 32
		aG = aI
		goto V
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ&8192 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
X:
	m.G0 = i + 16
	aK = e
	goto c
Q:
	R = e + 12
	goto R
S:
	aE = R
	aF = c
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ&-4161537 | c<<15
	goto X
o:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&2048 != 0 {
		goto Y
	}
	U = 0
	b6 = m.G0
	V = b6 - 16
	m.G0 = V
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	if aM == U {
		goto Z
	}
	v = aM
aa:
	if v != 0 {
		goto ab
	}
ac:
	X = v
e:
	m.StepsLeft = b - 1
	b9 = Fn5645(m, X)
	a = m.M
	b = m.StepsLeft
	aO = b9
ad:
	m.StepsLeft = b - 1
	Fn5770(m, aO, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + 16
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cb
ae:
	if aP&8192 != 0 {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aQ = cc
ag:
	k = aQ
	q = base.B2i32(2 <= uint32(h))
	goto p
Y:
	aP = aL
	goto ae
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(v+328)))
	aO = ca
	goto ad
Z:
	m.StepsLeft = b - 1
	W = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	if W == 0 {
		X = U
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aN == 0 {
		X = U
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	v = b7
	goto aa
ab:
	b8 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b8 == 0 {
		goto ah
	}
	goto ac
af:
	aQ = d + 12
	goto ag
q:
	if q != 0 {
		an = h
		goto C
	}
	w = base.B2i32(h == 0)
	goto r
s:
	if w != 0 {
		ab = w
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if Y == 2 {
		ab = Y
		goto b
	}
	x = Y
	goto t
u:
	Z = 0
	m.StepsLeft = b - 1
	cg = Fn4715(m, u, x, Z, Z, Z)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ch = m.G1
	if ch == aR {
		D = x
		E = d
		F = k
		G = q
		H = aR
		goto a
	}
	aa = cg
	goto v
w:
	m.StepsLeft = b
	return aa
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	ck = m.G0
	aS = 16
	ac = ck - aS
	m.G0 = ac
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	cl = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	cm = Fn10862(m, cl)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aS
	if cm != 0 {
		goto ai
	}
	aU = 2322
aj:
	y = aU
	goto y
ai:
	aU = 2321
	goto aj
z:
	z = 0
	co = m.G1
	if co == 2 {
		goto ak
	}
	ad = u
	A = 3169
	ae = z
	r = y
	af = d
	aV = z
al:
	cz = m.G1
	if cz == 2 {
		goto am
	}
	ag = z
an:
	cG = m.G1
	if cG == 0 {
		goto ao
	}
	B = ad
	ai = ae
	s = aV
ap:
	cI = m.G1
	if B != 0 {
		goto aq
	}
	aW = 1
ar:
	aj = 0
	cJ = m.G1
	if base.B2i32(cJ == aj)|base.B2i32(ag == aj) != 0 {
		goto as
	}
	aX = aj
at:
	if aX != 0 {
		goto au
	}
	ak = ai
av:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	al = B
	am = A
ax:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ag == 1) != 0 {
		goto ay
	}
	a1 = r
az:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c0 = m.G1
	if c0 == 1 {
		D = y
		E = d
		F = k
		G = q
		H = 2
		goto a
	}
	a7 = a6
	goto A
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 24
	cs = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ad = ct
	A = cu
	ae = cv
	r = cw
	af = cx
	aV = cy
	goto al
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	a6 = 0
	goto f
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ag = cF
	goto an
ao:
	cH = m.G0
	f = cH - 32
	m.G0 = f
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	B = base.B2i32(r == ah)
	ai = ah
	s = f
	goto ap
aq:
	aW = cI
	goto ar
as:
	aX = aW
	goto at
au:
	aY = 0
	m.StepsLeft = b - 1
	cK = Fn8127(m, r, af, aY, -1)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		a2 = B
		a3 = A
		a4 = ai
		a5 = aY
		goto g
	}
	ak = cK
	goto av
aw:
	aZ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aZ
	al = s + 8
	am = aZ
	goto ax
ay:
	m.StepsLeft = b - 1
	cO = Fn11122(m, 5071, al, ak, am)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cP = m.G1
	if cP == a0 {
		a2 = al
		a3 = am
		a4 = ak
		a5 = a0
		goto g
	}
	a1 = cO
	goto az
aA:
	m.G0 = s + 32
	a6 = a1
	goto f
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a8 == 10 {
		goto aB
	}
	a9 = a8
aC:
	m.StepsLeft = b
	return a9
aB:
	a9 = 2
	goto aC
D:
	ba = 0
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	C = an
	ap = ba
	aq = 1
aE:
	db = m.G1
	if db == 2 {
		goto aF
	}
	ar = ba
aG:
	di = m.G1
	bb = 0
	if base.B2i32(di == bb)|base.B2i32(ar == bb) != 0 {
		goto aH
	}
	as = C
aI:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ar == 1) != 0 {
		goto aJ
	}
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 1 {
		D = an
		E = d
		F = k
		G = q
		H = 3
		goto a
	}
	goto E
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	C = c8
	ap = c9
	aq = da
	goto aE
h:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = be
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bd
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	goto aM
aF:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	ar = dh
	goto aG
aH:
	m.StepsLeft = b - 1
	dj = Fn10881(m, C, ap, aq)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bd = C
		be = 0
		goto h
	}
	as = dj
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5273(m, as)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dm = m.G1
	if dm == bc {
		bd = as
		be = bc
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, g, bk, bl, bm, bn, bo, bp, h, J, u int32
	var K, L, N, bq, br, bs, bt, bu, bv, bw, p, bx, au, O, by, bz int32
	var bA, bB, bC, P, bD, bE, bF, c, Q, av, bG, bH, bI, bJ, bK, bL int32
	var bM, aw, bN, bO, ax, i, bP, ay, az, bQ, bR, e, bS, bT, bU, R int32
	var aA, S, aB, aC, aD, aE, aF, j, aG, aH, aI, aJ, bV, bW, bX, bY int32
	var bZ, b0, T, b1, b2, b3, aK, b4, d, b5, aL, U, b6, V, aM, W int32
	var aN, b7, v, b8, X, b9, ca, aO, cb, aP, cc, aQ, k, q, cd, w int32
	var ce, Y, x, cf, aR, Z, cg, ch, aa, ci, ab, cj, ck, aS, ac, aT int32
	var cl, cm, aU, y, cn, z, co, cp, cq, cr, cs, l, ct, cu, cv, cw int32
	var cx, cy, ad, A, ae, r, af, aV, cz, cA, cB, cC, cD, cE, cF, ag int32
	var cG, cH, f, ah, B, ai, s, cI, aW, aj, cJ, aX, aY, cK, cL, ak int32
	var cM, aZ, al, am, cN, cO, a0, cP, a1, cQ, a2, a3, a4, a5, cR, cS int32
	var cT, cU, cV, cW, n, cX, cY, cZ, a6, c0, a7, c1, a8, a9, an, c2 int32
	var ba, c3, c4, c5, c6, c7, ao, c8, c9, da, C, ap, aq, db, dc, dd int32
	var de, df, dg, dh, ar, di, bb, dj, dk, as, dl, bc, dm, dn, bd, be int32
	var do, dp, dq, dr, ds, dt, at, du, dv, dw, dx, dy, D, E, F, G int32
	var H, dz, dA, dB, dC, dD, dE, o, dF, dG, dH int32
	var I int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	h = l0
	J = l1
	u = l2
	K = t
	L = t
	N = t
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	p = t
l:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(p == au) != 0 {
		goto m
	}
	d = K
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	k = L
	q = N
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	w = h
r:
	ce = m.G1
	if ce == 0 {
		goto s
	}
	x = w
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	aa = x
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	ab = aa
b:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	y = ab
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	a7 = y
A:
	c1 = m.G1
	if c1 == 0 {
		goto B
	}
	an = a7
C:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
E:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bk
	J = bp
	u = bl
	K = bm
	L = bn
	N = bo
	goto j
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = H
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = G
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	p = bw
	goto l
m:
	O = 0
	by = m.G1
	if by == 2 {
		goto G
	}
	c = 1
	Q = O
	av = O
H:
	bG = m.G1
	if bG == 2 {
		goto I
	}
	aw = O
J:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	i = av
L:
	bP = m.G1
	ay = 0
	if base.B2i32(bP == ay)|base.B2i32(aw == ay) != 0 {
		goto M
	}
	e = Q
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		D = h
		E = K
		F = L
		G = N
		H = 0
		goto a
	}
	d = aK
	goto n
G:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = bD
	Q = bF
	av = bE
	goto H
P:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = az
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	aK = 0
	goto c
I:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aw = bM
	goto J
K:
	bO = m.G0
	ax = bO - 16
	m.G0 = ax
	i = ax
	goto L
M:
	az = 0
	m.StepsLeft = b - 1
	bQ = Fn4026(m, az, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto P
	}
	e = bQ
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bT&32 != 0 {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	R = bU
R:
	if c == 0 {
		goto d
	}
	aA = c & 7
	if aA == 0 {
		goto S
	}
	S = R
	aB = aA
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	aC = S + 4
	aD = aB - 1
	if aD != 0 {
		S = aC
		aB = aD
		goto T
	}
	aE = aC
	aF = c & -8
U:
	if uint32(c) < 8 {
		goto d
	}
	j = aE
	aG = aF
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = I
	*(*int64)(unsafe.Add(a, uint32(j+24))) = I
	*(*int64)(unsafe.Add(a, uint32(j+16))) = I
	aH = 8
	*(*int64)(unsafe.Add(a, uint32(j+aH))) = I
	aI = aG - aH
	if aI != 0 {
		j = j + 32
		aG = aI
		goto V
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ&8192 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
X:
	m.G0 = i + 16
	aK = e
	goto c
Q:
	R = e + 12
	goto R
S:
	aE = R
	aF = c
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ&-4161537 | c<<15
	goto X
o:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&2048 != 0 {
		goto Y
	}
	U = 0
	b6 = m.G0
	V = b6 - 16
	m.G0 = V
	aM = *(*int32)(unsafe.Add(a, _consts[35]))
	if aM == U {
		goto Z
	}
	v = aM
aa:
	if v != 0 {
		goto ab
	}
ac:
	X = v
e:
	m.StepsLeft = b - 1
	b9 = Fn5645(m, X)
	a = m.M
	b = m.StepsLeft
	aO = b9
ad:
	m.StepsLeft = b - 1
	Fn5770(m, aO, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + 16
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cb
ae:
	if aP&8192 != 0 {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aQ = cc
ag:
	k = aQ
	q = base.B2i32(2 <= uint32(h))
	goto p
Y:
	aP = aL
	goto ae
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(v+328)))
	aO = ca
	goto ad
Z:
	m.StepsLeft = b - 1
	W = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	if W == 0 {
		X = U
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if aN == 0 {
		X = U
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	v = b7
	goto aa
ab:
	b8 = *(*int32)(unsafe.Add(a, _consts[36]))
	if b8 == 0 {
		goto ah
	}
	goto ac
af:
	aQ = d + 12
	goto ag
q:
	if q != 0 {
		an = h
		goto C
	}
	w = base.B2i32(h == 0)
	goto r
s:
	if w != 0 {
		ab = w
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if Y == 2 {
		ab = Y
		goto b
	}
	x = Y
	goto t
u:
	aR = 0
	Z = 1
	m.StepsLeft = b - 1
	cg = Fn4715(m, u, x, aR, Z, aR)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == Z {
		D = x
		E = d
		F = k
		G = q
		H = Z
		goto a
	}
	aa = cg
	goto v
w:
	m.StepsLeft = b
	return aa
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	ck = m.G0
	aS = 16
	ac = ck - aS
	m.G0 = ac
	m.StepsLeft = b - 1
	aT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	cl = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	m.StepsLeft = b - 1
	cm = Fn10862(m, cl)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aS
	if cm != 0 {
		goto ai
	}
	aU = 2324
aj:
	y = aU
	goto y
ai:
	aU = 2323
	goto aj
z:
	z = 0
	co = m.G1
	if co == 2 {
		goto ak
	}
	ad = u
	A = 3169
	ae = z
	r = y
	af = d
	aV = z
al:
	cz = m.G1
	if cz == 2 {
		goto am
	}
	ag = z
an:
	cG = m.G1
	if cG == 0 {
		goto ao
	}
	B = ad
	ai = ae
	s = aV
ap:
	cI = m.G1
	if B != 0 {
		goto aq
	}
	aW = 1
ar:
	aj = 0
	cJ = m.G1
	if base.B2i32(cJ == aj)|base.B2i32(ag == aj) != 0 {
		goto as
	}
	aX = aj
at:
	if aX != 0 {
		goto au
	}
	ak = ai
av:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	al = B
	am = A
ax:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ag == 1) != 0 {
		goto ay
	}
	a1 = r
az:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c0 = m.G1
	if c0 == 1 {
		D = y
		E = d
		F = k
		G = q
		H = 2
		goto a
	}
	a7 = a6
	goto A
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 24
	cs = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ad = ct
	A = cu
	ae = cv
	r = cw
	af = cx
	aV = cy
	goto al
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	a6 = 0
	goto f
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ag = cF
	goto an
ao:
	cH = m.G0
	f = cH - 32
	m.G0 = f
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	B = base.B2i32(r == ah)
	ai = ah
	s = f
	goto ap
aq:
	aW = cI
	goto ar
as:
	aX = aW
	goto at
au:
	aY = 0
	m.StepsLeft = b - 1
	cK = Fn8127(m, r, af, aY, -1)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		a2 = B
		a3 = A
		a4 = ai
		a5 = aY
		goto g
	}
	ak = cK
	goto av
aw:
	aZ = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aZ
	al = s + 8
	am = aZ
	goto ax
ay:
	m.StepsLeft = b - 1
	cO = Fn11122(m, 5071, al, ak, am)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cP = m.G1
	if cP == a0 {
		a2 = al
		a3 = am
		a4 = ak
		a5 = a0
		goto g
	}
	a1 = cO
	goto az
aA:
	m.G0 = s + 32
	a6 = a1
	goto f
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a8 == 10 {
		goto aB
	}
	a9 = a8
aC:
	m.StepsLeft = b
	return a9
aB:
	a9 = 2
	goto aC
D:
	ba = 0
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	C = an
	ap = ba
	aq = 1
aE:
	db = m.G1
	if db == 2 {
		goto aF
	}
	ar = ba
aG:
	di = m.G1
	bb = 0
	if base.B2i32(di == bb)|base.B2i32(ar == bb) != 0 {
		goto aH
	}
	as = C
aI:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ar == 1) != 0 {
		goto aJ
	}
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 1 {
		D = an
		E = d
		F = k
		G = q
		H = 3
		goto a
	}
	goto E
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	C = c8
	ap = c9
	aq = da
	goto aE
h:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = be
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bd
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	goto aM
aF:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	ar = dh
	goto aG
aH:
	m.StepsLeft = b - 1
	dj = Fn10881(m, C, ap, aq)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bd = C
		be = 0
		goto h
	}
	as = dj
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5273(m, as)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dm = m.G1
	if dm == bc {
		bd = as
		be = bc
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4895(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, L, N, O, P, n, Q, R, S, T, c, f, x, g, U int32
	var V, W, X, Y, Z, aa, o, ab, ac, y, q, h, ad, ae, z, A int32
	var B, i, j, af, r, C, ag, D, ah, ai, aj, E, ak, d, al, am int32
	var an, ao, F, ap, k, l, aq, G, ar, as, H, I, J, at, au, s int32
	var av, aw, ax, t, u, v, w, ay, az, aA, aB, aC, aD, p, aE, aF int32
	var aG int32
	e = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	c = l0
	f = e
	x = e
	g = e
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	o = e
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	q = e
	h = x
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	B = q
	i = f
	j = g
j:
	af = m.G1
	if af == 0 {
		goto k
	}
l:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(o == D) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	k = i
	l = j
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	H = c
	I = k
	J = l
u:
	at = m.G1
	if at == 0 {
		goto v
	}
	s = H
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = Q
	f = T
	x = R
	g = S
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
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
	ac = m.G0
	y = ac - 16
	m.G0 = y
	q = base.B2i32(c == 0)
	h = y
	goto h
i:
	if q != 0 {
		k = f
		l = g
		goto a
	}
	if c&3 != 0 {
		k = f
		l = g
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&31 != 12 {
		k = f
		l = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	B = A
	i = A
	j = z
	goto j
k:
	r = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 27758980 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if C != 0 {
		r = C
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27758980)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = c
		u = i
		v = j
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
	if j&1 == 0 {
		goto B
	}
	d = E
C:
	if d == 0 {
		H = d
		I = i
		J = j
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+76)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	an = am & 247
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = ao + 248
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap - 1
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
B:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	d = ak
	goto C
r:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25220606)
	a = m.M
	b = m.StepsLeft
	G = 1
	ar = m.G1
	if ar == G {
		t = c
		u = k
		v = l
		w = G
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	s = au
	goto w
x:
	m.StepsLeft = b - 1
	Fn5099(m, s, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		t = s
		u = I
		v = J
		w = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aC, aD, aE, aF, aG, p, aH, aI, aJ, aK, aL, c, D, E, d int32
	var e, aM, aN, aO, aP, aQ, aR, aS, f, aT, ak, aU, aV, g, aW, h int32
	var aX, aY, al, am, V, i, j, aZ, F, W, X, a0, an, a1, a2, G int32
	var a3, ao, a4, H, I, a5, Y, a6, a7, a8, a9, ba, J, bb, bc, bd int32
	var be, q, r, ap, aq, bf, bg, bh, bi, bj, bk, bl, K, bm, bn, ar int32
	var bo, bp, L, k, bq, N, l, br, bs, bt, n, O, P, bu, s, bv int32
	var as, Q, bw, bx, Z, by, at, aa, bz, R, bA, bB, au, bC, av, aw int32
	var ab, bD, ac, S, ad, bE, bF, bG, ae, af, ag, ah, bH, bI, bJ, bK int32
	var bL, bM, T, bN, bO, bP, ax, bQ, ai, bR, o, t, u, v, bS, bT int32
	var bU, ay, az, aA, aB, bV, bW, aj, bX, bY, bZ, w, x, y, z, A int32
	var B, b0, b1, b2, b3, b4, b5, C, b6, b7, b8 int32
	U = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	c = l0
	D = l1
	E = l2
	d = U
	e = U
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = U
i:
	aT = m.G1
	ak = 0
	if base.B2i32(aT == ak)|base.B2i32(f == ak) != 0 {
		goto j
	}
	g = D
k:
	aW = m.G1
	if aW != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	V = h
	i = d
	j = e
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	X = V
q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	G = X
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	I = c
w:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	ai = I
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	o = ai
	t = G
	u = i
	v = j
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	ay = o
	az = t
	aA = u
	aB = v
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	aj = ay
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aH
	D = aL
	E = aI
	d = aJ
	e = aK
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = B
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(C))) = w
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto i
j:
	m.StepsLeft = b - 1
	aU = Fn5300(m, D, E)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		w = c
		x = D
		y = E
		z = d
		A = e
		B = 0
		goto a
	}
	g = aU
	goto k
l:
	h = E
	goto m
n:
	if h != 0 {
		o = c
		t = h
		u = d
		v = e
		goto b
	}
	if c&3 != 0 {
		o = c
		t = h
		u = d
		v = e
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		o = c
		t = h
		u = d
		v = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = al & -2
	V = am
	i = al
	j = am
	goto o
p:
	F = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 27758980 {
		G = F
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if W != 0 {
		F = W
		goto J
	}
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, j, 27758980)
	a = m.M
	b = m.StepsLeft
	an = 1
	a1 = m.G1
	if a1 == an {
		w = c
		x = g
		y = X
		z = i
		A = j
		B = an
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = c + 20
	if i&1 == 0 {
		goto K
	}
	H = ao
L:
	if H == 0 {
		ay = H
		az = G
		aA = i
		aB = j
		goto D
	}
	I = H
	goto w
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	H = a4
	goto L
x:
	Y = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	q = I
	r = g
	ap = Y
	aq = Y
N:
	bf = m.G1
	if bf == 2 {
		goto O
	}
	K = Y
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	L = ap
	k = aq
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	n = q
	O = r
	P = L
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	s = O
V:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(K == as) != 0 {
		goto W
	}
	Z = P
X:
	by = m.G1
	if by == 0 {
		aw = s
		ab = Z
		goto Y
	}
	at = s
	aa = Z
Z:
	bz = m.G1
	if bz != 0 {
		goto aa
	}
	R = k + 12
ab:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(K == 1) != 0 {
		goto ac
	}
	av = aa
ad:
	aw = R
	ab = av
Y:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
	ac = n
	S = aw
	ad = ab
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(K == 2) != 0 {
		goto af
	}
ag:
	bG = m.G1
	if bG == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		w = I
		x = g
		y = G
		z = i
		A = j
		B = 2
		goto a
	}
	ai = ax
	goto y
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	be = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q = bb
	r = be
	ap = bc
	aq = bd
	goto N
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ae
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = k
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	ax = 0
	goto e
O:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	K = bl
	goto P
Q:
	bn = m.G0
	ar = bn - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bo = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(bo+24)))
	L = base.B2i32(bp == q)
	k = ar
	goto R
S:
	if L != 0 {
		ac = q
		S = r
		ad = L
		goto d
	}
	N = q
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))))
		n = N
		O = base.B2i32(bt&7 != 2)
		P = l
		goto T
	}
	m.StepsLeft = b - 1
	br = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(br+24)))
	if l != bs {
		N = l
		goto ai
	}
	ac = l
	S = r
	ad = l
	goto d
U:
	if O != 0 {
		at = O
		aa = P
		goto Z
	}
	s = k + 12
	goto V
W:
	Q = 0
	m.StepsLeft = b - 1
	bw = Fn4883(m, n, -1, s, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ae = n
		af = s
		ag = P
		ah = Q
		goto c
	}
	Z = bw
	goto X
aa:
	R = at
	goto ab
ac:
	m.StepsLeft = b - 1
	bB = Fn4897(m, n, -1, R, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		ae = n
		af = R
		ag = aa
		ah = au
		goto c
	}
	av = bB
	goto ad
ae:
	m.G0 = k + 16
	ax = ab
	goto e
af:
	m.StepsLeft = b - 1
	Fn5273(m, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ae = ac
		af = S
		ag = ad
		ah = 2
		goto c
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b
	return ai
A:
	m.StepsLeft = b - 1
	Fn5140(m, o, 25220606)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = o
		x = g
		y = t
		z = u
		A = v
		B = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bW = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		w = aj
		x = g
		y = az
		z = aA
		A = aB
		B = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aj, ak, al, am, an, g, ao, ap, aq, ar, as, c, d, T, h int32
	var i, at, au, av, aw, ax, ay, az, o, aA, e, aB, aC, U, V, B int32
	var p, j, aD, q, C, D, aE, W, aF, aG, X, aH, Y, Z, aI, aa int32
	var ab, aJ, f, ac, aK, aL, E, F, G, aM, r, H, s, t, aN, ad int32
	var aO, aP, aQ, aR, aS, u, aT, aU, aV, aW, v, I, J, K, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, ae, af, a5, a6, ag, a7, a8, a9, ba, bb int32
	var bc, bd, w, be, bf, bg, ah, ai, bh, L, bi, k, x, y, z, A int32
	var bj, bk, bl, N, O, P, Q, R, S, bm, bn, bo, bp, bq, br, l int32
	var bs, bt, bu int32
	n = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	d = l1
	T = n
	h = n
	i = n
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	o = n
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
	B = e
	p = h
	j = i
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	D = B
n:
	aE = m.G1
	W = 0
	if base.B2i32(aE == W)|base.B2i32(o == W) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	X = D
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	r = c
	H = d
	s = X
	t = p
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	L = r
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	k = L
	x = H
	y = s
	z = t
	A = j
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	bl = m.G1
	if bl == 0 {
		goto z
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
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ao
	d = as
	T = ap
	h = aq
	i = ar
	goto f
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = S
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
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
	o = az
	goto h
i:
	e = T
	goto j
k:
	if e != 0 {
		k = c
		x = d
		y = e
		z = h
		A = i
		goto a
	}
	if c&3 != 0 {
		k = c
		x = d
		y = e
		z = h
		A = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = c
		x = d
		y = e
		z = h
		A = i
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	B = V
	p = V
	j = U
	goto l
m:
	q = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 27759368 {
		X = q
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if C != 0 {
		q = C
		goto A
	}
	D = C
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27759368)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		N = c
		O = d
		P = D
		Q = p
		R = j
		S = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Y = c + 20
	Z = 1
	if j&Z == 0 {
		goto B
	}
	aa = Y
C:
	ab = d + 8
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if aJ&2 == 0 {
		E = d
		F = Z
		G = ab
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac&8192 != 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(f+20)))
	E = f
	F = aK
	G = aL
c:
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = aM
	H = E
	s = G
	t = F
	goto t
B:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = aI
	goto C
D:
	E = f
	F = int32(uint32(ac)>>15) & 127
	G = f + 12
	goto c
u:
	ad = 2
	aO = m.G1
	if aO == ad {
		goto E
	}
	v = r
	I = t
	J = s
	K = ad
F:
	aX = m.G1
	aY = m.G1
	if aY == 2 {
		goto G
	}
	ae = 0
H:
	if base.B2i32(aX == 0)|base.B2i32(ae == 0) != 0 {
		goto I
	}
	ag = v
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = 1
	bh = m.G1
	if bh == ai {
		N = r
		O = H
		P = s
		Q = t
		R = j
		S = ai
		goto b
	}
	L = ah
	goto v
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aT
	I = aU
	J = aV
	K = aW
	goto F
L:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = af
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ah = 0
	goto d
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ae = a4
	goto H
I:
	af = 0
	m.StepsLeft = b - 1
	a5 = Fn8135(m, v, I, J, K, af)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto L
	}
	ag = a5
	goto J
K:
	ah = ag
	goto d
w:
	m.StepsLeft = b
	return L
x:
	m.StepsLeft = b - 1
	Fn5140(m, k, 25167007)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		N = k
		O = x
		P = y
		Q = z
		R = A
		S = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, e, K, L, aa int32
	var ab, aE, aF, aG, aH, aI, aJ, aK, f, aL, aM, N, t, c, aN, i int32
	var aO, ac, ad, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, v, O, P int32
	var Q, aY, aZ, a0, a1, a2, a3, a4, a5, ae, af, a6, a7, ag, a8, a9 int32
	var ba, bb, bc, bd, be, w, bf, bg, bh, ah, bi, d, bj, bk, x, bl int32
	var bm, ai, bn, y, bo, aj, R, bp, bq, ak, S, al, br, z, A, bs int32
	var am, bt, bu, bv, bw, bx, j, by, bz, bA, bB, bC, g, B, k, T int32
	var an, bD, bE, bF, bG, bH, bI, bJ, C, bK, bL, l, D, E, bM, ao int32
	var bN, bO, F, bP, bQ, G, H, bR, ap, bS, bT, bU, bV, bW, bX, U int32
	var V, W, bY, bZ, b0, b1, b2, b3, n, b4, b5, b6, b7, b8, aq, X int32
	var Y, b9, ca, I, cb, cc, cd, ar, as, at, ce, cf, Z, cg, ch, ci int32
	var o, p, q, r, cj, ck, cl, cm, cn, co, s, cp, cq, cr int32
	J = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	e = l0
	K = l1
	L = l2
	aa = J
	ab = J
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	f = J
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	t = aa
	c = ab
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	i = t
k:
	aO = m.G1
	ac = 0
	if base.B2i32(aO == ac)|base.B2i32(f == ac) != 0 {
		goto l
	}
	d = e
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	x = i
o:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	y = x
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
s:
	aj = d
	R = y
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	z = aj
	A = c
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	aq = z
	X = R
	Y = A
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	I = aq
B:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	ar = I
	as = X
	at = Y
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	Z = ar
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	m.StepsLeft = b
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = az
	K = aD
	L = aA
	aa = aB
	ab = aC
	goto e
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto g
h:
	aM = m.G0
	N = aM - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e
	t = base.B2i32(e == 2)
	c = N
	goto i
j:
	if t != 0 {
		aj = e
		R = t
		goto t
	}
	i = c + 16
	goto k
l:
	ad = 0
	aP = m.G1
	if aP == 2 {
		goto L
	}
	v = e
	O = 3617
	P = ad
	Q = i
M:
	aY = m.G1
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	ae = ad
O:
	if base.B2i32(aY == 0)|base.B2i32(ae == 0) != 0 {
		goto P
	}
	ag = v
Q:
	a8 = m.G1
	if a8 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G1
	if bi == 1 {
		o = e
		p = i
		q = c
		r = 0
		goto a
	}
	d = ah
	goto m
L:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aU
	O = aV
	P = aW
	Q = aX
	goto M
S:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = af
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Q
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ah = 0
	goto c
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ae = a5
	goto O
P:
	af = 0
	m.StepsLeft = b - 1
	a6 = Fn10930(m, v, O, P, Q, 10, af)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto S
	}
	ag = a6
	goto Q
R:
	ah = ag
	goto c
n:
	if d == 10 {
		aq = d
		X = i
		Y = c
		goto z
	}
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	x = bk
	goto o
p:
	m.StepsLeft = b - 1
	bm = Fn7675(m, d, x)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		o = d
		p = x
		q = c
		r = ai
		goto a
	}
	y = bm
	goto q
r:
	if y == 0 {
		ar = d
		as = y
		at = c
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto s
u:
	bq = m.G0
	ak = 16
	S = bq - ak
	m.G0 = S
	m.StepsLeft = b - 1
	al = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	m.G0 = S + ak
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = al
	A = br
	goto v
w:
	am = 0
	bt = m.G1
	if bt == 2 {
		goto T
	}
	g = z
	B = K
	k = A
	T = L
	an = am
U:
	bD = m.G1
	if bD == 2 {
		goto V
	}
	C = am
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	D = T
	E = an
Y:
	bM = m.G1
	ao = 0
	if base.B2i32(bM == ao)|base.B2i32(C == ao) != 0 {
		goto Z
	}
	F = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	G = F
	H = D
ac:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(C == 1) != 0 {
		goto ad
	}
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 2) != 0 {
		goto ah
	}
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
ak:
	b7 = m.G1
	if b7 == 1 {
		o = z
		p = R
		q = A
		r = 2
		goto a
	}
	goto x
T:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = by
	B = bC
	k = bz
	T = bA
	an = bB
	goto U
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = W
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = E
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	goto ak
V:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	C = bJ
	goto W
X:
	bL = m.G0
	l = bL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	D = l + 8
	E = l
	goto Y
Z:
	m.StepsLeft = b - 1
	bN = Fn5367(m, g, k, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		U = k
		V = D
		W = 0
		goto b
	}
	F = bN
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = bQ
	H = F
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5368(m, g, B, H, G)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bS = m.G1
	if bS == ap {
		U = G
		V = H
		W = ap
		goto b
	}
	goto ae
af:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(g+84))) = uint8(bU)
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5308(m, g, B)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		U = G
		V = H
		W = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ca = *(*int32)(unsafe.Add(a, _consts[29]))
	I = ca
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25288325, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = I
		p = X
		q = Y
		r = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cf = *(*int32)(unsafe.Add(a, _consts[29]))
	Z = cf
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25288357, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		o = Z
		p = as
		q = at
		r = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aZ, a0, a1, a2, a3, v, a4, a5, a6, a7, ah, i, L, w, a8 int32
	var a9, ba, bb, bc, bd, be, g, bf, bg, N, c, bh, ai, O, bi, bj int32
	var bk, bl, bm, P, bn, bo, bp, d, aj, ak, bq, br, bs, bt, bu, bv int32
	var bw, j, bx, by, al, x, h, bz, bA, bB, k, bC, am, bD, an, bE int32
	var bF, Q, bG, l, bH, ao, bI, ap, bJ, R, bK, y, bL, bM, bN, aq int32
	var bO, bP, ar, z, as, bQ, bR, bS, at, bT, A, B, C, bU, bV, bW int32
	var bX, bY, bZ, S, b0, b1, b2, au, b3, T, b4, U, b5, D, E, b6 int32
	var av, b7, b8, b9, ca, cb, aw, cc, cd, e, ax, ce, cf, cg, ch, ci int32
	var cj, ck, ay, cl, cm, V, cn, co, W, cp, az, aA, cq, cr, aB, aC int32
	var cs, ct, cu, cv, cw, cx, cy, aD, cz, cA, cB, aE, aF, cC, n, cD int32
	var aG, F, cE, aH, cF, cG, cH, cI, cJ, aI, cK, cL, f, aJ, cM, cN int32
	var cO, cP, cQ, cR, cS, aK, cT, cU, X, cV, cW, Y, cX, aL, aM, cY int32
	var cZ, aN, aO, c0, c1, c2, c3, c4, c5, c6, aP, c7, c8, c9, aQ, da int32
	var o, db, aR, aS, dc, dd, aT, Z, G, de, df, dg, p, dh, aa, di int32
	var H, dj, dk, dl, dm, dn, do, ab, dp, dq, dr, I, ac, ad, ds, dt int32
	var du, dv, dw, dx, dy, ae, dz, aU, dA, dB, af, dC, aV, dD, dE, aW int32
	var aX, dF, dG, dH, dI, dJ, dK, ag, dL, dM, dN, dO, dP, aY, dQ, q int32
	var r, s, t, u, dR, dS, dT, dU, dV, dW, J, dX, dY, dZ int32
	K = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	ah = l0
	i = l1
	L = K
	w = K
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	g = K
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	c = ah
m:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(g == ai) != 0 {
		goto n
	}
	T = i
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	D = T
	E = L
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	n = w
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	F = D
u:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	o = F
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	Z = o
	G = E
y:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
	p = Z
A:
	dh = m.G1
	if dh != 0 {
		goto B
	}
	aa = base.B2i32(p&1 == 0)
C:
	di = m.G1
	if di == 0 {
		goto D
	}
	H = c
E:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	aY = H
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = a4
	i = a7
	L = a5
	w = a6
	goto i
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = u
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = t
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	m.StepsLeft = b
	return 0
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
	bg = m.G0
	N = bg - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	c = N
	goto m
n:
	O = 0
	bi = m.G1
	if bi == 2 {
		goto K
	}
	d = i
	aj = O
	ak = O
L:
	bq = m.G1
	if bq == 2 {
		goto M
	}
	j = O
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
	x = aj
	h = ak
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	k = x
R:
	bC = m.G1
	if k != 0 {
		goto S
	}
	am = 1
T:
	if am != 0 {
		goto U
	}
	l = k
V:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 1) != 0 {
		goto W
	}
	R = d
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	y = R
Z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 2) != 0 {
		goto aa
	}
	aq = y
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	ar = aq
ad:
	z = ar
	as = l
ae:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto af
	}
	at = z
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		q = c
		r = i
		s = L
		t = w
		u = 0
		goto a
	}
	T = au
	goto o
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	bo = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = bn
	aj = bp
	ak = bo
	goto L
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = C
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = h
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	au = 0
	goto c
M:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	j = bw
	goto N
O:
	by = m.G0
	al = by - 16
	m.G0 = al
	x = base.B2i32(d == 0)
	h = al
	goto P
Q:
	if x != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA&31 == 5 {
		z = d
		as = x
		goto ae
	}
d:
	bB = *(*int32)(unsafe.Add(a, _consts[42]))
	k = bB
	goto R
S:
	am = bC
	goto T
U:
	bD = m.G1
	an = 0
	if base.B2i32(bD == an)|base.B2i32(j == an) != 0 {
		goto ai
	}
	Q = k
aj:
	bG = m.G1
	if bG == 0 {
		goto ak
	}
al:
	l = Q
	goto V
ai:
	m.StepsLeft = b - 1
	bE = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		A = d
		B = k
		C = 0
		goto b
	}
	Q = bE
	goto aj
ak:
	*(*int32)(unsafe.Add(a, _consts[42])) = Q
	goto al
W:
	ao = 0
	m.StepsLeft = b - 1
	bI = Fn11096(m, d, l, ao, ao, d)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bJ = m.G1
	if bJ == ap {
		A = d
		B = l
		C = ap
		goto b
	}
	R = bI
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	y = h + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	bM = Fn9649(m, y)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		A = y
		B = l
		C = 2
		goto b
	}
	aq = bM
	goto ab
ac:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = bP
	goto ad
af:
	m.StepsLeft = b - 1
	bR = Fn5460(m, z)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		A = z
		B = as
		C = 3
		goto b
	}
	at = bR
	goto ag
ah:
	m.G0 = h + 16
	au = at
	goto c
p:
	U = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = b5
	E = U
	goto q
r:
	av = 0
	b7 = m.G1
	if b7 == 2 {
		goto am
	}
	e = D
	ax = av
an:
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	ay = av
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	V = ax
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	W = V
at:
	cp = m.G1
	az = 0
	if base.B2i32(cp == az)|base.B2i32(ay == az) != 0 {
		goto au
	}
	aB = e
av:
	aC = aB
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	cC = m.G1
	if cC == aF {
		q = c
		r = D
		s = E
		t = w
		u = aF
		goto a
	}
	n = aE
	goto s
am:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	e = cc
	ax = cd
	goto an
ay:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = W
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aE = 0
	goto e
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ay = ck
	goto ap
aq:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	V = base.B2i32(cm&18432 == 2048)
	goto ar
as:
	if V != 0 {
		aC = e
		goto aw
	}
	m.StepsLeft = b - 1
	co = Fn7656(m, e)
	a = m.M
	b = m.StepsLeft
	W = co
	goto at
au:
	aA = 1
	m.StepsLeft = b - 1
	cq = Fn9561(m, W, e, aA)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aA {
		goto ay
	}
	aB = cq
	goto av
ax:
	aE = aC
	goto e
t:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	F = aG
	goto u
v:
	aH = 0
	cF = m.G1
	if cF == 2 {
		goto az
	}
	f = F
	aJ = aH
aA:
	cM = m.G1
	if cM == 2 {
		goto aB
	}
	aK = aH
aC:
	cT = m.G1
	if cT == 0 {
		goto aD
	}
	X = aJ
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	Y = X
aG:
	cX = m.G1
	aL = 0
	if base.B2i32(cX == aL)|base.B2i32(aK == aL) != 0 {
		goto aH
	}
	aN = f
aI:
	aO = aN
aJ:
	c0 = m.G1
	if c0 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	da = m.G1
	if da == 1 {
		q = c
		r = F
		s = E
		t = n
		u = 2
		goto a
	}
	o = aQ
	goto w
az:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aI)))
	cL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f = cK
	aJ = cL
	goto aA
aL:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = Y
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	aQ = 0
	goto f
aB:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aK = cS
	goto aC
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	X = base.B2i32(cU&18432 == 2048)
	goto aE
aF:
	if X != 0 {
		aO = f
		goto aJ
	}
	m.StepsLeft = b - 1
	cW = Fn7656(m, f)
	a = m.M
	b = m.StepsLeft
	Y = cW
	goto aG
aH:
	aM = 1
	m.StepsLeft = b - 1
	cY = Fn9561(m, Y, f, aM)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == aM {
		goto aL
	}
	aN = cY
	goto aI
aK:
	aQ = aO
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	aR = o + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	dc = base.B2i32(aS&32 == 0)
	if aS&32 == 0 {
		goto aM
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = dd
aN:
	Z = dc
	G = aT
	goto y
aM:
	aT = aR
	goto aN
z:
	m.StepsLeft = b - 1
	df = Fn10232(m, 2676, G, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		q = c
		r = Z
		s = G
		t = n
		u = 3
		goto a
	}
	p = df
	goto A
B:
	aa = G
	goto C
D:
	if aa != 0 {
		aY = c
		goto I
	}
	H = p >> 1
	goto E
F:
	dk = m.G1
	if dk == 2 {
		goto aO
	}
	I = 25223894
	ac = H
	ad = n
aP:
	ds = m.G1
	if ds == 2 {
		goto aQ
	}
	ae = 0
aR:
	dz = m.G1
	aU = 0
	if base.B2i32(dz == aU)|base.B2i32(ae == aU) != 0 {
		goto aS
	}
	af = I
aT:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(ae == 1) != 0 {
		goto aU
	}
aV:
	dE = m.G1
	if dE == 0 {
		goto aW
	}
aX:
	dO = m.G1
	if dO == 1 {
		q = H
		r = p
		s = aa
		t = n
		u = 4
		goto a
	}
	goto G
aO:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	dq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	I = dp
	ac = dq
	ad = dr
	goto aP
g:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aX
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto aX
aQ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ae = dy
	goto aR
aS:
	m.StepsLeft = b - 1
	dA = Fn5235(m, I, ac, ad)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aW = I
		aX = 0
		goto g
	}
	af = dA
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5273(m, af)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dD = m.G1
	if dD == aV {
		aW = af
		aX = aV
		goto g
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = aY + 16
	m.StepsLeft = b
	return p
}
func Fn5409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, g, D, E, F int32
	var G, ag, ah, ai, aj, ak, al, am, k, an, ao, H, I, J, K, ap int32
	var aq, L, q, N, ar, O, P, h, as, Q, l, e, r, n, c, i int32
	var at, R, o, s, au, t, u, av, S, aw, v, ax, T, w, ay, az int32
	var p, aA, U, aB, aC, x, V, aD, aE, y, z, aF, aG, aH, A, B int32
	var C, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ int32
	d = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	g = l0
	D = d
	E = d
	F = d
	G = d
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	k = d
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	l = g
	e = D
	r = d
	n = E
	c = F
	i = G
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	o = l
	s = n
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	u = o
l:
	av = m.G1
	S = 0
	if base.B2i32(av == S)|base.B2i32(k == S) != 0 {
		goto m
	}
n:
	v = u
b:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	T = v
	w = s
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	p = T
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	x = p
	V = w
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	y = x
	z = V
x:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	aH = m.G1
	if aH == 0 {
		goto A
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
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = ab
	D = af
	E = ac
	F = ad
	G = ae
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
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
	k = am
	goto f
g:
	ao = m.G0
	H = ao - 32
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(g+J)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = m.G0
	L = 16
	q = aq - L
	m.G0 = q
	m.StepsLeft = b - 1
	N = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N+28)))
	O = *(*int32)(unsafe.Add(a, uint32(ar+J)))
	m.G0 = q + L
	*(*int32)(unsafe.Add(a, uint32(K+16))) = 0
	P = K + 8
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	as = base.B2i32(O == h)
	if O == h {
		goto B
	}
	Q = h
C:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	l = h
	e = ap
	r = as
	n = base.B2i32(h == 0)
	c = H
	i = I
	goto h
B:
	Q = I
	goto C
i:
	if n != 0 {
		T = l
		w = n
		goto p
	}
	R = base.B2i32(r == 0)
	if r == 0 {
		x = l
		V = R
		goto v
	}
	o = base.B2i32(i == 0)
	s = R
	goto j
k:
	if o != 0 {
		v = o
		goto b
	}
	t = i & 3
	if t != 0 {
		v = t
		goto b
	}
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	Fn5669(m, e, i)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = u
		B = s
		C = 0
		goto a
	}
	goto n
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	p = az
	goto r
s:
	m.StepsLeft = b - 1
	Fn5099(m, p, 25262601, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aB = m.G1
	if aB == U {
		A = p
		B = w
		C = U
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	y = aE
	z = c + 16
	goto x
y:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25386088, z)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		A = y
		B = z
		C = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, p, X, Y, Z, c, i, D, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, e, ai, aj, E, F, G, f, g, ak, y int32
	var H, al, I, am, an, ao, J, ap, q, aq, K, L, z, ar, as, N int32
	var at, A, au, h, k, l, av, aw, ax, O, P, Q, ay, az, B, aA int32
	var aB, aC, r, s, t, u, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var aM, d, C, w, n, R, x int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	i = o
	D = o
	d = 0
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	j = o
f:
	ah = m.G1
	if ah != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	G = o
	f = i
	g = e
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	z = c
	w = d
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = z
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	h = A
	k = f
	l = g
	n = w
b:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	O = h
	P = k
	Q = l
	R = n
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	B = O
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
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
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = X
	i = Z
	D = Y
	d = aM
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	j = ag
	goto f
g:
	e = D
	goto h
i:
	if e != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	f = E
	g = F
	goto j
k:
	y = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27760984 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if H != 0 {
		y = H
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27760984)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = c
		s = f
		t = g
		x = d
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if f&1 == 0 {
		goto F
	}
	q = J
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+144))))
	if aq == 0 {
		O = q
		P = f
		Q = g
		R = d
		goto y
	}
	C = *(*int64)(unsafe.Add(a, uint32(q+8)))
	K = base.B2i32(1073741823 < uint64(C))
	if K == 0 {
		goto H
	}
	z = K
	w = C
	goto r
F:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	q = ap
	goto G
H:
	L = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(C)<<(uint(L)%32) | L
s:
	m.StepsLeft = b - 1
	as = Fn4279(m, w)
	a = m.M
	b = m.StepsLeft
	N = 1
	at = m.G1
	if at == N {
		r = z
		s = f
		t = g
		x = w
		u = N
		goto a
	}
	A = as
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25187777)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = h
		s = k
		t = l
		x = n
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		r = B
		s = P
		t = Q
		x = R
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5579(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, p, X, Y, Z, c, i, D, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, e, ai, aj, E, F, G, f, g, ak, y int32
	var H, al, I, am, an, ao, J, ap, q, aq, K, L, z, ar, as, N int32
	var at, A, au, h, k, l, av, aw, ax, O, P, Q, ay, az, B, aA int32
	var aB, aC, r, s, t, u, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var aM, d, C, w, n, R, x int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	i = o
	D = o
	d = 0
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	j = o
f:
	ah = m.G1
	if ah != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	G = o
	f = i
	g = e
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	z = c
	w = d
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = z
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	h = A
	k = f
	l = g
	n = w
b:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	O = h
	P = k
	Q = l
	R = n
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	B = O
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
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
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = X
	i = Z
	D = Y
	d = aM
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	j = ag
	goto f
g:
	e = D
	goto h
i:
	if e != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	f = E
	g = F
	goto j
k:
	y = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27760984 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if H != 0 {
		y = H
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27760984)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = c
		s = f
		t = g
		x = d
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if f&1 == 0 {
		goto F
	}
	q = J
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+144))))
	if aq == 0 {
		O = q
		P = f
		Q = g
		R = d
		goto y
	}
	C = *(*int64)(unsafe.Add(a, uint32(q+16)))
	K = base.B2i32(1073741823 < uint64(C))
	if K == 0 {
		goto H
	}
	z = K
	w = C
	goto r
F:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	q = ap
	goto G
H:
	L = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(C)<<(uint(L)%32) | L
s:
	m.StepsLeft = b - 1
	as = Fn4279(m, w)
	a = m.M
	b = m.StepsLeft
	N = 1
	at = m.G1
	if at == N {
		r = z
		s = f
		t = g
		x = w
		u = N
		goto a
	}
	A = as
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25187777)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = h
		s = k
		t = l
		x = n
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		r = B
		s = P
		t = Q
		x = R
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, p, X, Y, Z, c, i, D, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, e, ai, aj, E, F, G, f, g, ak, y int32
	var H, al, I, am, an, ao, J, ap, q, aq, K, L, z, ar, as, N int32
	var at, A, au, h, k, l, av, aw, ax, O, P, Q, ay, az, B, aA int32
	var aB, aC, r, s, t, u, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var aM, d, C, w, n, R, x int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	i = o
	D = o
	d = 0
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	j = o
f:
	ah = m.G1
	if ah != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	G = o
	f = i
	g = e
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	z = c
	w = d
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = z
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	h = A
	k = f
	l = g
	n = w
b:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	O = h
	P = k
	Q = l
	R = n
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	B = O
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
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
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = X
	i = Z
	D = Y
	d = aM
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	j = ag
	goto f
g:
	e = D
	goto h
i:
	if e != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	f = E
	g = F
	goto j
k:
	y = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27760984 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if H != 0 {
		y = H
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27760984)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = c
		s = f
		t = g
		x = d
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if f&1 == 0 {
		goto F
	}
	q = J
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+144))))
	if aq == 0 {
		O = q
		P = f
		Q = g
		R = d
		goto y
	}
	C = *(*int64)(unsafe.Add(a, uint32(q+40)))
	K = base.B2i32(1073741823 < uint64(C))
	if K == 0 {
		goto H
	}
	z = K
	w = C
	goto r
F:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	q = ap
	goto G
H:
	L = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(C)<<(uint(L)%32) | L
s:
	m.StepsLeft = b - 1
	as = Fn4279(m, w)
	a = m.M
	b = m.StepsLeft
	N = 1
	at = m.G1
	if at == N {
		r = z
		s = f
		t = g
		x = w
		u = N
		goto a
	}
	A = as
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25187777)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = h
		s = k
		t = l
		x = n
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		r = B
		s = P
		t = Q
		x = R
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5585(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, al, am, an, ao, ap, s, aq, ar, as, c, l, K, at, au, av int32
	var aw, ax, ay, az, n, aA, h, aB, aC, L, N, O, i, j, aD, C int32
	var P, aE, Q, aF, aG, aH, R, aI, t, aJ, S, T, D, aK, U, aL int32
	var aM, aN, aO, aP, E, aQ, V, aR, aS, aT, aU, aV, aW, aX, W, aY int32
	var X, aZ, u, a0, Y, Z, a1, a2, d, a3, aa, ab, ac, a4, ad, a5 int32
	var a6, a7, a8, a9, ba, bb, F, bc, bd, be, G, ae, bf, H, bg, k int32
	var o, p, bh, bi, bj, af, ag, ah, bk, bl, I, bm, bn, bo, v, w int32
	var x, y, bp, bq, br, bs, bt, bu, z, bv, bw, bx int32
	var by, f, J, A, bz, bA, g, ai, aj, e, q, ak, B int64
	r = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	l = r
	K = r
	f = 0
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	n = r
g:
	aA = m.G1
	if aA != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	O = r
	i = l
	j = h
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(n == Q) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	D = c
	A = f
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	H = D
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	k = H
	o = i
	p = j
	q = A
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	af = k
	ag = o
	ah = p
	ak = q
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	I = af
B:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	by = *(*int64)(unsafe.Add(a, uint32(s)+8))
	as = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = aq
	l = as
	K = ar
	f = by
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = y
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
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
	n = az
	goto g
h:
	h = K
	goto i
j:
	if h != 0 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	if c&3 != 0 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		k = c
		o = l
		p = h
		q = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	i = L
	j = N
	goto k
l:
	C = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27760984 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if P != 0 {
		C = P
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5139(m, j, 27760984)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = j
		B = f
		y = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = c + 20
	if i&1 == 0 {
		goto G
	}
	t = R
H:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	if aJ == 0 {
		af = t
		ag = i
		ah = j
		ak = f
		goto z
	}
	J = *(*int64)(unsafe.Add(a, uint32(t+48)))
	S = base.B2i32(2147483647 < uint64(J+1073741824))
	if S == 0 {
		goto I
	}
	D = S
	A = J
	goto s
G:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	t = aI
	goto H
I:
	T = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(J)<<(uint(T)%32) | T
t:
	U = 0
	aL = m.G1
	if aL == 2 {
		goto J
	}
	g = A
	V = U
	ai = 0
K:
	aR = m.G1
	if aR == 2 {
		goto L
	}
	W = U
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	u = V
	e = ai
O:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(W == Y) != 0 {
		goto P
	}
	d = u
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bf = m.G1
	if bf == ae {
		v = D
		w = i
		x = j
		B = A
		y = ae
		goto a
	}
	H = G
	goto u
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	bz = *(*int64)(unsafe.Add(a, uint32(E)))
	bA = *(*int64)(unsafe.Add(a, uint32(E)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	g = bz
	V = aQ
	ai = bA
	goto K
S:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = e
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	G = 0
	goto c
L:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto M
N:
	if !(uint64(g+1073741824) <= 2147483647) {
		aj = g >> 63
		aZ = *(*int32)(unsafe.Add(a, _consts[8]))
		u = aZ
		e = aj ^ g - aj
		goto O
	}
	X = 1
	G = base.I32_wrap_i64(g)<<(uint(X)%32) | X
	goto c
P:
	Z = 1
	m.StepsLeft = b - 1
	a1 = Fn4236(m, u, 2, Z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == Z {
		goto S
	}
	d = a1
	goto Q
R:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa&16384 != 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = e
	if 4294967296 <= uint64(e) {
		goto U
	}
	ad = base.B2i32(base.I32_wrap_i64(e) != 0)
V:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ad
W:
	if g < 0 {
		goto X
	}
Y:
	G = d
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto Z
	}
	ab = 0
aa:
	if 4294967296 <= uint64(e) {
		goto ab
	}
	ac = ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa&-16744449 | ac
	goto W
Z:
	ab = 32768
	goto aa
ab:
	ac = 65536
	goto ac
U:
	ad = 2
	goto V
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 & -8193
	goto Y
v:
	m.StepsLeft = b
	return H
w:
	m.StepsLeft = b - 1
	Fn5140(m, k, 25187777)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		v = k
		w = o
		x = p
		B = q
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bl = *(*int32)(unsafe.Add(a, _consts[29]))
	I = bl
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25187782, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = I
		w = ag
		x = ah
		B = ak
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5587(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, p, X, Y, Z, c, i, D, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, e, ai, aj, E, F, G, f, g, ak, y int32
	var H, al, I, am, an, ao, J, ap, q, aq, K, L, z, ar, as, N int32
	var at, A, au, h, k, l, av, aw, ax, O, P, Q, ay, az, B, aA int32
	var aB, aC, r, s, t, u, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var aM, d, C, w, n, R, x int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	i = o
	D = o
	d = 0
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	j = o
f:
	ah = m.G1
	if ah != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	G = o
	f = i
	g = e
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	an = m.G1
	if an == 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	z = c
	w = d
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	A = z
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	h = A
	k = f
	l = g
	n = w
b:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	O = h
	P = k
	Q = l
	R = n
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	B = O
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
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
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = X
	i = Z
	D = Y
	d = aM
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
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
	j = ag
	goto f
g:
	e = D
	goto h
i:
	if e != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	if c&3 != 0 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		h = c
		k = i
		l = e
		n = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	f = E
	g = F
	goto j
k:
	y = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27760984 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if H != 0 {
		y = H
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, g, 27760984)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		r = c
		s = f
		t = g
		x = d
		u = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = c + 20
	if f&1 == 0 {
		goto F
	}
	q = J
G:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+144))))
	if aq == 0 {
		O = q
		P = f
		Q = g
		R = d
		goto y
	}
	C = *(*int64)(unsafe.Add(a, uint32(q - -64)))
	K = base.B2i32(1073741823 < uint64(C))
	if K == 0 {
		goto H
	}
	z = K
	w = C
	goto r
F:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	q = ap
	goto G
H:
	L = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(C)<<(uint(L)%32) | L
s:
	m.StepsLeft = b - 1
	as = Fn4279(m, w)
	a = m.M
	b = m.StepsLeft
	N = 1
	at = m.G1
	if at == N {
		r = z
		s = f
		t = g
		x = w
		u = N
		goto a
	}
	A = as
	goto t
u:
	m.StepsLeft = b
	return A
v:
	m.StepsLeft = b - 1
	Fn5140(m, h, 25187777)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = h
		s = k
		t = l
		x = n
		u = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = *(*int32)(unsafe.Add(a, _consts[29]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25187782, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		r = B
		s = P
		t = Q
		x = R
		u = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, q int32
	var i, g, j, h, k, A, B, ae, af, ag, ah, ai, aj, ak, r, al int32
	var am, s, C, an, ao, ap, l, n, t, aq, D, ar, as, b, at, au int32
	var u, e, v, o, w, av, E, x, y, z, aw, F, G, H, I, J int32
	var ax, K, ay, az, L, N, O, P, Q, aA, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI int32
	p = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	q = l0
	i = l1
	g = l2
	j = l3
	h = l4
	k = l5
	A = p
	B = p
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	r = p
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	l = q
	n = A
	t = B
i:
	aq = m.G1
	D = 0
	if base.B2i32(aq == D)|base.B2i32(r == D) != 0 {
		goto j
	}
	b = l
k:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if b&3 != 0 {
		v = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 26 {
		v = e
		goto a
	}
	if e&127002 == 53274 {
		v = e
		goto a
	}
	if j&268435456 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e & -131078
	x = g
	y = e
	z = u
b:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	F = x
	G = y
	H = z
	I = base.B2i32(aw&64 == 0)
n:
	if I != 0 {
		goto o
	}
	J = 1
p:
	if J != 0 {
		goto q
	}
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = W
	i = ad
	g = X
	j = Y
	h = Z
	k = aa
	A = ab
	B = ac
	goto e
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = Q
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 32
	m.StepsLeft = c
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = ak
	goto g
h:
	am = m.G0
	s = am - 16
	m.G0 = s
	C = 12
	an = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+C)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+328)))
	l = ap
	n = s
	t = s + C
	goto i
j:
	m.StepsLeft = c - 1
	ar = Fn5662(m, l, i, g, h, k, t)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		L = l
		N = g
		O = h
		P = k
		Q = 0
		goto c
	}
	b = ar
	goto k
l:
	F = g
	G = h
	H = k
	I = i
	goto n
a:
	o = int32(uint32(u-12) >> 2)
	w = 127
	av = base.B2i32(uint32(o) < uint32(w))
	if uint32(o) < uint32(w) {
		goto t
	}
	E = w
u:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j&-66584577 | E<<19
	x = av
	y = v
	z = o
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = e | 131072
	x = g
	y = e
	z = u
	goto b
t:
	E = o
	goto u
o:
	J = at
	goto p
q:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	goto r
v:
	m.StepsLeft = c - 1
	Fn5663(m, b)
	a = m.M
	c = m.StepsLeft
	K = 1
	ay = m.G1
	if ay == K {
		L = b
		N = F
		O = G
		P = H
		Q = K
		goto c
	}
	goto w
s:
	m.G0 = n + 16
	m.StepsLeft = c
	return b
}
func Fn5701(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, k int32
	var y, z, A, B, C, D, E, aq, ar, as, at, au, av, aw, q, ax int32
	var F, r, ay, G, H, I, s, g, J, h, K, L, N, az, aA, t int32
	var u, aB, O, P, v, l, i, n, aC, Q, R, e, aD, aE, j, aF int32
	var S, aG, T, aH, aI, aJ, U, aK, o, aL, V, W, w, aM, p, X int32
	var Y, Z, aN, aO, aa, x, ab, aP, ac, aQ, aR, aS, aT, aU, aV, f int32
	var aW, aX, aY int32
	c = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	k = l0
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	q = c
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	G = y
	H = z
	I = A
	s = D
i:
	g = G
	J = H
	h = I
	K = B
	L = C
	N = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = m.G1
	if az == 0 {
		goto k
	}
	v = J
	l = K
	i = L
	n = N
l:
	aC = m.G1
	Q = 0
	if base.B2i32(aC == Q)&n == Q {
		goto m
	}
	x = g
	ab = v
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 32
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = ai
	y = ap
	z = aj
	A = ak
	B = al
	C = am
	D = an
	E = ao
	goto e
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 32
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	q = aw
	goto g
h:
	F = k + 524
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = base.B2i32(r == 0)
	if r == 0 {
		goto a
	}
	G = r
	H = ay
	I = 0
	s = F
	goto i
k:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aA) <= uint32(h) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+h<<2+8)))
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(t+18))))
	O = int32(*(*int16)(unsafe.Add(a, uint32(t+16))))
	P = aB*O + u
	v = u
	l = O
	i = P
	n = base.B2i32(uint32(P) <= uint32(u))
	goto l
m:
	R = g
	e = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if aD == 0 {
		goto q
	}
	j = R
r:
	aF = m.G1
	if j != 0 {
		goto s
	}
	S = 1
t:
	if S == 0 {
		w = j
		goto c
	}
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(q == T) != 0 {
		goto u
	}
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	o = j
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	W = o
z:
	w = W
c:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	Y = w
	Z = e
B:
	aN = m.G1
	if aN != 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = aO
D:
	x = aa
	ab = Z
	goto n
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = base.B2i32(aE&31 == 0)
	goto r
s:
	S = aF
	goto t
u:
	m.StepsLeft = b - 1
	Fn5698(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = 0
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	aJ = Fn5699(m, k, e)
	a = m.M
	b = m.StepsLeft
	U = 1
	aK = m.G1
	if aK == U {
		ac = U
		goto b
	}
	o = aJ
	goto x
y:
	V = base.B2i32(o == 0)
	if o == 0 {
		w = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	W = V
	goto z
A:
	p = e + l
	X = base.B2i32(uint32(p) < uint32(i))
	if uint32(p) < uint32(i) {
		R = X
		e = p
		goto p
	}
	Y = X
	Z = p
	goto B
C:
	aa = Y
	goto D
o:
	if x != 0 {
		g = x
		J = ab
		h = h + 1
		K = l
		L = i
		N = n
		goto j
	}
	goto a
	goto a
}
func Fn5824(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, q, ae, af, ag, d, r, G, ah, ai, aj int32
	var ak, al, am, an, h, ao, ap, H, I, e, aq, ar, as, s, J, t int32
	var K, at, i, au, j, av, aw, L, ax, ay, az, aA, N, aB, O, aC int32
	var k, aD, P, Q, aE, aF, R, u, aG, aH, S, c, l, aI, aJ, T int32
	var aK, n, aL, aM, f, aN, v, aO, aP, U, o, aQ, w, V, aR, aS int32
	var x, W, aT, aU, y, X, aV, aW, Y, p, aX, z, A, B, aY, aZ int32
	var a0, C, D, E, a1, a2, a3, a4, a5, a6, F, a7, a8, a9 int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto i
	}
	d = l0
	r = g
	G = g
j:
	ah = m.G1
	if ah == 2 {
		goto k
	}
	h = g
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	I = g
	e = G
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	k = d
p:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(h == P) != 0 {
		goto q
	}
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	R = k
	u = r
t:
	aG = m.G1
	if aG != 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u+328)))
	S = aH
v:
	c = R
	l = S
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	n = l
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	B = n
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = ae
	r = af
	G = ag
	goto j
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = E
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	m.StepsLeft = b
	return 0
k:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	h = an
	goto l
m:
	ap = m.G0
	H = ap - 16
	m.G0 = H
	I = base.B2i32(d&255 == 14)
	e = H
	goto n
o:
	if I != 0 {
		goto d
	}
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar&31 == 20 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&31 != 8 {
		goto b
	}
d:
	s = 0
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	if J == s {
		goto E
	}
	i = J
F:
	if i != 0 {
		goto G
	}
H:
	j = i
e:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if av == 1 {
		goto I
	}
J:
	if j == 0 {
		goto K
	}
	N = j + 328
L:
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aB
M:
	c = d
	l = O
	goto w
b:
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	k = aC
	goto p
E:
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	if t == 0 {
		j = s
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if K == 0 {
		j = s
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(K+12)))
	i = at
	goto F
G:
	au = *(*int32)(unsafe.Add(a, _consts[36]))
	if au == 0 {
		R = d
		u = i
		goto t
	}
	goto H
I:
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	L = aw + 616
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if ax != 0 {
		N = L
		goto L
	}
	goto J
K:
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+328)))
	O = aA
	goto M
q:
	Q = 0
	m.StepsLeft = b - 1
	Fn5099(m, k, 25235667, Q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		C = k
		D = r
		E = Q
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	S = u
	goto v
x:
	m.StepsLeft = b - 1
	aJ = Fn5825(m, l, c, 0)
	a = m.M
	b = m.StepsLeft
	T = 1
	aK = m.G1
	if aK == T {
		C = c
		D = l
		E = T
		goto a
	}
	n = aJ
	goto y
z:
	if n != 10 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	f = 0
	aN = m.G0
	v = aN - 16
	if c == f {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO&31 != 20 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = aP
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	B = aM
	goto A
N:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
c:
	if 44799 < uint32(c) {
		goto O
	}
	U = 8
P:
	o = int32(uint32(c) >> (uint(U) % 32))
	if o == 0 {
		z = f
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(aQ) <= uint32(o) {
		z = f
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	V = w + 20
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aR&1 == 0 {
		goto Q
	}
	x = V
R:
	W = int32(uint32(o) >> 9)
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aT) <= uint32(W) {
		p = f
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aU+W<<2)))
	if y == 0 {
		p = f
		goto h
	}
	X = y + 20
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if aV&1 == 0 {
		goto S
	}
	Y = X
T:
	p = Y + o&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	if p == 0 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = aX
g:
	A = z
	goto f
O:
	U = 12
	goto P
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	x = aS
	goto R
S:
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aW
	goto T
U:
	A = 0
	goto f
B:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25387376, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		C = c
		D = B
		E = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, aE, aF, G, l int32
	var H, t, U, V, W, aG, aH, aI, aJ, aK, aL, aM, n, aN, I, aO int32
	var J, d, X, i, aP, u, aQ, Y, aR, K, L, aS, Z, aT, aU, aV int32
	var aW, aX, aY, aZ, v, a0, a1, a2, a3, a4, a5, a6, a7, aa, N, a8 int32
	var a9, ab, ba, bb, bc, bd, be, bf, ac, bg, bh, bi, bj, bk, ad, bl int32
	var w, bm, bn, ae, o, bo, x, bp, bq, br, bs, bt, y, bu, bv, bw int32
	var bx, c, af, ag, ah, by, bz, bA, bB, bC, bD, bE, ai, bF, bG, aj int32
	var ak, z, p, g, bH, j, bI, bJ, al, bK, bL, bM, O, bN, bO, bP int32
	var bQ, bR, bS, P, bT, bU, am, Q, bV, bW, q, bX, an, e, bY, bZ int32
	var b0, b1, b2, b3, b4, A, b5, b6, b7, ao, ap, b8, R, b9, aq, r int32
	var k, ca, ar, cb, cc, cd, B, ce, cf, as, at, cg, ch, S, ci, cj int32
	var ck, C, cl, T, cm, cn, D, E, F, co, cp, cq, cr, cs, ct, h int32
	var cu, cv, cw int32
	_ = cj
	s = 0
	au = m.G1
	if au == 2 {
		goto i
	}
	G = l0
	l = l1
	H = l2
	t = l3
	U = s
	V = s
	W = s
j:
	aG = m.G1
	if aG == 2 {
		goto k
	}
	n = s
l:
	aN = m.G1
	if aN != 0 {
		goto m
	}
	I = base.B2i32(G == l)
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	J = V
p:
	d = G
	X = I
	i = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP != 0 {
		goto r
	}
	u = base.B2i32(d == 0)
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	L = u
u:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(n == Z) != 0 {
		goto v
	}
	w = L
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	ae = w
y:
	o = ae
d:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	R = o
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	r = R
	k = i
C:
	ca = m.G1
	ar = 0
	if k&base.B2i32(ca == ar) == ar {
		goto D
	}
	at = r
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	S = at
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	C = k
e:
	cl = m.G1
	if cl == 0 {
		goto J
	}
f:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = az
	l = aF
	H = aA
	t = aB
	U = aC
	V = aD
	W = aE
	goto j
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
	m.StepsLeft = b
	return 0
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = aM
	goto l
m:
	I = U
	goto n
o:
	if I != 0 {
		goto f
	}
	J = t + 4
	goto p
r:
	u = X
	goto s
t:
	if u != 0 {
		o = u
		goto d
	}
	Y = d & 3
	if Y != 0 {
		o = Y
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	K = aR & 1
	if K != 0 {
		o = K
		goto d
	}
	L = K
	goto u
v:
	aT = m.G1
	if aT == 2 {
		goto L
	}
	v = d
M:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	aa = 0
O:
	if base.B2i32(a0 == 0)|base.B2i32(aa == 0) != 0 {
		goto P
	}
	ab = v
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G1
	if bl == 1 {
		D = L
		E = i
		F = 0
		goto b
	}
	w = ad
	goto w
L:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	v = aZ
	goto M
S:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + ac
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ac
	ad = 0
	goto g
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	aa = a7
	goto O
P:
	N = 0
	m.StepsLeft = b - 1
	a8 = Fn8442(m, v, 4040, N, N)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto S
	}
	ab = a8
	goto Q
R:
	ad = base.B2i32(ab == 0)
	goto g
x:
	bn = base.B2i32(w == 0)
	if w == 0 {
		C = i
		goto e
	}
	ae = bn
	goto y
z:
	x = 0
	bp = m.G1
	if bp == 2 {
		goto T
	}
	c = d
	af = x
	ag = x
	ah = x
U:
	by = m.G1
	if by == 2 {
		goto V
	}
	ai = x
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	z = af
	p = ag
	g = ah
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	j = z
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
ac:
	bJ = m.G1
	al = 0
	if base.B2i32(bJ == al)|base.B2i32(ai == al) != 0 {
		goto ad
	}
ae:
	bL = m.G1
	if bL == 0 {
		goto af
	}
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	am = j
ak:
	Q = am
al:
	bV = m.G1
	if bV == 0 {
		goto am
	}
	q = Q
c:
	bX = m.G1
	if bX != 0 {
		goto an
	}
	an = 1
ao:
	e = an
a:
	bY = m.G1
	if bY == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = 1
	b8 = m.G1
	if b8 == ap {
		D = o
		E = i
		F = ap
		goto b
	}
	R = ao
	goto A
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c = bu
	af = bv
	ag = bx
	ah = bw
	goto U
aq:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	ao = 0
	goto h
V:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ai = bE
	goto W
X:
	bG = m.G0
	aj = bG - 16
	m.G0 = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	z = base.B2i32(ak == 0)
	p = ak
	g = aj
	goto Y
Z:
	if z != 0 {
		q = z
		goto c
	}
	j = p & 31
	goto aa
ab:
	switch j {
	case 0, 26, 28, 29, 30:
		q = j
		goto c
	case 1:
		goto ai
	case 2:
		goto ag
	default:
		Q = j
		goto al
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 27
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5129(m, 25170590, g)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aq
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	O = 1
	bN = *(*int32)(unsafe.Add(a, _consts[48]))
	if bN == c {
		e = O
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bO == 0 {
		q = O
		goto c
	}
	if p&8223 != 8194 {
		goto ar
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+68)))
	bQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if bP == bQ {
		e = O
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn4445(m, c)
	a = m.M
	b = m.StepsLeft
	e = bR
	goto a
ar:
	e = 0
	goto a
aj:
	P = 1
	bT = *(*int32)(unsafe.Add(a, _consts[50]))
	if bT == c {
		e = P
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, _consts[49]))
	if bU == c {
		e = P
		goto a
	}
	am = P
	goto ak
am:
	bW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bW == 0 {
		q = Q
		goto c
	}
	e = 0
	goto a
an:
	an = q
	goto ao
ap:
	m.G0 = g + 16
	ao = e
	goto h
B:
	if R != 0 {
		C = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	r = aq
	k = base.B2i32(aq == 0)
	goto C
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(n == 2) != 0 {
		goto as
	}
	B = r
at:
	ce = m.G1
	if ce == 0 {
		goto au
	}
	as = B
av:
	at = as
	goto E
as:
	m.StepsLeft = b - 1
	cc = Fn7675(m, d, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		D = r
		E = k
		F = 2
		goto b
	}
	B = cc
	goto at
au:
	cf = base.B2i32(B == 0)
	if B == 0 {
		C = k
		goto e
	}
	as = cf
	goto av
F:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	S = ch
	goto G
H:
	m.StepsLeft = b - 1
	cj = Fn4046(m, S, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		D = S
		E = k
		F = 3
		goto b
	}
	goto I
J:
	T = d + H
	cm = base.B2i32(l != T)
	if l != T {
		d = T
		X = cm
		i = C
		goto q
	}
	goto f
K:
	m.StepsLeft = b
	return 0
}
func Fn5995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, c, h, w int32
	var x, y, z, ae, af, ag, ah, ai, aj, ak, o, al, am, A, p, B int32
	var C, an, q, D, r, E, ao, i, ap, j, aq, ar, F, as, at, au int32
	var av, G, aw, H, ax, s, k, l, t, u, ay, v, I, az, g, n int32
	var aA, J, aB, aC, aD, aE, K, L, aF, N, aG, aH, O, P, aI, aJ int32
	var Q, R, S, aK, aL, aM, aN, aO, aP, e, aQ, aR, aS int32
	f = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	h = l1
	w = f
	x = f
	y = f
	z = f
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	o = f
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	k = w
	l = x
	t = y
	u = z
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	g = k
	n = l
k:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(o == J) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	K = g
	L = n
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
a:
	aH = m.G1
	if aH == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 24
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = Y
	h = ad
	w = Z
	x = aa
	y = ab
	z = ac
	goto e
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = S
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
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
	o = ak
	goto g
h:
	am = m.G0
	A = 16
	p = am - A
	m.G0 = p
	B = c + A
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	an = C & 65471
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(an)
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	if D == q {
		goto s
	}
	i = D
t:
	if i != 0 {
		goto u
	}
v:
	j = i
c:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if aq == 1 {
		goto w
	}
x:
	if j == 0 {
		goto y
	}
	G = j + 328
z:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw
A:
	s = H
B:
	k = s
	l = base.B2i32(s == c)
	t = p
	u = C
	goto i
C:
	ax = *(*int32)(unsafe.Add(a, uint32(i+328)))
	s = ax
	goto B
s:
	r = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	if r == 0 {
		j = q
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if E == 0 {
		j = q
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E+12)))
	i = ao
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	if ap == 0 {
		goto C
	}
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
	F = ar + 616
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if as != 0 {
		G = F
		goto z
	}
	goto x
y:
	at = *(*int32)(unsafe.Add(a, _consts[45]))
	au = *(*int32)(unsafe.Add(a, uint32(at+32)))
	av = *(*int32)(unsafe.Add(a, uint32(au+328)))
	H = av
	goto A
j:
	if l != 0 {
		K = k
		L = l
		goto o
	}
	v = k + 16
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	az = I & 65471
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(az)
	g = v
	n = I
	goto k
l:
	m.StepsLeft = b - 1
	Fn5997(m, c, h)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		Q = g
		R = n
		S = 0
		goto b
	}
	goto m
n:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aE = n&64 | aD&65471
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aE)
	goto a
p:
	m.StepsLeft = b - 1
	Fn5997(m, c, h)
	a = m.M
	b = m.StepsLeft
	N = 1
	aG = m.G1
	if aG == N {
		Q = K
		R = L
		S = N
		goto b
	}
	goto a
q:
	O = 16
	P = c + O
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aJ = aI&65471 | u&64
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aJ)
	m.G0 = t + O
	goto r
}
func Fn6164(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, i, A int32
	var W, l, n, o, p, aG, aH, aI, aJ, aK, aL, aM, q, aN, aO, X int32
	var B, Y, aP, aQ, r, aR, aS, C, Z, aT, aa, aU, aV, s, ab, ac int32
	var ad, aW, ae, af, t, D, aX, ag, u, aY, aZ, a0, a1, a2, f, a3 int32
	var a4, a5, a6, a7, a8, v, E, F, G, H, ah, a9, ba, bb, bc, bd int32
	var be, bf, ai, bg, bh, I, bi, aj, bj, bk, ak, bl, bm, bn, bo, bp int32
	var bq, br, g, bs, bt, bu, al, bv, J, bw, h, K, L, bx, by, am int32
	var bz, j, bA, an, ao, w, ap, N, k, aq, x, bB, ar, bC, bD, as int32
	var bE, y, bF, bG, bH, at, bI, z, bJ, O, P, Q, R, S, T, U int32
	var V, bK, bL, bM, bN, bO, bP, e, bQ, bR, bS int32
	c = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	i = l0
	A = c
	W = c
	l = c
	n = c
	o = c
	p = c
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	q = c
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	r = W
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	t = A
	D = r
k:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(q == ag) != 0 {
		goto l
	}
	J = i
m:
	bw = m.G1
	if bw == 0 {
		z = J
		goto a
	}
	h = J
	K = t
	L = D
n:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	j = n
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	ao = K
	w = L
	ap = o
	N = p
r:
	k = ao
	aq = l
	x = ap
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto t
	}
	y = aq
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	at = y
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	z = h
a:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 28
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = az
	A = aF
	W = aA
	l = aE
	n = aB
	o = aC
	p = aD
	goto e
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = aM
	goto g
h:
	aO = m.G0
	X = 16
	B = aO - X
	m.G0 = B
	m.StepsLeft = b - 1
	Y = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	aP = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aQ = Fn10862(m, aP)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + X
	r = base.B2i32(aQ != 0)
	goto i
j:
	if r != 0 {
		h = i
		K = A
		L = r
		goto n
	}
	aS = m.G0
	C = aS - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Z = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	aT = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aa = Fn10886(m, aT)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto z
	}
	s = 0
A:
	m.G0 = C + 16
	ab = 0
	ac = base.B2i32(s&1 == ab)
	if ac == ab {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn10035(m, s)
	a = m.M
	b = m.StepsLeft
	ae = ac
	af = aW
C:
	t = af
	D = ae
	goto k
z:
	aU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	s = aV
	goto A
B:
	ad = s << 8
	ae = ad
	af = ad | 14
	goto C
l:
	u = 0
	aY = m.G1
	if aY == 2 {
		goto D
	}
	v = i
	E = t
	F = u
	G = u
	H = 3092
	ah = u
E:
	a9 = m.G1
	if a9 == 2 {
		goto F
	}
	ai = u
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	I = ah
I:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ai == aj) != 0 {
		goto J
	}
	ak = v
K:
	bl = m.G1
	if bl == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		O = i
		P = t
		Q = D
		R = l
		S = n
		T = o
		U = p
		V = 0
		goto b
	}
	J = al
	goto m
D:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = a3
	E = a4
	F = a5
	G = a6
	H = a7
	ah = a8
	goto E
M:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	al = 0
	goto c
F:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto G
H:
	m.StepsLeft = b - 1
	bh = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	I = bh
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn4933(m, v, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto M
	}
	ak = bj
	goto K
L:
	al = ak
	goto c
o:
	m.StepsLeft = b - 1
	by = Fn6231(m)
	a = m.M
	b = m.StepsLeft
	am = 1
	bz = m.G1
	if bz == am {
		O = h
		P = K
		Q = L
		R = l
		S = n
		T = o
		U = p
		V = am
		goto b
	}
	j = by
	goto p
q:
	an = 0
	ao = an
	w = j + 12
	ap = an
	N = j + 20
	goto r
t:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar&8192 == 0 {
		goto N
	}
	if uint32(int32(uint32(ar)>>15)&127) <= uint32(k) {
		z = h
		goto a
	}
	as = w
O:
	bE = *(*int32)(unsafe.Add(a, uint32(as+x)))
	y = bE
	goto u
N:
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC <= k {
		z = h
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	as = bD
	goto O
v:
	m.StepsLeft = b - 1
	bG = Fn11114(m, y)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		O = h
		P = k
		Q = w
		R = y
		S = j
		T = x
		U = N
		V = 2
		goto b
	}
	at = bG
	goto w
x:
	k = k + 1
	aq = at
	x = x + 4
	goto s
y:
	m.StepsLeft = b
	return z
}
func Fn6228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a9, ba, bb, bc, bd, s, be, bf, bg, bh, bi, c, n, Z, ar int32
	var aa, bj, bk, bl, bm, bn, bo, bp, t, bq, br, as, i, bs, at, au int32
	var bt, bu, bv, bw, bx, av, by, bz, I, aw, bA, ab, bB, bC, bD, bE int32
	var bF, bG, bH, bI, ax, bJ, bK, ac, bL, ay, bM, bN, ad, bO, bP, bQ int32
	var bR, bS, bT, az, bU, bV, bW, aA, bX, o, bY, bZ, u, b0, b1, aB int32
	var b2, b3, g, aC, j, b4, aD, v, aE, aF, w, b5, aG, x, aH, aI int32
	var y, b6, ae, z, aJ, aK, A, b7, aL, aM, d, e, k, b8, J, af int32
	var b9, aN, aO, aP, aQ, ag, ah, K, p, q, L, aR, ca, aS, aT, N int32
	var ai, cb, B, cc, cd, ce, cf, cg, O, ch, ci, cj, ck, f, l, aU int32
	var aV, cl, cm, cn, co, cp, cq, cr, aW, cs, aX, aj, r, ak, ct, cu int32
	var P, Q, aY, aZ, C, cv, al, a0, cw, a1, a2, cx, a3, a4, cy, cz int32
	var cA, cB, cC, h, D, cD, a5, cE, E, cF, cG, cH, cI, cJ, cK, cL int32
	var R, cM, cN, cO, am, a6, cP, an, cQ, ao, F, cR, cS, cT, S, T int32
	var cU, cV, cW, a7, ap, a8, cX, cY, aq, cZ, c0, c1, U, V, W, X int32
	var Y, c2, c3, c4, c5, c6, c7, G, c8, c9, da int32
	H = 0
	a9 = m.G1
	if a9 == 2 {
		goto n
	}
	c = l0
	n = l1
	Z = H
	ar = H
	aa = H
o:
	bj = m.G1
	if bj == 2 {
		goto p
	}
	t = H
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	i = ar
s:
	bs = m.G1
	at = 0
	if base.B2i32(bs == at)|base.B2i32(t == at) != 0 {
		goto t
	}
	o = Z
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	u = aa
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	ai = o
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	an = c
A:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	ao = an
	F = ai
h:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	S = ao
	T = n
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 2) != 0 {
		goto E
	}
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	a7 = S
	ap = T
	a8 = F
H:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	aq = a7
J:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = be
	n = bi
	Z = bf
	ar = bg
	aa = bh
	goto o
c:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = Y
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = X
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	m.StepsLeft = b
	return 0
p:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	t = bp
	goto q
r:
	br = m.G0
	as = br - 32
	m.G0 = as
	i = as
	goto s
t:
	au = 0
	bt = m.G1
	if bt == 2 {
		goto N
	}
	I = c
	aw = au
O:
	bA = m.G1
	if bA != 0 {
		goto P
	}
	ab = 0
Q:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto R
	}
	ax = au
S:
	if base.B2i32(bB == 0)|base.B2i32(ax == 0) != 0 {
		goto T
	}
	ac = I
U:
	bL = m.G1
	if bL == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = m.G1
	if bX == 1 {
		U = c
		V = n
		W = Z
		X = aa
		Y = 0
		goto c
	}
	o = aA
	goto u
W:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(az))) = I
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ab
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	aA = 0
	goto i
N:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	I = by
	aw = bz
	goto O
P:
	ab = aw
	goto Q
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ax = bI
	goto S
T:
	m.StepsLeft = b - 1
	bJ = Fn4623(m, I)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto W
	}
	ac = bJ
	goto U
V:
	if ac < 0 {
		ad = ab
		goto j
	}
	ay = ac & 16777215
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	if bM <= ay {
		ad = 0
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[7])))
	ad = bN
j:
	aA = ad
	goto i
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	u = base.B2i32(bZ != 1)
	goto w
x:
	if u != 0 {
		ao = c
		F = o
		goto h
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	if b1&1 != 0 {
		ao = c
		F = o
		goto h
	}
	aB = c + 16
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b2&32 != 0 {
		goto X
	}
	g = aB
Y:
	aC = 0
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g&3 == aC {
		goto k
	}
	if j == 0 {
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b4 == 0 {
		goto Z
	}
	aD = 1
	v = j - aD
	aE = 0
	aF = base.B2i32(v != aE)
	w = g + aD
	if w&3 == aE {
		d = w
		e = v
		k = aF
		goto a
	}
	if v == 0 {
		d = w
		e = v
		k = aF
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b5 == 0 {
		p = w
		q = v
		goto b
	}
	aG = 2
	x = j - aG
	aH = 0
	aI = base.B2i32(x != aH)
	y = g + aG
	if y&3 == aH {
		d = y
		e = x
		k = aI
		goto a
	}
	if x == 0 {
		d = y
		e = x
		k = aI
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b6 == 0 {
		p = y
		q = x
		goto b
	}
	ae = 3
	z = j - ae
	aJ = 0
	aK = base.B2i32(z != aJ)
	A = g + ae
	if A&ae == aJ {
		d = A
		e = z
		k = aK
		goto a
	}
	if z == 0 {
		d = A
		e = z
		k = aK
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b7 == 0 {
		p = A
		q = z
		goto b
	}
	aL = 4
	aM = j - aL
	d = g + aL
	e = aM
	k = base.B2i32(aM != 0)
a:
	if k == 0 {
		goto l
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b8 == 0 {
		ah = d
		K = e
		goto m
	}
	if uint32(e) < 4 {
		ah = d
		K = e
		goto m
	}
	J = d
	af = e
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	aN = b9 ^ 0
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		p = J
		q = af
		goto b
	}
	aP = 4
	aQ = J + aP
	ag = af - aP
	if 3 < uint32(ag) {
		J = aQ
		af = ag
		goto aa
	}
	ah = aQ
	K = ag
m:
	if K == 0 {
		goto l
	}
	p = ah
	q = K
b:
	L = p
	aR = q
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 0 == ca {
		goto ac
	}
	aS = 1
	aT = aR - aS
	if aT != 0 {
		L = L + aS
		aR = aT
		goto ab
	}
l:
	N = 0
ad:
	if N != 0 {
		a7 = c
		ap = n
		a8 = N
		goto H
	}
	ai = N
	goto y
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = b3
	goto Y
k:
	d = g
	e = j
	k = base.B2i32(j != aC)
	goto a
Z:
	p = g
	q = j
	goto b
ac:
	N = L
	goto ad
z:
	B = 0
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	f = c
	l = 1
	aU = B
	aV = B
af:
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	aW = B
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	aj = B
	r = aU
	ak = B
aj:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
	aY = aj
	aZ = ak
	C = aV
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
an:
	cx = m.G1
	a3 = 0
	if base.B2i32(cx == a3)|base.B2i32(aW == a3) != 0 {
		goto ao
	}
ap:
	cz = m.G1
	if cz == 0 {
		goto aq
	}
f:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	h = r
	D = C
d:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	E = h
e:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = 1
	cP = m.G1
	if cP == a6 {
		U = c
		V = n
		W = ai
		X = u
		Y = a6
		goto c
	}
	an = am
	goto A
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f = ch
	l = ck
	aU = ci
	aV = cj
	goto af
au:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = C
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	am = 0
	goto g
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aW = cr
	goto ah
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = aX & 8192
	r = f + 16
	ak = aX
	goto aj
ak:
	if aj == 0 {
		goto av
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if f == 0 {
		goto aw
	}
	if f&3 != 0 {
		goto ax
	}
	if ak&1073745920 == 0 {
		goto ay
	}
	aY = Q
	aZ = base.B2i32(l <= 0)
	C = P
	goto al
av:
	cu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	h = r
	D = cu
	goto d
aw:
	h = Q
	D = P
	goto d
ax:
	h = Q
	D = P
	goto d
ay:
	h = Q
	D = P
	goto d
am:
	if aZ != 0 {
		goto f
	}
	al = aY + C
	a0 = l + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cw != 0 {
		goto an
	}
	a1 = 1
	a2 = a0 - a1
	if 2 <= a2 {
		al = al + a1
		a0 = a2
		goto az
	}
	goto f
ao:
	a4 = 0
	m.StepsLeft = b - 1
	Fn9544(m, f, C, a4, l)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto au
	}
	goto ap
aq:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cA&32 == 0 {
		E = r
		goto e
	}
	goto f
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	E = cC
	goto e
as:
	a5 = h + D
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(cE)
	if l < 2 {
		E = h
		goto e
	}
	if l == 0 {
		E = h
		goto e
	}
	base.MemoryFill(m, a5, int32(0), l)
	am = h
	goto g
at:
	am = E
	goto g
B:
	m.G0 = i + 32
	m.StepsLeft = b
	return an
C:
	cS = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	S = cT
	T = i + 16
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25206260, T)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		U = S
		V = T
		W = F
		X = u
		Y = 2
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = cY
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25258443, i)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		U = aq
		V = ap
		W = a8
		X = u
		Y = 3
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ax, ay, az, aA, aB, j, aC, aD, aE, aF, aG, e, V, W, H int32
	var I, aH, aI, aJ, aK, aL, aM, aN, k, aO, aP, J, X, Y, aQ, aR int32
	var K, l, s, aS, aT, aU, aV, aW, t, g, h, aX, Z, aa, aY, aZ int32
	var a0, a1, a2, n, a3, a4, a5, a6, a7, L, N, u, o, ab, a8, a9 int32
	var ba, bb, bc, bd, be, O, bf, bg, ac, d, bh, ad, ae, bi, bj, v int32
	var bk, bl, bm, af, bn, ag, bo, ah, ai, bp, bq, br, bs, bt, bu, p int32
	var bv, bw, bx, aj, by, c, bz, ak, al, am, P, Q, bA, bB, bC, bD int32
	var bE, bF, bG, bH, w, bI, bJ, bK, bL, bM, bN, bO, bP, an, ao, bQ int32
	var bR, ap, bS, bT, bU, bV, bW, bX, aq, bY, bZ, b0, b1, b2, ar, as int32
	var b3, R, b4, f, S, T, x, y, b5, b6, b7, q, z, b8, at, b9 int32
	var ca, cb, U, cc, A, cd, au, ce, cf, av, cg, B, C, D, E, F int32
	var G, ch, ci, cj, ck, cl, cm, r, cn, co, cp int32
	var aw int64
	i = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	e = l0
	V = i
	W = i
	H = i
	I = i
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	k = i
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	l = V
	s = W
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	t = s
	g = H
	h = I
m:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(k == Z) != 0 {
		goto n
	}
	c = l
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	P = e
	Q = t
q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	R = P
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	f = R
	S = c
	T = Q
	x = g
	y = h
b:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	q = S
	z = T
v:
	b8 = m.G1
	if z != 0 {
		goto w
	}
	at = 1
x:
	if at != 0 {
		goto y
	}
	A = f
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
	av = A
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aC
	V = aG
	W = aD
	H = aE
	I = aF
	goto g
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = G
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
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
	k = aN
	goto i
j:
	aP = m.G0
	J = aP - 16
	m.G0 = J
	m.StepsLeft = b - 1
	X = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+248)))
	if aQ == 0 {
		goto D
	}
	K = 2
E:
	m.G0 = J + 16
	l = K
	s = base.B2i32(K == 2)
	goto k
D:
	aR = *(*int32)(unsafe.Add(a, uint32(Y+244)))
	K = aR
	goto E
l:
	if s != 0 {
		f = e
		S = l
		T = s
		x = H
		y = I
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aV = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	t = aW
	g = aT
	h = aU
	goto m
n:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	L = l
	N = t
	u = g
	o = h
	ab = aa
G:
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	O = aa
I:
	bf = m.G1
	if bf == 0 {
		goto J
	}
	d = ab
K:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(O == ad) != 0 {
		goto L
	}
	v = u
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(O == 1) != 0 {
		goto P
	}
	ag = o
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = m.G1
	if by == 1 {
		B = e
		C = l
		D = t
		E = g
		F = h
		G = 0
		goto a
	}
	c = aj
	goto o
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = a3
	N = a7
	u = a4
	o = a5
	ab = a6
	goto G
d:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ai
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = d
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	aj = 0
	goto c
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	O = be
	goto I
J:
	bg = m.G0
	ac = bg - 32
	m.G0 = ac
	d = ac
	goto K
L:
	ae = 0
	m.StepsLeft = b - 1
	bi = Fn6669(m, u, o, ae)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		ah = u
		ai = ae
		goto d
	}
	v = bi
	goto M
N:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn5317(m, 4367, d, 4368, v)
	a = m.M
	b = m.StepsLeft
	af = 1
	bn = m.G1
	if bn == af {
		ah = v
		ai = af
		goto d
	}
	ag = bm
	goto Q
R:
	m.G0 = d + 32
	aj = ag
	goto c
p:
	ak = base.B2i32(c == 10)
	if c == 10 {
		f = e
		S = c
		T = ak
		x = g
		y = h
		goto b
	}
	al = 0
	am = base.B2i32(c&1 == al)
	if am != al {
		P = am
		Q = ak
		goto q
	}
	if !(c < 0) {
		m.StepsLeft = b
		return int32(uint32(c) >> 1)
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 0 - c>>1
	m.StepsLeft = b
	return -1
r:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	w = c
T:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto U
	}
	an = 0
V:
	if base.B2i32(bI == 0)|base.B2i32(an == 0) != 0 {
		goto W
	}
	ap = w
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	b3 = m.G1
	if b3 == as {
		B = P
		C = c
		D = Q
		E = g
		F = h
		G = as
		goto a
	}
	R = ar
	goto s
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	w = bH
	goto T
Z:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ao
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + aq
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = w
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aq
	ar = 0
	goto e
U:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	an = bP
	goto V
W:
	ao = 0
	m.StepsLeft = b - 1
	bQ = Fn7510(m, w, ao)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto Z
	}
	ap = bQ
	goto X
Y:
	ar = ap
	goto e
t:
	m.StepsLeft = b
	return R
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = b7
	z = base.B2i32(b6 == 0)
	goto v
w:
	at = b8
	goto x
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 2) != 0 {
		goto aa
	}
	U = f
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	A = U
	goto z
aa:
	m.StepsLeft = b - 1
	ca = Fn10242(m, q, 3145, f, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		B = f
		C = q
		D = z
		E = x
		F = y
		G = 2
		goto a
	}
	U = ca
	goto ab
ac:
	m.StepsLeft = b
	return U
A:
	au = 1
	m.StepsLeft = b - 1
	ce = Fn10242(m, q, 3145, A, au)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == au {
		B = A
		C = q
		D = z
		E = x
		F = y
		G = 3
		goto a
	}
	av = ce
	goto B
C:
	m.StepsLeft = b
	return av
}
func Fn6726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, U, V, W, X, Y, v, Z, aa, ab, c, d, D, ac, ad, ae int32
	var af, ag, ah, ai, e, aj, l, ak, w, n, al, E, x, am, F, an int32
	var ao, ap, aq, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC int32
	var G, aD, H, aE, y, aF, I, J, aG, aH, aI, aJ, aK, aL, aM, K int32
	var aN, aO, aP, aQ, aR, z, L, aS, q, aT, k, aU, r, aV, aW, aX int32
	var s, aY, aZ, a0, a1, a2, a3, a4, a5, t, a6, a7, a8, a9, ba, bb int32
	var bc, bd, N, O, be, bf, P, bg, bh, bi, bj, bk, bl, Q, bm, bn int32
	var bo, bp, bq, R, br, u, bs, bt, bu, o, p, bv, bw, bx, S, T int32
	var by, bz, A, bA, bB, bC, g, h, i, j, bD, bE, bF, bG, bH, bI int32
	var B, bJ, bK, bL int32
	C = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	c = l0
	d = l1
	D = C
g:
	ac = m.G1
	if ac == 2 {
		goto h
	}
	e = C
i:
	aj = m.G1
	if aj != 0 {
		goto j
	}
	l = base.B2i32(c == 0)
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	n = l
m:
	al = m.G1
	if n != 0 {
		goto n
	}
	E = 1
o:
	x = 0
	am = m.G1
	if base.B2i32(am == x)|base.B2i32(e == x) != 0 {
		goto p
	}
	F = x
q:
	if F != 0 {
		goto r
	}
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	q = n
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	k = q
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	r = d
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
	s = r
C:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	u = s
E:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	o = u
	p = k
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	S = o
	T = p
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	A = c
N:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Z
	d = ab
	D = aa
	goto g
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = j
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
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
	e = ai
	goto i
j:
	l = D
	goto k
l:
	if l != 0 {
		o = d
		p = l
		goto b
	}
	if c&3 != 0 {
		o = d
		p = l
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&2048 != 0 {
		o = d
		p = w
		goto b
	}
	n = base.B2i32(w&16415 != 16389)
	goto m
n:
	E = al
	goto o
p:
	F = E
	goto q
r:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		g = c
		h = d
		i = n
		j = 0
		goto a
	}
	goto s
t:
	ap = m.G1
	if ap == 2 {
		goto R
	}
	f = d
S:
	aw = m.G1
	if aw == 2 {
		goto T
	}
	G = 0
U:
	aD = m.G1
	if aD == 0 {
		goto V
	}
	y = f
W:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(G == I) != 0 {
		goto X
	}
Y:
	aH = m.G1
	if aH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 1
	aS = m.G1
	if aS == L {
		g = c
		h = d
		i = n
		j = L
		goto a
	}
	q = z
	goto u
R:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	f = av
	goto S
aa:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = J
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + K
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + K
	z = 0
	goto c
T:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto U
V:
	if f&1 != 0 {
		goto ab
	}
	if f == 0 {
		goto d
	}
	if f&2 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&31 != 10 {
		goto d
	}
	z = base.B2i32(H&8192 == 0)
	goto c
ab:
	z = int32(uint32(f) >> 31)
	goto c
d:
	aE = *(*int32)(unsafe.Add(a, _consts[29]))
	y = aE
	goto W
X:
	J = 0
	m.StepsLeft = b - 1
	Fn5099(m, y, 25219037, J)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto aa
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if q != 0 {
		S = d
		T = q
		goto L
	}
	k = base.B2i32(d&1 == 0)
	goto w
x:
	if k != 0 {
		s = d
		goto C
	}
	r = d >> 1
	goto y
z:
	m.StepsLeft = b - 1
	Fn6691(m, c, r)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = c
		h = r
		i = k
		j = 2
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return c
D:
	aZ = m.G1
	if aZ == 2 {
		goto ac
	}
	t = s
ad:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto ae
	}
	N = 0
af:
	if base.B2i32(a6 == 0)|base.B2i32(N == 0) != 0 {
		goto ag
	}
	P = t
ah:
	bg = m.G1
	if bg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		g = c
		h = s
		i = k
		j = 3
		goto a
	}
	u = R
	goto E
ac:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	t = a5
	goto ad
aj:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = O
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + Q
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + Q
	R = 0
	goto e
ae:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	N = bd
	goto af
ag:
	O = 0
	m.StepsLeft = b - 1
	be = Fn7510(m, t, O)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto aj
	}
	P = be
	goto ah
ai:
	R = P
	goto e
F:
	m.StepsLeft = b - 1
	Fn6691(m, c, u)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		g = c
		h = u
		i = k
		j = 4
		goto a
	}
	goto G
H:
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = c
		h = o
		i = p
		j = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	A = bz
	goto N
O:
	m.StepsLeft = b - 1
	Fn5099(m, A, 25376965, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = A
		h = S
		i = T
		j = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, e, f, ac, F int32
	var G, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, H, aQ, ad, n, aR int32
	var aS, aT, aU, aV, o, aW, aX, aY, aZ, a0, d, h, p, ae, q, a1 int32
	var a2, a3, a4, a5, a6, a7, I, a8, a9, af, L, r, ba, bb, ag, ah int32
	var ai, i, j, bc, N, aj, bd, ak, be, bf, bg, al, bh, s, bi, bj int32
	var t, u, bk, am, bl, bm, O, P, Q, bn, bo, R, bp, bq, br, S int32
	var T, U, V, bs, bt, bu, bv, bw, bx, v, by, bz, bA, an, bB, w int32
	var bC, ao, bD, ap, bE, bF, bG, bH, bI, W, bJ, bK, bL, X, Y, Z int32
	var bM, bN, bO, bP, bQ, bR, bS, aq, bT, J, bU, ar, bV, bW, as, bX int32
	var bY, bZ, b0, b1, b2, b3, aa, b4, b5, b6, at, au, b7, c, b8, av int32
	var b9, ab, k, x, ca, cb, cc, cd, ce, K, cf, cg, ch, ci, aw, cj int32
	var y, z, A, B, C, ck, cl, cm, cn, co, cp, D, cq, cr, cs int32
	E = 0
	ax = m.G1
	if ax == 2 {
		goto i
	}
	e = l0
	f = l1
	ac = E
	F = E
	G = E
j:
	aH = m.G1
	if aH == 2 {
		goto k
	}
	g = E
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	H = ac
n:
	aQ = m.G1
	ad = 0
	if base.B2i32(aQ == ad)|base.B2i32(g == ad) != 0 {
		goto o
	}
	w = H
p:
	bC = m.G1
	if w != 0 {
		goto q
	}
	ao = 1
r:
	if ao != 0 {
		goto s
	}
	aw = w
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aC
	f = aG
	ac = aD
	F = aE
	G = aF
	goto j
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = C
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = B
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
k:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto l
m:
	if f != -1 {
		aP = *(*int32)(unsafe.Add(a, uint32(e+4)))
		H = aP
		goto n
	}
	m.StepsLeft = b
	return 0
o:
	n = 0
	aR = m.G1
	if aR == 2 {
		goto v
	}
	d = H
	h = f
	p = n
	ae = n
	q = n
w:
	a1 = m.G1
	if a1 == 2 {
		goto x
	}
	I = n
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	L = n
	r = ae
A:
	ba = m.G1
	if ba == 0 {
		goto B
	}
	ai = L
	i = p
	j = q
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
E:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(I == ak) != 0 {
		goto F
	}
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	t = i
	u = j
b:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(I == 1) != 0 {
		goto K
	}
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	O = d
	P = t
	Q = u
e:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	R = O
O:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(I == 2) != 0 {
		goto P
	}
Q:
	br = m.G1
	if br == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bB = m.G1
	if bB == 1 {
		y = e
		z = H
		A = F
		B = G
		C = 0
		goto a
	}
	w = an
	goto p
v:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d = aW
	h = aX
	p = a0
	ae = aY
	q = aZ
	goto w
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = V
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	an = 0
	goto f
x:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	I = a7
	goto y
z:
	a9 = m.G0
	af = a9 - 16
	m.G0 = af
	L = base.B2i32(d == 0)
	r = af
	goto A
B:
	if L != 0 {
		t = p
		u = q
		goto b
	}
	if d&3 != 0 {
		t = p
		u = q
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if bb&31 != 12 {
		t = p
		u = q
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	ai = ah
	i = ah
	j = ag
	goto C
D:
	N = ai
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 27763312 {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if aj != 0 {
		N = aj
		goto S
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5139(m, i, 27763312)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		S = d
		T = i
		U = j
		V = 0
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	al = d + 20
	if j&1 == 0 {
		goto T
	}
	s = al
U:
	if h < 0 {
		O = s
		P = i
		Q = j
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if bi <= h {
		O = s
		P = i
		Q = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h<<2+s+4)))
	m.G0 = r + 16
	an = bj
	goto f
T:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	s = bh
	goto U
K:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25175556)
	a = m.M
	b = m.StepsLeft
	am = 1
	bl = m.G1
	if bl == am {
		S = d
		T = t
		U = u
		V = am
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	bo = *(*int32)(unsafe.Add(a, _consts[52]))
	R = bo
	goto O
P:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25285212, r)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		S = R
		T = P
		U = Q
		V = 2
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ao = bC
	goto r
s:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
	c = w
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
	k = F
	x = G
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
aa:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto ab
	}
d:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	K = e
ad:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 3) != 0 {
		goto ae
	}
af:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto ag
	}
ah:
	aw = c
	goto t
V:
	ap = 0
	bE = m.G1
	if bE == 2 {
		goto ai
	}
	X = 7
	Y = ap
	Z = 16
aj:
	bM = m.G1
	if bM == 2 {
		goto ak
	}
	aq = ap
al:
	bT = m.G1
	if bT == 0 {
		goto am
	}
	J = X
an:
	bU = m.G1
	ar = 0
	if base.B2i32(bU == ar)|base.B2i32(aq == ar) != 0 {
		goto ao
	}
	as = J
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = 1
	b7 = m.G1
	if b7 == au {
		y = e
		z = w
		A = F
		B = G
		C = au
		goto a
	}
	c = at
	goto W
ai:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	bK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = bJ
	Y = bK
	Z = bL
	goto aj
ar:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = J
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	at = 0
	goto g
ak:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aq = bS
	goto al
am:
	J = X<<12 | 256 | 26
	goto an
ao:
	m.StepsLeft = b - 1
	bV = Fn5665(m, Y, J, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ar
	}
	as = bV
	goto ap
aq:
	at = as
	goto g
X:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = av
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 0
	if c == av {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 | 524288
h:
	ab = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ab
	k = ab
	x = base.B2i32(ab == 0)
	goto Y
Z:
	if x != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5669(m, c, k)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		y = e
		z = c
		A = k
		B = x
		C = 2
		goto a
	}
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	ce = *(*int32)(unsafe.Add(a, uint32(e+4)))
	K = ce
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6852(m, K, f, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = K
		z = c
		A = k
		B = x
		C = 3
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn6839(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		y = K
		z = c
		A = k
		B = x
		C = 4
		goto a
	}
	goto ah
u:
	m.StepsLeft = b
	return aw
}
func Fn7180(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, r, ac, ad, ae, af, c, h, i, F, ag int32
	var ah, ai, aj, ak, al, am, j, an, d, ao, ap, G, H, s, A, e int32
	var aq, t, B, C, ar, I, as, at, J, au, K, av, L, N, O, aw int32
	var k, l, f, ax, P, ay, Q, az, aA, aB, R, D, aC, S, aD, g int32
	var n, o, p, aE, aF, aG, T, U, V, W, aH, aI, E, aJ, aK, aL int32
	var u, v, w, x, y, aM, aN, aO, aP, aQ, aR, z, aS, aT, aU int32
	q = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	h = q
	i = q
	F = q
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	j = q
f:
	an = m.G1
	if an != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	s = h
	A = i
	e = d
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	C = A
l:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	J = C
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	k = c
	l = s
	f = J
r:
	ax = m.G1
	if k != 0 {
		goto s
	}
	P = 1
t:
	if P != 0 {
		goto u
	}
	D = k
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	g = D
	n = l
	o = f
	p = e
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	T = g
	U = n
	V = o
	W = p
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	E = T
C:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = ac
	h = af
	i = ad
	F = ae
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = y
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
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
	j = am
	goto f
g:
	d = F
	goto h
i:
	if d != 0 {
		g = c
		n = h
		o = i
		p = d
		goto b
	}
	if c&3 != 0 {
		g = c
		n = h
		o = i
		p = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		g = c
		n = h
		o = i
		p = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	s = G
	A = H
	e = H
	goto j
k:
	t = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27768804 {
		J = t
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if B != 0 {
		t = B
		goto G
	}
	C = B
	goto l
m:
	m.StepsLeft = b - 1
	Fn5139(m, e, 27768804)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = c
		v = s
		w = C
		x = e
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = c + 20
	if s&1 != 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	L = av
I:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = N + 4
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	k = aw
	l = O
	f = N
	goto r
H:
	L = K
	goto I
s:
	P = ax
	goto t
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
K:
	aA = m.G1
	if aA != 0 {
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	R = aB
M:
	D = R
	goto v
J:
	m.StepsLeft = b - 1
	Fn6839(m, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	az = m.G1
	if az == Q {
		u = k
		v = l
		w = f
		x = e
		y = Q
		goto a
	}
	goto K
L:
	R = k
	goto M
w:
	S = *(*int32)(unsafe.Add(a, uint32(D+32)))
	aD = base.B2i32(S == 0)
	if S == 0 {
		T = aD
		U = l
		V = f
		W = e
		goto A
	}
	m.StepsLeft = b
	return f
x:
	m.StepsLeft = b - 1
	Fn5140(m, g, 25221498)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		u = g
		v = n
		w = o
		x = p
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	E = aI
	goto C
D:
	m.StepsLeft = b - 1
	Fn5099(m, E, 25280094, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		u = E
		v = U
		w = V
		x = W
		y = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7190(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aW, aX, aY, aZ, a0, o, a1, a2, a3, a4, a5, g, ad, ae, af int32
	var ag, a6, a7, a8, a9, ba, bb, bc, ah, bd, be, ai, bf, F, j, h int32
	var bg, bh, aj, G, ak, al, bi, am, bj, H, e, w, k, bk, an, I int32
	var ao, bl, x, ap, p, aq, J, c, K, L, ar, bm, as, at, au, N int32
	var av, aw, O, ax, ay, az, bn, aA, aB, bo, aC, aD, aE, P, aF, aG int32
	var Q, aH, aI, bp, bq, br, bs, q, f, aJ, aK, bt, y, R, z, bu int32
	var aL, aM, bv, bw, bx, by, bz, S, bA, bB, bC, A, i, aN, bD, bE int32
	var bF, bG, bH, bI, bJ, B, bK, bL, T, d, bM, aO, U, bN, aP, bO int32
	var bP, C, bQ, bR, bS, D, bT, bU, aQ, bV, V, bW, E, W, bX, bY int32
	var bZ, aR, b0, X, Y, Z, b1, b2, b3, b4, b5, b6, aa, b7, b8, b9 int32
	var aS, ca, ab, cb, r, s, t, cc, ac, cd, l, ce, aT, u, cf, cg int32
	var ch, aU, aV, ci, cj, ck, cl, cm, cn, co, v, cp, cq, cr int32
	n = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	g = l0
	ad = n
	ae = n
	af = n
	ag = n
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	ah = n
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	F = ae
	j = af
	h = ag
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	aj = F
o:
	G = g
	ak = ad
	al = aj
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto q
	}
	e = G
	w = ak
	k = al
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	y = e
	R = w
	z = k
t:
	bu = m.G1
	aL = 0
	if base.B2i32(bu == aL)|base.B2i32(ah == aL) != 0 {
		goto u
	}
	ab = y
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	r = ab
	s = R
	t = z
b:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	aT = r
y:
	u = aT
c:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	aU = u
A:
	aV = aU
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = a1
	ad = a5
	ae = a4
	af = a2
	ag = a3
	goto i
D:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = h
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	m.StepsLeft = b
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto k
l:
	be = m.G0
	ai = be - 16
	m.G0 = ai
	bf = *(*int32)(unsafe.Add(a, _consts[53]))
	F = base.B2i32(g == 0)
	j = ai
	h = bf
	goto m
n:
	if F != 0 {
		u = g
		goto c
	}
	bh = base.B2i32(g == h)
	if g == h {
		u = g
		goto c
	}
	aj = bh
	goto o
q:
	am = G + 4
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	H = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	e = H
	w = base.B2i32(H == 0)
	k = am
	goto r
s:
	if w != 0 {
		r = e
		s = w
		t = k
		goto b
	}
	an = e & 3
	if an != 0 {
		r = e
		s = an
		t = k
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I&31 != 5 {
		r = e
		s = I
		t = k
		goto b
	}
	ao = e + 16
	if I&8192 != 0 {
		goto E
	}
	x = ao
F:
	ap = 25378639
	p = 0
	aq = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	J = aq & 255
	if J == p {
		goto G
	}
	m.StepsLeft = b - 1
	c = Fn12745(m, x, aq)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		q = p
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if K == 0 {
		goto H
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if L == 0 {
		q = p
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ar == 0 {
		goto I
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if az == 0 {
		q = p
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if bn == 0 {
		goto J
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bp == 0 {
		q = p
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if bq == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bs = Fn12765(m, c, ap)
	a = m.M
	b = m.StepsLeft
	q = bs
d:
	f = q
a:
	if f == 0 {
		r = e
		s = f
		t = k
		goto b
	}
	aJ = f + 4
	aK = x - aJ
	bt = *(*int32)(unsafe.Add(a, uint32(e+12)))
	y = aK + bt
	R = aK
	z = aJ
	goto t
E:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	x = bl
	goto F
G:
	f = x
	goto a
H:
	f = c
	goto a
I:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = 8
	at = bm<<(uint(as)%32) | L
	au = J<<(uint(as)%32) | K
	if at == au {
		goto L
	}
	N = c
	av = at
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	if O == 0 {
		goto N
	}
	ax = av<<8&65280 | O
	if ax != au {
		N = aw
		av = ax
		goto M
	}
N:
	if O&255 != 0 {
		goto O
	}
	ay = 0
P:
	f = ay
	goto a
L:
	f = c
	goto a
O:
	ay = aw
	goto P
J:
	aA = 8
	aB = 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aC = 24
	aD = az<<(uint(aA)%32) | L<<(uint(aB)%32) | bo<<(uint(aC)%32)
	aE = K<<(uint(aB)%32) | J<<(uint(aC)%32) | ar<<(uint(aA)%32)
	if aD == aE {
		goto Q
	}
	P = c
	aF = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	if Q == 0 {
		goto S
	}
	aH = (aF | Q) << 8
	if aH != aE {
		P = aG
		aF = aH
		goto R
	}
S:
	if Q != 0 {
		goto T
	}
	aI = 0
U:
	f = aI
	goto a
Q:
	f = c
	goto a
T:
	aI = aG
	goto U
K:
	m.StepsLeft = b - 1
	br = Fn12764(m, c, ap)
	a = m.M
	b = m.StepsLeft
	f = br
	goto a
u:
	aM = 0
	bv = m.G1
	if bv == 2 {
		goto V
	}
	A = z
	i = y
	aN = aM
W:
	bD = m.G1
	if bD == 2 {
		goto X
	}
	B = aM
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	d = aN
aa:
	bM = m.G1
	if bM == 0 {
		goto ab
	}
	U = A
ac:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(B == aP) != 0 {
		goto ad
	}
ae:
	bP = m.G1
	if bP == 0 {
		goto af
	}
	C = U
f:
	bQ = m.G1
	if bQ == 0 {
		goto ag
	}
	D = C
ah:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(B == 1) != 0 {
		goto ai
	}
	V = D
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	E = V
	W = i
al:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(B == 2) != 0 {
		goto am
	}
	aR = E
an:
	b0 = m.G1
	if b0 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ca = m.G1
	if ca == 1 {
		goto D
	}
	ab = aS
	goto v
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	A = bA
	i = bC
	aN = bB
	goto W
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = d
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aS = 0
	goto g
X:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	B = bJ
	goto Y
Z:
	bL = m.G0
	T = bL - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 1610612736
	d = T
	goto aa
ab:
	if A != 0 {
		C = A
		goto f
	}
	aO = 25404899
	if i == 0 {
		C = aO
		goto f
	}
	U = aO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		X = U
		Y = i
		Z = 0
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	bR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(bS)
	D = d + 4
	goto ah
ai:
	m.StepsLeft = b - 1
	bU = Fn9558(m, D)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bV = m.G1
	if bV == aQ {
		X = D
		Y = i
		Z = aQ
		goto e
	}
	V = bU
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	E = d + 4
	W = d + 30
	goto al
am:
	m.StepsLeft = b - 1
	bY = Fn9532(m, 28519984, E, W)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		X = E
		Y = W
		Z = 2
		goto e
	}
	aR = bY
	goto an
ao:
	m.G0 = d + 32
	aS = aR
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	aV = ab
	goto B
x:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ac+86))))
	if cd&32 == 0 {
		u = ac
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(ac+104)))
	if l == 0 {
		u = l
		goto c
	}
	ce = base.B2i32(l != h)
	if l != h {
		G = l
		ak = s
		al = ce
		goto p
	}
	aT = l
	goto y
z:
	cg = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+32)))
	aU = ch
	goto A
C:
	m.G0 = j + 16
	m.StepsLeft = b
	return aV
}
func Fn7299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, ai, g, aj, ak, al, am, an, d, I, h, J int32
	var i, ao, ap, aq, ar, as, at, au, e, av, aw, K, ax, u, v, ay int32
	var az, C, D, L, N, O, aA, P, Q, w, aB, R, S, aC, aD, j int32
	var aE, k, E, aF, T, c, aG, F, aH, aI, x, aJ, aK, aL, l, y int32
	var n, aM, aN, aO, z, aP, U, aQ, aR, aS, aT, aU, aV, aW, aX, G int32
	var aY, aZ, a0, a1, a2, a3, a4, V, a5, W, a6, H, a7, X, Y, a8 int32
	var a9, ba, bb, bc, bd, be, Z, bf, bg, bh, bi, bj, bk, bl, A, aa int32
	var ab, ac, bm, bn, bo, ad, B, bp, o, p, q, r, s, bq, br, bs int32
	var bt, bu, bv, t, bw, bx, by int32
	f = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	d = l0
	I = f
	h = f
	J = f
	i = f
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	e = f
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	u = I
	v = J
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	w = u
k:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(e == R) != 0 {
		goto l
	}
	j = d
m:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	k = j
	E = w
c:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	c = E
p:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	x = k
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
	l = x
	y = h
	n = i
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	z = y
v:
	aP = m.G1
	if z != 0 {
		goto w
	}
	U = 1
x:
	if U == 0 {
		B = l
		goto b
	}
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	A = l
	aa = c
	ab = z
	ac = n
B:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	ad = A
D:
	B = ad
b:
	bp = m.G1
	if bp == 0 {
		goto E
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
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aj
	I = an
	h = am
	J = ak
	i = al
	goto e
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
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
	e = au
	goto g
h:
	aw = m.G0
	K = aw - 16
	m.G0 = K
	ax = *(*int32)(unsafe.Add(a, _consts[35]))
	u = ax
	v = K
	goto i
j:
	if u != 0 {
		k = d
		E = u
		goto c
	}
	az = m.G0
	C = 16
	D = az - C
	m.G0 = D
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L+28)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(N+C)))
	P = *(*int32)(unsafe.Add(a, uint32(aA+32)))
	m.G0 = D + C
	Q = base.B2i32(P == O)
	if P == O {
		k = d
		E = Q
		goto c
	}
	w = Q
	goto k
l:
	S = 1
	m.StepsLeft = b - 1
	aC = Fn8485(m, d, S)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == S {
		o = d
		p = w
		q = h
		r = i
		s = 0
		goto a
	}
	j = aC
	goto m
n:
	if j&1 == 0 {
		A = j
		aa = w
		ab = h
		ac = i
		goto B
	}
	B = j >> 1
	goto b
o:
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	c = T
	goto p
q:
	F = 1
	m.StepsLeft = b - 1
	aH = Fn7293(m, c, k, F, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == F {
		o = k
		p = c
		q = h
		r = i
		s = F
		goto a
	}
	x = aH
	goto r
s:
	if x != 6 {
		B = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+76)))
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
	l = 6
	y = aK
	n = aL
	goto t
u:
	m.StepsLeft = b - 1
	aN = Fn7675(m, y, n)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		o = l
		p = c
		q = y
		r = n
		s = 2
		goto a
	}
	z = aN
	goto v
w:
	U = aP
	goto x
y:
	aR = m.G1
	if aR == 2 {
		goto F
	}
	G = c
G:
	aY = m.G1
	if aY == 2 {
		goto H
	}
	V = 0
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
	H = G
K:
	a7 = m.G1
	X = 0
	if base.B2i32(a7 == X)|base.B2i32(V == X) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
O:
	bk = m.G1
	if bk == 1 {
		o = l
		p = c
		q = z
		r = n
		s = 3
		goto a
	}
	goto z
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	G = aX
	goto G
P:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + Z
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = H
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + Z
	goto O
H:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = a4
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(W+16))) = 6
	a6 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	H = a6
	goto K
L:
	Y = 1
	m.StepsLeft = b - 1
	Fn12436(m, H, Y)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == Y {
		goto P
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
C:
	m.StepsLeft = b - 1
	bn = Fn7484(m, A)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		o = A
		p = aa
		q = ab
		r = ac
		s = 4
		goto a
	}
	ad = bn
	goto D
E:
	m.G0 = v + 16
	m.StepsLeft = b
	return B
}
func Fn7394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, as, at, au, av, aw, h, ax, ay, az, aA, aB, e, i, W, X int32
	var Y, aC, aD, aE, aF, aG, aH, aI, r, aJ, Z, C, D, j, s, aK int32
	var aa, aL, aM, E, aN, F, aO, ab, aP, aQ, ac, ad, G, f, c, aR int32
	var aS, aT, ae, aU, t, u, aV, v, aW, aX, aY, aZ, a0, H, a1, a2 int32
	var a3, k, af, ag, a4, a5, a6, a7, a8, a9, ba, l, bb, bc, ah, ai int32
	var g, aj, n, bd, be, bf, ak, bg, bh, I, bi, w, bj, o, bk, bl int32
	var al, bm, x, bn, am, bo, y, bp, bq, br, J, bs, K, bt, bu, bv int32
	var z, A, B, bw, bx, by, bz, bA, bB, L, bC, bD, bE, an, ao, bF int32
	var N, bG, bH, bI, O, bJ, P, Q, bK, bL, ap, aq, ar, d, bM, R int32
	var S, T, U, V, bN, bO, bP, bQ, bR, bS, p, bT, bU, bV int32
	q = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	e = l0
	i = l1
	W = q
	X = q
	Y = q
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	r = q
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	D = W
	j = X
	s = Y
k:
	aK = m.G1
	aa = 0
	if base.B2i32(aK == aa)|base.B2i32(r == aa) != 0 {
		goto l
	}
	E = D
m:
	aN = m.G1
	if aN != 0 {
		goto n
	}
	F = base.B2i32(E != 2)
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	G = e
	f = F
	c = j
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	t = G
	u = i
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	N = t
u:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 2) != 0 {
		goto v
	}
	O = c
w:
	bJ = m.G1
	if bJ == 0 {
		d = O
		goto a
	}
	P = u
	Q = O
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	ar = Q
z:
	d = ar
a:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = ax
	i = aB
	W = ay
	X = az
	Y = aA
	goto g
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = V
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = s
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	goto i
j:
	Z = m.G0
	C = Z - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	D = Z
	j = -1
	s = C
	goto k
l:
	m.StepsLeft = b - 1
	aL = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		R = e
		S = i
		T = D
		U = j
		V = 0
		goto c
	}
	E = aL
	goto m
n:
	F = E
	goto o
p:
	if F != 0 {
		d = j
		goto a
	}
	ab = e + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aP&32 != 0 {
		goto B
	}
	ac = ab
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ad <= 0 {
		d = j
		goto a
	}
	G = ad - 1
	f = ac
	c = -1
	goto q
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aQ
	goto C
r:
	switch G {
	case 0:
		P = i
		Q = c
		goto x
	default:
		d = c
		goto a
	case 7:
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aS != 101 {
		d = c
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = aT ^ 1735289188
	aU = *(*int32)(unsafe.Add(a, uint32(f+1)))
	if ae|(aU^1685021550) != 0 {
		d = c
		goto a
	}
	t = s + 12
	u = ae
	goto s
t:
	v = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	k = t
	af = v
	ag = v
E:
	a4 = m.G1
	if a4 == 2 {
		goto F
	}
	l = v
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
	g = af
	aj = v
	n = ag
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
K:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(l == ak) != 0 {
		goto L
	}
	I = g
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
O:
	w = I
P:
	bj = m.G1
	if bj != 0 {
		goto Q
	}
	o = n + 12
R:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto S
	}
	x = w
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	y = x
V:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 2) != 0 {
		goto W
	}
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	J = y
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	K = J
ab:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 3) != 0 {
		goto ac
	}
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	bF = m.G1
	if bF == ao {
		R = t
		S = u
		T = f
		U = c
		V = ao
		goto c
	}
	N = an
	goto u
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	k = a1
	af = a2
	ag = a3
	goto E
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	an = 0
	goto d
F:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	l = ba
	goto G
H:
	bc = m.G0
	ah = bc - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	g = ai
	aj = base.B2i32(ai == 0)
	n = ah
	goto I
J:
	if aj != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be&31 == 5 {
		w = g
		goto P
	}
e:
	goto K
L:
	m.StepsLeft = b - 1
	bg = Fn7699(m, g, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		z = k
		A = g
		B = 0
		goto b
	}
	I = bg
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	goto O
Q:
	o = k
	goto R
S:
	m.StepsLeft = b - 1
	bl = Fn9659(m, w, o)
	a = m.M
	b = m.StepsLeft
	al = 1
	bm = m.G1
	if bm == al {
		z = o
		A = w
		B = al
		goto b
	}
	x = bl
	goto T
U:
	if x != 0 {
		J = x
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bo != 0 {
		K = am
		goto ab
	}
	y = am
	goto V
W:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		z = o
		A = y
		B = 2
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.G0 = n + 16
	an = J
	goto d
ac:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		z = o
		A = K
		B = 3
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	bH = Fn4624(m, N)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		R = N
		S = u
		T = f
		U = c
		V = 2
		goto c
	}
	O = bH
	goto w
y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bL != 69 {
		d = Q
		goto a
	}
	if P == 6 {
		goto af
	}
	ap = -1
ag:
	if P != 0 {
		goto ah
	}
	aq = 2
ai:
	ar = aq
	goto z
af:
	ap = 1
	goto ag
ah:
	aq = ap
	goto ai
A:
	m.G0 = s + 16
	m.StepsLeft = b
	return d
}
func Fn7461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aT, aU, aV, aW, aX, K, aY, aZ, a0, c, ah, ai, a1, a2, a3 int32
	var a4, a5, a6, a7, g, a8, a9, aj, p, d, ba, bb, q, bc, ak, al int32
	var bd, be, bf, bg, bh, L, bi, bj, bk, h, N, am, bl, bm, bn, bo int32
	var bp, bq, br, an, bs, i, bt, ao, ap, bu, bv, r, bw, aq, bx, by int32
	var s, bz, bA, bB, bC, bD, bE, O, bF, bG, bH, P, bI, t, bJ, ar int32
	var as, bK, bL, at, au, bM, bN, u, bO, av, bP, bQ, bR, bS, bT, Q int32
	var bU, bV, bW, j, R, aw, bX, bY, bZ, b0, b1, b2, b3, ax, b4, k int32
	var b5, ay, az, b6, b7, v, b8, aA, b9, ca, w, cb, cc, cd, ce, cf int32
	var cg, S, ch, ci, cj, T, aB, ck, x, cl, aC, cm, e, cn, y, co int32
	var cp, cq, cr, cs, ct, z, cu, cv, cw, cx, A, U, V, W, cy, cz int32
	var cA, cB, cC, cD, cE, cF, aD, aE, cG, cH, aF, cI, cJ, cK, cL, cM int32
	var cN, cO, B, cP, cQ, cR, aG, cS, l, cT, aH, X, C, cU, Y, aI int32
	var cV, cW, Z, cX, aa, cY, cZ, c0, c1, c2, n, c3, c4, c5, c6, c7 int32
	var D, E, ab, aJ, ac, c8, c9, da, db, dc, dd, de, ad, df, dg, aK int32
	var f, dh, aL, di, dj, ae, dk, dl, aM, aN, af, dm, aO, dn, do, aP int32
	var aQ, aR, aS, dp, dq, dr, ds, dt, du, o, dv, dw, dx, dy, dz, F int32
	var G, H, I, dA, dB, dC, dD, dE, dF, ag, dG, dH, dI int32
	J = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	c = l0
	ah = J
	ai = J
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	g = J
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	p = ah
	d = ai
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	q = p
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(g == ak) != 0 {
		goto r
	}
	t = q
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	as = t
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	u = as
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	x = u
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	e = x
a:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	y = e
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	l = y
D:
	cT = m.G1
	if cT != 0 {
		goto E
	}
	if l == 10 {
		Y = c
		aI = l
		goto F
	}
	aH = base.B2i32(l&-3 != 0)
G:
	X = l
	C = aH
g:
	cU = m.G1
	if cU == 0 {
		goto H
	}
	Y = C
	aI = X
F:
	cV = m.G1
	if cV == 0 {
		goto I
	}
	Z = d
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = aY
	ah = a0
	ai = aZ
	goto k
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = I
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = H
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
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
	a9 = m.G0
	aj = a9 - 16
	m.G0 = aj
	p = base.B2i32(c&1 == 0)
	d = aj
	goto o
p:
	if p != 0 {
		as = p
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	q = bb
	goto q
r:
	al = 0
	bd = m.G1
	if bd == 2 {
		goto N
	}
	h = q
	N = 60
	am = al
O:
	bl = m.G1
	if bl == 2 {
		goto P
	}
	an = al
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	i = am
S:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(an == ao) != 0 {
		goto T
	}
	r = h
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		F = c
		G = q
		H = d
		I = 0
		goto b
	}
	t = P
	goto s
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	h = bi
	N = bj
	am = bk
	goto O
W:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ap
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	P = 0
	goto c
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	an = br
	goto Q
R:
	if h != 0 {
		i = 0
		goto S
	}
	P = 1
	goto c
T:
	ap = 0
	m.StepsLeft = b - 1
	bu = Fn10906(m, h, N, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto W
	}
	r = bu
	goto U
V:
	if r == 0 {
		s = i
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aq == 0 {
		s = i
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bx&15 == 7 {
		s = i
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(uint32(by)>>20) & 1
d:
	P = s
	goto c
t:
	ar = base.B2i32(t == 0)
	if t == 0 {
		e = ar
		goto a
	}
	X = ar
	C = int32(uint32(c) >> 31)
	goto g
v:
	bL = base.B2i32(c == 0)
	if c == 0 {
		e = bL
		goto a
	}
	at = c & 2
	if at != 0 {
		e = at
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		e = bM
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	u = bN
	goto w
x:
	av = 0
	bP = m.G1
	if bP == 2 {
		goto X
	}
	j = u
	R = 60
	aw = av
Y:
	bX = m.G1
	if bX == 2 {
		goto Z
	}
	ax = av
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	k = aw
ac:
	b5 = m.G1
	ay = 0
	if base.B2i32(b5 == ay)|base.B2i32(ax == ay) != 0 {
		goto ad
	}
	v = j
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	ck = m.G1
	if ck == aB {
		F = c
		G = u
		H = d
		I = aB
		goto b
	}
	x = T
	goto y
X:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j = bU
	R = bV
	aw = bW
	goto Y
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = az
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	T = 0
	goto e
Z:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ax = b3
	goto aa
ab:
	if j != 0 {
		k = 0
		goto ac
	}
	T = 1
	goto e
ad:
	az = 0
	m.StepsLeft = b - 1
	b6 = Fn10906(m, j, R, az)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ag
	}
	v = b6
	goto ae
af:
	if v == 0 {
		w = k
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aA == 0 {
		w = k
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if b9&15 == 7 {
		w = k
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(uint32(ca)>>20) & 1
f:
	T = w
	goto e
z:
	aC = base.B2i32(x == 0)
	if x == 0 {
		e = aC
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = aC
	C = base.B2i32(cm&32 == 0)
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	y = d + 12
	goto B
C:
	cp = m.G1
	if cp == 2 {
		goto ah
	}
	A = c
	U = 60
	V = 1
	W = y
ai:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aj
	}
	aD = 0
ak:
	if base.B2i32(cy == 0)|base.B2i32(aD == 0) != 0 {
		goto al
	}
	aF = A
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cS = m.G1
	if cS == 1 {
		F = c
		G = y
		H = d
		I = 2
		goto b
	}
	l = aG
	goto D
ah:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = cu
	U = cv
	V = cw
	W = cx
	goto ai
ao:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aE
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aG = 0
	goto h
aj:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aD = cF
	goto ak
al:
	aE = 0
	m.StepsLeft = b - 1
	cG = Fn10930(m, A, U, V, W, 10, aE)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ao
	}
	aF = cG
	goto am
an:
	aG = aF
	goto h
E:
	aH = c
	goto G
H:
	m.G0 = d + 16
	m.StepsLeft = b
	return C
I:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = cW
	goto J
K:
	aa = 0
	cY = m.G1
	if cY == 2 {
		goto ap
	}
	D = Y
	E = Z
	ab = 25226624
	aJ = aa
	ac = aa
aq:
	c8 = m.G1
	if c8 == 2 {
		goto ar
	}
	ad = aa
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	f = aJ
au:
	dh = m.G1
	aL = 0
	if base.B2i32(dh == aL)|base.B2i32(ad == aL) != 0 {
		goto av
	}
	ae = E
aw:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
	aN = D
	af = ac
ay:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ad == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
aC:
	dy = m.G1
	if dy == 1 {
		F = Y
		G = aI
		H = Z
		I = 3
		goto b
	}
	goto L
ap:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = c3
	E = c7
	ab = c4
	aJ = c5
	ac = c6
	goto aq
i:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aS
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aR
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	goto aC
ar:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ad = de
	goto as
at:
	dg = m.G0
	aK = dg - 16
	m.G0 = aK
	f = aK
	goto au
av:
	m.StepsLeft = b - 1
	di = Fn4517(m, E)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aP = D
		aQ = E
		aR = ac
		aS = 0
		goto i
	}
	ae = di
	goto aw
ax:
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aM = Fn7656(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
	af = dl
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5099(m, af, 25208123, f)
	a = m.M
	b = m.StepsLeft
	aO = 1
	dn = m.G1
	if dn == aO {
		aP = aN
		aQ = ae
		aR = af
		aS = aO
		goto i
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ag, ah, ai, aj, ak, p, al, am, an, ao, g, c, L, N, ap int32
	var aq, ar, as, at, au, av, h, aw, ax, O, q, d, ay, P, az, Q int32
	var aA, aB, z, aC, e, aD, r, aE, R, S, T, A, aF, aG, U, aH int32
	var B, aI, f, s, aJ, t, aK, V, aL, aM, aN, aO, aP, i, aQ, aR int32
	var aS, aT, aU, u, C, v, D, E, aV, aW, aX, aY, aZ, a0, a1, F int32
	var a2, W, a3, a4, G, a5, a6, H, a7, a8, X, a9, Y, ba, Z, aa int32
	var ab, bb, bc, bd, be, bf, bg, j, bh, bi, bj, ac, bk, I, bl, w int32
	var bm, ad, bn, bo, J, bp, bq, ae, br, bs, af, K, bt, k, l, n int32
	var o, bu, bv, bw, bx, by, bz, x, bA, bB, bC int32
	y = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	g = l0
	c = l1
	L = y
	N = y
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	h = y
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	q = L
	d = N
k:
	ay = m.G1
	if q != 0 {
		goto l
	}
	P = 1
m:
	if P != 0 {
		goto n
	}
	e = g
o:
	aD = m.G1
	if aD != 0 {
		goto p
	}
	r = base.B2i32(e == 0)
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	A = r
s:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	B = e
u:
	aI = m.G1
	if aI == 0 {
		K = B
		goto c
	}
	f = B
	s = A
b:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	t = s
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	I = t
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	w = I
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	J = c
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	af = f
G:
	K = af
c:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = al
	c = ao
	L = am
	N = an
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = o
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = b
	return 0
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	h = av
	goto i
j:
	ax = m.G0
	O = ax - 32
	m.G0 = O
	q = base.B2i32(g&1 == 0)
	d = O
	goto k
l:
	P = ay
	goto m
n:
	az = m.G1
	Q = 0
	if base.B2i32(az == Q)|base.B2i32(h == Q) != 0 {
		goto I
	}
	z = g
J:
	aC = m.G1
	if aC == 0 {
		K = z
		goto c
	}
	e = z
	goto o
I:
	m.StepsLeft = b - 1
	aA = Fn7501(m, g, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		k = g
		l = c
		n = q
		o = 0
		goto a
	}
	z = aA
	goto J
p:
	r = q
	goto q
r:
	if r != 0 {
		f = e
		s = r
		goto b
	}
	R = e & 2
	if R != 0 {
		f = e
		s = R
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = base.B2i32(S&31 != 10)
	if S&31 != 10 {
		f = e
		s = T
		goto b
	}
	A = T
	goto s
t:
	m.StepsLeft = b - 1
	aG = Fn4323(m, e, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		k = e
		l = c
		n = A
		o = U
		goto a
	}
	B = aG
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3697
	t = d + 24
	goto w
x:
	V = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	u = 3607
	C = c
	v = f
	D = t
	E = V
L:
	aV = m.G1
	if aV == 2 {
		goto M
	}
	F = V
N:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(F == W) != 0 {
		goto O
	}
	G = v
P:
	a5 = m.G1
	if a5 == 0 {
		goto Q
	}
	H = E
R:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(F == 1) != 0 {
		goto S
	}
	Y = u
T:
	ba = m.G1
	if ba == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G1
	if bk == 1 {
		k = f
		l = c
		n = t
		o = 2
		goto a
	}
	I = ac
	goto y
K:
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
	u = aQ
	C = aU
	v = aR
	D = aS
	E = aT
	goto L
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ac = 0
	goto d
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	F = a1
	goto N
O:
	m.StepsLeft = b - 1
	a3 = Fn5714(m, v)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Z = v
		aa = E
		ab = 0
		goto e
	}
	G = a3
	goto P
Q:
	m.StepsLeft = b - 1
	a6 = Fn5320(m)
	a = m.M
	b = m.StepsLeft
	H = a6
	goto R
S:
	m.StepsLeft = b - 1
	a8 = Fn10287(m, u, C, G, D, 0, H)
	a = m.M
	b = m.StepsLeft
	X = 1
	a9 = m.G1
	if a9 == X {
		Z = G
		aa = H
		ab = X
		goto e
	}
	Y = a8
	goto T
U:
	ac = Y
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	w = d + 16
	goto A
B:
	ad = 1
	m.StepsLeft = b - 1
	bn = Fn10915(m, c, 42, ad, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ad {
		k = f
		l = c
		n = w
		o = 3
		goto a
	}
	J = bn
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	goto E
F:
	ae = 1
	m.StepsLeft = b - 1
	br = Fn10915(m, f, 45, ae, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == ae {
		k = f
		l = J
		n = w
		o = 4
		goto a
	}
	af = br
	goto G
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return K
}
func Fn7528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, d, c, ag, ah, aZ int32
	var a0, a1, a2, a3, a4, a5, f, a6, a7, ai, x, g, a8, a9, K, ba int32
	var bb, L, N, bc, aj, y, bd, be, bf, bg, bh, j, bi, bj, bk, bl int32
	var bm, h, z, ak, al, am, bn, bo, bp, bq, br, bs, bt, O, bu, bv int32
	var e, an, k, A, B, bw, ao, bx, by, l, bz, P, bA, Q, C, bB int32
	var bC, ap, D, aq, bD, R, bE, bF, S, bG, ar, as, at, bH, au, av int32
	var aw, bI, bJ, bK, bL, bM, bN, n, bO, bP, bQ, ax, bR, E, bS, ay int32
	var T, bT, i, bU, az, bV, bW, bX, bY, bZ, o, b0, b1, b2, b3, b4 int32
	var F, U, G, V, W, b5, b6, b7, b8, b9, ca, cb, X, cc, aA, cd int32
	var ce, Y, cf, cg, Z, ch, ci, aB, cj, aC, ck, aD, aE, aF, cl, cm int32
	var cn, co, cp, cq, p, cr, cs, ct, aG, aH, cu, q, cv, cw, r, cx int32
	var aI, cy, cz, cA, aa, cB, H, cC, aJ, cD, cE, ab, cF, ac, ad, ae int32
	var cG, aK, cH, cI, cJ, cK, cL, cM, cN, aL, cO, cP, cQ, cR, cS, cT int32
	var cU, aM, cV, cW, af, cX, aN, aO, cY, cZ, c0, c1, c2, c3, c4, aP int32
	var c5, c6, c7, c8, c9, da, db, s, t, u, v, dc, dd, de, df, dg int32
	var dh, I, di, dj, dk int32
	J = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	d = l0
	c = l1
	ag = J
	ah = J
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	f = J
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	x = ag
	g = ah
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	K = x
p:
	ba = m.G1
	if ba|K == 0 {
		goto q
	}
	N = K
r:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(f == aj) != 0 {
		goto s
	}
	E = N
t:
	bS = m.G1
	if E != 0 {
		goto u
	}
	ay = 1
v:
	if ay == 0 {
		ac = d
		ad = c
		ae = E
		goto c
	}
	T = E
d:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	i = T
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	q = d
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	r = c
B:
	cx = m.G1
	if r != 0 {
		goto C
	}
	aI = 1
D:
	if aI != 0 {
		goto E
	}
	H = r
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	ab = H
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	ac = q
	ad = ab
	ae = i
c:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	db = m.G1
	if db == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aV
	c = aY
	ag = aW
	ah = aX
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = v
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	m.StepsLeft = b
	return 0
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto l
m:
	a7 = m.G0
	ai = a7 - 16
	m.G0 = ai
	x = base.B2i32(c == 1)
	g = ai
	goto n
o:
	if x != 0 {
		ac = d
		ad = c
		ae = x
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	K = a9 & 32
	goto p
q:
	bb = base.B2i32(c == 0)
	if c == 0 {
		T = bb
		goto d
	}
	L = c & 3
	if L != 0 {
		T = L
		goto d
	}
	N = L
	goto r
s:
	y = 0
	bd = m.G1
	if bd == 2 {
		goto M
	}
	h = 1
	z = c
	ak = y
	al = y
	am = y
N:
	bn = m.G1
	if bn == 2 {
		goto O
	}
	O = y
P:
	bu = m.G1
	if bu == 0 {
		goto Q
	}
	k = ak
	A = al
	B = am
R:
	bw = m.G1
	ao = 0
	if base.B2i32(bw == ao)|base.B2i32(O == ao) != 0 {
		goto S
	}
	l = A
T:
	bz = m.G1
	if bz != 0 {
		goto U
	}
	P = base.B2i32(l == 0)
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	aq = l
X:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(O == 1) != 0 {
		goto Y
	}
	S = h
Z:
	bG = m.G1
	if bG != 0 {
		goto aa
	}
	if S&-3 != 0 {
		goto ab
	}
	ar = 0
ac:
	as = ar
ad:
	at = as
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		s = d
		t = c
		u = N
		v = 0
		goto a
	}
	E = ax
	goto t
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = bi
	z = bm
	ak = bj
	al = bk
	am = bl
	goto N
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = av
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	ax = 0
	goto e
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	O = bt
	goto P
Q:
	bv = m.G0
	e = bv - 32
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 303130
	k = e
	A = an
	B = e + 8
	goto R
S:
	m.StepsLeft = b - 1
	bx = Fn10914(m, A, h, 140, B)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		au = A
		av = B
		aw = 0
		goto f
	}
	l = bx
	goto T
U:
	P = B
	goto V
W:
	if P != 0 {
		D = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if Q == 0 {
		D = Q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB&15 != 1 {
		D = C
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if bC != 3729 {
		D = C
		goto b
	}
	if h == z {
		goto ag
	}
	ap = 0
ah:
	at = ap
	goto ae
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	aq = D
	goto X
ag:
	ap = 6
	goto ah
Y:
	R = 1
	m.StepsLeft = b - 1
	bE = Fn10915(m, h, 140, R, k)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == R {
		au = aq
		av = P
		aw = R
		goto f
	}
	S = bE
	goto Z
aa:
	as = S
	goto ad
ab:
	ar = 6
	goto ac
af:
	m.G0 = k + 32
	ax = at
	goto e
u:
	ay = bS
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 47
	i = g + 8
	goto x
y:
	az = 0
	bV = m.G1
	if bV == 2 {
		goto ai
	}
	F = 3607
	U = c
	G = d
	V = i
	W = az
aj:
	b5 = m.G1
	if b5 == 2 {
		goto ak
	}
	X = az
al:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(X == aA) != 0 {
		goto am
	}
	Y = G
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	Z = W
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
	aC = F
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = 1
	cu = m.G1
	if cu == aH {
		s = d
		t = c
		u = i
		v = aH
		goto a
	}
	q = aG
	goto z
ai:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = b0
	U = b4
	G = b1
	V = b2
	W = b3
	goto aj
h:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aF
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aE
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 20
	aG = 0
	goto g
ak:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	X = cb
	goto al
am:
	m.StepsLeft = b - 1
	cd = Fn5714(m, G)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aD = G
		aE = W
		aF = 0
		goto h
	}
	Y = cd
	goto an
ao:
	m.StepsLeft = b - 1
	cg = Fn5320(m)
	a = m.M
	b = m.StepsLeft
	Z = cg
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn10287(m, F, U, Y, V, 0, Z)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cj = m.G1
	if cj == aB {
		aD = Y
		aE = Z
		aF = aB
		goto h
	}
	aC = ci
	goto ar
as:
	aG = aC
	goto g
A:
	cw = *(*int32)(unsafe.Add(a, _consts[62]))
	r = cw
	goto B
C:
	aI = cx
	goto D
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 2) != 0 {
		goto at
	}
	aa = r
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
aw:
	H = aa
	goto F
at:
	m.StepsLeft = b - 1
	cz = Fn10027(m, 25214787, 5)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = q
		t = r
		u = i
		v = 2
		goto a
	}
	aa = cz
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[62])) = aa
	goto aw
G:
	aJ = 0
	m.StepsLeft = b - 1
	cD = Fn10915(m, q, H, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		s = q
		t = H
		u = i
		v = 3
		goto a
	}
	ab = cD
	goto H
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return ab
J:
	aK = 0
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	aL = aK
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	aM = aK
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	af = aL
aC:
	cX = m.G1
	aN = 0
	if base.B2i32(cX == aN)|base.B2i32(aM == aN) != 0 {
		goto aD
	}
aE:
	cZ = m.G1
	if cZ == 0 {
		goto aF
	}
aG:
	da = m.G1
	if da == 1 {
		s = ac
		t = ad
		u = ae
		v = 4
		goto a
	}
	goto K
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aL = cN
	goto ay
aH:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aO
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + aP
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = af
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + aP
	goto aG
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = cU
	goto aA
aB:
	cW = *(*int32)(unsafe.Add(a, _consts[60]))
	af = cW
	goto aC
aD:
	aO = 0
	m.StepsLeft = b - 1
	Fn5099(m, af, 25342603, aO)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7540(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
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
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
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
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) < c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn4298(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J == -1 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	aB = aA
	aC = aA
	ad = ac
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	e = aB
	p = ad
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	aB = cs
	aC = ct
	ad = ba
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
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
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	e = U
	p = ae
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn12675(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn4294(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn4255(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn4298(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q == 3 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn7466(m, h, d, 62)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
aA:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = av
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 0
	m.StepsLeft = b - 1
	b5 = Fn4303(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aA
	}
	aw = b5
	goto ay
az:
	ay = aw
	goto g
K:
	m.StepsLeft = b
	return B
}
func Fn7589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, c, d, W, k, aM int32
	var aN, aO, aP, aQ, aR, aS, l, aT, u, aU, X, Y, v, aV, Z, aW int32
	var f, aX, aY, aa, aZ, a0, J, a1, ab, w, a2, ac, a3, a4, a5, a6 int32
	var a7, n, a8, a9, ba, o, K, ad, bb, bc, bd, be, bf, bg, bh, x int32
	var bi, bj, ae, L, p, bk, af, ag, ah, ai, aj, ak, N, bl, al, bm int32
	var bn, y, bo, bp, am, bq, z, br, bs, bt, q, bu, an, ao, g, bv int32
	var O, P, bw, bx, by, bz, bA, bB, r, bC, bD, bE, ap, aq, bF, Q int32
	var bG, ar, h, s, bH, bI, bJ, R, bK, i, as, bL, j, S, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, at, bU, bV, A, T, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, au, b4, b5, av, b6, b7, b8, b9, ca, cb, cc, aw, cd int32
	var ce, cf, ax, cg, ay, B, ch, C, D, E, F, ci, cj, ck, cl, cm int32
	var cn, G, co, cp, cq int32
	var az, cr, cs, aA, aB, U, e, ct, aC, cu, V, H float64
	I = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	l = I
k:
	aT = m.G1
	if aT != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	v = u
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	f = v
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
s:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	w = J
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bK = m.G1
	if bK == 0 {
		goto C
	}
	i = R
	as = s
D:
	bL = m.G1
	if bL == 0 {
		goto E
	}
	j = as
	S = k
F:
	bM = m.G1
	if bM == 0 {
		goto G
	}
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	ay = j
J:
	B = ay
d:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aI
	d = aL
	W = aJ
	k = aK
	goto i
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = F
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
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
	l = aS
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if c>>(uint(X)%32) < d>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aW&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	aZ = Fn4298(m, d, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = aZ
	goto u
v:
	if J == 3 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	az = float64(0)
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	o = w
	K = d
	aA = az
	aB = az
	ad = ac
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	x = ac
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	L = K
	e = aA
	p = ad
U:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	N = L
	V = e
	H = aB
W:
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bu = m.G1
	if bu == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bv = m.G1
	if bv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bF = m.G1
	if bF == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	cr = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a8
	K = ba
	aA = cr
	aB = cs
	ad = a9
	goto Q
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = P
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	ap = 0
	goto f
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	x = bh
	goto S
T:
	bj = m.G0
	ae = bj - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	e = U
	p = ae
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	ct = Fn12675(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cu = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cu
	H = ct
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aC = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aC, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aC) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bm = Fn4294(m, V)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		O = N
		P = 0
		goto e
	}
	y = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	bp = Fn4255(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bq = m.G1
	if bq == am {
		O = y
		P = am
		goto e
	}
	z = bp
	goto aa
ab:
	m.StepsLeft = b - 1
	bs = Fn4298(m, o, z)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		O = z
		P = 2
		goto e
	}
	q = bs
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q == -1 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bI = Fn7466(m, h, d, 60)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bI
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bP = m.G1
	if bP == 2 {
		goto at
	}
	A = i
	T = d
au:
	bW = m.G1
	bX = m.G1
	if bX == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bW == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	av = A
ay:
	b6 = m.G1
	if b6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	ay = ax
	goto J
at:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(at)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bU
	T = bV
	goto au
aA:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = A
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	ax = 0
	goto g
av:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	au = b3
	goto aw
ax:
	m.StepsLeft = b - 1
	b4 = Fn4303(m, A, T, 2)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aA
	}
	av = b4
	goto ay
az:
	ax = av
	goto g
K:
	m.StepsLeft = b
	return B
}
func Fn7694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bF, bG, bH, bI, bJ, s, bK, bL, bM, bN, bO, e, ao, a5, ap int32
	var aq, bP, bQ, bR, bS, bT, bU, bV, g, bW, bX, D, E, t, bY, a6 int32
	var bZ, b0, d, b1, b2, f, h, b3, b4, F, b5, b6, b7, b8, b9, G int32
	var ca, cb, cc, cd, ar, a7, as, at, ce, cf, cg, ch, ci, cj, ck, H int32
	var cl, cm, I, J, k, cn, a8, co, cp, K, cq, a9, cr, L, N, cs int32
	var ct, ba, cu, O, cv, cw, cx, bb, cy, au, av, aw, ax, cz, cA, cB int32
	var cC, cD, cE, P, cF, cG, cH, bc, bd, cI, u, cJ, be, cK, Q, cL int32
	var cM, cN, cO, cP, R, cQ, cR, cS, cT, ay, bf, az, aA, cU, cV, cW int32
	var cX, cY, cZ, c0, S, c1, c2, T, U, l, c3, bg, c4, c5, V, c6 int32
	var bh, c7, W, X, c8, c9, bi, da, Y, db, dc, dd, bj, de, aB, aC int32
	var aD, aE, df, dg, dh, di, dj, dk, Z, dl, dm, dn, bk, do, aa, dp int32
	var bl, bm, aF, dq, dr, ab, ds, aG, dt, du, dv, dw, dx, aH, dy, dz int32
	var dA, aI, bn, aJ, dB, dC, dD, dE, dF, dG, dH, v, dI, dJ, w, ac int32
	var aK, dK, bo, bp, dL, dM, x, dN, y, dO, aL, aM, dP, bq, dQ, dR int32
	var i, dS, dT, dU, dV, dW, z, dX, dY, dZ, br, d0, ad, ae, af, d1 int32
	var d2, d3, d4, d5, d6, aN, d7, d8, d9, bs, ea, bt, aO, ag, eb, A int32
	var ah, ec, bu, ed, ee, ef, eg, eh, aP, ei, ej, ek, ai, j, bv, el int32
	var em, en, eo, ep, eq, er, aj, es, et, aQ, c, eu, bw, aR, ev, bx int32
	var ew, ex, ak, ey, ez, eA, al, eB, eC, by, eD, aS, eE, am, aT, eF int32
	var eG, eH, bz, eI, aU, aV, aW, eJ, eK, eL, eM, eN, eO, aX, eP, eQ int32
	var eR, bA, eS, aY, eT, eU, eV, eW, eX, eY, aZ, eZ, e0, e1, an, a0 int32
	var a1, e2, e3, e4, e5, e6, e7, e8, a2, e9, bB, fa, fb, a3, fc, bC int32
	var fd, fe, bD, bE, ff, fg, fh, fi, fj, fk, a4, fl, fm, fn, fo, fp int32
	var n, o, p, q, r, fq, fr, fs, ft, fu, fv, B, fw, fx, fy int32
	C = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	e = l0
	ao = l1
	a5 = C
	ap = C
	aq = C
q:
	bP = m.G1
	if bP == 2 {
		goto r
	}
	g = C
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	E = ao
	t = a5
u:
	bY = m.G1
	a6 = 0
	if base.B2i32(bY == a6)|base.B2i32(g == a6) != 0 {
		goto v
	}
	d = E
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	f = ap
	h = aq
y:
	b3 = m.G1
	if b3|h == 0 {
		goto z
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	u = d
B:
	cJ = m.G1
	if u != 0 {
		goto C
	}
	be = 1
D:
	if be != 0 {
		goto E
	}
	aF = u
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	ab = e
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	bt = aF
J:
	aO = ab
	ag = bt
f:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	A = aO
	ah = ag
g:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	aY = ah
M:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	fp = m.G1
	if fp == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bK
	ao = bO
	a5 = bL
	ap = bM
	aq = bN
	goto q
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = r
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = q
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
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
	bX = m.G0
	D = bX - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ao
	E = D + 12
	t = D
	goto u
v:
	m.StepsLeft = b - 1
	bZ = Fn10050(m, E)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = e
		o = E
		p = ap
		q = aq
		r = 0
		goto a
	}
	d = bZ
	goto w
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = b2
	h = base.B2i32(d == 0)
	goto y
z:
	if base.B2i32(d&14 == 0)&base.B2i32(174 < uint32(d)) != 0 {
		aO = e
		ag = d
		goto f
	}
	if base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) != 0 {
		aO = e
		ag = d
		goto f
	}
	A = e
	ah = d
	goto g
A:
	F = 0
	b5 = m.G1
	if b5 == 2 {
		goto Q
	}
	ar = f
	a7 = F
	as = F
	at = F
R:
	ce = m.G1
	if ce == 2 {
		goto S
	}
	H = F
T:
	cl = m.G1
	if cl == 0 {
		goto U
	}
	J = ar
	k = a7
V:
	cn = m.G1
	a8 = 0
	if base.B2i32(cn == a8)|base.B2i32(H == a8) != 0 {
		goto W
	}
	K = at
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
	L = J
	N = as
Z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(H == 1) != 0 {
		goto aa
	}
	O = L
ab:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(H == 2) != 0 {
		goto ac
	}
	bb = O
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bd = 1
	cI = m.G1
	if cI == bd {
		n = e
		o = d
		p = f
		q = h
		r = bd
		goto a
	}
	u = bc
	goto B
Q:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(G)))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ar = ca
	a7 = cd
	as = cb
	at = cc
	goto R
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ax
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	bc = 0
	goto h
S:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	H = ck
	goto T
U:
	cm = m.G0
	I = cm - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ar
	J = I + 12
	k = I
	goto V
W:
	m.StepsLeft = b - 1
	co = Fn9655(m, J)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		au = J
		av = as
		aw = at
		ax = 0
		goto c
	}
	K = co
	goto X
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	L = a9
	N = cr
	goto Z
aa:
	m.StepsLeft = b - 1
	ct = Fn4625(m, L)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cu = m.G1
	if cu == ba {
		au = L
		av = N
		aw = K
		ax = ba
		goto c
	}
	O = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	cw = Fn10020(m, K, N, O, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		au = O
		av = N
		aw = K
		ax = 2
		goto c
	}
	bb = cw
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.G0 = k + 16
	bc = base.B2i32(bb == 0)
	goto h
C:
	be = cJ
	goto D
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	aa = u
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	bm = aa
ai:
	aF = bm
	goto F
af:
	Q = 0
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	ay = f
	bf = Q
	az = Q
	aA = Q
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	S = Q
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	U = ay
	l = bf
ao:
	c3 = m.G1
	bg = 0
	if base.B2i32(c3 == bg)|base.B2i32(S == bg) != 0 {
		goto ap
	}
	V = aA
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	W = U
	X = az
as:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(S == 1) != 0 {
		goto at
	}
	Y = W
au:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(S == 2) != 0 {
		goto av
	}
	bj = Y
aw:
	de = m.G1
	if de == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	do = m.G1
	if do == 1 {
		n = e
		o = u
		p = f
		q = h
		r = 2
		goto a
	}
	aa = bk
	goto ag
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	cR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ay = cQ
	bf = cT
	az = cR
	aA = cS
	goto ak
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aE
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bk = 0
	goto i
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	S = c0
	goto am
an:
	c2 = m.G0
	T = c2 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	U = T + 12
	l = T
	goto ao
ap:
	m.StepsLeft = b - 1
	c4 = Fn9655(m, U)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aB = U
		aC = az
		aD = aA
		aE = 0
		goto d
	}
	V = c4
	goto aq
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	W = bh
	X = c7
	goto as
at:
	m.StepsLeft = b - 1
	c9 = Fn4625(m, W)
	a = m.M
	b = m.StepsLeft
	bi = 1
	da = m.G1
	if da == bi {
		aB = W
		aC = X
		aD = V
		aE = bi
		goto d
	}
	Y = c9
	goto au
av:
	m.StepsLeft = b - 1
	dc = Fn10020(m, V, X, Y, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aB = Y
		aC = X
		aD = V
		aE = 2
		goto d
	}
	bj = dc
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	bk = base.B2i32(bj == 10)
	goto i
ah:
	bl = base.B2i32(aa == 0)
	if aa == 0 {
		A = e
		ah = bl
		goto g
	}
	bm = bl
	goto ai
G:
	dr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ab = dr
	goto H
I:
	aG = 0
	dt = m.G1
	if dt == 2 {
		goto ay
	}
	aI = ab
	bn = aG
	aJ = aG
az:
	dB = m.G1
	if dB == 2 {
		goto aA
	}
	v = aG
aB:
	dI = m.G1
	if dI == 0 {
		goto aC
	}
	ac = aI
	aK = bn
aD:
	dK = m.G1
	bo = 0
	if base.B2i32(dK == bo)|base.B2i32(v == bo) != 0 {
		goto aE
	}
	x = ac
aF:
	dN = m.G1
	if dN != 0 {
		goto aG
	}
	y = base.B2i32(x&1 == 0)
aH:
	dO = m.G1
	if dO == 0 {
		goto aI
	}
	aM = x
aJ:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(v == 1) != 0 {
		goto aK
	}
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	i = aM
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
aP:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(v == 2) != 0 {
		goto aQ
	}
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	z = i
j:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(v == 3) != 0 {
		goto aT
	}
	br = z
aU:
	d0 = m.G1
	if d0 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ea = m.G1
	if ea == 1 {
		n = ab
		o = aF
		p = f
		q = h
		r = 3
		goto a
	}
	bt = bs
	goto J
ay:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 12
	dx = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aH)))
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dy
	bn = dA
	aJ = dz
	goto az
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = af
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ad
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ae
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bs = 0
	goto k
aA:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	v = dH
	goto aB
aC:
	dJ = m.G0
	w = dJ - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	ac = w + 8 | 1
	aK = w
	goto aD
aE:
	bp = 0
	m.StepsLeft = b - 1
	dL = Fn9532(m, 28484744, ac, bp)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ad = ac
		ae = aJ
		af = bp
		goto b
	}
	x = dL
	goto aF
aG:
	y = aJ
	goto aH
aI:
	if y != 0 {
		i = x
		goto aN
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x&-2)))
	if aL&255 == 14 {
		z = aL
		goto j
	}
	aM = aL
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5129(m, 25237308, 0)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dQ = m.G1
	if dQ == bq {
		ad = aM
		ae = y
		af = bq
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if i == 0 {
		goto l
	}
	if i&2 != 0 {
		goto l
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if dT&31 == 20 {
		z = i
		goto j
	}
l:
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5129(m, 25237308, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		ad = i
		ae = y
		af = 2
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	dY = Fn10017(m, z)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		ad = z
		ae = y
		af = 3
		goto b
	}
	br = dY
	goto aU
aV:
	m.G0 = aK + 16
	bs = br
	goto k
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return ag
L:
	bu = 0
	ed = m.G1
	if ed == 2 {
		goto aW
	}
	ai = 27770752
	j = 29
	bv = bu
aX:
	el = m.G1
	if el == 2 {
		goto aY
	}
	aj = bu
aZ:
	es = m.G1
	if es == 0 {
		goto a0
	}
	c = bv
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	aR = ai
a3:
	ev = m.G1
	bx = 0
	if base.B2i32(ev == bx)|base.B2i32(aj == bx) != 0 {
		goto a4
	}
a5:
	ex = m.G1
	if ex == 0 {
		goto a6
	}
	ak = aR
m:
	ey = m.G1
	if ey == 0 {
		goto a7
	}
	al = ak
a8:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aj == 1) != 0 {
		goto a9
	}
	aS = al
ba:
	eE = m.G1
	if eE == 0 {
		goto bb
	}
	am = aS
	aT = j
bc:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(aj == 2) != 0 {
		goto bd
	}
	bz = am
be:
	eI = m.G1
	if eI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eS = m.G1
	if eS == 1 {
		n = A
		o = ah
		p = f
		q = h
		r = 4
		goto a
	}
	aY = bA
	goto M
aW:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	ej = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ai = ei
	j = ek
	bv = ej
	goto aX
e:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aW
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	bA = 0
	goto n
aY:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aj = er
	goto aZ
a0:
	et = m.G0
	aQ = et - 32
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 1610612736
	c = aQ
	goto a1
a2:
	if ai != 0 {
		ak = ai
		goto m
	}
	bw = 25404899
	if j == 0 {
		ak = bw
		goto m
	}
	aR = bw
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		aU = aR
		aV = j
		aW = 0
		goto e
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	ez = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	eA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(eA)
	al = c + 4
	goto a8
a9:
	m.StepsLeft = b - 1
	eC = Fn9558(m, al)
	a = m.M
	b = m.StepsLeft
	by = 1
	eD = m.G1
	if eD == by {
		aU = al
		aV = j
		aW = by
		goto e
	}
	aS = eC
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	am = c + 4
	aT = c + 30
	goto bc
bd:
	m.StepsLeft = b - 1
	eG = Fn9532(m, 28519984, am, aT)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aU = am
		aV = aT
		aW = 2
		goto e
	}
	bz = eG
	goto be
bf:
	m.G0 = c + 32
	bA = bz
	goto n
N:
	eU = m.G1
	if eU == 2 {
		goto bg
	}
	an = aY
	a0 = A
	a1 = f
bh:
	e2 = m.G1
	if e2 == 2 {
		goto bi
	}
	a2 = 0
bj:
	e9 = m.G1
	bB = 0
	if base.B2i32(e9 == bB)|base.B2i32(a2 == bB) != 0 {
		goto bk
	}
	a3 = an
bl:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(a2 == 1) != 0 {
		goto bm
	}
bn:
	fe = m.G1
	if fe == 0 {
		goto bo
	}
bp:
	fo = m.G1
	if fo == 1 {
		n = A
		o = aY
		p = f
		q = h
		r = 5
		goto a
	}
	goto O
bg:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	an = eZ
	a0 = e0
	a1 = e1
	goto bh
o:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = bE
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bD
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	goto bp
bi:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a2 = e8
	goto bj
bk:
	m.StepsLeft = b - 1
	fa = Fn5157(m, an, a0, a1)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bD = an
		bE = 0
		goto o
	}
	a3 = fa
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5273(m, a3)
	a = m.M
	b = m.StepsLeft
	bC = 1
	fd = m.G1
	if fd == bC {
		bD = a3
		bE = bC
		goto o
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bl, bm, bn, bo, bp, j, bq, br, bs, bt, bu, bv, y, ac, ad int32
	var aQ, ae, af, bw, bx, by, bz, bA, bB, bC, f, bD, bE, z, A, r int32
	var bF, aR, bG, bH, d, bI, bJ, e, g, bK, bL, B, bM, bN, bO, bP int32
	var bQ, C, bR, bS, bT, bU, ag, aS, ah, ai, bV, bW, bX, bY, bZ, b0 int32
	var b1, D, b2, b3, E, F, k, b4, aT, b5, b6, G, b7, aU, b8, H int32
	var I, b9, ca, aV, cb, J, cc, cd, ce, aW, cf, aj, ak, al, am, cg int32
	var ch, ci, cj, ck, cl, K, cm, cn, co, aX, aY, cp, L, cq, cr, cs int32
	var N, ct, an, cu, cv, cw, cx, cy, ao, cz, cA, cB, ap, aZ, aq, cC int32
	var cD, cE, cF, cG, cH, cI, s, cJ, cK, t, O, ar, cL, a0, a1, cM int32
	var cN, u, cO, v, cP, as, at, cQ, a2, cR, cS, h, cT, cU, cV, cW int32
	var cX, w, cY, cZ, c0, a3, c1, P, Q, R, c2, c3, c4, c5, c6, c7 int32
	var au, c8, c9, da, a4, db, a5, S, dc, dd, de, df, dg, dh, av, di int32
	var dj, dk, T, aw, U, dl, dm, dn, do, dp, dq, dr, ax, ds, a6, dt int32
	var du, dv, a7, dw, dx, a8, dy, dz, dA, dB, dC, dD, ay, dE, dF, dG int32
	var a9, dH, az, dI, V, dJ, ba, dK, dL, dM, dN, dO, aA, dP, dQ, dR int32
	var W, i, bb, dS, dT, dU, dV, dW, dX, dY, X, dZ, d0, aB, c, d1 int32
	var bc, aC, d2, bd, d3, d4, Y, d5, d6, d7, Z, d8, d9, be, ea, aD int32
	var eb, aa, aE, ec, ed, ee, bf, ef, aF, aG, aH, eg, eh, ei, ej, ek int32
	var el, aI, em, en, eo, bg, ep, aJ, eq, er, es, et, eu, ev, aK, ew int32
	var ex, ey, ab, aL, aM, ez, eA, eB, eC, eD, eE, eF, aN, eG, bh, eH int32
	var eI, aO, eJ, bi, eK, eL, bj, bk, eM, eN, eO, eP, eQ, eR, aP, eS int32
	var eT, eU, eV, eW, l, n, o, p, eX, eY, eZ, e0, e1, e2, q, e3 int32
	var e4, e5 int32
	_ = dv
	x = 0
	bl = m.G1
	if bl == 2 {
		goto o
	}
	y = l0
	ac = l1
	ad = l2
	aQ = x
	ae = x
	af = x
p:
	bw = m.G1
	if bw == 2 {
		goto q
	}
	f = x
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	A = ac
	r = aQ
t:
	bF = m.G1
	aR = 0
	if base.B2i32(bF == aR)|base.B2i32(f == aR) != 0 {
		goto u
	}
	d = A
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	e = ae
	g = af
x:
	bK = m.G1
	if bK|g == 0 {
		goto y
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	L = d
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	N = L
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	a5 = N
E:
	S = a5
F:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	az = S
H:
	dI = m.G1
	if dI == 0 {
		goto I
	}
	V = az
e:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	aJ = V
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bq
	ac = bv
	ad = br
	aQ = bs
	ae = bt
	af = bu
	goto p
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = p
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 24
	m.StepsLeft = b
	return 0
q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto r
s:
	bE = m.G0
	z = bE - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ac
	A = z + 12
	r = z
	goto t
u:
	m.StepsLeft = b - 1
	bG = Fn10050(m, A)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		l = A
		n = ae
		o = af
		p = 0
		goto a
	}
	d = bG
	goto v
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = bJ
	g = base.B2i32(d == 0)
	goto x
y:
	if base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) != 0 {
		S = d
		goto F
	}
	V = d
	goto e
z:
	B = 0
	bM = m.G1
	if bM == 2 {
		goto O
	}
	ag = e
	aS = B
	ah = B
	ai = B
P:
	bV = m.G1
	if bV == 2 {
		goto Q
	}
	D = B
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	F = ag
	k = aS
T:
	b4 = m.G1
	aT = 0
	if base.B2i32(b4 == aT)|base.B2i32(D == aT) != 0 {
		goto U
	}
	G = ai
V:
	b7 = m.G1
	if b7 == 0 {
		goto W
	}
	H = F
	I = ah
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(D == 1) != 0 {
		goto Y
	}
	J = H
Z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(D == 2) != 0 {
		goto aa
	}
	aW = J
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	cp = m.G1
	if cp == aY {
		l = d
		n = e
		o = g
		p = aY
		goto a
	}
	L = aX
	goto A
O:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	bS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ag = bR
	aS = bU
	ah = bS
	ai = bT
	goto P
c:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = am
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = al
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aX = 0
	goto f
Q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	D = b1
	goto R
S:
	b3 = m.G0
	E = b3 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ag
	F = E + 12
	k = E
	goto T
U:
	m.StepsLeft = b - 1
	b5 = Fn9655(m, F)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aj = F
		ak = ah
		al = ai
		am = 0
		goto c
	}
	G = b5
	goto V
W:
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	H = aU
	I = b8
	goto X
Y:
	m.StepsLeft = b - 1
	ca = Fn4625(m, H)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cb = m.G1
	if cb == aV {
		aj = H
		ak = I
		al = G
		am = aV
		goto c
	}
	J = ca
	goto Z
aa:
	m.StepsLeft = b - 1
	cd = Fn10020(m, G, I, J, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aj = J
		ak = I
		al = G
		am = 2
		goto c
	}
	aW = cd
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.G0 = k + 16
	aX = base.B2i32(aW == 2)
	goto f
B:
	cr = base.B2i32(L == 0)
	if L == 0 {
		V = cr
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	N = cs
	goto C
D:
	an = 0
	cu = m.G1
	if cu == 2 {
		goto ad
	}
	ap = N
	aZ = an
	aq = an
ae:
	cC = m.G1
	if cC == 2 {
		goto af
	}
	s = an
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	O = ap
	ar = aZ
ai:
	cL = m.G1
	a0 = 0
	if base.B2i32(cL == a0)|base.B2i32(s == a0) != 0 {
		goto aj
	}
	u = O
ak:
	cO = m.G1
	if cO != 0 {
		goto al
	}
	v = base.B2i32(u&1 == 0)
am:
	cP = m.G1
	if cP == 0 {
		goto an
	}
	at = u
ao:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(s == 1) != 0 {
		goto ap
	}
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	h = at
as:
	cT = m.G1
	if cT == 0 {
		goto at
	}
au:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(s == 2) != 0 {
		goto av
	}
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	w = h
g:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 3) != 0 {
		goto ay
	}
	a3 = w
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	db = m.G1
	if db == 1 {
		l = N
		n = e
		o = g
		p = 2
		goto a
	}
	a5 = a4
	goto E
ad:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	cA = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = cz
	aZ = cB
	aq = cA
	goto ae
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = R
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(au))) = P
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = Q
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	a4 = 0
	goto h
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	s = cI
	goto ag
ah:
	cK = m.G0
	t = cK - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	O = t + 8 | 1
	ar = t
	goto ai
aj:
	a1 = 0
	m.StepsLeft = b - 1
	cM = Fn9532(m, 28484744, O, a1)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		P = O
		Q = aq
		R = a1
		goto b
	}
	u = cM
	goto ak
al:
	v = aq
	goto am
an:
	if v != 0 {
		h = u
		goto as
	}
	as = *(*int32)(unsafe.Add(a, uint32(u&-2)))
	if as&255 == 14 {
		w = as
		goto g
	}
	at = as
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5129(m, 25237308, 0)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cR = m.G1
	if cR == a2 {
		P = at
		Q = v
		R = a2
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if h == 0 {
		goto i
	}
	if h&2 != 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU&31 == 20 {
		w = h
		goto g
	}
i:
	goto au
av:
	m.StepsLeft = b - 1
	Fn5129(m, 25237308, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		P = h
		Q = v
		R = 2
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	cZ = Fn10017(m, w)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		P = w
		Q = v
		R = 3
		goto b
	}
	a3 = cZ
	goto az
aA:
	m.G0 = ar + 16
	a4 = a3
	goto h
G:
	dd = m.G1
	if dd == 2 {
		goto aB
	}
	T = y
	aw = S
	U = ad
aC:
	dl = m.G1
	if dl == 2 {
		goto aD
	}
	ax = 0
aE:
	ds = m.G1
	a6 = 0
	if base.B2i32(ds == a6)|base.B2i32(ax == a6) != 0 {
		goto aF
	}
aG:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ax == 1) != 0 {
		goto aH
	}
aI:
	dx = m.G1
	if dx == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dH = m.G1
	if dH == 1 {
		l = S
		n = e
		o = g
		p = 3
		goto a
	}
	az = a9
	goto H
aB:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(av)))
	dj = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(av)+8))
	T = di
	aw = dj
	U = dk
	goto aC
k:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = a8
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = U
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	a9 = 0
	goto j
aD:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ax = dr
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn10739(m, T)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		a8 = 0
		goto k
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	dv = Fn10743(m, T, aw, U)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dw = m.G1
	if dw == a7 {
		a8 = a7
		goto k
	}
	goto aI
aJ:
	a9 = U
	goto j
I:
	m.G0 = r + 16
	m.StepsLeft = b
	return az
J:
	ba = 0
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	W = 27770880
	i = 50
	bb = ba
aL:
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	X = ba
aN:
	dZ = m.G1
	if dZ == 0 {
		goto aO
	}
	c = bb
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	aC = W
aR:
	d2 = m.G1
	bd = 0
	if base.B2i32(d2 == bd)|base.B2i32(X == bd) != 0 {
		goto aS
	}
aT:
	d4 = m.G1
	if d4 == 0 {
		goto aU
	}
	Y = aC
l:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	Z = Y
aW:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(X == 1) != 0 {
		goto aX
	}
	aD = Z
aY:
	eb = m.G1
	if eb == 0 {
		goto aZ
	}
	aa = aD
	aE = i
a0:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(X == 2) != 0 {
		goto a1
	}
	bf = aa
a2:
	ef = m.G1
	if ef == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ep = m.G1
	if ep == 1 {
		l = V
		n = e
		o = g
		p = 4
		goto a
	}
	aJ = bg
	goto K
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	W = dP
	i = dR
	bb = dQ
	goto aL
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aH
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = c
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 12
	bg = 0
	goto m
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	X = dY
	goto aN
aO:
	d0 = m.G0
	aB = d0 - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 1610612736
	c = aB
	goto aP
aQ:
	if W != 0 {
		Y = W
		goto l
	}
	bc = 25404899
	if i == 0 {
		Y = bc
		goto l
	}
	aC = bc
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		aF = aC
		aG = i
		aH = 0
		goto d
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	d6 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d6
	d7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(d7)
	Z = c + 4
	goto aW
aX:
	m.StepsLeft = b - 1
	d9 = Fn9558(m, Z)
	a = m.M
	b = m.StepsLeft
	be = 1
	ea = m.G1
	if ea == be {
		aF = Z
		aG = i
		aH = be
		goto d
	}
	aD = d9
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aa = c + 4
	aE = c + 30
	goto a0
a1:
	m.StepsLeft = b - 1
	ed = Fn9532(m, 28519984, aa, aE)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aF = aa
		aG = aE
		aH = 2
		goto d
	}
	bf = ed
	goto a2
a3:
	m.G0 = c + 32
	bg = bf
	goto m
L:
	er = m.G1
	if er == 2 {
		goto a4
	}
	ab = aJ
	aL = y
	aM = e
a5:
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	aN = 0
a7:
	eG = m.G1
	bh = 0
	if base.B2i32(eG == bh)|base.B2i32(aN == bh) != 0 {
		goto a8
	}
	aO = ab
a9:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aN == 1) != 0 {
		goto ba
	}
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
bd:
	eV = m.G1
	if eV == 1 {
		l = aJ
		n = e
		o = g
		p = 5
		goto a
	}
	goto M
a4:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	ex = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ab = ew
	aL = ex
	aM = ey
	goto a5
n:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bk
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aM
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	goto bd
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aN = eF
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn5157(m, ab, aL, aM)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bj = ab
		bk = 0
		goto n
	}
	aO = eH
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5273(m, aO)
	a = m.M
	b = m.StepsLeft
	bi = 1
	eK = m.G1
	if eK == bi {
		bj = aO
		bk = bi
		goto n
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, j, k int32
	var l, o, p, q, K, ay, az, aA, aB, aC, aD, aE, x, aF, r, aG int32
	var L, N, y, aH, O, g, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, c, n, z, s, A, P, Q, R, B, aW, aX int32
	var aY, aZ, a0, a1, a2, C, a3, a4, S, a5, a6, a7, T, U, a8, a9 int32
	var t, u, D, E, ba, V, bb, bc, W, bd, X, be, bf, Y, bg, bh int32
	var bi, v, F, G, H, bj, bk, Z, bl, aa, bm, ab, ac, ad, ae, af int32
	var bn, bo, bp, bq, br, bs, f, bt, bu, bv, bw, I, bx, by, w, bz int32
	var bA, ag, bB, b, bC, ah, ai, bD, bE, aj, ak, bF, bG, bH, bI, bJ int32
	var bK, i, bL, bM, bN int32
	var al, bO, bP, bQ, bR, bS, bT, bU, bV int64
	J = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	j = l0
	k = l1
	l = l2
	o = l3
	p = l4
	q = l5
	K = J
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	x = J
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	r = base.B2i32(k == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	y = r
l:
	aH = m.G1
	O = 0
	if base.B2i32(aH == O)|base.B2i32(x == O) != 0 {
		goto m
	}
n:
	I = y
a:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	w = I
p:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(x == 1) != 0 {
		goto q
	}
	b = w
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+24))
	j = ar
	k = as
	l = at
	o = au
	p = av
	q = aw
	K = ax
	goto f
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ak
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = d
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto h
i:
	r = K
	goto j
k:
	if r != 0 {
		I = r
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = base.B2i32(L&32512 != 20224)
	if L&32512 != 20224 {
		I = N
		goto a
	}
	y = N
	goto l
m:
	g = 0
	aI = m.G1
	if aI == 2 {
		goto t
	}
	c = j
	n = g
	z = 25235883
	s = g
	A = g
	P = g
	Q = g
	R = g
	B = g
u:
	aW = m.G1
	if aW == 2 {
		goto v
	}
	C = g
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	t = n
	u = P
	D = Q
	E = R
y:
	ba = m.G1
	V = 0
	if base.B2i32(ba == V)|base.B2i32(C == V) != 0 {
		goto z
	}
	W = t
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	v = c
	F = W
	G = A
	H = B
C:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
	aa = v
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
c:
	bw = m.G1
	if bw == 1 {
		aj = y
		ak = 0
		goto b
	}
	goto n
t:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aN
	n = aV
	z = aO
	s = aP
	A = aQ
	P = aR
	Q = aS
	R = aT
	B = aU
	goto u
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 36
	goto c
v:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	C = a2
	goto w
x:
	a4 = m.G0
	S = a4 - 16
	m.G0 = S
	if n != 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	T = a6 - a7
	U = c + 144
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = a9
	u = S
	D = T
	E = a8
	goto y
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	T = a5
	U = n + 8
	goto H
z:
	m.StepsLeft = d - 1
	bb = Fn6355(m, t)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ab = c
		ac = t
		ad = A
		ae = B
		af = 0
		goto d
	}
	W = bb
	goto A
B:
	X = c + 240
	be = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bf = be | 4096
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	Y = c + 260
	bg = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+156)))
	v = bi
	F = Y
	G = bg
	H = bh
	goto C
D:
	m.StepsLeft = d - 1
	bk = Fn5098(m, G, H, E, D, v, z, s)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bl = m.G1
	if bl == Z {
		ab = v
		ac = F
		ad = G
		ae = H
		af = Z
		goto d
	}
	aa = bk
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	m.G0 = u + 16
	goto c
o:
	by = *(*int32)(unsafe.Add(a, uint32(j+204)))
	w = by
	goto p
q:
	m.StepsLeft = d - 1
	bA = Fn7443(m, w, 47, 76, 4)
	a = m.M
	d = m.StepsLeft
	ag = 1
	bB = m.G1
	if bB == ag {
		aj = w
		ak = ag
		goto b
	}
	b = bA
	goto r
s:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = al
	*(*int64)(unsafe.Add(a, uint32(b+12))) = al
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 12032
	bO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bP
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	ah = j + 208
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD&32767 | bE<<15
	bQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = bV
	m.StepsLeft = d
	return b
}
func Fn8127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, h, i, j int32
	var k, J, K, ak, al, am, an, ao, ap, aq, n, ar, as, L, l, c int32
	var at, o, au, d, av, aw, ax, ay, az, aA, N, aB, aC, t, aD, O int32
	var aE, u, aF, P, v, p, aG, Q, aH, aI, aJ, aK, aL, w, aM, aN int32
	var aO, x, y, z, aP, aQ, aR, aS, aT, aU, aV, R, aW, q, aX, S int32
	var aY, aZ, T, a0, a1, a2, a3, a4, a5, a6, A, a7, a8, a9, U, ba int32
	var f, bb, bc, B, bd, be, V, C, bf, bg, r, bh, W, bi, bj, X int32
	var Y, bk, bl, D, E, bm, bn, bo, F, G, H, I, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	k = l3
	J = s
	K = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	n = s
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	l = J
	c = K
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	p = l
k:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(n == Q) != 0 {
		goto l
	}
	f = p
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	C = f
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	r = h
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	X = r
	Y = C
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	D = X
	E = i
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ae
	i = aj
	j = af
	k = ag
	J = ah
	K = ai
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = I
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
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
	n = aq
	goto g
h:
	as = m.G0
	L = as - 32
	m.G0 = L
	l = base.B2i32(uint32(j-65536) <= 4294901758)
	c = L
	goto i
j:
	if l != 0 {
		C = l
		goto o
	}
	if uint32(k-65536) <= 4294901758 {
		X = h
		Y = l
		goto u
	}
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	au = *(*int32)(unsafe.Add(a, uint32(o+8)))
	d = au
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay&2147418113 == 1717960705 {
		goto D
	}
	N = d + 28
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(N) < uint32(aB+aC<<2) {
		d = N
		goto A
	}
	v = 0
b:
	p = v
	goto k
E:
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aD&2 == 0 {
		goto F
	}
	P = t
G:
	v = P
	goto b
B:
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aw != 0 {
		goto E
	}
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+4)))
	v = aA
	goto b
F:
	O = t
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O-4)))
	u = aE & -4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF&2 == 0 {
		O = u
		goto H
	}
	P = u
	goto G
l:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	x = 4
	y = p
	z = 20
J:
	aP = m.G1
	if aP == 2 {
		goto K
	}
	R = 0
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	q = x
N:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(R == S) != 0 {
		goto O
	}
	T = q
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		F = h
		G = i
		H = p
		I = 0
		goto a
	}
	f = U
	goto m
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = aM
	y = aN
	z = aO
	goto J
R:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	U = 0
	goto c
K:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto L
M:
	q = x<<12 | 0 | 26
	goto N
O:
	m.StepsLeft = b - 1
	aY = Fn5665(m, y, q, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto R
	}
	T = aY
	goto P
Q:
	U = T
	goto c
n:
	bc = m.G0
	B = bc - 16
	m.G0 = B
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	if bd == 0 {
		goto S
	}
T:
	m.G0 = B + 16
	V = 16
	*(*int32)(unsafe.Add(a, uint32(f+V))) = j&65535 | k<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int32)(unsafe.Add(a, uint32(f+8))) = h
	m.G0 = c + 32
	m.StepsLeft = b
	return f
S:
	m.StepsLeft = b - 1
	be = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = be
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	r = bg
	goto q
r:
	m.StepsLeft = b - 1
	Fn5099(m, r, 25297685, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bi = m.G1
	if bi == W {
		F = r
		G = i
		H = C
		I = W
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	D = bl
	E = c + 16
	goto w
x:
	m.StepsLeft = b - 1
	Fn5099(m, D, 25297644, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		F = D
		G = E
		H = Y
		I = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, U, V, W, X, Y, l, Z, aa, ab, ac, ad, c, d, J, A int32
	var n, ae, af, ag, ah, ai, aj, ak, e, al, am, s, an, K, ao, ap int32
	var L, t, u, aq, v, N, w, B, ar, O, as, C, D, at, P, o int32
	var x, au, Q, y, f, av, R, p, g, aw, S, ax, ay, az, aA, aB int32
	var aC, E, T, z, F, aD, aE, G, H, I, aF, aG, h, i, j, k int32
	var aH, aI, aJ, aK, aL, aM, q, aN, aO, aP int32
	r = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	d = l1
	J = r
	A = r
	n = r
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = r
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	s = J
j:
	an = m.G1
	K = 0
	if base.B2i32(an == K)|base.B2i32(e == K) != 0 {
		goto k
	}
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	t = s
	u = A
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	w = t
	B = u
p:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	C = w
	D = B
b:
	at = m.G1
	if at == 0 {
		goto s
	}
	o = C
	x = D
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	y = x
	f = n
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	p = o
	g = y
x:
	aw = m.G1
	if g != 0 {
		goto y
	}
	S = 1
z:
	if S != 0 {
		goto A
	}
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	T = p
D:
	z = T
	F = g
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	G = z
	H = F
	I = f
c:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
d:
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = Z
	d = aa
	J = ab
	A = ac
	n = ad
	goto f
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = k
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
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
	e = ak
	goto h
i:
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	s = am
	goto j
k:
	m.StepsLeft = b - 1
	Fn5734(m, c, s)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = s
		i = A
		j = n
		k = 0
		goto a
	}
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(d+240)))
	t = L
	u = base.B2i32(L == 0)
	goto n
o:
	if u != 0 {
		C = t
		D = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(t+12)))
	N = base.B2i32(v == 0)
	if v == 0 {
		C = v
		D = N
		goto b
	}
	w = v
	B = N
	goto p
q:
	m.StepsLeft = b - 1
	Fn5734(m, c, w)
	a = m.M
	b = m.StepsLeft
	O = 1
	as = m.G1
	if as == O {
		h = w
		i = B
		j = n
		k = O
		goto a
	}
	goto r
s:
	P = *(*int32)(unsafe.Add(a, uint32(d+24)))
	o = P
	x = base.B2i32(P == 0)
	goto t
u:
	if x != 0 {
		G = o
		H = x
		I = n
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+24)))
	y = Q
	f = base.B2i32(Q == 0)
	goto v
w:
	if f != 0 {
		z = o
		F = y
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(y+12)))
	p = R
	g = base.B2i32(R == 0)
	goto x
y:
	S = aw
	goto z
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
J:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	aB = m.G1
	if aB == 0 {
		goto M
	}
	goto B
I:
	m.StepsLeft = b - 1
	Fn5734(m, c, p)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		h = p
		i = g
		j = f
		k = 2
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn11243(m, c, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = p
		i = g
		j = f
		k = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return
C:
	E = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if E == 0 {
		G = E
		H = g
		I = f
		goto c
	}
	T = E
	goto D
F:
	m.StepsLeft = b - 1
	Fn11241(m, c, z)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = z
		i = F
		j = f
		k = 4
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn11243(m, c, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		h = G
		i = H
		j = I
		k = 5
		goto a
	}
	goto d
	goto d
}
func Fn8532(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, d, aw, ax, ay int32
	var az, by, bz, bA, bB, bC, bD, bE, h, bF, bG, L, aA, x, aB, N int32
	var O, y, aC, aD, aE, aF, aG, P, aH, aI, Q, aJ, aK, R, aL, aM int32
	var bH, S, z, k, T, l, bI, aN, bJ, aO, bK, bL, e, bM, bN, bO int32
	var aP, bP, aQ, n, A, bQ, U, bR, bS, bT, bU, bV, V, bW, bX, bY int32
	var c, aR, aS, bZ, b0, b1, b2, b3, b4, b5, B, b6, b7, aT, C, o int32
	var b8, D, b9, W, ca, aU, cb, X, Y, cc, aV, cd, ce, E, cf, F int32
	var cg, ch, aW, ci, aX, G, Z, cj, aa, aY, ck, cl, ab, cm, cn, co int32
	var ac, ad, ae, cp, cq, cr, cs, ct, cu, af, cv, cw, cx, aZ, a0, cy int32
	var H, cz, cA, cB, I, cC, a1, cD, p, J, cE, a2, cF, a3, ag, cG int32
	var cH, cI, cJ, cK, ah, cL, cM, cN, f, ai, aj, cO, cP, cQ, cR, cS int32
	var cT, cU, ak, cV, a4, cW, cX, g, cY, al, cZ, am, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, K, bd, c0, an, c1, c2, be, c3, c4, bf, bg, bh int32
	var bi, c5, c6, c7, c8, c9, da, ao, db, dc, dd, bj, de, ap, df, aq int32
	var dg, dh, di, dj, dk, dl, ar, dm, dn, do, as, q, at, dp, dq, dr int32
	var ds, dt, du, dv, bk, dw, bl, au, dx, bm, dy, dz, dA, dB, dC, dD int32
	var dE, dF, av, dG, dH, dI, dJ, dK, dL, r, s, t, u, v, dM, dN int32
	var dO, dP, dQ, dR, w, dS, dT, dU int32
	var bn int64
	i = 0
	bo = m.G1
	if bo == 2 {
		goto k
	}
	d = l0
	aw = i
	ax = i
	ay = i
	az = i
l:
	by = m.G1
	if by == 2 {
		goto m
	}
	h = i
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	z = aw
	k = ax
	T = ay
	l = az
p:
	bI = m.G1
	if z != 0 {
		goto q
	}
	aN = 1
r:
	if aN != 0 {
		goto s
	}
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bt
	aw = bx
	ax = bu
	ay = bv
	az = bw
	goto l
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = v
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 20
	m.StepsLeft = b
	return 0
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	h = bE
	goto n
o:
	bG = m.G0
	L = bG - 16
	m.G0 = L
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aB = L + 12
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O <= N {
		S = N
		goto d
	}
	if 174 < uint32(x) {
		goto v
	}
	y = x
w:
	aC = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	aD = 2
	aE = aC + O<<(uint(aD)%32)
	aF = 1
	aG = O - aF
	P = y & aG
	aH = *(*int32)(unsafe.Add(a, uint32(aE+P<<(uint(aD)%32))))
	if y != int32(uint32(aH)>>(uint(aF)%32)) {
		goto x
	}
	aM = P
y:
	bH = *(*int32)(unsafe.Add(a, uint32(aC+aM<<2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	S = 1
d:
	z = S
	k = L
	T = x
	l = aB
	goto p
v:
	y = int32(uint32(x) >> 4)
	goto w
x:
	aI = P
	Q = 1
	aJ = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ&1 == 0 {
		S = N
		goto d
	}
	aK = 1
	R = (aI + Q) & aG
	aL = *(*int32)(unsafe.Add(a, uint32(aE+R<<2)))
	if y != int32(uint32(aL)>>(uint(aK)%32)) {
		aI = R
		Q = Q + aK
		aJ = aL
		goto z
	}
	aM = R
	goto y
q:
	aN = bI
	goto r
s:
	bJ = m.G1
	aO = 0
	if base.B2i32(bJ == aO)|base.B2i32(h == aO) != 0 {
		goto A
	}
	e = T
B:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	n = d
	A = z
D:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	H = A
F:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	I = H
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	p = n
	J = l
J:
	cE = m.G1
	if p != 0 {
		goto K
	}
	a2 = 1
L:
	if a2 != 0 {
		goto M
	}
	aq = p
N:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	goto t
A:
	m.StepsLeft = b - 1
	bK = Fn11114(m, 2)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = d
		s = z
		t = T
		u = l
		v = 0
		goto a
	}
	e = bK
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	bN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if aP != 0 {
		goto Q
	}
	aQ = 0
R:
	n = aQ
	A = bN
	goto D
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	aQ = bP
	goto R
E:
	U = 0
	bR = m.G1
	if bR == 2 {
		goto S
	}
	c = A
	aR = U
	aS = U
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	B = U
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
	C = aR
	o = aS
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	D = C
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	Y = D
ab:
	cc = m.G1
	aV = 0
	if base.B2i32(cc == aV)|base.B2i32(B == aV) != 0 {
		goto ac
	}
	E = Y
ad:
	cf = m.G1
	if base.B2i32(cf == 0)&base.B2i32(E == 2) != 0 {
		aa = c
		aY = E
		goto ae
	}
	F = E
af:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(B == 1) != 0 {
		goto ag
	}
	aX = c
ah:
	G = aX
	Z = F
e:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	aa = G
	aY = Z
ae:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	ab = aa
ak:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(B == 2) != 0 {
		goto al
	}
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cy = m.G1
	if cy == a0 {
		r = n
		s = A
		t = e
		u = l
		v = a0
		goto a
	}
	H = aZ
	goto F
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	bX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = bW
	aR = bY
	aS = bX
	goto T
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ae
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aZ = 0
	goto f
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	B = b5
	goto V
W:
	b7 = m.G0
	aT = b7 - 16
	m.G0 = aT
	C = base.B2i32(c&255 == 14)
	o = aT
	goto X
Y:
	if C != 0 {
		G = c
		Z = C
		goto e
	}
	D = base.B2i32(c == 0)
	goto Z
aa:
	if D != 0 {
		X = D
		goto c
	}
	W = c & 3
	if W != 0 {
		X = W
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 == 20 {
		G = c
		Z = W
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = base.B2i32(aU&31 != 5)
	if aU&31 != 5 {
		X = cb
		goto c
	}
	F = c
	goto af
c:
	Y = X
	goto ab
ac:
	m.StepsLeft = b - 1
	cd = Fn7702(m, c, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ac = c
		ad = Y
		ae = 0
		goto b
	}
	E = cd
	goto ad
ag:
	m.StepsLeft = b - 1
	ch = Fn10034(m, F)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ci = m.G1
	if ci == aW {
		ac = c
		ad = F
		ae = aW
		goto b
	}
	aX = ch
	goto ah
ai:
	m.G0 = o + 16
	aZ = G
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	cl = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25250964, o)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ac = ab
		ad = aY
		ae = 2
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	cA = Fn10017(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		r = n
		s = H
		t = e
		u = l
		v = 2
		goto a
	}
	I = cA
	goto H
I:
	a1 = n + 292
	cD = *(*int32)(unsafe.Add(a, uint32(a1)))
	p = cD
	J = a1
	goto J
K:
	a2 = cE
	goto L
M:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 3) != 0 {
		goto ao
	}
	ap = p
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	aq = ap
	goto N
ao:
	a3 = 2
	ag = 0
	cG = m.G1
	if cG == a3 {
		goto as
	}
	f = a3
	ai = ag
	aj = ag
at:
	cO = m.G1
	if cO == 2 {
		goto au
	}
	ak = ag
av:
	cV = m.G1
	a4 = 0
	if base.B2i32(cV == a4)|base.B2i32(ak == a4) != 0 {
		goto aw
	}
	g = aj
ax:
	cY = m.G1
	if cY == 0 {
		goto ay
	}
	al = ai
az:
	cZ = m.G1
	if cZ == 0 {
		goto aA
	}
	K = f
	bd = al
aB:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ak == 1) != 0 {
		goto aC
	}
	be = K
aD:
	c3 = m.G1
	if c3 == 0 {
		goto aE
	}
g:
	c4 = m.G1
	if c4 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	de = m.G1
	if de == 1 {
		r = p
		s = I
		t = e
		u = J
		v = 3
		goto a
	}
	ap = bj
	goto ap
as:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = cL
	ai = cN
	aj = cM
	goto at
i:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bi
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bh
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bj = 0
	goto h
au:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ak = cU
	goto av
aw:
	m.StepsLeft = b - 1
	cW = Fn5838(m, 16)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bf = f
		bg = ai
		bh = aj
		bi = 0
		goto i
	}
	g = cW
	goto ax
ay:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(g))) = bn
	al = base.B2i32(f <= 0)
	goto az
aA:
	if al != 0 {
		goto g
	}
	am = 2
	a5 = 3
	a6 = int32(uint32(f) >> (uint(a5) % 32))
	a7 = a6 | int32(uint32(int32(uint32(f)>>(uint(am)%32))|f|a6)>>(uint(am)%32))
	a8 = 4
	a9 = a7 | int32(uint32(a7)>>(uint(a8)%32))
	ba = a9 | int32(uint32(a9)>>8)
	bb = int32(uint32(ba) >> 16)
	bc = (ba|bb)<<(uint(am)%32) + a8
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	K = bc << (uint(a5) % 32)
	bd = bb
	goto aB
aC:
	an = 1
	m.StepsLeft = b - 1
	c1 = Fn5677(m, an, K)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == an {
		bf = K
		bg = bd
		bh = g
		bi = an
		goto i
	}
	be = c1
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = be
	goto g
aF:
	bj = g
	goto h
aq:
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	goto ar
O:
	dh = m.G1
	if dh == 2 {
		goto aG
	}
	as = aq
	q = I
	at = e
aH:
	dp = m.G1
	if dp == 2 {
		goto aI
	}
	bk = 0
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
	au = q
aL:
	dx = m.G1
	bm = 0
	if base.B2i32(dx == bm)|base.B2i32(bk == bm) != 0 {
		goto aM
	}
aN:
	dz = m.G1
	if dz == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		r = aq
		s = I
		t = e
		u = J
		v = 4
		goto a
	}
	goto P
aG:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = dm
	q = dn
	at = do
	goto aH
aO:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	goto j
aI:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bk = dv
	goto aJ
aK:
	if 174 < uint32(q) {
		goto aP
	}
	bl = q
aQ:
	au = bl
	goto aL
aP:
	bl = int32(uint32(q) >> 4)
	goto aQ
aM:
	m.StepsLeft = b - 1
	Fn10071(m, as, au, at)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aO
	}
	goto aN
u:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.G0 = k + 16
	m.StepsLeft = b
	return dL
}
func Fn8567(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, t, u, O int32
	var P, v, w, au, av, aw, ax, ay, az, aA, x, aB, aC, g, aD, j int32
	var k, l, n, aE, Q, aF, aG, aH, aI, aJ, y, aK, aL, aM, o, z int32
	var A, aN, aO, aP, aQ, aR, aS, aT, aU, R, aV, aW, S, aX, aY, aZ int32
	var a0, a1, a2, a3, B, a4, a5, a6, T, a7, C, a8, D, a9, E, U int32
	var V, F, h, ba, W, c, X, Y, Z, bb, G, aa, ab, H, bc, i int32
	var p, q, I, bd, J, K, r, s, be, ac, bf, bg, L, N, bh, bi int32
	var bj, bk, ad, ae, af, ag, ah, ai, bl, bm, bn, bo, bp, bq, e, br int32
	var bs, bt int32
	f = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	t = l0
	u = l1
	O = f
	P = f
	v = f
	w = f
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	x = f
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	j = t
	k = u
	l = O
	n = P
j:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(x == Q) != 0 {
		goto k
	}
	C = j
l:
	a8 = m.G1
	if a8 != 0 {
		goto m
	}
	D = base.B2i32(C == 0)
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	V = D
	F = k
	h = v
p:
	ba = m.G1
	if F != 0 {
		goto q
	}
	W = 1
r:
	if W != 0 {
		goto s
	}
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
a:
	bk = m.G1
	if bk == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = ao
	u = at
	O = ap
	P = aq
	v = ar
	w = as
	goto f
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ai
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	m.StepsLeft = b
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	x = aA
	goto h
i:
	aC = m.G0
	g = aC - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	aD = *(*int32)(unsafe.Add(a, uint32(t+84)))
	j = aD
	k = g + 12
	l = g + 8
	n = g
	goto j
k:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	o = j
	z = k
	A = l
y:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto z
	}
	R = 0
A:
	if base.B2i32(aN == 0)|base.B2i32(R == 0) != 0 {
		goto B
	}
	S = o
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		ad = j
		ae = k
		af = l
		ag = v
		ah = w
		ai = 0
		goto b
	}
	C = T
	goto l
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	o = aK
	z = aL
	A = aM
	goto y
E:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	T = 0
	goto c
z:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	R = aU
	goto A
B:
	m.StepsLeft = b - 1
	aV = Fn9478(m, o, z, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto E
	}
	S = aV
	goto C
D:
	T = S
	goto c
m:
	D = C
	goto n
o:
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	V = U
	F = base.B2i32(U == E)
	h = E
	goto p
q:
	W = ba
	goto r
s:
	c = V
	X = F
	Y = l
	Z = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto G
	}
	i = c
	p = X
	q = Y
	I = Z
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	r = q
	s = I
J:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(x == 1) != 0 {
		goto K
	}
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
N:
	L = r
	N = s
d:
	bh = m.G1
	if bh == 0 {
		goto O
	}
P:
	goto t
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = 4
	ab = c + aa
	H = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(G+aa))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	i = G
	p = c
	q = base.B2i32(bc != 1)
	I = H
	goto H
I:
	if q != 0 {
		L = q
		N = I
		goto d
	}
	J = p - 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		L = J
		N = K
		goto d
	}
	r = J
	s = K
	goto J
K:
	m.StepsLeft = b - 1
	Fn8392(m, s)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bf = m.G1
	if bf == ac {
		ad = i
		ae = p
		af = r
		ag = h
		ah = s
		ai = ac
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn5863(m, p-12, 24)
	a = m.M
	b = m.StepsLeft
	bi = base.B2i32(i != h)
	if i != h {
		c = i
		X = bi
		Y = L
		Z = N
		goto F
	}
	goto P
u:
	m.StepsLeft = b - 1
	Fn5863(m, h, 12)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	m.G0 = n + 16
	goto w
}
func Fn8733(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aw, ax, ay, az, aA, ab, aB, aC, c, ac, aD, aE, aF, aG, aH int32
	var aI, aJ, e, aK, r, aL, aM, ad, ae, P, af, aN, aO, s, aP, ag int32
	var aQ, aR, t, aS, Q, ah, R, aT, f, aU, aV, j, aW, aX, aY, aZ int32
	var a0, g, a1, a2, a3, a4, a5, a6, S, h, u, ai, v, w, a7, a8 int32
	var a9, ba, bb, bc, bd, k, be, bf, x, y, d, bg, aj, bh, bi, ak int32
	var bj, bk, z, bl, al, bm, bn, T, am, bo, bp, an, ao, bq, A, B int32
	var C, br, bs, bt, l, bu, U, bv, bw, D, bx, by, bz, E, bA, ap int32
	var F, G, H, I, J, bB, bC, bD, bE, bF, bG, i, bH, bI, bJ, aq int32
	var ar, bK, V, bL, K, bM, as, bN, bO, at, L, W, bP, n, X, bQ int32
	var bR, N, bS, bT, bU, au, Y, Z, bV, bW, aa, bX, bY, bZ, o, p int32
	var q, b0, b1, b2, b3, b4, b5, av, b6, b7, b8 int32
	O = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	ac = O
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	e = O
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	r = c & 1
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	P = r
	af = O
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	s = P
q:
	aP = m.G1
	ag = 0
	if base.B2i32(aP == ag)|base.B2i32(e == ag) != 0 {
		goto r
	}
	t = s
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	ah = t
u:
	R = ah
v:
	aT = m.G1
	if aT != 0 {
		goto w
	}
	f = R&31 - 5
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
z:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	V = c
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	K = V
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	at = K
F:
	L = at
	W = f
c:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	n = L
	X = W
d:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	N = X
I:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	au = n
K:
	Y = au
	Z = N
e:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	aa = Y
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c = aB
	ac = aC
	goto i
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(av))) = o
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = p
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	e = aJ
	goto k
l:
	r = ac
	goto m
n:
	if r != 0 {
		L = c
		W = r
		goto c
	}
	aM = base.B2i32(c == 0)
	if c == 0 {
		n = c
		X = aM
		goto d
	}
	ad = c & 2
	if ad != 0 {
		n = c
		X = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	P = ae
	af = base.B2i32(ae&31 == 10)
	goto o
p:
	if af != 0 {
		R = P
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, _consts[63]))
	s = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = Fn7675(m, c, s)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		o = c
		p = s
		q = 0
		goto a
	}
	t = aQ
	goto s
t:
	if t == 0 {
		Y = c
		Z = t
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 10 {
		Y = c
		Z = Q
		goto e
	}
	ah = Q
	goto u
w:
	f = R
	goto x
y:
	switch f {
	case 0:
	default:
		K = c
		goto D
	case 5:
		L = c
		W = f
		goto c
	}
	goto z
A:
	j = 0
	aW = m.G1
	if aW == 2 {
		goto Q
	}
	S = c
	h = 10
	u = j
	ai = j
	v = j
	w = j
R:
	a7 = m.G1
	if a7 == 2 {
		goto S
	}
	k = j
T:
	be = m.G1
	if be == 0 {
		goto U
	}
	y = S
	d = ai
V:
	bg = m.G1
	aj = 0
	if base.B2i32(bg == aj)|base.B2i32(k == aj) != 0 {
		goto W
	}
	ak = y
X:
	bj = m.G1
	if bj == 0 {
		goto Y
	}
	z = ak
Z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 1) != 0 {
		goto aa
	}
ab:
	bn = m.G1
	if bn == 0 {
		goto ac
	}
	A = z
	B = v
	C = w
ad:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto ae
	}
	l = A
af:
	bu = m.G1
	if bu != 0 {
		goto ag
	}
	U = base.B2i32(u == 0)
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
	D = l
aj:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 3) != 0 {
		goto ak
	}
al:
	bz = m.G1
	if bz == 0 {
		goto am
	}
	E = D
f:
	bA = m.G1
	if bA == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bK = m.G1
	if bK == ar {
		o = c
		p = f
		q = ar
		goto a
	}
	V = aq
	goto B
Q:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = a1
	h = a6
	u = a2
	ai = a3
	v = a4
	w = a5
	goto R
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = J
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 24
	aq = 0
	goto g
S:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	k = bd
	goto T
U:
	bf = m.G0
	x = bf - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	y = x + 12
	d = x
	goto V
W:
	m.StepsLeft = b - 1
	bh = Fn9649(m, y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		F = y
		G = h
		H = v
		I = w
		J = 0
		goto b
	}
	ak = bh
	goto X
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = bk
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn9654(m, z)
	a = m.M
	b = m.StepsLeft
	al = 1
	bm = m.G1
	if bm == al {
		F = z
		G = h
		H = v
		I = w
		J = al
		goto b
	}
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = T + 16
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if bo&32 != 0 {
		goto ao
	}
	an = am
ap:
	if u != 0 {
		goto aq
	}
	ao = d + 8
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(T+12)))
	A = bq
	B = an
	C = ao
	goto ad
ao:
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bp
	goto ap
aq:
	ao = 0
	goto ar
ae:
	m.StepsLeft = b - 1
	bs = Fn4270(m, B, A, C, 0, h, 7)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		F = A
		G = h
		H = B
		I = C
		J = 2
		goto b
	}
	l = bs
	goto af
ag:
	U = h
	goto ah
ai:
	if U != 0 {
		E = l
		goto f
	}
	if l != 2 {
		E = l
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = bw
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4277(m, D)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		F = D
		G = U
		H = B
		I = C
		J = 3
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = d + 16
	if E == 2 {
		goto as
	}
	ap = E
at:
	aq = ap
	goto g
as:
	ap = 1
	goto at
C:
	m.StepsLeft = b
	return V
E:
	as = 0
	m.StepsLeft = b - 1
	bN = Fn10915(m, K, 3489, as, as)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		o = K
		p = f
		q = 2
		goto a
	}
	at = bN
	goto F
G:
	m.StepsLeft = b
	return L
H:
	bR = *(*int32)(unsafe.Add(a, _consts[63]))
	N = bR
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn7675(m, n, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = n
		p = N
		q = 3
		goto a
	}
	au = bT
	goto K
L:
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn5099(m, aa, 25218661, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = aa
		p = Z
		q = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, au, l, h int32
	var c, E, F, G, v, av, aw, ax, ay, az, aA, aB, w, aC, aD, e int32
	var aE, aF, p, aG, q, aH, H, r, aI, x, i, I, J, K, L, y int32
	var N, O, P, z, Q, R, aJ, n, S, aK, aL, s, t, aM, T, aN int32
	var aO, j, aP, A, aQ, u, aR, U, aS, V, aT, B, aU, W, X, aV int32
	var Y, d, Z, aW, C, aX, aa, D, aY, aZ, a0, a1, a2, ab, ac, a3 int32
	var ad, ae, a4, af, ag, ah, ai, a5, a6, a7, a8, a9, ba, g, bb, bc int32
	var bd int32
	var o int64
	k = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	l = l0
	h = l1
	c = l2
	E = k
	F = k
	G = k
	v = k
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	w = k
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	e = E
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	s = F
	t = G
m:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(w == T) != 0 {
		goto n
	}
	j = s
o:
	aP = m.G1
	if aP != 0 {
		goto p
	}
	A = base.B2i32(0 <= j)
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	u = c
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	B = j
u:
	aU = m.G1
	if aU|B == 0 {
		ae = u
		goto v
	}
	W = u
	X = B
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	ab = W
	ac = X
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	ad = ab
B:
	ae = ad
v:
	a4 = m.G1
	if a4 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 28
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ao
	h = au
	c = ap
	E = aq
	F = ar
	G = as
	v = at
	goto g
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ai
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 28
	m.StepsLeft = b
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	w = aB
	goto i
j:
	m.StepsLeft = b - 1
	aD = Fn12768(m, 44)
	a = m.M
	b = m.StepsLeft
	e = aD
	goto k
l:
	if e == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = o
	*(*int64)(unsafe.Add(a, uint32(e+12))) = o
	*(*int64)(unsafe.Add(a, uint32(e+20))) = o
	*(*int64)(unsafe.Add(a, uint32(e+28))) = o
	*(*int64)(unsafe.Add(a, uint32(e+36))) = o
	if c&3 == 0 {
		i = c
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF == 0 {
		goto E
	}
	p = c + 1
	if p&3 == 0 {
		i = p
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aG == 0 {
		n = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		i = q
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH == 0 {
		n = q
		goto c
	}
	H = 3
	r = c + H
	if r&H == 0 {
		i = r
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI == 0 {
		n = r
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		n = x
		goto c
	}
	i = x
b:
	I = i - 5
	J = i - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	y = J + K
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = y
		goto F
	}
	P = L
	z = y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aJ != 0 {
		P = R
		z = z + Q
		goto G
	}
	n = R
c:
	S = n - c
H:
	aK = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	s = aL
	t = S + c
	goto m
D:
	ab = c
	ac = -5
	goto z
E:
	S = 0
	goto H
n:
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 27901888, c, t)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		af = c
		ag = s
		ah = v
		ai = 0
		goto d
	}
	j = aN
	goto o
p:
	A = v
	goto q
r:
	if A != 0 {
		u = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h+44))) = t
	*(*int32)(unsafe.Add(a, uint32(h+40))) = c
	W = c
	X = j
	goto w
t:
	U = 0
	m.StepsLeft = b - 1
	aS = Fn9101(m, e, j, U, U, h)
	a = m.M
	b = m.StepsLeft
	V = 1
	aT = m.G1
	if aT == V {
		af = u
		ag = j
		ah = A
		ai = V
		goto d
	}
	B = aS
	goto u
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y == 0 {
		goto e
	}
	d = Y
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(Z-8) {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn9066(m, aX)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		d = aa
		goto I
	}
e:
	goto y
a:
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9066(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12770(m, a1)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn9066(m, a0)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9066(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	D = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if D == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn12770(m, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, D)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	switch Z {
	case 0:
	case 1:
		goto O
	default:
		goto a
	case 4:
		goto L
	case 5:
		goto N
	case 6:
		goto M
	case 7:
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aW == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C == 0 {
		goto a
	}
	if C == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12770(m, C)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ad = ac
	goto B
C:
	m.StepsLeft = b
	return ae
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, S, T, az, aA int32
	var aB, bt, bu, bv, bw, bx, by, bz, g, bA, bB, aC, aD, bC, h, bD int32
	var d, bE, bF, bG, bH, aE, bI, bJ, U, bK, aF, bL, V, bM, bN, aG int32
	var i, bO, bP, aH, bQ, bR, aI, aJ, W, bS, bT, D, c, X, n, bU int32
	var aK, bV, bW, o, p, Y, bX, aL, Z, bY, aM, E, bZ, b0, b1, b2 int32
	var b3, F, b4, b5, b6, b7, e, aN, aO, aP, b8, b9, ca, cb, cc, cd int32
	var ce, aQ, cf, cg, aa, aR, q, ch, ci, ab, G, ac, ad, cj, aS, ck int32
	var cl, H, cm, aT, cn, co, ae, cp, cq, cr, cs, ct, cu, I, cv, cw int32
	var cx, aU, cy, J, cz, cA, aV, cB, cC, r, s, aW, cD, cE, t, cF int32
	var aX, cG, cH, cI, af, cJ, K, cK, ag, cL, cM, cN, cO, cP, j, cQ int32
	var cR, cS, cT, cU, cV, ah, ai, aj, ak, aY, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, a0, c3, c4, a1, al, am, c5, u, a2, an, a3, c6, ao, a4 int32
	var a5, ap, c7, v, c8, a6, aq, ar, c9, a7, a8, da, db, a9, dc, dd int32
	var de, df, dg, dh, di, k, dj, dk, dl, ba, dm, L, dn, N, do, dp int32
	var dq, dr, ds, O, dt, du, dv, dw, as, bb, bc, bd, dx, dy, dz, dA int32
	var dB, dC, dD, be, dE, dF, at, w, dG, f, dH, dI, dJ, dK, dL, dM int32
	var bf, dN, dO, au, dP, bg, dQ, av, dR, P, aw, ax, ay, dS, bh, bi int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, d4, d5, x, y int32
	var z, A, B, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	R = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	S = l0
	T = l1
	az = l2
	aA = R
	aB = R
p:
	bt = m.G1
	if bt == 2 {
		goto q
	}
	g = R
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	c = az
	X = aA
	n = aB
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = S
	p = T
	Y = X
v:
	bX = m.G1
	if o != 0 {
		goto w
	}
	aL = 1
x:
	Z = 0
	bY = m.G1
	if base.B2i32(bY == Z)|base.B2i32(g == Z) != 0 {
		goto y
	}
	aM = Z
z:
	if aM != 0 {
		goto A
	}
	J = Y
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	r = o
	s = p
	aW = J
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	t = aW
J:
	cF = m.G1
	if t != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	K = t
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	L = c
P:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bo
	T = bs
	az = bp
	aA = bq
	aB = br
	goto p
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto r
s:
	bB = m.G0
	aC = 16
	aD = bB - aC
	m.G0 = aD
	bC = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bC-aC)+12)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&2147418113 == 1717960705 {
		goto W
	}
	aE = d + 28
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aE) < uint32(bI+bJ<<2) {
		d = aE
		goto T
	}
d:
	aI = h + 68
X:
	aJ = 2
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == 0 {
		D = aJ
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if bS&126976 != 8192 {
		D = aJ
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	D = bT
g:
	c = D
	X = base.B2i32(D == 0)
	n = aD
	goto t
h:
	aI = i - 8
	goto X
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bO == i {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = 5
	if bP&aH != aH {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if bR&1 == 0 {
		goto h
	}
	goto d
W:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if aG == 0 {
		goto d
	}
	i = aG
	goto e
Y:
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bK&2 != 0 {
		i = U
		goto e
	}
	aF = U
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	V = bL & -4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM&2 == 0 {
		aF = V
		goto Z
	}
	i = V
	goto e
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF != 0 {
		goto Y
	}
	goto V
u:
	if X != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(aK&31 == 5)
	if aK&31 == 5 {
		r = S
		s = T
		aW = bV
		goto H
	}
i:
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 25240492
	goto v
w:
	aL = bX
	goto x
y:
	aM = aL
	goto z
A:
	E = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	e = c
	aN = E
	aO = E
	aP = E
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	aQ = E
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	ab = e
	G = aN
	ac = aO
	ad = aP
af:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aQ == aS) != 0 {
		goto ag
	}
	H = G
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = o
		y = p
		z = c
		A = Y
		B = 0
		goto a
	}
	J = aU
	goto B
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e = b4
	aN = b5
	aO = b7
	aP = b6
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aU = 0
	goto j
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = ce
	goto ad
ae:
	cg = m.G0
	aa = cg - 16
	m.G0 = aa
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	q = e + 4
b:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	ci = Fn7655(m, ch)
	a = m.M
	b = m.StepsLeft
	ab = 0
	G = ci
	ac = aa + 15
	ad = aa
	goto af
k:
	switch e {
	case 0:
		q = 28518452
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if e&1 != 0 {
		goto am
	}
	aR = 28520028
an:
	q = aR
	goto b
al:
	q = 28518448
	goto b
ak:
	q = 28518444
	goto b
am:
	aR = 28518380
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn10640(m, G, ac, 4972)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aj
	}
	H = ck
	goto ah
ai:
	if H == 2 {
		ae = ab
		goto l
	}
	aT = H + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cn&32 == 0 {
		ae = aT
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = co
l:
	m.G0 = ad + 16
	aU = ae
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, p, 25355988, n)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		x = o
		y = p
		z = c
		A = J
		B = aV
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = *(*int32)(unsafe.Add(a, _consts[64]))
	t = cE
	goto J
K:
	aX = cF
	goto L
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	af = t
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	K = af
	goto N
ao:
	m.StepsLeft = b - 1
	cH = Fn10027(m, 25300084, 3)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = r
		y = s
		z = c
		A = t
		B = 2
		goto a
	}
	af = cH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[64])) = af
	goto ar
O:
	ag = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	ah = c
	ai = K
	aj = r
	ak = s
	aY = ag
	aZ = ag
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a0 = ag
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aq = aY
	ar = aZ
ax:
	c9 = m.G1
	a7 = 0
	if base.B2i32(c9 == a7)|base.B2i32(a0 == a7) != 0 {
		goto ay
	}
	a9 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dm = m.G1
	if dm == 1 {
		x = r
		y = s
		z = c
		A = K
		B = 3
		goto a
	}
	L = ba
	goto P
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = cQ
	ai = cV
	aj = cR
	ak = cS
	aY = cT
	aZ = cU
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	ba = 0
	goto m
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto av
aw:
	c4 = m.G0
	a1 = 16
	al = c4 - a1
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	c5 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c5+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = a2 & 2147418113
	if an == 858980353 {
		v = 0
		goto c
	}
	if an == 1145307137 {
		v = 0
		goto c
	}
	if a2&2 == 0 {
		goto aC
	}
	a5 = u
	ap = an
aD:
	if ap == 858980353 {
		v = 0
		goto c
	}
	if ap == 1145307137 {
		v = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	v = c7
c:
	*(*int32)(unsafe.Add(a, uint32(am+80))) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = c8 | 2048
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	aq = a6
	ar = al
	goto ax
aC:
	a3 = u
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = c6 & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&2 == 0 {
		a3 = ao
		goto aE
	}
	a5 = ao
	ap = a4 & 2147418113
	goto aD
ay:
	a8 = 0
	m.StepsLeft = b - 1
	da = Fn10948(m, ah, ai, aj, ak, a8)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	a9 = da
	goto az
aA:
	m.G0 = ar + 16
	ba = a9
	goto m
Q:
	N = 0
	do = m.G1
	if do == 2 {
		goto aF
	}
	as = L
	bb = N
	bc = N
	bd = N
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	be = N
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aw = bb
	ax = bc
	ay = bd
aK:
	dS = m.G1
	bh = 0
	if base.B2i32(dS == bh)|base.B2i32(be == bh) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
n:
	d4 = m.G1
	if d4 == 1 {
		x = r
		y = s
		z = L
		A = K
		B = 4
		goto a
	}
	goto R
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	as = dt
	bb = du
	bc = dw
	bd = dv
	goto aG
aO:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto n
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	be = dD
	goto aI
aJ:
	dF = m.G0
	at = dF - 16
	m.G0 = at
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH != 0 {
		goto aQ
	}
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK&2147418113 == 1717960705 {
		goto aS
	}
	bf = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(bf) < uint32(dN+dO<<2) {
		f = bf
		goto aP
	}
	P = 0
f:
	aw = P
	ax = w
	ay = at
	goto aK
aT:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dP&2 != 0 {
		P = au
		goto f
	}
	bg = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	av = dQ & -4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dR&2 == 0 {
		bg = av
		goto aU
	}
	P = av
	goto f
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dI != 0 {
		goto aT
	}
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	P = dM
	goto f
aL:
	bi = 0
	m.StepsLeft = b - 1
	Fn10956(m, ax, aw, bi, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = ay + 16
	goto n
S:
	m.G0 = n + 16
	m.StepsLeft = b
	return L
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, S, T, az, aA int32
	var aB, bt, bu, bv, bw, bx, by, bz, g, bA, bB, aC, aD, bC, h, bD int32
	var d, bE, bF, bG, bH, aE, bI, bJ, U, bK, aF, bL, V, bM, bN, aG int32
	var i, bO, bP, aH, bQ, bR, aI, aJ, W, bS, bT, D, c, X, n, bU int32
	var aK, bV, bW, o, p, Y, bX, aL, Z, bY, aM, E, bZ, b0, b1, b2 int32
	var b3, F, b4, b5, b6, b7, e, aN, aO, aP, b8, b9, ca, cb, cc, cd int32
	var ce, aQ, cf, cg, aa, aR, q, ch, ci, ab, G, ac, ad, cj, aS, ck int32
	var cl, H, cm, aT, cn, co, ae, cp, cq, cr, cs, ct, cu, I, cv, cw int32
	var cx, aU, cy, J, cz, cA, aV, cB, cC, r, s, aW, cD, cE, t, cF int32
	var aX, cG, cH, cI, af, cJ, K, cK, ag, cL, cM, cN, cO, cP, j, cQ int32
	var cR, cS, cT, cU, cV, ah, ai, aj, ak, aY, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, a0, c3, c4, a1, al, am, c5, u, a2, an, a3, c6, ao, a4 int32
	var a5, ap, c7, v, c8, a6, aq, ar, c9, a7, a8, da, db, a9, dc, dd int32
	var de, df, dg, dh, di, k, dj, dk, dl, ba, dm, L, dn, N, do, dp int32
	var dq, dr, ds, O, dt, du, dv, dw, as, bb, bc, bd, dx, dy, dz, dA int32
	var dB, dC, dD, be, dE, dF, at, w, dG, f, dH, dI, dJ, dK, dL, dM int32
	var bf, dN, dO, au, dP, bg, dQ, av, dR, P, aw, ax, ay, dS, bh, bi int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, d4, d5, x, y int32
	var z, A, B, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	R = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	S = l0
	T = l1
	az = l2
	aA = R
	aB = R
p:
	bt = m.G1
	if bt == 2 {
		goto q
	}
	g = R
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	c = az
	X = aA
	n = aB
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = S
	p = T
	Y = X
v:
	bX = m.G1
	if o != 0 {
		goto w
	}
	aL = 1
x:
	Z = 0
	bY = m.G1
	if base.B2i32(bY == Z)|base.B2i32(g == Z) != 0 {
		goto y
	}
	aM = Z
z:
	if aM != 0 {
		goto A
	}
	J = Y
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	r = o
	s = p
	aW = J
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	t = aW
J:
	cF = m.G1
	if t != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	K = t
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	L = c
P:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bo
	T = bs
	az = bp
	aA = bq
	aB = br
	goto p
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto r
s:
	bB = m.G0
	aC = 16
	aD = bB - aC
	m.G0 = aD
	bC = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bC-aC)+12)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&2147418113 == 1717960705 {
		goto W
	}
	aE = d + 28
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aE) < uint32(bI+bJ<<2) {
		d = aE
		goto T
	}
d:
	aI = h + 68
X:
	aJ = 2
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == 0 {
		D = aJ
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if bS&126976 != 8192 {
		D = aJ
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	D = bT
g:
	c = D
	X = base.B2i32(D == 0)
	n = aD
	goto t
h:
	aI = i - 8
	goto X
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bO == i {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = 5
	if bP&aH != aH {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if bR&1 == 0 {
		goto h
	}
	goto d
W:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if aG == 0 {
		goto d
	}
	i = aG
	goto e
Y:
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bK&2 != 0 {
		i = U
		goto e
	}
	aF = U
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	V = bL & -4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM&2 == 0 {
		aF = V
		goto Z
	}
	i = V
	goto e
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF != 0 {
		goto Y
	}
	goto V
u:
	if X != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(aK&31 == 5)
	if aK&31 == 5 {
		r = S
		s = T
		aW = bV
		goto H
	}
i:
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 25240492
	goto v
w:
	aL = bX
	goto x
y:
	aM = aL
	goto z
A:
	E = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	e = c
	aN = E
	aO = E
	aP = E
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	aQ = E
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	ab = e
	G = aN
	ac = aO
	ad = aP
af:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aQ == aS) != 0 {
		goto ag
	}
	H = G
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = o
		y = p
		z = c
		A = Y
		B = 0
		goto a
	}
	J = aU
	goto B
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e = b4
	aN = b5
	aO = b7
	aP = b6
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aU = 0
	goto j
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = ce
	goto ad
ae:
	cg = m.G0
	aa = cg - 16
	m.G0 = aa
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	q = e + 4
b:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	ci = Fn7655(m, ch)
	a = m.M
	b = m.StepsLeft
	ab = 0
	G = ci
	ac = aa + 15
	ad = aa
	goto af
k:
	switch e {
	case 0:
		q = 28518452
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if e&1 != 0 {
		goto am
	}
	aR = 28520028
an:
	q = aR
	goto b
al:
	q = 28518448
	goto b
ak:
	q = 28518444
	goto b
am:
	aR = 28518380
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn10640(m, G, ac, 4972)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aj
	}
	H = ck
	goto ah
ai:
	if H == 2 {
		ae = ab
		goto l
	}
	aT = H + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cn&32 == 0 {
		ae = aT
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = co
l:
	m.G0 = ad + 16
	aU = ae
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, p, 25355988, n)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		x = o
		y = p
		z = c
		A = J
		B = aV
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = *(*int32)(unsafe.Add(a, _consts[65]))
	t = cE
	goto J
K:
	aX = cF
	goto L
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	af = t
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	K = af
	goto N
ao:
	m.StepsLeft = b - 1
	cH = Fn10027(m, 25300083, 4)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = r
		y = s
		z = c
		A = t
		B = 2
		goto a
	}
	af = cH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[65])) = af
	goto ar
O:
	ag = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	ah = c
	ai = K
	aj = r
	ak = s
	aY = ag
	aZ = ag
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a0 = ag
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aq = aY
	ar = aZ
ax:
	c9 = m.G1
	a7 = 0
	if base.B2i32(c9 == a7)|base.B2i32(a0 == a7) != 0 {
		goto ay
	}
	a9 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dm = m.G1
	if dm == 1 {
		x = r
		y = s
		z = c
		A = K
		B = 3
		goto a
	}
	L = ba
	goto P
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = cQ
	ai = cV
	aj = cR
	ak = cS
	aY = cT
	aZ = cU
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	ba = 0
	goto m
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto av
aw:
	c4 = m.G0
	a1 = 16
	al = c4 - a1
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	c5 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c5+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = a2 & 2147418113
	if an == 858980353 {
		v = 0
		goto c
	}
	if an == 1145307137 {
		v = 0
		goto c
	}
	if a2&2 == 0 {
		goto aC
	}
	a5 = u
	ap = an
aD:
	if ap == 858980353 {
		v = 0
		goto c
	}
	if ap == 1145307137 {
		v = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	v = c7
c:
	*(*int32)(unsafe.Add(a, uint32(am+80))) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = c8 | 2048
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	aq = a6
	ar = al
	goto ax
aC:
	a3 = u
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = c6 & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&2 == 0 {
		a3 = ao
		goto aE
	}
	a5 = ao
	ap = a4 & 2147418113
	goto aD
ay:
	a8 = 0
	m.StepsLeft = b - 1
	da = Fn10948(m, ah, ai, aj, ak, a8)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	a9 = da
	goto az
aA:
	m.G0 = ar + 16
	ba = a9
	goto m
Q:
	N = 0
	do = m.G1
	if do == 2 {
		goto aF
	}
	as = L
	bb = N
	bc = N
	bd = N
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	be = N
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aw = bb
	ax = bc
	ay = bd
aK:
	dS = m.G1
	bh = 0
	if base.B2i32(dS == bh)|base.B2i32(be == bh) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
n:
	d4 = m.G1
	if d4 == 1 {
		x = r
		y = s
		z = L
		A = K
		B = 4
		goto a
	}
	goto R
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	as = dt
	bb = du
	bc = dw
	bd = dv
	goto aG
aO:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto n
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	be = dD
	goto aI
aJ:
	dF = m.G0
	at = dF - 16
	m.G0 = at
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH != 0 {
		goto aQ
	}
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK&2147418113 == 1717960705 {
		goto aS
	}
	bf = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(bf) < uint32(dN+dO<<2) {
		f = bf
		goto aP
	}
	P = 0
f:
	aw = P
	ax = w
	ay = at
	goto aK
aT:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dP&2 != 0 {
		P = au
		goto f
	}
	bg = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	av = dQ & -4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dR&2 == 0 {
		bg = av
		goto aU
	}
	P = av
	goto f
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dI != 0 {
		goto aT
	}
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	P = dM
	goto f
aL:
	bi = 0
	m.StepsLeft = b - 1
	Fn10956(m, ax, aw, bi, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = ay + 16
	goto n
S:
	m.G0 = n + 16
	m.StepsLeft = b
	return L
}
func Fn9165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bj, bk, bl, bm, bn, l, bo, bp, bq, br, bs, S, T, az, aA int32
	var aB, bt, bu, bv, bw, bx, by, bz, g, bA, bB, aC, aD, bC, h, bD int32
	var d, bE, bF, bG, bH, aE, bI, bJ, U, bK, aF, bL, V, bM, bN, aG int32
	var i, bO, bP, aH, bQ, bR, aI, aJ, W, bS, bT, D, c, X, n, bU int32
	var aK, bV, bW, o, p, Y, bX, aL, Z, bY, aM, E, bZ, b0, b1, b2 int32
	var b3, F, b4, b5, b6, b7, e, aN, aO, aP, b8, b9, ca, cb, cc, cd int32
	var ce, aQ, cf, cg, aa, aR, q, ch, ci, ab, G, ac, ad, cj, aS, ck int32
	var cl, H, cm, aT, cn, co, ae, cp, cq, cr, cs, ct, cu, I, cv, cw int32
	var cx, aU, cy, J, cz, cA, aV, cB, cC, r, s, aW, cD, cE, t, cF int32
	var aX, cG, cH, cI, af, cJ, K, cK, ag, cL, cM, cN, cO, cP, j, cQ int32
	var cR, cS, cT, cU, cV, ah, ai, aj, ak, aY, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, a0, c3, c4, a1, al, am, c5, u, a2, an, a3, c6, ao, a4 int32
	var a5, ap, c7, v, c8, a6, aq, ar, c9, a7, a8, da, db, a9, dc, dd int32
	var de, df, dg, dh, di, k, dj, dk, dl, ba, dm, L, dn, N, do, dp int32
	var dq, dr, ds, O, dt, du, dv, dw, as, bb, bc, bd, dx, dy, dz, dA int32
	var dB, dC, dD, be, dE, dF, at, w, dG, f, dH, dI, dJ, dK, dL, dM int32
	var bf, dN, dO, au, dP, bg, dQ, av, dR, P, aw, ax, ay, dS, bh, bi int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, d4, d5, x, y int32
	var z, A, B, d6, d7, d8, d9, ea, eb, C, ec, ed, ee int32
	R = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	S = l0
	T = l1
	az = l2
	aA = R
	aB = R
p:
	bt = m.G1
	if bt == 2 {
		goto q
	}
	g = R
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	c = az
	X = aA
	n = aB
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = S
	p = T
	Y = X
v:
	bX = m.G1
	if o != 0 {
		goto w
	}
	aL = 1
x:
	Z = 0
	bY = m.G1
	if base.B2i32(bY == Z)|base.B2i32(g == Z) != 0 {
		goto y
	}
	aM = Z
z:
	if aM != 0 {
		goto A
	}
	J = Y
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	r = o
	s = p
	aW = J
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	t = aW
J:
	cF = m.G1
	if t != 0 {
		goto K
	}
	aX = 1
L:
	if aX != 0 {
		goto M
	}
	K = t
N:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	L = c
P:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
R:
	d5 = m.G1
	if d5 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = bo
	T = bs
	az = bp
	aA = bq
	aB = br
	goto p
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	g = bz
	goto r
s:
	bB = m.G0
	aC = 16
	aD = bB - aC
	m.G0 = aD
	bC = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(bC-aC)+12)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	d = bD
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 0 {
		goto U
	}
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH&2147418113 == 1717960705 {
		goto W
	}
	aE = d + 28
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aE) < uint32(bI+bJ<<2) {
		d = aE
		goto T
	}
d:
	aI = h + 68
X:
	aJ = 2
	W = *(*int32)(unsafe.Add(a, uint32(aI)))
	if W == 0 {
		D = aJ
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if bS&126976 != 8192 {
		D = aJ
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W+8)))
	D = bT
g:
	c = D
	X = base.B2i32(D == 0)
	n = aD
	goto t
h:
	aI = i - 8
	goto X
e:
	bO = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	if bO == i {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = 5
	if bP&aH != aH {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if bR&1 == 0 {
		goto h
	}
	goto d
W:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if aG == 0 {
		goto d
	}
	i = aG
	goto e
Y:
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bK&2 != 0 {
		i = U
		goto e
	}
	aF = U
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aF-4)))
	V = bL & -4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bM&2 == 0 {
		aF = V
		goto Z
	}
	i = V
	goto e
U:
	bF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bF != 0 {
		goto Y
	}
	goto V
u:
	if X != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = base.B2i32(aK&31 == 5)
	if aK&31 == 5 {
		r = S
		s = T
		aW = bV
		goto H
	}
i:
	bW = *(*int32)(unsafe.Add(a, _consts[29]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 25240492
	goto v
w:
	aL = bX
	goto x
y:
	aM = aL
	goto z
A:
	E = 0
	bZ = m.G1
	if bZ == 2 {
		goto aa
	}
	e = c
	aN = E
	aO = E
	aP = E
ab:
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	aQ = E
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	ab = e
	G = aN
	ac = aO
	ad = aP
af:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(aQ == aS) != 0 {
		goto ag
	}
	H = G
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = o
		y = p
		z = c
		A = Y
		B = 0
		goto a
	}
	J = aU
	goto B
aa:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e = b4
	aN = b5
	aO = b7
	aP = b6
	goto ab
aj:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aU = 0
	goto j
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aQ = ce
	goto ad
ae:
	cg = m.G0
	aa = cg - 16
	m.G0 = aa
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	q = e + 4
b:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	ci = Fn7655(m, ch)
	a = m.M
	b = m.StepsLeft
	ab = 0
	G = ci
	ac = aa + 15
	ad = aa
	goto af
k:
	switch e {
	case 0:
		q = 28518452
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if e&1 != 0 {
		goto am
	}
	aR = 28520028
an:
	q = aR
	goto b
al:
	q = 28518448
	goto b
ak:
	q = 28518444
	goto b
am:
	aR = 28518380
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn10640(m, G, ac, 4972)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aj
	}
	H = ck
	goto ah
ai:
	if H == 2 {
		ae = ab
		goto l
	}
	aT = H + 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cn&32 == 0 {
		ae = aT
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	ae = co
l:
	m.G0 = ad + 16
	aU = ae
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, p, 25355988, n)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		x = o
		y = p
		z = c
		A = J
		B = aV
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cE = *(*int32)(unsafe.Add(a, _consts[66]))
	t = cE
	goto J
K:
	aX = cF
	goto L
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 2) != 0 {
		goto ao
	}
	af = t
ap:
	cJ = m.G1
	if cJ == 0 {
		goto aq
	}
ar:
	K = af
	goto N
ao:
	m.StepsLeft = b - 1
	cH = Fn10027(m, 25223070, 5)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		x = r
		y = s
		z = c
		A = t
		B = 2
		goto a
	}
	af = cH
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[66])) = af
	goto ar
O:
	ag = 0
	cL = m.G1
	if cL == 2 {
		goto as
	}
	ah = c
	ai = K
	aj = r
	ak = s
	aY = ag
	aZ = ag
at:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	a0 = ag
av:
	c3 = m.G1
	if c3 == 0 {
		goto aw
	}
	aq = aY
	ar = aZ
ax:
	c9 = m.G1
	a7 = 0
	if base.B2i32(c9 == a7)|base.B2i32(a0 == a7) != 0 {
		goto ay
	}
	a9 = aq
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dm = m.G1
	if dm == 1 {
		x = r
		y = s
		z = c
		A = K
		B = 3
		goto a
	}
	L = ba
	goto P
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = cQ
	ai = cV
	aj = cR
	ak = cS
	aY = cT
	aZ = cU
	goto at
aB:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = a8
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	ba = 0
	goto m
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a0 = c2
	goto av
aw:
	c4 = m.G0
	a1 = 16
	al = c4 - a1
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	c5 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c5+a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = a2 & 2147418113
	if an == 858980353 {
		v = 0
		goto c
	}
	if an == 1145307137 {
		v = 0
		goto c
	}
	if a2&2 == 0 {
		goto aC
	}
	a5 = u
	ap = an
aD:
	if ap == 858980353 {
		v = 0
		goto c
	}
	if ap == 1145307137 {
		v = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	v = c7
c:
	*(*int32)(unsafe.Add(a, uint32(am+80))) = v
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = c8 | 2048
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	aq = a6
	ar = al
	goto ax
aC:
	a3 = u
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ao = c6 & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a4&2 == 0 {
		a3 = ao
		goto aE
	}
	a5 = ao
	ap = a4 & 2147418113
	goto aD
ay:
	a8 = 0
	m.StepsLeft = b - 1
	da = Fn10948(m, ah, ai, aj, ak, a8)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aB
	}
	a9 = da
	goto az
aA:
	m.G0 = ar + 16
	ba = a9
	goto m
Q:
	N = 0
	do = m.G1
	if do == 2 {
		goto aF
	}
	as = L
	bb = N
	bc = N
	bd = N
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	be = N
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aw = bb
	ax = bc
	ay = bd
aK:
	dS = m.G1
	bh = 0
	if base.B2i32(dS == bh)|base.B2i32(be == bh) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
n:
	d4 = m.G1
	if d4 == 1 {
		x = r
		y = s
		z = L
		A = K
		B = 4
		goto a
	}
	goto R
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	du = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	as = dt
	bb = du
	bc = dw
	bd = dv
	goto aG
aO:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 16
	goto n
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	be = dD
	goto aI
aJ:
	dF = m.G0
	at = dF - 16
	m.G0 = at
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = w
	dG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	f = dG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH != 0 {
		goto aQ
	}
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK&2147418113 == 1717960705 {
		goto aS
	}
	bf = f + 28
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	dO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(bf) < uint32(dN+dO<<2) {
		f = bf
		goto aP
	}
	P = 0
f:
	aw = P
	ax = w
	ay = at
	goto aK
aT:
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dP&2 != 0 {
		P = au
		goto f
	}
	bg = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	av = dQ & -4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dR&2 == 0 {
		bg = av
		goto aU
	}
	P = av
	goto f
aQ:
	dI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if dI != 0 {
		goto aT
	}
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+4)))
	P = dM
	goto f
aL:
	bi = 0
	m.StepsLeft = b - 1
	Fn10956(m, ax, aw, bi, as)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = ay + 16
	goto n
S:
	m.G0 = n + 16
	m.StepsLeft = b
	return L
}
func Fn9241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, aK, h, n int32
	var D, i, j, N, O, aL, aM, aN, aO, aP, aQ, aR, k, aS, aT, P int32
	var aU, c, o, aV, Q, E, aW, aX, aY, aZ, a0, p, a1, a2, a3, a4 int32
	var F, q, R, S, a5, a6, a7, a8, a9, ba, bb, T, bc, bd, G, U int32
	var H, I, be, V, W, bf, bg, X, bh, bi, bj, bk, bl, bm, bn, r int32
	var bo, bp, bq, Y, br, l, bs, s, bt, bu, Z, bv, bw, bx, by, bz int32
	var aa, bA, bB, t, ab, bC, bD, bE, bF, bG, bH, bI, ac, bJ, bK, u int32
	var bL, ad, J, bM, bN, f, bO, ae, bP, af, bQ, bR, bS, bT, bU, bV int32
	var ag, bW, bX, bY, ah, ai, bZ, aj, ak, K, b0, v, b1, b2, al, b3 int32
	var b4, b5, b6, b7, am, b8, b9, w, an, ca, cb, cc, cd, ce, cf, cg int32
	var ao, ch, ci, x, cj, ap, L, ck, cl, g, cm, aq, cn, ar, co, cp int32
	var cq, cr, cs, ct, as, cu, cv, cw, at, cx, au, av, y, cy, cz, aw int32
	var cA, cB, ax, ay, cC, z, A, B, cD, cE, cF, cG, cH, cI, e, cJ int32
	var cK, cL int32
	C = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	h = l0
	n = l1
	D = l2
	i = l3
	j = l4
	N = C
	O = C
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	k = C
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	c = N
	o = O
j:
	aV = m.G1
	Q = 0
	if base.B2i32(aV == Q)|base.B2i32(k == Q) != 0 {
		goto k
	}
	l = o
l:
	bs = m.G1
	if bs == 0 {
		goto m
	}
	s = h
n:
	bt = m.G1
	if bt|s != 0 {
		goto o
	}
	ak = 1
	K = i<<(uint(ak)%32) | ak
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	v = K
r:
	b1 = m.G1
	if b1|v != 0 {
		goto s
	}
	av = 1
	y = j<<(uint(av)%32) | av
t:
	cy = m.G1
	if cy == 0 {
		goto u
	}
v:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 3) != 0 {
		goto w
	}
	ax = y
x:
	ay = ax
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aE
	n = aK
	D = aF
	i = aG
	j = aH
	N = aI
	O = aJ
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = B
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 28
	m.StepsLeft = b
	return 0
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto h
i:
	aT = m.G0
	P = aT - 32
	m.G0 = P
	aU = *(*int32)(unsafe.Add(a, _consts[67]))
	c = P
	o = aU
	goto j
k:
	E = 0
	aW = m.G1
	if aW == 2 {
		goto A
	}
	F = h
	q = o
	R = E
	S = E
B:
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	T = E
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	H = R
	I = S
F:
	be = m.G1
	V = 0
	if base.B2i32(be == V)|base.B2i32(T == V) != 0 {
		goto G
	}
	X = q
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		z = h
		A = o
		B = 0
		goto a
	}
	l = Y
	goto l
A:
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
	F = a1
	q = a2
	R = a4
	S = a3
	goto B
J:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = W
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	Y = 0
	goto b
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	T = bb
	goto D
E:
	bd = m.G0
	G = bd - 16
	m.G0 = G
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = U
	H = U
	I = G
	goto F
G:
	W = 0
	m.StepsLeft = b - 1
	bf = Fn10928(m, H, F, q, W)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto J
	}
	X = bf
	goto H
I:
	m.G0 = I + 16
	Y = X
	goto b
m:
	if l == 0 {
		ay = 10
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	s = base.B2i32(1073741823 < uint32(i))
	goto n
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
	aj = s
L:
	K = aj
	goto p
K:
	Z = 0
	bv = m.G1
	if bv == 2 {
		goto M
	}
	t = i
	ab = Z
N:
	bC = m.G1
	if bC == 2 {
		goto O
	}
	ac = Z
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
	u = ab
R:
	bL = m.G1
	ad = 0
	if base.B2i32(bL == ad)|base.B2i32(ac == ad) != 0 {
		goto S
	}
	f = u
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bZ = m.G1
	if bZ == ai {
		z = s
		A = l
		B = ai
		goto a
	}
	aj = ah
	goto L
M:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = bA
	ab = bB
	goto N
V:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = t
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = u
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	ah = 0
	goto c
O:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ac = bI
	goto P
Q:
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	u = bK
	goto R
S:
	J = 1
	m.StepsLeft = b - 1
	bM = Fn4236(m, u, J, J)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == J {
		goto V
	}
	f = bM
	goto T
U:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&16384 != 0 {
		goto W
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = t
	af = 1
X:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = af
	ah = f
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae&-16744449 | 32768
	af = t
	goto X
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	v = base.B2i32(1073741823 < uint32(j))
	goto r
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	au = v
Z:
	y = au
	goto t
Y:
	al = 0
	b3 = m.G1
	if b3 == 2 {
		goto aa
	}
	w = j
	an = al
ab:
	ca = m.G1
	if ca == 2 {
		goto ac
	}
	ao = al
ad:
	ch = m.G1
	if ch == 0 {
		goto ae
	}
	x = an
af:
	cj = m.G1
	ap = 0
	if base.B2i32(cj == ap)|base.B2i32(ao == ap) != 0 {
		goto ag
	}
	g = x
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		z = v
		A = l
		B = 2
		goto a
	}
	au = at
	goto Z
aa:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = b8
	an = b9
	goto ab
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(as))) = w
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = x
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	at = 0
	goto d
ac:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ao = cg
	goto ad
ae:
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	x = ci
	goto af
ag:
	L = 1
	m.StepsLeft = b - 1
	ck = Fn4236(m, x, L, L)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == L {
		goto aj
	}
	g = ck
	goto ah
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq&16384 != 0 {
		goto ak
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = w
	ar = 1
al:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ar
	at = g
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = aq&-16744449 | 32768
	ar = w
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	goto v
w:
	aw = 1
	m.StepsLeft = b - 1
	cA = Fn10237(m, n, 4363, c, aw)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aw {
		z = y
		A = l
		B = 3
		goto a
	}
	ax = cA
	goto x
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return ay
}
func Fn9245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, h, n int32
	var D, i, j, N, O, aK, aL, aM, aN, aO, aP, aQ, k, aR, aS, P int32
	var aT, c, o, aU, Q, E, aV, aW, aX, aY, aZ, p, a0, a1, a2, a3 int32
	var F, q, R, S, a4, a5, a6, a7, a8, a9, ba, T, bb, bc, G, U int32
	var H, I, bd, V, W, be, bf, X, bg, bh, bi, bj, bk, bl, bm, r int32
	var bn, bo, bp, Y, bq, l, br, s, bs, bt, Z, bu, bv, bw, bx, by int32
	var aa, bz, bA, t, ab, bB, bC, bD, bE, bF, bG, bH, ac, bI, bJ, u int32
	var bK, ad, J, bL, bM, f, bN, ae, bO, af, bP, bQ, bR, bS, bT, bU int32
	var ag, bV, bW, bX, ah, ai, bY, aj, ak, K, bZ, v, b0, b1, al, b2 int32
	var b3, b4, b5, b6, am, b7, b8, w, an, b9, ca, cb, cc, cd, ce, cf int32
	var ao, cg, ch, x, ci, ap, L, cj, ck, g, cl, aq, cm, ar, cn, co int32
	var cp, cq, cr, cs, as, ct, cu, cv, at, cw, au, av, y, cx, cy, cz int32
	var cA, aw, ax, cB, z, A, B, cC, cD, cE, cF, cG, cH, e, cI, cJ int32
	var cK int32
	C = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	h = l0
	n = l1
	D = l2
	i = l3
	j = l4
	N = C
	O = C
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	k = C
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	c = N
	o = O
j:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(k == Q) != 0 {
		goto k
	}
	l = o
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	s = h
n:
	bs = m.G1
	if bs|s != 0 {
		goto o
	}
	ak = 1
	K = i<<(uint(ak)%32) | ak
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	v = K
r:
	b0 = m.G1
	if b0|v != 0 {
		goto s
	}
	av = 1
	y = j<<(uint(av)%32) | av
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
v:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 3) != 0 {
		goto w
	}
	aw = y
x:
	ax = aw
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aD
	n = aJ
	D = aE
	i = aF
	j = aG
	N = aH
	O = aI
	goto f
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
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
	k = aQ
	goto h
i:
	aS = m.G0
	P = aS - 32
	m.G0 = P
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	c = P
	o = aT
	goto j
k:
	E = 0
	aV = m.G1
	if aV == 2 {
		goto A
	}
	F = h
	q = o
	R = E
	S = E
B:
	a4 = m.G1
	if a4 == 2 {
		goto C
	}
	T = E
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	H = R
	I = S
F:
	bd = m.G1
	V = 0
	if base.B2i32(bd == V)|base.B2i32(T == V) != 0 {
		goto G
	}
	X = q
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = m.G1
	if bq == 1 {
		z = h
		A = o
		B = 0
		goto a
	}
	l = Y
	goto l
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	F = a0
	q = a1
	R = a3
	S = a2
	goto B
J:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = W
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	Y = 0
	goto b
C:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	T = ba
	goto D
E:
	bc = m.G0
	G = bc - 16
	m.G0 = G
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = U
	H = U
	I = G
	goto F
G:
	W = 0
	m.StepsLeft = b - 1
	be = Fn10928(m, H, F, q, W)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto J
	}
	X = be
	goto H
I:
	m.G0 = I + 16
	Y = X
	goto b
m:
	if l == 0 {
		ax = 10
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	s = base.B2i32(1073741823 < uint32(i))
	goto n
o:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
	aj = s
L:
	K = aj
	goto p
K:
	Z = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	t = i
	ab = Z
N:
	bB = m.G1
	if bB == 2 {
		goto O
	}
	ac = Z
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	u = ab
R:
	bK = m.G1
	ad = 0
	if base.B2i32(bK == ad)|base.B2i32(ac == ad) != 0 {
		goto S
	}
	f = u
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bY = m.G1
	if bY == ai {
		z = s
		A = l
		B = ai
		goto a
	}
	aj = ah
	goto L
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = bz
	ab = bA
	goto N
V:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = t
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = u
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	ah = 0
	goto c
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[8]))
	u = bJ
	goto R
S:
	J = 1
	m.StepsLeft = b - 1
	bL = Fn4236(m, u, J, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == J {
		goto V
	}
	f = bL
	goto T
U:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&16384 != 0 {
		goto W
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = t
	af = 1
X:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = af
	ah = f
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae&-16744449 | 32768
	af = t
	goto X
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	v = base.B2i32(1073741823 < uint32(j))
	goto r
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	au = v
Z:
	y = au
	goto t
Y:
	al = 0
	b2 = m.G1
	if b2 == 2 {
		goto aa
	}
	w = j
	an = al
ab:
	b9 = m.G1
	if b9 == 2 {
		goto ac
	}
	ao = al
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	x = an
af:
	ci = m.G1
	ap = 0
	if base.B2i32(ci == ap)|base.B2i32(ao == ap) != 0 {
		goto ag
	}
	g = x
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		z = v
		A = l
		B = 2
		goto a
	}
	au = at
	goto Z
aa:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = b7
	an = b8
	goto ab
aj:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(as))) = w
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = x
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	at = 0
	goto d
ac:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ao = cf
	goto ad
ae:
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	x = ch
	goto af
ag:
	L = 1
	m.StepsLeft = b - 1
	cj = Fn4236(m, x, L, L)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == L {
		goto aj
	}
	g = cj
	goto ah
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq&16384 != 0 {
		goto ak
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = w
	ar = 1
al:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = ar
	at = g
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = aq&-16744449 | 32768
	ar = w
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	goto v
w:
	m.StepsLeft = b - 1
	cz = Fn10237(m, n, 4365, c, 2)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		z = y
		A = l
		B = 3
		goto a
	}
	aw = cz
	goto x
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return ax
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, Y, Z, aa, ab, ac, o, ad, ae, af, ag, c, e, d, H, ah int32
	var ai, aj, ak, al, am, an, f, ao, ap, I, w, J, aq, ar, p, as int32
	var g, q, at, K, x, au, L, av, aw, ax, r, N, s, h, O, ay int32
	var az, i, aA, P, aB, aC, Q, y, R, S, T, U, V, aD, W, z int32
	var A, aE, aF, t, aG, aH, aI, X, B, C, aJ, aK, u, aL, aM, aN int32
	var D, E, F, aO, aP, aQ, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var v, aX, aY, aZ int32
	G = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	e = l1
	d = l2
	H = G
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	f = G
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	p = H
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	q = p
j:
	at = m.G1
	if q != 0 {
		goto k
	}
	K = 1
l:
	x = 0
	au = m.G1
	if base.B2i32(au == x)|base.B2i32(f == x) != 0 {
		goto m
	}
	L = x
n:
	if L != 0 {
		goto o
	}
p:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto q
	}
	r = base.B2i32(c <= 0)
r:
	if r != 0 {
		goto s
	}
	N = 1
t:
	if N != 0 {
		goto u
	}
	T = c
	U = e
	V = r
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	W = T
	z = U
	A = V
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	t = W
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	X = t
	B = z
	C = A
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	u = X
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	aN = m.G1
	if aN == 0 {
		goto I
	}
	D = u
	E = B
	F = C
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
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
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = ad
	e = ae
	d = af
	H = ag
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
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
	f = an
	goto f
g:
	ap = m.G0
	I = 16
	w = ap - I
	m.G0 = w
	m.StepsLeft = b - 1
	J = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	ar = Fn10861(m, aq)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + I
	p = ar
	goto h
i:
	if p != 0 {
		W = c
		z = e
		A = p
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 33554432 <= uint32(g) {
		X = c
		B = e
		C = g
		goto D
	}
	if d == 0 {
		D = c
		E = e
		F = g
		goto b
	}
	if g&2048|d&3 != 0 {
		D = c
		E = e
		F = g
		goto b
	}
	q = base.B2i32(g&16415 != 16389)
	goto j
k:
	K = at
	goto l
m:
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		j = c
		k = e
		l = q
		n = 0
		goto a
	}
	goto p
q:
	r = q
	goto r
s:
	N = aw
	goto t
u:
	s = c
	h = e
	O = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto N
	}
	i = O
O:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
Q:
	aC = m.G1
	if aC == 0 {
		goto R
	}
	R = s
	S = h
S:
	T = R
	U = S
	V = i
	goto v
N:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	i = az
	goto O
P:
	m.StepsLeft = b - 1
	Fn9337(m, d, i)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		j = s
		k = h
		l = i
		n = P
		goto a
	}
	goto Q
R:
	Q = h + 4
	y = s - 1
	if y != 0 {
		s = y
		h = Q
		O = i
		goto M
	}
	R = y
	S = Q
	goto S
w:
	m.StepsLeft = b
	return d
y:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aF
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, t, 25287750, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		j = t
		k = z
		l = A
		n = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aK = *(*int32)(unsafe.Add(a, _consts[69]))
	u = aK
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, u, 25231783, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		j = u
		k = B
		l = C
		n = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn5243(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = D
		k = E
		l = F
		n = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, D, E, F, G, H, j, I, J, K, L, b, e, k, f, N int32
	var O, P, Q, R, S, T, p, U, q, r, s, c, g, t, V, W int32
	var X, Y, u, v, w, Z, x, aa, y, ab, ac, n, ad, ae, z, A int32
	var af, B, o, ag, ah, C, h, ai, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar int32
	i = 0
	D = m.G1
	if D == 2 {
		goto e
	}
	b = l0
	e = l1
	k = l3
	f = l4
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	p = i
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	c = i
	g = i
	t = i
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(p == y) != 0 {
		goto m
	}
	n = b
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
	B = e
p:
	o = B
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	C = o
s:
	h = C
b:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = I
	e = J
	k = K
	f = L
	goto f
u:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = d
	return 0
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	p = T
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s
	g = q
	t = base.B2i32(s&2048 == r)
	goto j
k:
	if t != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	if W != X {
		goto a
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	if c&31 != 26 {
		goto c
	}
	if c&127002 != 53274 {
		goto v
	}
c:
	if c&8192 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Y&67633150 == 0 {
		goto d
	}
a:
	if uint32(g) <= uint32(l2) {
		goto w
	}
	goto l
d:
	u = 12288
	if c&u == u {
		goto a
	}
	v = b + 16
	if c&8192 != 0 {
		o = v
		goto q
	}
	h = v
	goto b
v:
	if c&8192 == 0 {
		goto a
	}
	goto d
w:
	w = b + 16
	if c&8192 != 0 {
		goto x
	}
	x = w
y:
	if g == 0 {
		h = e
		goto b
	}
	if g == 0 {
		h = e
		goto b
	}
	base.MemoryCopy(m, e, x, g)
	m.StepsLeft = d
	return e
x:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z
	goto y
m:
	m.StepsLeft = d - 1
	ab = Fn9612(m, b)
	a = m.M
	d = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto u
	}
	n = ab
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	ae = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = z + 16
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if af&32 == 0 {
		h = A
		goto b
	}
	B = A
	goto p
r:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ah
	goto s
t:
	m.StepsLeft = d
	return h
}
func Fn9699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, as, at, au, av, aw, f, ax, ay, az, aA, aB, d, c, Q, R int32
	var k, aC, aD, aE, aF, aG, aH, aI, l, aJ, u, g, aK, n, aL, S int32
	var T, U, v, w, aM, V, x, aN, aO, aP, aQ, aR, o, aS, aT, aU int32
	var aV, y, p, W, X, aW, aX, aY, aZ, a0, a1, a2, Y, a3, a4, z int32
	var Z, A, B, a5, aa, ab, a6, a7, ac, a8, a9, ba, bb, bc, bd, be int32
	var q, bf, bg, bh, ad, bi, r, bj, bk, bl, ae, bm, C, bn, e, af int32
	var bo, ag, ah, D, ai, bp, s, E, t, bq, br, bs, aj, bt, ak, bu int32
	var bv, F, al, bw, bx, G, H, I, am, by, bz, an, J, ao, ap, aq int32
	var ar, h, bA, K, L, N, O, P, bB, bC, bD, bE, bF, bG, i, bH int32
	var bI, bJ int32
	j = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	d = l0
	c = l1
	Q = j
	R = j
	k = j
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	l = j
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	u = Q
	g = R
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	n = u
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	w = n
n:
	aM = m.G1
	V = 0
	if base.B2i32(aM == V)|base.B2i32(l == V) != 0 {
		goto o
	}
	r = w
p:
	bj = m.G1
	if bj|r == 0 {
		goto q
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	C = d
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	e = C
	af = r
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	s = af
	E = g
	t = k
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	aj = E
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	ar = s
A:
	h = ar
a:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ax
	c = aB
	Q = ay
	R = az
	k = aA
	goto f
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = P
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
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
	l = aI
	goto h
i:
	u = 6
	g = base.B2i32(d == c)
	goto j
k:
	if g != 0 {
		h = u
		goto a
	}
	n = base.B2i32(c == 0)
	goto l
m:
	if n != 0 {
		v = n
		goto c
	}
	S = c & 3
	if S != 0 {
		v = S
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = base.B2i32(T&31 == 5)
	if T&31 == 5 {
		e = d
		af = U
		goto u
	}
	v = U
c:
	w = v
	goto n
o:
	x = 0
	aN = m.G1
	if aN == 2 {
		goto C
	}
	y = c
	p = 3377
	W = x
	X = x
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	Y = x
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	A = W
	B = X
H:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(Y == aa) != 0 {
		goto I
	}
	ac = p
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = m.G1
	if bi == 1 {
		K = d
		L = w
		N = g
		O = k
		P = 0
		goto b
	}
	r = ad
	goto p
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	y = aS
	p = aT
	W = aV
	X = aU
	goto D
L:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	ad = 0
	goto d
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Y = a2
	goto F
G:
	a4 = m.G0
	z = a4 - 16
	m.G0 = z
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Z
	A = Z
	B = z
	goto H
I:
	ab = 0
	m.StepsLeft = b - 1
	a6 = Fn10928(m, A, y, p, ab)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto L
	}
	ac = a6
	goto J
K:
	m.G0 = B + 16
	ad = ac
	goto d
q:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	bl = Fn9700(m, c, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		K = d
		L = r
		N = g
		O = k
		P = ae
		goto b
	}
	C = bl
	goto s
t:
	m.StepsLeft = b
	return C
v:
	ag = 0
	ah = 12
	D = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	bp = base.B2i32(D != ai)
	if D != ai {
		h = ag
		goto a
	}
	s = ag
	E = bp
	t = D
	goto w
x:
	m.StepsLeft = b - 1
	br = Fn9697(m, e, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		K = e
		L = s
		N = E
		O = t
		P = 2
		goto b
	}
	aj = br
	goto y
z:
	if aj == 0 {
		h = s
		goto a
	}
	ak = e + 16
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bu&32 != 0 {
		goto M
	}
	F = ak
N:
	al = c + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw&32 != 0 {
		goto O
	}
	G = al
P:
	if G == F {
		h = 6
		goto a
	}
	if t != 0 {
		goto Q
	}
R:
	ap = 0
S:
	if ap != 0 {
		goto T
	}
	aq = 6
U:
	ar = aq
	goto A
M:
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	F = bv
	goto N
O:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	G = bx
	goto P
Q:
	H = F
	I = G
	am = t
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	an = by - bz
	if an != 0 {
		ap = an
		goto S
	}
	J = 1
	ao = am - J
	if ao != 0 {
		H = H + J
		I = I + J
		am = ao
		goto V
	}
	goto R
T:
	aq = 0
	goto U
B:
	m.StepsLeft = b
	return h
}
func Fn9725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, c, e int32
	var y, z, p, A, q, aj, ak, al, am, an, ao, ap, r, aq, ar, B int32
	var as, C, D, s, n, k, at, E, t, au, F, av, aw, o, ax, G int32
	var H, I, ay, az, u, aA, J, K, aB, L, aC, h, i, l, N, aD int32
	var aE, v, aF, aG, aH, w, x, aI, aJ, O, aK, P, aL, aM, aN, Q int32
	var j, aO, R, S, T, U, V, W, aP, aQ, aR, aS, aT, aU, f, aV int32
	var aW, aX int32
	g = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	c = l0
	e = l1
	y = g
	z = g
	p = g
	A = g
	q = g
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	r = g
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	s = y
	n = z
	k = A
k:
	at = m.G1
	if n != 0 {
		goto l
	}
	E = 1
m:
	t = 0
	au = m.G1
	if base.B2i32(au == t)|base.B2i32(r == t) != 0 {
		goto n
	}
	F = t
o:
	if F != 0 {
		goto p
	}
	o = s
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	h = c
	i = o
	l = n
	N = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	v = N
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	w = v
	x = q
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
	P = i
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
b:
	aN = m.G1
	if aN != 0 {
		goto A
	}
	Q = 0
B:
	j = Q
a:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	e = ai
	y = ad
	z = ae
	p = af
	A = ag
	q = ah
	goto g
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = W
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 28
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
	r = ap
	goto i
j:
	ar = m.G0
	B = ar - 16
	m.G0 = B
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	C = 127
	D = int32(uint32(as)>>22) & C
	s = D
	n = base.B2i32(D != C)
	k = B
	goto k
l:
	E = at
	goto m
n:
	F = E
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		R = c
		S = s
		T = n
		U = p
		V = q
		W = 0
		goto c
	}
	o = av
	goto q
r:
	G = c + 16
	H = 0
	if o < H {
		u = H
		goto d
	}
	I = o & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if ay <= I {
		u = 0
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[7])))
	u = az
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = 0
	K = base.B2i32(aA&32 == J)
	if K == J {
		goto D
	}
	L = G
E:
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = aC
	i = u
	l = L
	N = K
	goto s
D:
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	L = aB
	goto E
t:
	if h != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(i+12)))
		v = base.B2i32(aE != 1)
		goto u
	}
	j = 3
	goto a
v:
	if v != 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	if aG&1 != 0 {
		goto e
	}
	if h != 1 {
		j = e
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aH == 32 {
		goto b
	}
	j = e
	goto a
e:
	w = h + l
	x = k + 12
	goto w
x:
	m.StepsLeft = b - 1
	aJ = Fn4669(m, l, w, x, i)
	a = m.M
	b = m.StepsLeft
	O = 1
	aK = m.G1
	if aK == O {
		R = h
		S = i
		T = l
		U = w
		V = x
		W = O
		goto c
	}
	P = aJ
	goto y
z:
	if P != 32 {
		j = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aM != h {
		j = e
		goto a
	}
	goto b
A:
	Q = e
	goto B
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
}
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, N, O, P, Q, R, i, S, T, U, V, g, d, e, D, W int32
	var X, Y, Z, aa, ab, ac, h, ad, ae, E, b, F, af, ag, ah, ai int32
	var G, aj, ak, al, am, H, f, an, I, u, ao, ap, aq, ar, as, at int32
	var j, au, av, aw, ax, v, w, x, y, ay, az, aA, aB, aC, aD, aE int32
	var aF, J, z, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO, aP, aQ, K int32
	var aR, aS, l, aT, aU, aV, n, aW, aX, aY, A, aZ, B, C, a0, a1 int32
	var a2, L, a3, o, p, q, r, a4, a5, a6, a7, a8, a9, s, ba, bb int32
	var bc int32
	_ = aj
	t = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	g = l0
	d = l1
	e = l2
	D = t
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	h = t
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	b = D
	F = t
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	ai = m.G1
	G = 0
	if base.B2i32(ai == G)|base.B2i32(h == G) != 0 {
		goto l
	}
b:
	al = m.G1
	if al == 0 {
		goto m
	}
	f = e
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	u = g
p:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	l = u
c:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	n = l
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	A = n
w:
	aZ = m.G1
	if aZ == 0 {
		goto x
	}
	B = A
	C = d
y:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	L = f
A:
	a3 = m.G1
	if a3 == 0 {
		goto B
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
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g = S
	d = T
	e = U
	D = V
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = r
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = c
	return 0
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = ac
	goto g
h:
	ae = m.G0
	E = ae - 32
	m.G0 = E
	b = E
	F = base.B2i32(e == 0)
	goto i
j:
	if F != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+68)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag&16777215<<4)+uint32(_consts[70])))
	if base.B2i32(ah == 0) == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = c - 1
	aj = Fn4622(m, e)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		o = g
		p = d
		q = e
		r = 0
		goto a
	}
	goto b
m:
	if e == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+68)))
	H = am & 16777215
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1610612736
	f = H
	goto n
C:
	H = 0
	goto D
o:
	if g != 0 {
		l = g
		goto c
	}
	I = 25404899
	if d == 0 {
		l = I
		goto c
	}
	u = I
	goto p
q:
	ap = m.G1
	if ap == 2 {
		goto E
	}
	v = 25299558
	w = 755
	x = 25209693
	y = 25343082
F:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto G
	}
	J = 0
H:
	if base.B2i32(ay == 0)|base.B2i32(J == 0) != 0 {
		goto I
	}
J:
	aH = m.G1
	if aH == 0 {
		goto K
	}
L:
	K = 1
	aR = m.G1
	if aR == K {
		o = u
		p = d
		q = f
		r = K
		goto a
	}
	goto r
E:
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
	v = au
	w = av
	x = aw
	y = ax
	goto F
M:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	goto L
G:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = aF
	goto H
I:
	z = 0
	m.StepsLeft = c - 1
	Fn5136(m, v, w, x, y, z, z)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto M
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
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f<<22 | -1073733627
	aV = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(aV)
	n = b + 4
	goto u
v:
	m.StepsLeft = c - 1
	aX = Fn9558(m, n)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		o = n
		p = d
		q = f
		r = 2
		goto a
	}
	A = aX
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = b + 4
	C = b + 30
	goto y
z:
	m.StepsLeft = c - 1
	a1 = Fn9532(m, 28519984, B, C)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = B
		p = C
		q = f
		r = 3
		goto a
	}
	L = a1
	goto A
B:
	m.G0 = b + 32
	m.StepsLeft = c
	return L
}
func Fn10054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ag, ah, ai, aj, ak, p, al, am, an, ao, i, A, q, N, ap int32
	var aq, ar, as, at, au, av, e, aw, ax, j, d, ay, O, az, aA, aB int32
	var aC, aD, r, aE, aF, aG, aH, c, s, k, B, aI, aJ, aK, aL, aM int32
	var aN, aO, P, aP, aQ, C, aR, Q, D, aS, R, aT, aU, E, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, t, a3, a4, a5, S, a6, f, a7, F, a8 int32
	var a9, T, ba, u, bb, bc, bd, g, be, v, bf, G, H, bg, U, bh int32
	var bi, bj, bk, bl, V, bm, bn, I, w, bo, bp, bq, br, bs, bt, bu int32
	var W, bv, bw, X, bx, Y, by, bz, bA, bB, bC, bD, bE, bF, Z, bG int32
	var bH, bI, bJ, bK, h, bL, bM, bN, aa, bO, bP, bQ, bR, bS, ab, bT int32
	var bU, J, x, bV, bW, bX, bY, bZ, b0, b1, ac, b2, b3, ad, b4, ae int32
	var b5, b6, b7, b8, b9, ca, cb, cc, af, cd, ce, cf, cg, ch, y, ci int32
	var l, n, o, cj, ck, cl, cm, cn, co, z, cp, cq, cr int32
	var K int64
	L = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	i = l0
	A = l1
	q = l2
	N = L
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	e = L
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	d = N
j:
	ay = m.G1
	O = 0
	if base.B2i32(ay == O)|base.B2i32(e == O) != 0 {
		goto k
	}
	f = q
l:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	T = i
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	u = T
p:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
	g = f
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	v = u
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	H = g
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	h = H
z:
	bL = m.G1
	if bL|h&2 == 0 {
		goto A
	}
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	y = h
b:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = al
	A = ao
	q = am
	N = an
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = o
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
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
	e = av
	goto h
i:
	ax = m.G0
	j = ax - 32
	m.G0 = j
	K = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(j))) = K
	d = j
	goto j
k:
	az = m.G1
	if az == 2 {
		goto G
	}
	c = d
	s = i
	k = A
	B = q
H:
	aI = m.G1
	if aI == 2 {
		goto I
	}
	P = 0
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	C = B
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
	D = s
N:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(P == R) != 0 {
		goto O
	}
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	E = D
c:
	aV = m.G1
	if aV == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		l = i
		n = q
		o = 0
		goto a
	}
	f = S
	goto l
G:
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
	c = aE
	s = aF
	k = aG
	B = aH
	goto H
S:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	S = 0
	goto d
I:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto J
K:
	m.StepsLeft = b - 1
	aQ = Fn4619(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	C = aQ
	goto L
M:
	if s != 0 {
		E = s
		goto c
	}
	Q = 25404899
	if k == 0 {
		E = Q
		goto c
	}
	D = Q
	goto N
O:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = C<<22 | -1073733627
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = k
	*(*int32)(unsafe.Add(a, uint32(c+16))) = E
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aW
	S = c
	goto d
m:
	F = 1
	m.StepsLeft = b - 1
	a8 = Fn10016(m, f, F)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == F {
		l = i
		n = f
		o = F
		goto a
	}
	T = a8
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = d + 24 | 1
	goto p
q:
	m.StepsLeft = b - 1
	bc = Fn9531(m, 28484744, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		l = u
		n = f
		o = 2
		goto a
	}
	g = bc
	goto r
s:
	if g != 0 {
		v = base.B2i32(g&1 == 0)
		goto t
	}
	y = 2
	goto b
u:
	if v != 0 {
		h = g
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if G&255 == 14 {
		y = G
		goto b
	}
	H = G
	goto v
w:
	U = 0
	bh = m.G1
	if bh == 2 {
		goto T
	}
	I = 25237308
	w = U
U:
	bo = m.G1
	if bo == 2 {
		goto V
	}
	W = U
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
Y:
	bx = m.G1
	Y = 0
	if base.B2i32(bx == Y)|base.B2i32(W == Y) != 0 {
		goto Z
	}
aa:
	bz = m.G1
	if bz == 0 {
		goto ab
	}
ac:
	bJ = m.G1
	if bJ == 1 {
		l = v
		n = H
		o = 3
		goto a
	}
	goto x
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	I = bm
	w = bn
	goto U
ad:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = w
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	goto ac
V:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	W = bu
	goto W
X:
	bw = m.G0
	X = bw - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = w
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5127(m, I, w)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if bM&31 == 20 {
		y = h
		goto b
	}
	goto B
C:
	aa = 0
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	J = 25237308
	x = aa
af:
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	ac = aa
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
aj:
	b4 = m.G1
	ae = 0
	if base.B2i32(b4 == ae)|base.B2i32(ac == ae) != 0 {
		goto ak
	}
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
an:
	cg = m.G1
	if cg == 1 {
		l = v
		n = h
		o = 4
		goto a
	}
	goto D
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	J = bT
	x = bU
	goto af
ao:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(af))) = J
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = x
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	goto an
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ac = b1
	goto ah
ai:
	b3 = m.G0
	ad = b3 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = x
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5127(m, J, x)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = d + 32
	m.StepsLeft = b
	return y
}
func Fn10254(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, F, Y, Z, aa, aO int32
	var aP, aQ, aR, aS, aT, aU, g, aV, aW, ab, ac, aX, ad, ae, aY, af int32
	var c, l, G, n, aZ, a0, o, a1, ag, p, a2, a3, a4, a5, a6, q int32
	var a7, a8, a9, ba, H, r, s, ah, bb, bc, bd, be, bf, bg, bh, I int32
	var bi, bj, ai, h, bk, aj, bl, bm, J, bn, K, bo, L, bp, bq, ak int32
	var br, al, am, bs, bt, bu, bv, bw, bx, t, by, bz, bA, an, bB, e int32
	var bC, bD, ao, ap, u, bE, bF, bG, bH, bI, bJ, N, bK, bL, bM, f int32
	var v, w, bN, bO, bP, bQ, bR, bS, bT, aq, bU, ar, bV, bW, as, x int32
	var O, bX, bY, at, bZ, b0, P, y, b1, au, i, av, b2, Q, R, d int32
	var b3, b4, aw, S, b5, T, U, b6, ax, b7, b8, b9, ca, cb, cc, cd int32
	var ce, V, cf, cg, ch, ay, ci, cj, ck, z, cl, cm, cn, az, co, aA int32
	var cp, cq, cr, aB, cs, aC, aD, ct, W, X, aE, cu, cv, cw, A, B int32
	var C, D, cx, cy, cz, cA, cB, cC, E, cD, cE, cF int32
	_ = b7
	j = 0
	aF = m.G1
	if aF == 2 {
		goto j
	}
	F = l0
	Y = j
	Z = j
	aa = j
k:
	aO = m.G1
	if aO == 2 {
		goto l
	}
	g = j
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	c = F
	l = Y
	G = Z
	n = aa
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	o = G
q:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(g == ag) != 0 {
		goto r
	}
	e = o
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	u = l
u:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	z = u
y:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	az = z
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	W = c
	X = az
	aE = e
C:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
a:
	cw = m.G1
	if cw == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = aK
	Y = aN
	Z = aL
	aa = aM
	goto k
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = D
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	m.StepsLeft = b
	return
l:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto m
n:
	aW = m.G0
	ab = 16
	ac = aW - ab
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, uint32(F+ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(aX+36)))
	ae = ad + 160
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = 3
	c = ad
	l = ae
	G = base.B2i32(aY&af == af)
	n = ac
	goto o
p:
	if G != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[71]))
	o = a0
	goto q
r:
	p = 0
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	H = o
	r = p
	s = p
	ah = p
H:
	bb = m.G1
	if bb == 2 {
		goto I
	}
	I = p
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	h = ah
L:
	bk = m.G1
	aj = 0
	if base.B2i32(bk == aj)|base.B2i32(I == aj) != 0 {
		goto M
	}
	J = r
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	K = J
P:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(I == 1) != 0 {
		goto Q
	}
	ak = s
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bB = m.G1
	if bB == 1 {
		A = c
		B = l
		C = o
		D = 0
		goto b
	}
	e = an
	goto s
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H = a7
	r = ba
	s = a8
	ah = a9
	goto H
g:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	an = 0
	goto f
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	I = bh
	goto J
K:
	bj = m.G0
	ai = bj - 16
	m.G0 = ai
	h = ai
	goto L
M:
	m.StepsLeft = b - 1
	bl = Fn9576(m, r, s)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		al = r
		am = 0
		goto g
	}
	J = bl
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	K = h + 12
	goto P
Q:
	L = 1
	m.StepsLeft = b - 1
	bp = Fn7690(m, L, K, H)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == L {
		al = K
		am = L
		goto g
	}
	ak = bp
	goto R
S:
	m.G0 = h + 16
	an = ak
	goto f
t:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = 3
	if bD&ao == ao {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	u = ap
	goto u
v:
	bF = m.G1
	if bF == 2 {
		goto T
	}
	f = u
	v = e
	w = 10
U:
	bN = m.G1
	if bN == 2 {
		goto V
	}
	aq = 0
W:
	bU = m.G1
	if bU == 0 {
		goto X
	}
	R = f
	d = w
Y:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	T = R
	U = d
aa:
	b6 = m.G1
	ax = 0
	if base.B2i32(b6 == ax)|base.B2i32(aq == ax) != 0 {
		goto ab
	}
c:
	ay = 1
	ci = m.G1
	if ci == ay {
		A = c
		B = u
		C = e
		D = ay
		goto b
	}
	goto w
T:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f = bK
	v = bL
	w = bM
	goto U
ac:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto c
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aq = bT
	goto W
X:
	if w == 10 {
		goto ad
	}
	Q = w
ae:
	R = base.B2i32(v == Q)
	d = Q
	goto Y
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	as = bV + bW<<2
	if uint32(ar) < uint32(as) {
		goto af
	}
ag:
	i = 0
d:
	if i != 0 {
		goto ah
	}
	av = f + 76
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	Q = b2
	goto ae
af:
	x = ar
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bX&128 != 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x+8)))
	at = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+at)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+84))))
	switch b0&31 - at {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
e:
	au = x + 28
	if uint32(au) < uint32(as) {
		x = au
		goto aj
	}
	goto ag
al:
	P = O - 12
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	if y == 0 {
		goto h
	}
	if y&3 != 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b1&31 == 26 {
		goto e
	}
	i = P
	goto d
ak:
	i = O - 12
	goto d
h:
	if y&1 == 0 {
		i = P
		goto d
	}
	goto e
ah:
	av = i
	goto ai
Z:
	if R != 0 {
		goto c
	}
	if d == 0 {
		S = d
		goto i
	}
	if d&3 != 0 {
		S = d
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b4&31 == 26 {
		goto am
	}
	aw = d
an:
	S = aw
i:
	b5 = *(*int32)(unsafe.Add(a, _consts[72]))
	T = b5
	U = S
	goto aa
am:
	aw = 2
	goto an
ab:
	m.StepsLeft = b - 1
	b7 = Fn10742(m, v, T, U)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ac
	}
	goto c
x:
	ck = *(*int32)(unsafe.Add(a, uint32(c+180)))
	z = ck
	goto y
z:
	m.StepsLeft = b - 1
	cm = Fn4046(m, z, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		A = c
		B = z
		C = e
		D = 2
		goto b
	}
	az = cm
	goto A
B:
	aA = c + 160
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cq = cp & 127
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aB = cr + 16
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cs | 2
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c+192)))
	if aD == 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+196)))
	W = ct
	X = aD
	aE = aC
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		A = W
		B = X
		C = aE
		D = 3
		goto b
	}
	goto a
E:
	m.G0 = n + 16
	goto F
}
func Fn10288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ah, ai, aj, ak, al, n, am, an, ao, ap, aq, o, j, p, t int32
	var u, ar, as, at, au, av, aw, ax, d, ay, K, az, L, aA, aB, N int32
	var aC, e, aD, B, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, C int32
	var v, D, O, P, aO, aP, aQ, aR, aS, aT, aU, Q, aV, aW, E, F int32
	var w, aX, R, aY, aZ, S, a0, a1, T, a2, a3, a4, a5, a6, a7, r int32
	var a8, a9, ba, U, V, bb, c, bc, bd, x, W, be, bf, bg, X, bh int32
	var k, bi, y, bj, Y, Z, bk, G, H, bl, aa, bm, bn, bo, bp, bq int32
	var br, bs, ab, bt, bu, bv, bw, bx, by, bz, ac, bA, bB, z, bC, ad int32
	var bD, bE, I, bF, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, af int32
	var bQ, l, bR, bS, bT, bU, bV, bW, J, bX, ag, bY, bZ, f, g, h int32
	var i, b0, b1, b2, b3, b4, b5, s, b6, b7, b8 int32
	_, _, _ = bS, bV, bY
	A = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	o = l0
	j = l1
	p = l2
	t = A
	u = A
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	d = A
i:
	ay = m.G1
	if p != 0 {
		goto j
	}
	K = 1
k:
	if K != 0 {
		goto l
	}
	e = o
m:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	c = u
o:
	bc = m.G1
	bd = m.G1
	if bd != 0 {
		goto p
	}
	x = base.B2i32(c != 10)
q:
	if x != 0 {
		goto r
	}
	W = 1
s:
	if W != 0 {
		goto t
	}
	k = e
u:
	bi = m.G1
	if bi != 0 {
		goto v
	}
	y = base.B2i32(c == 0)
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	H = y
y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	l = H
A:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
C:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
E:
	J = l
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
c:
	m.StepsLeft = b
	return
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = am
	j = aq
	p = an
	t = ao
	u = ap
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = i
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = ax
	goto i
j:
	K = ay
	goto k
l:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(d == L) != 0 {
		goto H
	}
	N = o
I:
	aC = m.G1
	if aC == 0 {
		goto J
	}
	e = N
	goto m
H:
	m.StepsLeft = b - 1
	aA = Fn6067(m, o, j, 6)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		f = o
		g = t
		h = u
		i = 0
		goto a
	}
	N = aA
	goto I
J:
	m.StepsLeft = b
	return
n:
	B = 0
	aE = m.G1
	if aE == 2 {
		goto K
	}
	C = e
	v = j
	D = 10
	O = B
	P = B
L:
	aO = m.G1
	if aO == 2 {
		goto M
	}
	Q = B
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
	F = O
	w = P
P:
	aX = m.G1
	R = 0
	if base.B2i32(aX == R)|base.B2i32(Q == R) != 0 {
		goto Q
	}
	S = v
R:
	a0 = m.G1
	if a0 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	bb = m.G1
	if bb == V {
		f = e
		g = t
		h = u
		i = V
		goto a
	}
	c = U
	goto o
K:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = aJ
	v = aK
	D = aL
	O = aN
	P = aM
	goto L
T:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	U = 0
	goto d
M:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	Q = aU
	goto N
O:
	aW = m.G0
	E = aW - 16
	m.G0 = E
	F = E + 12
	w = E
	goto P
Q:
	m.StepsLeft = b - 1
	aY = Fn6050(m, C, v, F)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto T
	}
	S = aY
	goto R
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.G0 = w + 16
	if S != 0 {
		goto U
	}
	T = D
V:
	U = T
	goto d
U:
	T = a1
	goto V
p:
	x = t
	goto q
r:
	W = bc
	goto s
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 2) != 0 {
		goto W
	}
	X = e
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	k = X
	goto u
W:
	m.StepsLeft = b - 1
	bf = Fn6067(m, e, j, p)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		f = e
		g = x
		h = c
		i = 2
		goto a
	}
	X = bf
	goto X
Y:
	m.StepsLeft = b
	return
v:
	y = x
	goto w
x:
	if y != 0 {
		G = y
		goto b
	}
	Y = c & 3
	if Y != 0 {
		G = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = base.B2i32(Z&31 != 8)
	if Z&31 != 8 {
		G = bk
		goto b
	}
	J = c
	goto F
b:
	H = G
	goto y
z:
	aa = 0
	bm = m.G1
	if bm == 2 {
		goto Z
	}
	ab = aa
aa:
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	ac = aa
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	z = ab
ae:
	bC = m.G1
	ad = 0
	if base.B2i32(bC == ad)|base.B2i32(ac == ad) != 0 {
		goto af
	}
	I = z
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bQ = m.G1
	if bQ == 1 {
		f = k
		g = H
		h = c
		i = 3
		goto a
	}
	l = af
	goto A
Z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ab = bs
	goto aa
ai:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + ae
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + ae
	af = 0
	goto e
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ac = bz
	goto ac
ad:
	bB = *(*int32)(unsafe.Add(a, _consts[19]))
	z = bB
	goto ae
af:
	m.StepsLeft = b - 1
	bD = Fn5665(m, z, 8, 40)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ai
	}
	I = bD
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(I+12))) = 2
	af = I
	goto e
B:
	m.StepsLeft = b - 1
	bS = Fn6067(m, l, c, 6)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		f = k
		g = l
		h = c
		i = 4
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	bV = Fn6067(m, k, j, l)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		f = k
		g = l
		h = c
		i = 5
		goto a
	}
	goto E
G:
	ag = 6
	m.StepsLeft = b - 1
	bY = Fn6067(m, J, p, ag)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = k
		g = J
		h = c
		i = ag
		goto a
	}
	goto c
	goto c
}
func Fn10379(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, d, G, H int32
	var j, s, t, ar, as, at, au, av, aw, ax, l, ay, I, az, n, o int32
	var aA, J, aB, aC, g, aD, K, L, N, c, h, k, O, aE, p, P int32
	var Q, R, aF, aG, S, aH, aI, aJ, aK, aL, T, aM, aN, u, U, aO int32
	var aP, aQ, aR, aS, aT, aU, V, aV, aW, q, aX, v, w, aY, W, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, X, a7, a8, a9, Y, ba, bb, Z, bc int32
	var aa, bd, be, bf, bg, bh, ab, bi, bj, x, ac, bk, bl, bm, bn, bo int32
	var bp, bq, ad, br, bs, r, bt, y, z, bu, ae, bv, bw, bx, by, bz int32
	var bA, bB, bC, af, bD, bE, bF, bG, bH, A, B, C, D, E, F, bI int32
	var bJ, bK, bL, bM, bN, i, bO, bP, bQ int32
	e = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	d = l0
	G = e
	H = e
	j = e
	s = e
	t = e
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	l = e
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	n = G
	o = H
i:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(l == J) != 0 {
		goto j
	}
	g = s
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(d+24)))
	N = K - L
	c = L
	h = N
	k = K
	O = base.B2i32(1073741824 <= uint32(N))
m:
	aE = m.G1
	if O|aE == 0 {
		goto n
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	Z = j
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = al
	G = aq
	H = am
	j = an
	s = ap
	t = ao
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = F
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = E
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
	m.StepsLeft = b
	return
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = ax
	goto g
h:
	I = d + 16
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	n = I
	o = az << 1
	goto i
j:
	m.StepsLeft = b - 1
	aB = Fn5762(m, o, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = n
		B = o
		C = j
		D = s
		E = t
		F = 0
		goto a
	}
	g = aB
	goto k
l:
	c = n
	h = o
	k = t
	O = j
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if c == k {
		goto b
	}
	P = h << 2
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, g, c<<2+p, P)
b:
	if 1073741824 <= uint32(c) {
		Z = p
		goto r
	}
	if c == 0 {
		goto c
	}
	Q = c << 2
	if Q == 0 {
		goto c
	}
	base.MemoryCopy(m, g+h<<2, p, Q)
c:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+28))) = g
	m.StepsLeft = b - 1
	Fn5863(m, p, k<<2)
	a = m.M
	b = m.StepsLeft
	R = d + 16
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF << 1
	m.StepsLeft = b
	return
o:
	S = 0
	aH = m.G1
	if aH == 2 {
		goto v
	}
	u = 4
	U = S
w:
	aO = m.G1
	if aO == 2 {
		goto x
	}
	V = S
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	v = u
	w = U
A:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(V == W) != 0 {
		goto B
	}
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
E:
	Y = 1
	ba = m.G1
	if ba == Y {
		A = c
		B = h
		C = j
		D = g
		E = k
		F = Y
		goto a
	}
	goto p
v:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u = aM
	U = aN
	goto w
F:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = w
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	goto E
x:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = aU
	goto y
z:
	aW = m.G0
	q = aW - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	v = aX
	w = q
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, v, 25350671, w)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = 0
	bd = m.G1
	if bd == 2 {
		goto G
	}
	x = 4
	ac = aa
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	ad = aa
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	y = x
	z = ac
L:
	bu = m.G1
	ae = 0
	if base.B2i32(bu == ae)|base.B2i32(ad == ae) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
P:
	bG = m.G1
	if bG == 1 {
		A = c
		B = h
		C = Z
		D = g
		E = k
		F = 2
		goto a
	}
	goto t
G:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	bj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	x = bi
	ac = bj
	goto H
Q:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = z
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto P
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ad = bq
	goto J
K:
	bs = m.G0
	r = bs - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	y = bt
	z = r
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, y, 25350671, z)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, cl, cm, cn, co, cp, r, cq, cr, cs, ct, cu, j, c, at, s int32
	var a8, cv, cw, cx, cy, cz, cA, cB, d, cC, cD, t, cE, a9, cF, ba int32
	var k, cG, cH, cI, cJ, cK, u, cL, cM, cN, cO, cP, bb, bc, bd, au int32
	var G, cQ, cR, cS, cT, cU, cV, cW, H, cX, cY, be, cZ, c0, v, I int32
	var J, c1, bf, c2, bg, c3, c4, av, c5, K, c6, bh, L, c7, c8, bi int32
	var c9, w, da, bj, bk, aw, ax, db, dc, dd, bl, de, bm, df, ay, az int32
	var aA, aB, dg, dh, di, dj, dk, dl, x, dm, dn, do, bn, dp, aC, dq int32
	var e, dr, ds, dt, bo, bp, du, N, dv, dw, dx, dy, dz, O, dA, dB int32
	var dC, dD, P, aD, aE, aF, dE, dF, dG, dH, dI, dJ, dK, aG, dL, dM int32
	var Q, dN, bq, br, dO, dP, y, dQ, dR, dS, dT, aH, aI, aJ, dU, dV int32
	var bs, dW, bt, dX, bu, bv, bw, bx, by, dY, dZ, d0, d1, d2, d3, R int32
	var d4, d5, d6, bz, bA, d7, aK, d8, S, d9, T, ea, eb, ec, ed, ee int32
	var U, ef, eg, eh, ei, l, aL, aM, bB, ej, ek, el, em, en, eo, ep int32
	var z, eq, er, bC, A, es, bD, et, eu, V, ev, ew, W, n, ex, X int32
	var ey, bE, ez, aN, eA, eB, eC, aO, eD, bF, eE, eF, eG, bG, eH, eI int32
	var bH, aP, eJ, eK, aQ, eL, Y, Z, aa, eM, eN, eO, eP, eQ, eR, ab int32
	var eS, eT, eU, bI, eV, ac, eW, bJ, eX, eY, eZ, e0, e1, bK, e2, e3 int32
	var ad, bL, e4, e5, e6, e7, e8, e9, fa, bM, fb, fc, bN, B, fd, fe int32
	var aR, bO, ff, aS, bP, aT, fg, bQ, fh, fi, aU, fj, fk, fl, fm, fn int32
	var fo, fp, bR, fq, fr, fs, bS, ft, o, fu, ae, fv, fw, fx, fy, fz int32
	var af, fA, fB, fC, fD, p, aV, aW, bT, fE, fF, fG, fH, fI, fJ, fK int32
	var C, fL, fM, bU, D, fN, bV, fO, fP, ag, fQ, fR, ah, q, fS, ai int32
	var fT, bW, fU, aX, fV, fW, fX, aY, fY, bX, fZ, f0, f1, bY, f2, f3 int32
	var bZ, aZ, f4, f5, a0, f6, aj, ak, al, f7, f8, f9, ga, gb, gc, am int32
	var gd, ge, gf, b0, gg, an, gh, b1, gi, gj, gk, gl, gm, b2, gn, gp int32
	var ao, b3, gq, gr, gs, gt, gu, gv, gw, b4, gx, gy, b5, E, gz, gA int32
	var a1, b6, gB, a2, b7, a3, gC, b8, gD, gE, a4, gF, gG, gH, gI, gJ int32
	var gK, gL, b9, gM, gN, gO, ca, gP, ap, gQ, cb, gR, gS, gT, gU, gV int32
	var cc, gW, gX, aq, cd, gY, gZ, g0, g1, g2, g3, g4, ce, g5, g6, ar int32
	var as, g7, cf, g8, g9, cg, ha, hb, hc, hd, he, hf, hg, ch, hh, hi int32
	var hj, ci, hk, cj, a5, ck, hl, hm, a6, hn, ho, f, g, h, i, hp int32
	var hq, hr, hs, ht, hu, F, hv, hw, hx int32
	a7 = 0
	cl = m.G1
	if cl == 2 {
		goto r
	}
	j = l0
	c = l1
	at = l2
	s = l3
	a8 = a7
s:
	cv = m.G1
	if cv == 2 {
		goto t
	}
	d = a7
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
	t = a8
w:
	cE = m.G1
	if t != 0 {
		goto x
	}
	a9 = 1
y:
	if a9 != 0 {
		goto z
	}
	e = t
A:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto B
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bo = dt
C:
	if bo != 0 {
		goto D
	}
	bp = 1
E:
	if bp != 0 {
		goto F
	}
	S = j
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	ac = S
I:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	o = ac
K:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	an = c
M:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
	ap = an
O:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	cj = o
Q:
	a5 = cj
	ck = ap
R:
	hl = m.G1
	if hl == 0 {
		goto S
	}
	a6 = ck
T:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 7) != 0 {
		goto U
	}
e:
	m.StepsLeft = b
	return
r:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = cq
	c = cu
	at = cr
	s = cs
	a8 = ct
	goto s
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = i
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 20
	m.StepsLeft = b
	return
t:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	d = cB
	goto u
v:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	t = base.B2i32(cD != 2)
	goto w
x:
	a9 = cE
	goto y
z:
	cF = m.G1
	ba = 0
	if base.B2i32(cF == ba)|base.B2i32(d == ba) != 0 {
		goto V
	}
	aC = t
W:
	dq = m.G1
	if dq == 0 {
		goto X
	}
Y:
	e = aC
	goto A
V:
	k = 0
	cG = m.G1
	if cG == 2 {
		goto Z
	}
	bb = k
	bc = k
	bd = k
	au = k
	G = k
aa:
	cQ = m.G1
	if cQ == 2 {
		goto ab
	}
	H = k
ac:
	cX = m.G1
	if cX == 0 {
		goto ad
	}
	v = bb
	I = bc
	J = bd
ae:
	c1 = m.G1
	if I != 0 {
		goto af
	}
	bf = 1
ag:
	if bf != 0 {
		goto ah
	}
	K = v
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	L = I
ak:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(H == 1) != 0 {
		goto al
	}
	w = K
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	aw = L
	ax = G
ao:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(H == 2) != 0 {
		goto ap
	}
	bl = au
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
as:
	bm = w
at:
	df = m.G1
	if df == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dp = m.G1
	if dp == 1 {
		f = j
		g = c
		h = t
		i = 0
		goto a
	}
	aC = bn
	goto W
Z:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bb = cL
	bc = cP
	bd = cM
	au = cO
	G = cN
	goto aa
d:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aB
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = au
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	bn = 0
	goto f
ab:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	H = cW
	goto ac
ad:
	cY = m.G0
	be = cY - 16
	m.G0 = be
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	c0 = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	v = cZ
	I = base.B2i32(c0 == 0)
	J = be
	goto ae
af:
	bf = c1
	goto ag
ah:
	c2 = m.G1
	bg = 0
	if base.B2i32(c2 == bg)|base.B2i32(H == bg) != 0 {
		goto av
	}
	av = v
aw:
	c5 = m.G1
	if c5 == 0 {
		bm = av
		goto at
	}
	K = av
	goto ai
av:
	m.StepsLeft = b - 1
	c3 = Fn5665(m, v, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		ay = v
		az = I
		aA = G
		aB = 0
		goto d
	}
	av = c3
	goto aw
aj:
	m.StepsLeft = b - 1
	bh = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bh
	L = bh
	goto ak
al:
	m.StepsLeft = b - 1
	c8 = Fn5664(m, L, K, 7, 24)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c9 = m.G1
	if c9 == bi {
		ay = K
		az = L
		aA = G
		aB = bi
		goto d
	}
	w = c8
	goto am
an:
	bj = w + 20
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = w + 12
	*(*int64)(unsafe.Add(a, uint32(bk))) = 0
	aw = bj
	ax = bk
	goto ao
ap:
	m.StepsLeft = b - 1
	dc = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ay = w
		az = aw
		aA = ax
		aB = 2
		goto d
	}
	bl = dc
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl
	goto as
au:
	m.G0 = J + 16
	bn = bm
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	goto Y
B:
	bo = e
	goto C
D:
	bp = dr
	goto E
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 1) != 0 {
		goto ax
	}
	aK = j
ay:
	d8 = m.G1
	if d8 == 0 {
		a5 = aK
		ck = c
		goto R
	}
	S = aK
	goto G
ax:
	N = 0
	dv = m.G1
	if dv == 2 {
		goto az
	}
	P = c
	aD = N
	aE = N
	aF = N
aA:
	dE = m.G1
	if dE == 2 {
		goto aB
	}
	aG = N
aC:
	dL = m.G1
	if dL == 0 {
		goto aD
	}
	Q = P
aE:
	dN = m.G1
	bq = 0
	if base.B2i32(dN == bq)|base.B2i32(aG == bq) != 0 {
		goto aF
	}
aG:
	dP = m.G1
	if dP == 0 {
		goto aH
	}
	y = Q
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	aH = aD
	aI = aE
	aJ = aF
aK:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aG == 1) != 0 {
		goto aL
	}
	bt = y
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = 1
	d7 = m.G1
	if d7 == bA {
		f = j
		g = c
		h = e
		i = bA
		goto a
	}
	aK = bz
	goto ay
az:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	dB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = dA
	aD = dD
	aE = dB
	aF = dC
	goto aA
h:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = by
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bv
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bz = 0
	goto g
aB:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aG = dK
	goto aC
aD:
	if P != 0 {
		y = P
		goto aI
	}
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = dM
	goto aE
aF:
	br = 0
	m.StepsLeft = b - 1
	Fn5099(m, Q, 25235615, br)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bu = Q
		bv = aD
		bw = aE
		bx = aF
		by = br
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dR = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	dS = Fn12754(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dT = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aH = dS
	aI = dT
	aJ = dR
	goto aK
aL:
	m.StepsLeft = b - 1
	dV = Fn9554(m, aJ, y, aH, aI)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dW = m.G1
	if dW == bs {
		bu = y
		bv = aH
		bw = aI
		bx = aJ
		by = bs
		goto h
	}
	bt = dV
	goto aM
aN:
	bz = bt
	goto g
H:
	T = 0
	ea = m.G1
	if ea == 2 {
		goto aO
	}
	l = S
	aL = T
	aM = T
	bB = T
aP:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	z = T
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	A = bB
aT:
	es = m.G1
	bD = 0
	if base.B2i32(es == bD)|base.B2i32(z == bD) != 0 {
		goto aU
	}
	V = aM
aV:
	ev = m.G1
	if ev == 0 {
		goto aW
	}
	W = aL
	n = V
aX:
	ex = m.G1
	if ex == 0 {
		goto aY
	}
	X = W
aZ:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(z == 1) != 0 {
		goto a0
	}
a1:
	aN = X
a2:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(z == 2) != 0 {
		goto a3
	}
	aO = aN
a4:
	eD = m.G1
	if aO != 0 {
		goto a5
	}
	bF = 1
a6:
	if bF != 0 {
		goto a7
	}
	aP = n
a8:
	eJ = m.G1
	if eJ == 0 {
		goto a9
	}
ba:
	aQ = aP
i:
	eL = m.G1
	if eL == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eV = m.G1
	if eV == 1 {
		f = S
		g = c
		h = e
		i = 2
		goto a
	}
	ac = bI
	goto I
aO:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(U)))
	eg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l = ef
	aL = ei
	aM = eg
	bB = eh
	goto aP
b:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = aa
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	bI = 0
	goto j
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	z = ep
	goto aR
aS:
	er = m.G0
	bC = er - 16
	m.G0 = bC
	A = bC
	goto aT
aU:
	m.StepsLeft = b - 1
	et = Fn4650(m, l)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		Y = aL
		Z = aM
		aa = 0
		goto b
	}
	V = et
	goto aV
aW:
	if V != 0 {
		aQ = V
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, _consts[35]))
	W = ew
	n = 0
	goto aX
aY:
	if W != 0 {
		aN = W
		goto a2
	}
	X = A + 12
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn11517(m, X)
	a = m.M
	b = m.StepsLeft
	bE = 1
	ez = m.G1
	if ez == bE {
		Y = X
		Z = n
		aa = bE
		goto b
	}
	goto a1
a3:
	m.StepsLeft = b - 1
	eB = Fn4635(m, l)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		Y = aN
		Z = n
		aa = 2
		goto b
	}
	aO = eB
	goto a4
a5:
	bF = eD
	goto a6
a7:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(z == 3) != 0 {
		goto bc
	}
	bG = l
bd:
	eH = m.G1
	if eH != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	eI = Fn4630(m, bG)
	a = m.M
	b = m.StepsLeft
	bH = eI
bf:
	aP = bH
	goto a8
bc:
	m.StepsLeft = b - 1
	eF = Fn4640(m, l)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		Y = aO
		Z = n
		aa = 3
		goto b
	}
	bG = eF
	goto bd
be:
	bH = n
	goto bf
a9:
	eK = *(*int32)(unsafe.Add(a, _consts[35]))
	if eK != 0 {
		aQ = aP
		goto i
	}
	m.StepsLeft = b - 1
	Fn11521(m, A+12)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	m.G0 = A + 16
	bI = aQ
	goto j
J:
	bJ = 0
	eX = m.G1
	if eX == 2 {
		goto bg
	}
	ad = ac
	bL = bJ
bh:
	e4 = m.G1
	if e4 == 2 {
		goto bi
	}
	bM = bJ
bj:
	fb = m.G1
	if fb == 0 {
		goto bk
	}
	B = bL
bl:
	fd = m.G1
	if fd == 0 {
		goto bm
	}
	aT = ad
bn:
	fg = m.G1
	bQ = 0
	if base.B2i32(fg == bQ)|base.B2i32(bM == bQ) != 0 {
		goto bo
	}
bp:
	fi = m.G1
	if fi == 0 {
		goto bq
	}
	aU = aT
k:
	fj = m.G1
	if fj == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ft = m.G1
	if ft == 1 {
		f = ac
		g = c
		h = e
		i = 3
		goto a
	}
	o = bS
	goto K
bg:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ad = e2
	bL = e3
	goto bh
bs:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aT
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = B
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	bS = 0
	goto l
bi:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bM = fa
	goto bj
bk:
	fc = m.G0
	bN = fc - 16
	m.G0 = bN
	B = bN
	goto bl
bm:
	if ad == 0 {
		goto bt
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad+68)))
	aR = fe & 16777215
	bO = base.B2i32(255 < uint32(aR))
	if bO == 0 {
		goto bu
	}
	bP = bO
bv:
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	aT = bP
	goto bn
bt:
	aU = 2
	goto k
bu:
	ff = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	aS = Fn4056(m, ff, aR)
	a = m.M
	b = m.StepsLeft
	if aS != 2 {
		aU = aS
		goto k
	}
	bP = aS
	goto bv
bo:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, B)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bs
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.G0 = B + 16
	bS = aU
	goto l
L:
	ae = 0
	fv = m.G1
	if fv == 2 {
		goto bw
	}
	p = c
	aV = ae
	aW = ae
	bT = ae
bx:
	fE = m.G1
	if fE == 2 {
		goto by
	}
	C = ae
bz:
	fL = m.G1
	if fL == 0 {
		goto bA
	}
	D = bT
bB:
	fN = m.G1
	bV = 0
	if base.B2i32(fN == bV)|base.B2i32(C == bV) != 0 {
		goto bC
	}
	ag = aW
bD:
	fQ = m.G1
	if fQ == 0 {
		goto bE
	}
	ah = aV
	q = ag
bF:
	fS = m.G1
	if fS == 0 {
		goto bG
	}
	ai = ah
bH:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(C == 1) != 0 {
		goto bI
	}
bJ:
	aX = ai
bK:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(C == 2) != 0 {
		goto bL
	}
	aY = aX
bM:
	fY = m.G1
	if aY != 0 {
		goto bN
	}
	bX = 1
bO:
	if bX != 0 {
		goto bP
	}
	aZ = q
bQ:
	f4 = m.G1
	if f4 == 0 {
		goto bR
	}
bS:
	a0 = aZ
m:
	f6 = m.G1
	if f6 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gg = m.G1
	if gg == 1 {
		f = o
		g = c
		h = e
		i = 4
		goto a
	}
	an = b0
	goto M
bw:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	fB = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p = fA
	aV = fD
	aW = fB
	bT = fC
	goto bx
c:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = al
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(am))) = p
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = D
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 16
	b0 = 0
	goto n
by:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	C = fK
	goto bz
bA:
	fM = m.G0
	bU = fM - 16
	m.G0 = bU
	D = bU
	goto bB
bC:
	m.StepsLeft = b - 1
	fO = Fn4650(m, p)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		aj = aV
		ak = aW
		al = 0
		goto c
	}
	ag = fO
	goto bD
bE:
	if ag != 0 {
		a0 = ag
		goto m
	}
	fR = *(*int32)(unsafe.Add(a, _consts[35]))
	ah = fR
	q = 0
	goto bF
bG:
	if ah != 0 {
		aX = ah
		goto bK
	}
	ai = D + 12
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn11517(m, ai)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fU = m.G1
	if fU == bW {
		aj = ai
		ak = q
		al = bW
		goto c
	}
	goto bJ
bL:
	m.StepsLeft = b - 1
	fW = Fn4635(m, p)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aj = aX
		ak = q
		al = 2
		goto c
	}
	aY = fW
	goto bM
bN:
	bX = fY
	goto bO
bP:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(C == 3) != 0 {
		goto bU
	}
	bY = p
bV:
	f2 = m.G1
	if f2 != 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	f3 = Fn4630(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = f3
bX:
	aZ = bZ
	goto bQ
bU:
	m.StepsLeft = b - 1
	f0 = Fn4640(m, p)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		aj = aY
		ak = q
		al = 3
		goto c
	}
	bY = f0
	goto bV
bW:
	bZ = q
	goto bX
bR:
	f5 = *(*int32)(unsafe.Add(a, _consts[35]))
	if f5 != 0 {
		a0 = aZ
		goto m
	}
	m.StepsLeft = b - 1
	Fn11521(m, D+12)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	m.G0 = D + 16
	b0 = a0
	goto n
N:
	b1 = 0
	gi = m.G1
	if gi == 2 {
		goto bY
	}
	ao = an
	b3 = b1
bZ:
	gq = m.G1
	if gq == 2 {
		goto b0
	}
	b4 = b1
b1:
	gx = m.G1
	if gx == 0 {
		goto b2
	}
	E = b3
b3:
	gz = m.G1
	if gz == 0 {
		goto b4
	}
	a3 = ao
b5:
	gC = m.G1
	b8 = 0
	if base.B2i32(gC == b8)|base.B2i32(b4 == b8) != 0 {
		goto b6
	}
b7:
	gE = m.G1
	if gE == 0 {
		goto b8
	}
	a4 = a3
o:
	gF = m.G1
	if gF == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gP = m.G1
	if gP == 1 {
		f = o
		g = an
		h = e
		i = 5
		goto a
	}
	ap = ca
	goto O
bY:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 8
	gm = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(b2)))
	gp = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ao = gn
	b3 = gp
	goto bZ
ca:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = a3
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = E
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	ca = 0
	goto p
b0:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	b4 = gw
	goto b1
b2:
	gy = m.G0
	b5 = gy - 16
	m.G0 = b5
	E = b5
	goto b3
b4:
	if ao == 0 {
		goto cb
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	a1 = gA & 16777215
	b6 = base.B2i32(255 < uint32(a1))
	if b6 == 0 {
		goto cc
	}
	b7 = b6
cd:
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	a3 = b7
	goto b5
cb:
	a4 = 2
	goto o
cc:
	gB = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	a2 = Fn4056(m, gB, a1)
	a = m.M
	b = m.StepsLeft
	if a2 != 2 {
		a4 = a2
		goto o
	}
	b7 = a2
	goto cd
b6:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, E)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto ca
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	m.G0 = E + 16
	ca = a4
	goto p
P:
	cb = 0
	gR = m.G1
	if gR == 2 {
		goto ce
	}
	aq = ap
	cd = cb
cf:
	gY = m.G1
	if gY == 2 {
		goto cg
	}
	ce = cb
ch:
	g5 = m.G1
	if g5 == 0 {
		goto ci
	}
	as = cd
cj:
	g7 = m.G1
	cf = 0
	if base.B2i32(g7 == cf)|base.B2i32(ce == cf) != 0 {
		goto ck
	}
	cg = aq
cl:
	ha = m.G1
	if ha == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hk = m.G1
	if hk == 1 {
		f = o
		g = ap
		h = e
		i = 6
		goto a
	}
	cj = ci
	goto Q
ce:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 8
	gV = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(cc)))
	gX = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aq = gW
	cd = gX
	goto cf
cn:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = as
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	ci = 0
	goto q
cg:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	ce = g4
	goto ch
ci:
	g6 = m.G0
	ar = g6 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = o
	as = ar
	goto cj
ck:
	m.StepsLeft = b - 1
	g8 = Fn4028(m, 2, as)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cn
	}
	cg = g8
	goto cl
cm:
	m.G0 = as + 16
	ci = cg
	goto q
S:
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = hm
	goto T
U:
	m.StepsLeft = b - 1
	Fn4043(m, a6, at, a5)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = a5
		g = a6
		h = e
		i = 7
		goto a
	}
	goto e
	goto e
}
func Fn10680(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bb, bc, bd, be, bf, h, bg, bh, bi, bj, bk, bl, i, aw, ax int32
	var ay, O, P, bm, bn, bo, bp, bq, br, bs, v, bt, bu, Q, bv, w int32
	var x, j, bw, az, bx, aA, R, by, bz, bA, bB, bC, S, bD, bE, bF int32
	var q, aB, aC, bG, bH, bI, bJ, bK, bL, bM, aD, bN, bO, bP, T, U int32
	var bQ, aE, aF, bR, bS, aG, bT, bU, bV, bW, bX, bY, bZ, V, b0, b1 int32
	var b2, aH, b3, W, b4, c, b5, b6, y, b7, z, b8, aI, A, b9, X int32
	var k, aJ, aK, aL, aM, Y, aN, aO, aP, Z, aQ, aR, ca, r, aa, aS int32
	var s, l, n, cb, B, cc, o, cd, ce, cf, cg, ch, d, ci, cj, ck int32
	var cl, cm, cn, co, ab, t, ac, aT, aU, C, D, cp, cq, cr, cs, ct int32
	var cu, cv, E, cw, cx, aV, F, G, cy, cz, H, cA, aW, aX, cB, cC int32
	var u, cD, aY, I, cE, aZ, cF, a0, cG, e, cH, a1, cI, a2, ad, ae int32
	var cJ, cK, cL, af, cM, ag, ah, ai, aj, ak, cN, cO, cP, cQ, cR, cS int32
	var f, cT, cU, cV, a3, a4, cW, J, cX, cY, al, cZ, K, c0, a5, L int32
	var c1, am, a6, N, an, c2, c3, c4, a7, c5, ao, c6, ap, a8, c7, a9 int32
	var c8, ba, c9, aq, ar, as, at, au, av, da, db, dc, dd, de, df, p int32
	var dg, dh, di int32
	g = 0
	bb = m.G1
	if bb == 2 {
		goto i
	}
	i = l0
	aw = g
	ax = g
	ay = g
	O = g
	P = g
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	v = g
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	w = aw
	x = ax
	j = ay
n:
	bw = m.G1
	if x != 0 {
		goto o
	}
	az = 1
p:
	if az != 0 {
		goto q
	}
	c = i
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	s = x
	l = O
	n = P
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	B = w
v:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	J = B
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	al = J
z:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	a5 = al
B:
	L = a5
C:
	c1 = m.G1
	if c1 == 0 {
		goto D
	}
	a6 = s
E:
	N = L
	an = a6
e:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(v == 2) != 0 {
		goto F
	}
	a7 = c
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
I:
	ba = a7
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bg
	aw = bl
	ax = bh
	ay = bi
	O = bj
	P = bk
	goto j
c:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = av
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	m.StepsLeft = b
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	v = bs
	goto l
m:
	bu = m.G0
	Q = bu - 16
	m.G0 = Q
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = Q
	x = base.B2i32(bv != 36)
	j = Q
	goto n
o:
	az = bw
	goto p
q:
	bx = m.G1
	aA = 0
	if base.B2i32(bx == aA)|base.B2i32(v == aA) != 0 {
		goto L
	}
	W = i
M:
	b4 = m.G1
	if b4 == 0 {
		ba = W
		goto J
	}
	c = W
	goto r
L:
	R = 0
	by = m.G1
	if by == 2 {
		goto N
	}
	q = i
	aB = R
	aC = R
O:
	bG = m.G1
	if bG == 2 {
		goto P
	}
	aD = R
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	T = aB
	U = aC
S:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(aD == aE) != 0 {
		goto T
	}
	aG = q
U:
	bT = m.G1
	if bT == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		aq = i
		ar = w
		as = x
		at = O
		au = P
		av = 0
		goto c
	}
	W = aH
	goto M
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	q = bD
	aB = bF
	aC = bE
	goto O
W:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aH = 0
	goto f
P:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aD = bM
	goto Q
R:
	m.StepsLeft = b - 1
	bO = Fn12754(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bP = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	T = bO
	U = bP
	goto S
T:
	aF = 0
	m.StepsLeft = b - 1
	bR = Fn10026(m, q, T, U, aF)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto W
	}
	aG = bR
	goto U
V:
	aH = aG
	goto f
s:
	if c&3 == 0 {
		k = c
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b6 == 0 {
		goto X
	}
	y = c + 1
	if y&3 == 0 {
		k = y
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b7 == 0 {
		r = y
		goto b
	}
	z = c + 2
	if z&3 == 0 {
		k = z
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b8 == 0 {
		r = z
		goto b
	}
	aI = 3
	A = c + aI
	if A&aI == 0 {
		k = A
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b9 == 0 {
		r = A
		goto b
	}
	X = c + 4
	if X&3 != 0 {
		r = X
		goto b
	}
	k = X
a:
	aJ = k - 5
	aK = k - 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 4
	aM = aJ + aL
	Y = aK + aL
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	aO = -2139062144
	if (16843008-aN|aN)&aO == aO {
		aJ = aM
		aK = Y
		goto Y
	}
	aP = aM
	Z = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 1
	aR = aP + aQ
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ca != 0 {
		aP = aR
		Z = Z + aQ
		goto Z
	}
	r = aR
b:
	aa = r - c
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aS = aa + 1
	s = base.B2i32(uint32(aS) < 1024)
	l = aa
	n = aS
	goto t
X:
	aa = 0
	goto aa
u:
	if s != 0 {
		al = w
		goto z
	}
	B = j + 12
	goto v
w:
	o = 0
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	ab = B
	t = n
	ac = o
	aT = o
	aU = o
	C = o
	D = o
ac:
	cp = m.G1
	if cp == 2 {
		goto ad
	}
	E = o
ae:
	cw = m.G1
	if cw == 0 {
		goto af
	}
	F = aT
	G = aU
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	H = ab
ai:
	cA = m.G1
	aW = 0
	if base.B2i32(cA == aW)|base.B2i32(E == aW) != 0 {
		goto aj
	}
ak:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	u = H
am:
	cD = m.G1
	if cD == 0 {
		goto an
	}
	I = F
ao:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(E == 1) != 0 {
		goto ap
	}
	e = I
aq:
	cH = m.G1
	if cH == 0 {
		goto ar
	}
	ad = C
	ae = D
as:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(E == 2) != 0 {
		goto at
	}
	af = u
au:
	cM = m.G1
	if cM == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = 1
	cW = m.G1
	if cW == a4 {
		aq = c
		ar = B
		as = s
		at = l
		au = n
		av = a4
		goto c
	}
	J = a3
	goto x
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = ci
	t = co
	ac = cj
	aT = ck
	aU = cl
	C = cm
	D = cn
	goto ac
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ak
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aj
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	a3 = 0
	goto g
ad:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	E = cv
	goto ae
af:
	cx = m.G0
	aV = cx - 16
	m.G0 = aV
	F = base.B2i32(0 <= t)
	G = aV
	goto ag
ah:
	if F != 0 {
		u = ab
		goto am
	}
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	H = cz
	goto ai
aj:
	aX = 0
	m.StepsLeft = b - 1
	Fn5099(m, H, 25357498, aX)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ag = H
		ah = F
		ai = C
		aj = D
		ak = aX
		goto d
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	aY = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aY
	I = aY
	goto ao
ap:
	aZ = 0
	m.StepsLeft = b - 1
	cF = Fn5661(m, I, aZ, 32794, 1610612736, aZ, 16)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cG = m.G1
	if cG == a0 {
		ag = u
		ah = I
		ai = C
		aj = D
		ak = a0
		goto d
	}
	e = cF
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5671(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = e + 12
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cI)
	a2 = e + 4
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	ad = a1
	ae = a2
	goto as
at:
	m.StepsLeft = b - 1
	cK = Fn5838(m, t)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ag = u
		ah = e
		ai = ad
		aj = ae
		ak = 2
		goto d
	}
	af = cK
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ac)
	m.G0 = G + 16
	a3 = af
	goto g
y:
	cY = 36
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cY)
	L = J
	goto C
A:
	K = al - (n+15)&-16
	m.G0 = K
	c0 = 36
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(c0)
	if l == 0 {
		N = K
		an = s
		goto e
	}
	a5 = K
	goto B
D:
	am = L + 1
	if l == 0 {
		N = L
		an = am
		goto e
	}
	base.MemoryCopy(m, am, c, l)
	a6 = am
	goto E
F:
	m.StepsLeft = b - 1
	c3 = Fn10027(m, N, n)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aq = c
		ar = N
		as = an
		at = l
		au = n
		av = 2
		goto c
	}
	a7 = c3
	goto G
H:
	ao = j + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c6 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = a8
	if ap == a8 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	a9 = ap + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, c8, c7)
	a = m.M
	b = m.StepsLeft
h:
	goto I
K:
	m.G0 = j + 16
	m.StepsLeft = b
	return ba
}
func Fn10700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, v, g, T, w int32
	var U, aT, aU, aV, aW, aX, aY, aZ, x, a0, V, W, a1, X, a2, Y int32
	var a3, p, q, j, a4, Z, y, a5, a6, a7, a8, a9, z, ba, bb, bc int32
	var c, aa, ab, bd, be, bf, bg, bh, bi, bj, ac, bk, bl, ad, A, h int32
	var bm, bn, B, bo, C, ae, bp, bq, D, af, ag, br, bs, E, ah, bt int32
	var bu, ai, r, aj, F, bv, ak, bw, bx, G, by, k, bz, al, H, bA int32
	var bB, bC, bD, bE, bF, bG, I, bH, bI, bJ, am, bK, f, bL, bM, an int32
	var e, J, bN, bO, ao, ap, l, d, s, bP, aq, bQ, ar, bR, K, bS int32
	var as, at, au, av, bT, t, aw, bU, L, ax, ay, bV, az, N, aA, bW int32
	var bX, bY, bZ, b0, aB, b1, u, b2, O, b3, P, Q, b4, aC, b5, b6 int32
	var R, b7, aD, S, b8, aE, aF, aG, aH, aI, b9, ca, cb, cc, cd, ce int32
	var n, cf, cg, ch int32
	o = 0
	aJ = m.G1
	if aJ == 2 {
		goto m
	}
	v = l0
	g = l1
	T = o
	w = o
	U = o
n:
	aT = m.G1
	if aT == 2 {
		goto o
	}
	x = o
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	p = v
	q = T
	j = U
r:
	a4 = m.G1
	Z = 0
	if base.B2i32(a4 == Z)|base.B2i32(x == Z) != 0 {
		goto s
	}
	f = w
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	e = p
	J = q
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	d = e
	s = J
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	P = g
	Q = s
z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	R = Q
d:
	b7 = m.G1
	if b7 != 0 {
		goto D
	}
	aD = d
E:
	S = aD
e:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = aO
	g = aP
	T = aQ
	w = aS
	U = aR
	goto n
f:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aI
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	m.StepsLeft = b
	return 0
o:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	x = aZ
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V != 0 {
		goto G
	}
	W = 0
H:
	a1 = *(*int32)(unsafe.Add(a, _consts[74]))
	X = a1 + v&524287*20
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	Y = (a2 - 1) & 255 << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	p = a3
	q = Y
	j = W + Y
	goto r
G:
	W = V + 12
	goto H
s:
	y = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	c = p
	aa = y
	ab = y
J:
	bd = m.G1
	if bd == 2 {
		goto K
	}
	ac = y
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	A = aa
	h = ab
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	B = A
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	F = B
R:
	bv = m.G1
	ak = 0
	if base.B2i32(bv == ak)|base.B2i32(ac == ak) != 0 {
		goto S
	}
	G = c
T:
	by = m.G1
	if by == 0 {
		H = G
		goto g
	}
	k = G
a:
	bz = m.G1
	if bz != 0 {
		goto U
	}
	al = k<<4 | 15
V:
	H = al
g:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bK = m.G1
	if bK == 1 {
		aE = p
		aF = g
		aG = q
		aH = w
		aI = 0
		goto f
	}
	f = am
	goto t
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = ba
	aa = bc
	ab = bb
	goto J
X:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	am = 0
	goto h
K:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ac = bj
	goto L
M:
	bl = m.G0
	ad = bl - 16
	m.G0 = ad
	A = base.B2i32(uint32(c) < 175)
	h = ad
	goto N
O:
	if A != 0 {
		H = c
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, _consts[46]))
	B = base.B2i32(uint32(bn) <= uint32(c))
	goto P
Q:
	if B != 0 {
		k = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	ae = C + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if bp&1 == 0 {
		goto Y
	}
	D = ae
Z:
	af = 0
	ag = int32(uint32(c) >> 9)
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(br) <= uint32(ag) {
		r = af
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = *(*int32)(unsafe.Add(a, uint32(bs+ag<<2)))
	if E == 0 {
		r = af
		goto i
	}
	ah = E + 20
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if bt&1 != 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bu
ab:
	r = ai + c&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	if r == 0 {
		k = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == 0 {
		k = c
		goto a
	}
	F = aj
	goto R
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	D = bq
	goto Z
aa:
	ai = ah
	goto ab
S:
	m.StepsLeft = b - 1
	bw = Fn10017(m, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto X
	}
	G = bw
	goto T
U:
	al = k
	goto V
W:
	m.G0 = h + 16
	am = H
	goto h
u:
	bM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	an = *(*int32)(unsafe.Add(a, uint32(q+bM)))
	e = an
	J = base.B2i32(an == 0)
	goto v
w:
	if J != 0 {
		l = e
		goto b
	}
	if e&3 != 0 {
		l = e
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bO&1 != 0 {
		l = e
		goto b
	}
	ao = 18
	if f == 0 {
		S = ao
		goto e
	}
	if base.B2i32(f&14 == 2)&base.B2i32(174 < uint32(f)) != 0 {
		S = ao
		goto e
	}
	if base.B2i32(f&14 == 12)&base.B2i32(174 < uint32(f)) != 0 {
		goto ac
	}
	ap = e
ad:
	l = ap
b:
	d = l
	s = base.B2i32(l == 0)
	goto x
ac:
	ap = 18
	goto ad
y:
	if s != 0 {
		R = s
		goto d
	}
	aq = d & 3
	if aq != 0 {
		R = aq
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ar = bQ & 1
	if ar != 0 {
		O = ar
		goto c
	}
	bR = m.G0
	K = bR - 16
	m.G0 = K
	bS = *(*int32)(unsafe.Add(a, _consts[45]))
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if as != 0 {
		t = as
		goto j
	}
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if av == au {
		t = au
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(av+12)))
	t = bT
j:
	aw = *(*int32)(unsafe.Add(a, uint32(bS+44)))
	m.G0 = K + 16
	bU = base.B2i32(base.B2i32(aw == t) == 0)
	if base.B2i32(aw == t) == 0 {
		O = bU
		goto c
	}
	L = 0
	ax = *(*int32)(unsafe.Add(a, _consts[45]))
	ay = ax + 584
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bV == L {
		u = L
		goto k
	}
	az = 0
	N = az
	aA = az
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bW == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ax+580)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+N)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+36)))
	if bY == b0 {
		goto l
	}
	aB = aA + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(aB) < uint32(b1) {
		N = N + 12
		aA = aB
		goto ae
	}
	u = L
k:
	b2 = base.B2i32(u == 0)
	if u == 0 {
		O = b2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	m.StepsLeft = b
	return 0
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	P = b3
	Q = O
	goto z
af:
	u = 1
	goto k
l:
	goto af
A:
	m.StepsLeft = b - 1
	Fn5669(m, P, d)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b5 = m.G1
	if b5 == aC {
		aE = d
		aF = P
		aG = Q
		aH = f
		aI = aC
		goto f
	}
	goto B
C:
	m.StepsLeft = b
	return 0
D:
	aD = R
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	m.StepsLeft = b
	return 0
}
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aM, aN, aO, aP, aQ, h, aR, aS, aT, aU, aV, aW, z, i, c int32
	var J, aj, K, aX, aY, aZ, a0, a1, a2, a3, j, a4, a5, ak, g, a6 int32
	var al, L, a7, a8, a9, ba, bb, N, bc, bd, be, p, am, an, bf, bg int32
	var bh, bi, bj, bk, bl, ao, bm, bn, bo, O, P, bp, ap, aq, bq, br int32
	var ar, bs, bt, bu, bv, bw, bx, by, Q, bz, bA, bB, as, bC, d, bD int32
	var k, bE, bF, A, bG, bH, bI, bJ, bK, q, bL, bM, bN, bO, bP, r int32
	var l, at, au, R, bQ, bR, bS, bT, bU, bV, bW, B, bX, bY, av, bZ int32
	var b0, S, e, b1, C, b2, aw, b3, b4, D, b5, b6, E, b7, b8, ax int32
	var b9, T, ca, cb, cc, U, V, W, cd, ay, ce, cf, cg, X, Y, Z int32
	var aa, ab, ch, ci, cj, ck, cl, cm, s, cn, co, cp, az, cq, cr, F int32
	var cs, ac, ad, ct, cu, cv, cw, cx, cy, cz, cA, aA, cB, cC, n, aB int32
	var cD, t, aC, G, aD, aE, aF, cE, cF, f, H, cG, cH, aG, cI, ae int32
	var af, cJ, ag, aH, cK, aI, aJ, cL, cM, cN, cO, cP, cQ, cR, cS, I int32
	var cT, cU, cV, cW, cX, ah, cY, cZ, aK, ai, c0, aL, c1, c2, c3, u int32
	var v, w, x, c4, c5, c6, c7, c8, c9, o, da, db, dc int32
	_, _ = ce, c1
	y = 0
	aM = m.G1
	if aM == 2 {
		goto l
	}
	z = l0
	i = l1
	c = l2
	J = y
	aj = y
	K = y
m:
	aX = m.G1
	if aX == 2 {
		goto n
	}
	j = y
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	g = aj
q:
	a6 = m.G1
	al = 0
	if base.B2i32(a6 == al)|base.B2i32(j == al) != 0 {
		goto r
	}
	d = J
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	k = K
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
d:
	cr = m.G1
	if cr != 0 {
		goto y
	}
	F = base.B2i32(c == 0)
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	ad = F
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	I = ad
e:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	ah = I
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	ai = ah
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
f:
	c3 = m.G1
	if c3 == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = aR
	i = aW
	c = aS
	J = aU
	aj = aT
	K = aV
	goto m
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = x
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = b
	return
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	j = a3
	goto o
p:
	a5 = m.G0
	ak = a5 - 16
	m.G0 = ak
	g = ak
	goto q
r:
	L = 0
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	p = i
	am = L
	an = L
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	ao = L
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	O = am
	P = an
S:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(ao == ap) != 0 {
		goto T
	}
	ar = p
U:
	bs = m.G1
	if bs == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G1
	if bC == 1 {
		u = i
		v = J
		w = K
		x = 0
		goto a
	}
	d = as
	goto s
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	bd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	be = *(*int32)(unsafe.Add(a, uint32(N)+8))
	p = bc
	am = be
	an = bd
	goto O
W:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aq
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	as = 0
	goto g
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = bl
	goto Q
R:
	m.StepsLeft = b - 1
	bn = Fn12754(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bo = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	O = bn
	P = bo
	goto S
T:
	aq = 0
	m.StepsLeft = b - 1
	bq = Fn10026(m, p, O, P, aq)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto W
	}
	ar = bq
	goto U
V:
	as = ar
	goto g
t:
	k = base.B2i32(d&14 == 10) & base.B2i32(174 < uint32(d))
	goto u
v:
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto w
x:
	A = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	r = 25182513
	l = g
	at = A
	au = A
	R = A
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	B = A
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	S = at
	e = au
ac:
	b1 = m.G1
	if b1 == 0 {
		goto ad
	}
	C = S
ae:
	b2 = m.G1
	aw = 0
	if base.B2i32(b2 == aw)|base.B2i32(B == aw) != 0 {
		goto af
	}
	D = C
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	E = R
ai:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(B == 1) != 0 {
		goto aj
	}
	T = l
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	U = r
	V = T
	W = D
am:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(B == 2) != 0 {
		goto an
	}
h:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
i:
	az = 1
	cq = m.G1
	if cq == az {
		u = i
		v = d
		w = k
		x = az
		goto a
	}
	goto d
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bL
	l = bP
	at = bM
	au = bN
	R = bO
	goto Y
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	goto i
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	B = bW
	goto aa
ab:
	bY = m.G0
	av = bY - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bZ = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = base.B2i32(b0 == 2)
	e = av
	goto ac
ad:
	if S != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	C = e + 8
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn11179(m, C)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		X = r
		Y = l
		Z = C
		aa = R
		ab = 0
		goto b
	}
	D = b3
	goto ag
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = b6
	goto ai
aj:
	m.StepsLeft = b - 1
	b8 = Fn5107(m, 0, D, E, r, l)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b9 = m.G1
	if b9 == ax {
		X = r
		Y = l
		Z = D
		aa = E
		ab = ax
		goto b
	}
	T = b8
	goto ak
al:
	cb = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	cc = *(*int32)(unsafe.Add(a, _consts[77]))
	U = cb
	V = cc
	W = e + 12
	goto am
an:
	ay = 1
	m.StepsLeft = b - 1
	ce = Fn11034(m, U, V, ay, W)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ay {
		X = U
		Y = V
		Z = W
		aa = E
		ab = 2
		goto b
	}
	goto h
ao:
	m.G0 = e + 16
	goto i
y:
	F = i
	goto z
A:
	if F != 0 {
		I = F
		goto e
	}
	ac = c & 3
	if ac != 0 {
		I = ac
		goto e
	}
	ad = ac
	goto B
C:
	cu = m.G1
	if cu == 2 {
		goto ap
	}
	aA = 0
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
as:
	cK = m.G1
	aI = 0
	if base.B2i32(cK == aI)|base.B2i32(aA == aI) != 0 {
		goto at
	}
au:
	cM = m.G1
	if cM == 0 {
		goto av
	}
j:
	cS = m.G1
	if cS == 1 {
		u = ad
		v = d
		w = k
		x = 2
		goto a
	}
	goto D
aw:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	goto j
ap:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aA = cA
	goto aq
ar:
	cC = m.G0
	n = cC - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&30 != 2 {
		goto k
	}
	if aB&4096 != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	t = cD
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = t | 4096
	if aC == t {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == G {
		goto ay
	}
	aD = G
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if t != G {
		t = G
		goto ax
	}
k:
	aE = *(*int32)(unsafe.Add(a, _consts[35]))
	if aE == 0 {
		goto aA
	}
	f = aE
aB:
	H = *(*int32)(unsafe.Add(a, uint32(f+132)))
	cG = *(*int32)(unsafe.Add(a, uint32(f+136)))
	if H != cG {
		goto aC
	}
	aG = f + 128
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if H != 0 {
		goto aD
	}
	ae = 64
aE:
	m.StepsLeft = b - 1
	af = Fn12773(m, cI, ae<<2)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f+136))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG))) = af
	cJ = *(*int32)(unsafe.Add(a, uint32(f+132)))
	ag = cJ
	aH = af
aF:
	*(*int32)(unsafe.Add(a, uint32(f+132))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(aH+ag<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
c:
	m.G0 = n + 16
	goto j
ay:
	aD = aC
	goto az
aA:
	aF = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	cE = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+12)))
	f = cF
	goto aB
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(f+128)))
	ag = H
	aH = cH
	goto aF
aD:
	ae = H << 1
	goto aE
at:
	aJ = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25167500, aJ)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aw
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn10775(m, z, d, c)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = I
		v = d
		w = k
		x = 3
		goto a
	}
	goto F
G:
	cW = *(*int32)(unsafe.Add(a, _consts[45]))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+200))))
	ah = base.B2i32(cX&1 == 0)
	goto H
I:
	if ah != 0 {
		goto f
	}
	if d&1 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cZ = Fn10035(m, d)
	a = m.M
	b = m.StepsLeft
	aK = cZ
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aK
	ai = g + 12
	goto J
aG:
	aK = d<<8 | 14
	goto aH
K:
	aL = 1
	m.StepsLeft = b - 1
	c1 = Fn10999(m, z, 2929, aL, ai)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aL {
		u = ai
		v = d
		w = k
		x = 4
		goto a
	}
	goto f
L:
	m.G0 = g + 16
	goto M
}
func Fn10944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, c, r, s int32
	var H, I, J, as, at, au, av, aw, ax, ay, y, az, K, L, N, O int32
	var f, d, g, aA, P, aB, z, Q, h, t, i, aC, aD, R, S, aE int32
	var q, u, v, w, aF, T, U, aG, aH, A, aI, j, k, l, n, aJ int32
	var V, W, aK, aL, aM, aN, aO, B, aP, aQ, aR, x, C, D, aS, aT int32
	var aU, aV, aW, aX, aY, E, aZ, X, a0, a1, F, a2, Y, a3, a4, Z int32
	var aa, a5, a6, a7, a8, a9, ba, G, bb, bc, bd, ab, be, bf, ac, ad int32
	var ae, af, ag, bg, bh, bi, bj, bk, bl, o, bm, bn, bo int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	r = l1
	s = l2
	H = p
	I = p
	J = p
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	y = p
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	O = p
	f = H
	d = I
	g = J
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	u = f
	v = d
	w = g
l:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(y == T) != 0 {
		goto m
	}
	A = c
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	j = A
	k = u
	l = v
	n = w
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(y == 1) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = am
	r = an
	s = ao
	H = ap
	I = ar
	J = aq
	goto f
c:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ae
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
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
	y = ay
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(r+16)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L & 2147418113
	O = base.B2i32(N == 858980353)
	f = N
	d = L
	g = K
	goto j
k:
	if O != 0 {
		j = c
		k = f
		l = d
		n = g
		goto a
	}
	if f == 1145307137 {
		j = c
		k = f
		l = d
		n = g
		goto a
	}
	if d&2 == 0 {
		goto s
	}
	h = f
	t = g
t:
	if h == 858980353 {
		j = c
		k = h
		l = d
		n = t
		goto a
	}
	if h == 1145307137 {
		j = c
		k = h
		l = d
		n = t
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(t-4)))
	if i == 0 {
		j = c
		k = h
		l = d
		n = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	R = i & 3
	switch R - 1 {
	case 0:
		goto u
	default:
	case 2:
		q = 5034
		goto b
	}
	if i&255 != 14 {
		goto v
	}
w:
	q = 5037
b:
	u = q
	v = aD
	w = i
	goto l
s:
	P = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P-4)))
	z = aB & -4
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if Q&2 == 0 {
		P = z
		goto x
	}
	h = Q & 2147418113
	t = z
	goto t
u:
	q = 5035
	goto b
v:
	S = 5036
	if R != 0 {
		q = S
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if aE&31 != 20 {
		q = S
		goto b
	}
	goto w
m:
	U = 0
	m.StepsLeft = b - 1
	aG = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, r, s, v, U, w)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		ac = c
		ad = u
		ae = v
		af = w
		ag = U
		goto c
	}
	A = aG
	goto n
o:
	m.StepsLeft = b
	return A
p:
	V = 2
	W = 0
	aK = m.G1
	if aK == V {
		goto y
	}
	x = 25359399
	C = V
	D = W
z:
	aS = m.G1
	if aS == 2 {
		goto A
	}
	E = W
B:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(E == X) != 0 {
		goto C
	}
	F = x
D:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(E == 1) != 0 {
		goto E
	}
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
H:
	ab = 1
	be = m.G1
	if be == ab {
		ac = j
		ad = k
		ae = l
		af = n
		ag = ab
		goto c
	}
	goto q
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	x = aP
	C = aQ
	D = aR
	goto z
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	goto H
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	E = aY
	goto B
C:
	m.StepsLeft = b - 1
	a0 = Fn11213(m, x, C, D)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		Z = x
		aa = 0
		goto d
	}
	F = a0
	goto D
E:
	m.StepsLeft = b - 1
	Fn5273(m, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a3 = m.G1
	if a3 == Y {
		Z = F
		aa = Y
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, aP, j, k, l int32
	var g, W, X, aQ, aR, aS, aT, aU, aV, aW, n, aX, aY, z, aZ, Y int32
	var a0, c, A, a1, Z, a2, a3, a4, a5, a6, B, a7, a8, a9, C, D int32
	var E, ba, bb, bc, bd, be, bf, bg, aa, bh, o, bi, ab, bj, bk, ac int32
	var bl, bm, bn, bo, bp, bq, br, F, bs, bt, bu, ad, bv, e, bw, ae int32
	var af, bx, p, G, H, by, q, bz, i, bA, bB, bC, bD, bE, r, bF int32
	var bG, bH, bI, s, ag, ah, ai, bJ, bK, bL, bM, bN, bO, bP, aj, bQ int32
	var bR, I, ak, al, am, an, ao, bS, t, bT, ap, u, aq, v, bU, ar int32
	var bV, as, at, au, av, aw, bW, J, K, bX, ax, L, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, w, b6, b7, b8, ay, b9, az, ca, N, aA, O, cb int32
	var P, cc, cd, ce, cf, x, cg, aB, ch, ci, d, cj, aC, ck, cl, Q int32
	var cm, aD, cn, co, aE, R, S, T, U, V, cp, cq, cr, cs, ct, cu int32
	var h, cv, cw, cx int32
	_ = cd
	y = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	j = l0
	k = l1
	l = l2
	g = l3
	W = y
	X = y
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	n = y
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	c = W
	A = X
m:
	a1 = m.G1
	Z = 0
	if base.B2i32(a1 == Z)|base.B2i32(n == Z) != 0 {
		goto n
	}
	e = g
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	p = j
	G = k
	H = l
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	q = p
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
u:
	az = q
v:
	ca = m.G1
	if ca != 0 {
		goto w
	}
	N = A + 628
x:
	aA = az
	O = H
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb != 0 {
		goto z
	}
	P = c + 12
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	aB = O
E:
	ch = m.G1
	if ch == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aK
	k = aP
	l = aL
	g = aM
	W = aN
	X = aO
	goto i
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = V
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
	m.StepsLeft = b
	return 0
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto k
l:
	aY = m.G0
	z = aY - 16
	m.G0 = z
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if g != 0 {
		goto G
	}
H:
	c = z
	A = aZ
	goto m
G:
	Y = g + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0 + 1
	goto H
n:
	a2 = m.G1
	if a2 == 2 {
		goto I
	}
	C = 10
	D = g
	E = 20
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	aa = 0
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	o = C
N:
	bi = m.G1
	ab = 0
	if base.B2i32(bi == ab)|base.B2i32(aa == ab) != 0 {
		goto O
	}
	ac = o
P:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = m.G1
	if bv == 1 {
		R = j
		S = k
		T = l
		U = g
		V = 0
		goto a
	}
	e = ad
	goto o
I:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = a7
	D = a8
	E = a9
	goto J
R:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	ad = 0
	goto b
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aa = bg
	goto L
M:
	o = C<<12 | 256 | 26
	goto N
O:
	m.StepsLeft = b - 1
	bj = Fn5665(m, D, o, E)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto R
	}
	ac = bj
	goto P
Q:
	ad = ac
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l
	ae = e + 12
	*(*int32)(unsafe.Add(a, uint32(ae))) = k
	af = e + 8
	*(*int32)(unsafe.Add(a, uint32(af))) = j
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	p = bx
	G = af
	H = ae
	goto q
r:
	if p != 0 {
		az = p
		goto v
	}
	q = c + 8
	goto s
t:
	i = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	s = q
	ag = i
	ah = i
	ai = i
T:
	bJ = m.G1
	if bJ == 2 {
		goto U
	}
	aj = i
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	ap = i
	u = ag
	aq = ah
	v = ai
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	K = aq
Z:
	bX = m.G1
	ax = 0
	if base.B2i32(bX == ax)|base.B2i32(aj == ax) != 0 {
		goto aa
	}
c:
	bZ = m.G1
	if bZ == 0 {
		goto ab
	}
d:
	ay = 1
	b9 = m.G1
	if b9 == ay {
		R = q
		S = G
		T = H
		U = e
		V = ay
		goto a
	}
	goto u
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = bF
	ag = bI
	ah = bG
	ai = bH
	goto T
ac:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = L
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	goto d
U:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aj = bP
	goto V
W:
	bR = m.G0
	I = bR - 16
	m.G0 = I
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	al = *(*int32)(unsafe.Add(a, _consts[35]))
	if al != 0 {
		t = al
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if ao == an {
		t = an
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	t = bS
e:
	bT = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	ap = base.B2i32(t != bT)
	u = I
	aq = t
	v = ak
	goto X
Y:
	if ap == 0 {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	if at != 0 {
		J = at
		goto f
	}
	m.StepsLeft = b - 1
	au = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		J = av
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	J = bW
f:
	K = J
	goto Z
ad:
	ar = v + 48
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bV + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	goto c
aa:
	L = 0
	m.StepsLeft = b - 1
	Fn11518(m, K, v, L, L, s)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ac
	}
	goto c
ab:
	m.G0 = u + 16
	goto d
w:
	N = G
	goto x
z:
	P = aA
	goto A
B:
	m.StepsLeft = b - 1
	cd = Fn9481(m, N, e, 5032, P)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		R = P
		S = N
		T = O
		U = e
		V = 2
		goto a
	}
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = base.B2i32(x == 0)
	if x == 0 {
		aA = cg
		O = x
		goto y
	}
	aB = x
	goto E
F:
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	if ci == 0 {
		goto ae
	}
	aE = aB
af:
	m.G0 = c + 16
	m.StepsLeft = b
	return aE
ae:
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	cj = *(*int32)(unsafe.Add(a, uint32(d+184)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if cj != aC {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+188)))
	cl = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if ck != cl {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10133(m, d, aC)
	a = m.M
	b = m.StepsLeft
g:
	Q = d + 48
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	aD = cm - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aD
	cn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cn == 0 {
		goto ag
	}
ah:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = co
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto ah
}
func Fn11186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, U, V, W, X, Y, f, Z, aa, ab, ac, ad, g, d, c, l int32
	var H, ae, af, ag, ah, ai, aj, ak, n, al, am, h, an, I, t, o int32
	var i, ao, u, v, ap, J, aq, w, ar, K, x, j, e, as, at, L int32
	var au, av, N, O, y, z, A, aw, P, p, Q, R, ax, S, q, T int32
	var r, B, C, ay, az, D, E, F, G, aA, aB, aC, aD, aE, aF, k int32
	var aG, aH, aI int32
	s = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	g = l0
	d = l1
	c = l2
	l = s
	H = s
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	n = s
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	h = H
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	o = l
	i = h
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	v = o
o:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(n == J) != 0 {
		goto p
	}
q:
	w = v
d:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	j = w
	e = i
s:
	as = m.G1
	if as == 0 {
		goto t
	}
u:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
b:
	av = m.G1
	if av == 0 {
		goto w
	}
	z = j
	A = e
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	Q = z
	R = A
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	T = c
B:
	r = T
	B = Q
	C = R
e:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
a:
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = Z
	d = aa
	c = ab
	l = ad
	H = ac
	goto g
c:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = G
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = ak
	goto i
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = am
	goto k
l:
	switch h {
	case 0, 1:
	case 2:
		z = l
		A = h
		goto x
	case 3:
		Q = l
		R = h
		goto z
	default:
		goto a
	}
	I = 4
	t = *(*int32)(unsafe.Add(a, uint32(c+I)))
	*(*int32)(unsafe.Add(a, uint32(d+I))) = t
	o = base.B2i32(t == 0)
	i = t
	goto m
n:
	if o != 0 {
		w = o
		goto d
	}
	u = i & 3
	if u != 0 {
		w = u
		goto d
	}
	v = u
	goto o
p:
	m.StepsLeft = b - 1
	Fn5669(m, g, i)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		D = c
		E = v
		F = i
		G = 0
		goto c
	}
	goto q
r:
	K = 12
	x = *(*int32)(unsafe.Add(a, uint32(c+K)))
	*(*int32)(unsafe.Add(a, uint32(d+K))) = x
	j = base.B2i32(x == 0)
	e = x
	goto s
t:
	if j != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5669(m, g, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		D = c
		E = j
		F = e
		G = L
		goto c
	}
	goto b
w:
	N = 8
	O = *(*int32)(unsafe.Add(a, uint32(c+N)))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = O
	y = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if y == 0 {
		goto a
	}
	if y&3 == 0 {
		r = y
		B = j
		C = e
		goto e
	}
	goto a
y:
	P = 4
	p = *(*int32)(unsafe.Add(a, uint32(c+P)))
	*(*int32)(unsafe.Add(a, uint32(d+P))) = p
	if p == 0 {
		goto a
	}
	if p&3 == 0 {
		r = p
		B = z
		C = A
		goto e
	}
	goto a
A:
	S = 4
	q = *(*int32)(unsafe.Add(a, uint32(c+S)))
	*(*int32)(unsafe.Add(a, uint32(d+S))) = q
	if q == 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	T = q
	goto B
C:
	m.StepsLeft = b - 1
	Fn5669(m, g, r)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		D = r
		E = B
		F = C
		G = 2
		goto c
	}
	goto a
	goto a
}
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, G, H, I, J, K, i, L, N, O, P, d, h, e, x, Q int32
	var R, S, T, U, V, W, j, X, Y, y, b, z, Z, A, aa, ab int32
	var ac, B, ad, C, p, ae, D, af, ag, q, ah, r, k, ai, l, s int32
	var aj, ak, al, am, E, an, t, ao, f, g, ap, aq, ar, as, at, F int32
	var au, u, v, w, av, aw, ax, ay, az, aA, n, aB, aC, aD int32
	o = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	h = l1
	e = l2
	x = o
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	j = o
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	b = x
	z = o
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	p = b
j:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(j == D) != 0 {
		goto k
	}
	q = d
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	r = q
	k = p
n:
	ai = m.G1
	if base.B2i32(ai == 0)&base.B2i32(k&14 != 2) != 0 {
		f = r
		g = k
		goto a
	}
	l = r
	s = k
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	t = l
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	f = t
	g = s
a:
	ap = m.G1
	if ap == 0 {
		goto u
	}
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	au = m.G1
	if au == 0 {
		goto y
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
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = L
	h = N
	e = O
	x = P
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = w
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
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
	j = W
	goto f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	b = y
	z = y & 1
	goto h
i:
	if z == 0 {
		goto z
	}
	if b&16 == 0 {
		f = d
		g = b
		goto a
	}
	if b&1024 == 0 {
		r = d
		k = b
		goto n
	}
	B = int32(uint32(b)>>1) & 7
A:
	if B != 2 {
		f = d
		g = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = ad + 12
	*(*int32)(unsafe.Add(a, uint32(C))) = 5125
	p = C
	goto j
z:
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A&8193 != 1 {
		f = d
		g = b
		goto a
	}
	if A&64 == 0 {
		goto B
	}
C:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if ab&64 == 0 {
		f = d
		g = b
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	B = ac
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa == 1 {
		l = d
		s = b
		goto o
	}
	goto C
k:
	m.StepsLeft = c - 1
	af = Fn11307(m, d, h, e)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		u = d
		v = p
		w = 0
		goto b
	}
	q = af
	goto l
m:
	m.StepsLeft = c
	return q
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 5126
	goto q
r:
	m.StepsLeft = c - 1
	am = Fn11308(m, l, h, e)
	a = m.M
	c = m.StepsLeft
	E = 1
	an = m.G1
	if an == E {
		u = l
		v = s
		w = E
		goto b
	}
	t = am
	goto s
t:
	m.StepsLeft = c
	return t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 5127
	goto v
w:
	m.StepsLeft = c - 1
	as = Fn11309(m, f, h, e)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		u = f
		v = g
		w = 2
		goto b
	}
	F = as
	goto x
y:
	m.StepsLeft = c
	return F
}
func Fn11346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, az, e, h, p, q, k, r, s, L, N, aA, O, P, aB, aC int32
	var aD, aE, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ int32
	var S, T, t, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, X, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = aw
	L = base.B2i32(uint32(az<<(uint(H)%32)+o+32) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = at
	goto h
i:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	Q = P
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	R = P
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = Q
u:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + W
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto s
t:
	aQ = m.G0
	S = aQ - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, V)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == V {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = h + v
	*(*int32)(unsafe.Add(a, uint32(X))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+u))) = a9
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = X
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Y))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, az, e, h, p, q, k, r, s, L, N, aA, O, P, aB, aC int32
	var aD, aE, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ int32
	var S, T, t, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, X, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = aw
	L = base.B2i32(uint32(az<<(uint(H)%32)+o+32) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = at
	goto h
i:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	Q = P
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	R = P
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = Q
u:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + W
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto s
t:
	aQ = m.G0
	S = aQ - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, V)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == V {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = h + v
	*(*int32)(unsafe.Add(a, uint32(X))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+u))) = a9
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = X
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Y))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, b, af, ag, ah, ai, aj, ak, al, am, l int32
	var n, g, w, x, y, z, A, an, ao, ap, aq, ar, as, at, B, au int32
	var av, i, aw, j, C, D, ax, E, F, G, ay, az, H, o, I, J int32
	var K, aA, e, h, p, q, k, r, s, L, N, aB, O, P, aC, aD int32
	var aE, aF, aG, aH, aI, Q, aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR int32
	var S, T, t, aS, U, V, aT, aU, aV, aW, aX, aY, aZ, W, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, u, v, a9, ba, X, Y, Z, bb, bc int32
	var bd, be, bf, bg, c, bh, bi, bj int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	an = m.G1
	if an == 2 {
		goto c
	}
	B = d
d:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto e
	}
	i = 4
	aw = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	ax = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ay - az<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	aA = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = ax
	L = base.B2i32(uint32(aA<<(uint(H)%32)+o+36) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = af
	n = ag
	g = ah
	w = am
	x = ai
	y = aj
	z = ak
	A = al
	goto b
l:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	m.StepsLeft = f
	return 0
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	B = at
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = au
	goto h
i:
	aB = m.G1
	O = 0
	if base.B2i32(aB == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aC = m.G1
	if aC == 2 {
		goto p
	}
	Q = P
q:
	aJ = m.G1
	if aJ == 2 {
		goto r
	}
	R = P
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	t = Q
u:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
y:
	a5 = m.G1
	if a5 == 1 {
		goto l
	}
	goto n
p:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Q = aI
	goto q
z:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + W
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + W
	goto y
r:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto s
t:
	aR = m.G0
	S = aR - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, V)
	a = m.M
	f = m.StepsLeft
	aT = m.G1
	if aT == V {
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
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	ba = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = 16
	Y = h + X
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+v))) = ba
	*(*int32)(unsafe.Add(a, uint32(h+u))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	Z = 20
	*(*int32)(unsafe.Add(a, uint32(e-Z))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Z
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-X))) = a9
	m.StepsLeft = f
	return 10
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, L, az, e, h, p, q, k, r, s, N, O, aA, P, Q, aB int32
	var aC, aD, aE, aF, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var aQ, T, U, t, aR, V, W, aS, aT, aU, aV, aW, aX, aY, X, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 28
	L = J - K
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = L
	r = C
	s = aw
	N = base.B2i32(uint32(az<<(uint(H)%32)+o+K) < uint32(L))
f:
	if N != 0 {
		goto g
	}
	O = 1
h:
	if O != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	N = d
	goto f
g:
	O = at
	goto h
i:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(B == P) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	R = Q
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	S = Q
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = R
u:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(S == V) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	R = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + X
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + X
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto s
t:
	aQ = m.G0
	T = aQ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, W)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == W {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	Y = h + u
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+4))) = a9
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + v
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-16))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, b, ae, af, ag, ah, ai, aj, ak, al, l int32
	var n, g, w, x, y, z, A, am, an, ao, ap, aq, ar, as, B, at int32
	var au, i, av, j, C, D, aw, E, F, G, ax, ay, H, o, I, J int32
	var K, az, e, h, p, q, k, r, s, L, N, aA, O, P, aB, aC int32
	var aD, aE, aF, aG, aH, Q, aI, aJ, aK, aL, aM, aN, aO, R, aP, aQ int32
	var S, T, t, aR, U, V, aS, aT, aU, aV, aW, aX, aY, W, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, u, v, a8, a9, X, Y, ba, bb, bc int32
	var bd, be, bf, c, bg, bh, bi int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	am = m.G1
	if am == 2 {
		goto c
	}
	B = d
d:
	at = m.G1
	au = m.G1
	if au != 0 {
		goto e
	}
	i = 4
	av = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(av+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ax - ay<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	az = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = aw
	L = base.B2i32(uint32(az<<(uint(H)%32)+o+32) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 32
	ad = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ae
	n = af
	g = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto b
l:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 32
	m.StepsLeft = f
	return 0
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = as
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = at
	goto h
i:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aB = m.G1
	if aB == 2 {
		goto p
	}
	Q = P
q:
	aI = m.G1
	if aI == 2 {
		goto r
	}
	R = P
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	t = Q
u:
	aR = m.G1
	U = 0
	if base.B2i32(aR == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
y:
	a4 = m.G1
	if a4 == 1 {
		goto l
	}
	goto n
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = aH
	goto q
z:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + W
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + W
	goto y
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	R = aO
	goto s
t:
	aQ = m.G0
	S = aQ - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, V)
	a = m.M
	f = m.StepsLeft
	aS = m.G1
	if aS == V {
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
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = h + v
	*(*int32)(unsafe.Add(a, uint32(X))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+u))) = a9
	*(*int32)(unsafe.Add(a, uint32(h+4))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(e-v))) = X
	*(*int32)(unsafe.Add(a, uint32(e-20))) = s
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Y))) = a8
	m.StepsLeft = f
	return 10
}
func Fn11366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, b, af, ag, ah, ai, aj, ak, al, am, l int32
	var n, g, w, x, y, z, A, an, ao, ap, aq, ar, as, at, B, au int32
	var av, i, aw, j, C, D, ax, E, F, G, ay, az, H, o, I, J int32
	var K, aA, e, h, p, q, k, r, s, L, N, aB, O, P, aC, aD int32
	var aE, aF, aG, aH, aI, Q, aJ, aK, aL, aM, aN, aO, aP, R, aQ, aR int32
	var S, T, t, aS, U, V, aT, aU, aV, aW, aX, aY, aZ, W, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, u, v, a9, ba, X, Y, Z, bb, bc int32
	var bd, be, bf, bg, c, bh, bi, bj int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	w = d
	x = d
	y = d
	z = d
	A = d
b:
	an = m.G1
	if an == 2 {
		goto c
	}
	B = d
d:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto e
	}
	i = 4
	aw = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	C = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+j)))
	ax = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(D+E)))
	G = n + i
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(g+E)))
	H = 2
	o = ay - az<<(uint(H)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = o - i
	I = l + j
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 28
	aA = *(*int32)(unsafe.Add(a, uint32(F+i)))
	e = J
	h = o
	p = I
	q = F
	k = K
	r = C
	s = ax
	L = base.B2i32(uint32(aA<<(uint(H)%32)+o+36) < uint32(K))
f:
	if L != 0 {
		goto g
	}
	N = 1
h:
	if N != 0 {
		goto i
	}
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = af
	n = ag
	g = ah
	w = am
	x = ai
	y = aj
	z = ak
	A = al
	goto b
l:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	m.StepsLeft = f
	return 0
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	B = at
	goto d
e:
	e = l
	h = n
	p = w
	q = x
	k = y
	r = z
	s = A
	L = d
	goto f
g:
	N = au
	goto h
i:
	aB = m.G1
	O = 0
	if base.B2i32(aB == O)|base.B2i32(B == O) != 0 {
		goto m
	}
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	goto j
m:
	P = 0
	aC = m.G1
	if aC == 2 {
		goto p
	}
	Q = P
q:
	aJ = m.G1
	if aJ == 2 {
		goto r
	}
	R = P
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	t = Q
u:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(R == U) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
y:
	a5 = m.G1
	if a5 == 1 {
		goto l
	}
	goto n
p:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Q = aI
	goto q
z:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + W
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + W
	goto y
r:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = aP
	goto s
t:
	aR = m.G0
	S = aR - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, V)
	a = m.M
	f = m.StepsLeft
	aT = m.G1
	if aT == V {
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
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 8
	*(*int64)(unsafe.Add(a, uint32(e-u))) = 0
	v = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(g+v)))
	ba = *(*int32)(unsafe.Add(a, uint32(g+u)))
	X = 16
	Y = h + X
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(h+v))) = ba
	*(*int32)(unsafe.Add(a, uint32(h+u))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	*(*int32)(unsafe.Add(a, uint32(e-v))) = Y
	Z = 20
	*(*int32)(unsafe.Add(a, uint32(e-Z))) = s
	*(*int32)(unsafe.Add(a, uint32(e-24))) = h + Z
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-X))) = a9
	m.StepsLeft = f
	return 10
}
func Fn11367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var d, ab, ac, ad, ae, af, b, ag, ah, ai, aj, ak, al, am, an, l int32
	var n, g, v, w, x, y, z, ao, ap, aq, ar, as, at, au, A, av int32
	var aw, i, ax, j, B, C, ay, D, E, F, az, aA, G, o, H, I int32
	var J, aB, e, h, p, q, k, r, s, K, L, aC, N, O, aD, aE int32
	var aF, aG, aH, aI, aJ, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var R, S, t, aT, T, U, aU, aV, aW, aX, aY, aZ, a0, V, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, W, u, ba, bb, X, Y, Z, aa, bc int32
	var bd, be, bf, bg, bh, c, bi, bj, bk int32
	d = 0
	ab = m.G1
	if ab == 2 {
		goto a
	}
	l = l0
	n = l1
	g = l2
	v = d
	w = d
	x = d
	y = d
	z = d
b:
	ao = m.G1
	if ao == 2 {
		goto c
	}
	A = d
d:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto e
	}
	i = 4
	ax = *(*int32)(unsafe.Add(a, uint32(g+i)))
	j = 8
	B = *(*int32)(unsafe.Add(a, uint32(ax+j)))
	C = *(*int32)(unsafe.Add(a, uint32(B+j)))
	ay = *(*int32)(unsafe.Add(a, uint32(C+j)))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(C+D)))
	F = n + i
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+D)))
	G = 2
	o = az - aA<<(uint(G)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = o - i
	H = l + j
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = I - 28
	aB = *(*int32)(unsafe.Add(a, uint32(E+i)))
	e = I
	h = o
	p = H
	q = E
	k = J
	r = B
	s = ay
	K = base.B2i32(uint32(aB<<(uint(G)%32)+o+40) < uint32(J))
f:
	if K != 0 {
		goto g
	}
	L = 1
h:
	if L != 0 {
		goto i
	}
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = ag
	n = ah
	g = ai
	v = an
	w = aj
	x = ak
	y = al
	z = am
	goto b
l:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 32
	m.StepsLeft = f
	return 0
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto d
e:
	e = l
	h = n
	p = v
	q = w
	k = x
	r = y
	s = z
	K = d
	goto f
g:
	L = av
	goto h
i:
	aC = m.G1
	N = 0
	if base.B2i32(aC == N)|base.B2i32(A == N) != 0 {
		goto m
	}
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	goto j
m:
	O = 0
	aD = m.G1
	if aD == 2 {
		goto p
	}
	P = O
q:
	aK = m.G1
	if aK == 2 {
		goto r
	}
	Q = O
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	t = P
u:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(Q == T) != 0 {
		goto v
	}
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	a6 = m.G1
	if a6 == 1 {
		goto l
	}
	goto n
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = aJ
	goto q
z:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + V
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + V
	goto y
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto s
t:
	aS = m.G0
	R = aS - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	t = S
	goto u
v:
	U = 1
	m.StepsLeft = f - 1
	Fn10873(m, t, U)
	a = m.M
	f = m.StepsLeft
	aU = m.G1
	if aU == U {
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
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	W = 8
	*(*int64)(unsafe.Add(a, uint32(e-W))) = 0
	u = 12
	ba = *(*int32)(unsafe.Add(a, uint32(g+u)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+W)))
	X = 20
	Y = h + X
	*(*int32)(unsafe.Add(a, uint32(Y))) = 286326787
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(h+Z))) = bb
	*(*int32)(unsafe.Add(a, uint32(h+u))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	*(*int32)(unsafe.Add(a, uint32(e-u))) = Y
	*(*int32)(unsafe.Add(a, uint32(e-X))) = s
	aa = 24
	*(*int32)(unsafe.Add(a, uint32(e-aa))) = h + aa
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(e-Z))) = ba
	m.StepsLeft = f
	return 10
}
func Fn11658(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var e, x, h, U, p, q, y, j, k, aD, aE, aF, aG, aH, aI, aJ int32
	var z, aK, n, aL, r, V, W, i, s, f, l, aM, aN, X, A, t int32
	var B, Y, Z, aO, o, u, v, aP, aa, aQ, aR, C, aS, w, D, E int32
	var F, aT, G, H, I, J, K, L, aU, N, O, P, Q, R, S, aV int32
	var ab, aW, aX, aY, aZ, a0, a1, a2, ac, a3, a4, a5, a6, a7, a8, a9 int32
	var ad, ba, bb, T, bc, ae, af, bd, be, bf, bg, bh, bi, bj, bk, ag int32
	var bl, bm, bn, bo, bp, ah, bq, br, ai, aj, ak, al, am, an, ao, bs int32
	var bt, bu, bv, bw, bx, d, by, bz, bA int32
	_ = bd
	g = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	e = l0
	x = l1
	h = l2
	U = g
	p = g
	q = g
	y = g
	j = g
	k = g
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	z = g
g:
	aK = m.G1
	if aK != 0 {
		goto h
	}
	n = base.B2i32(h == 0)
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	i = n
	s = p
	f = q
	l = y
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	o = s
	u = j
	v = k
m:
	aP = m.G1
	aa = 0
	if base.B2i32(aP == aa)|base.B2i32(z == aa) != 0 {
		goto n
	}
	C = i
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
q:
	w = C
	D = o
	E = u
	F = v
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
t:
	G = w
	H = D
	I = f
	J = l
	K = E
	L = F
a:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	N = G
	O = H
	P = I
	Q = J
	R = K
	S = L
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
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
	e = au
	x = aC
	h = av
	U = aw
	p = ax
	q = ay
	y = az
	j = aA
	k = aB
	goto e
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto g
h:
	n = U
	goto i
j:
	if n != 0 {
		G = n
		H = p
		I = q
		J = y
		K = j
		L = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r^-1) < uint32(h) {
		N = n
		O = p
		P = q
		Q = r
		R = j
		S = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	W = h + r
	i = V
	s = base.B2i32(uint32(V) < uint32(W))
	f = W
	l = r
	goto k
l:
	if s == 0 {
		goto y
	}
	X = 1
	if uint32(i) <= uint32(X) {
		goto z
	}
	A = i
A:
	if 2 <= uint32(f) {
		goto B
	}
	Y = A
C:
	Z = e + 8
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = Y
	u = aO
	v = Z
	goto m
y:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = aN
	D = s
	E = j
	F = k
	goto r
z:
	A = X
	goto A
B:
	t = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		N = i
		O = t
		P = f
		Q = l
		R = j
		S = k
		goto b
	}
	B = t << 1
	if uint32(B) < uint32(f) {
		t = B
		goto D
	}
	Y = B
	goto C
n:
	m.StepsLeft = b - 1
	aQ = Fn5858(m, u, o, i)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = i
		aj = o
		ak = f
		al = l
		am = u
		an = v
		ao = 0
		goto c
	}
	C = aQ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = o
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h == 0 {
		G = w
		H = D
		I = f
		J = l
		K = E
		L = F
		goto a
	}
	base.MemoryCopy(m, w+l, x, h)
	goto t
u:
	m.StepsLeft = b
	return
v:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto E
	}
	ac = ab
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	ad = ab
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	T = ac
J:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		ao = ah
		goto c
	}
	goto w
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = a2
	goto F
O:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = T
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ag
	goto N
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9
	goto H
I:
	bb = *(*int32)(unsafe.Add(a, _consts[78]))
	T = bb
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	bd = Fn12712(m, 25394043, 33, af, T)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == af {
		goto O
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var e, x, h, U, p, q, y, j, k, aD, aE, aF, aG, aH, aI, aJ int32
	var z, aK, n, aL, r, V, W, i, s, f, l, aM, aN, X, A, t int32
	var B, Y, Z, aO, o, u, v, aP, aa, aQ, aR, C, aS, w, D, E int32
	var F, aT, G, H, I, J, K, L, aU, N, O, P, Q, R, S, aV int32
	var ab, aW, aX, aY, aZ, a0, a1, a2, ac, a3, a4, a5, a6, a7, a8, a9 int32
	var ad, ba, bb, T, bc, ae, af, bd, be, bf, bg, bh, bi, bj, bk, ag int32
	var bl, bm, bn, bo, bp, ah, bq, br, ai, aj, ak, al, am, an, ao, bs int32
	var bt, bu, bv, bw, bx, d, by, bz, bA int32
	_ = bd
	g = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	e = l0
	x = l1
	h = l2
	U = g
	p = g
	q = g
	y = g
	j = g
	k = g
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	z = g
g:
	aK = m.G1
	if aK != 0 {
		goto h
	}
	n = base.B2i32(h == 0)
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	i = n
	s = p
	f = q
	l = y
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	o = s
	u = j
	v = k
m:
	aP = m.G1
	aa = 0
	if base.B2i32(aP == aa)|base.B2i32(z == aa) != 0 {
		goto n
	}
	C = i
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
q:
	w = C
	D = o
	E = u
	F = v
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
t:
	G = w
	H = D
	I = f
	J = l
	K = E
	L = F
a:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	N = G
	O = H
	P = I
	Q = J
	R = K
	S = L
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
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
	e = au
	x = aC
	h = av
	U = aw
	p = ax
	q = ay
	y = az
	j = aA
	k = aB
	goto e
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ao
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 36
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto g
h:
	n = U
	goto i
j:
	if n != 0 {
		G = n
		H = p
		I = q
		J = y
		K = j
		L = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r^-1) < uint32(h) {
		N = n
		O = p
		P = q
		Q = r
		R = j
		S = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	W = h + r
	i = V
	s = base.B2i32(uint32(V) < uint32(W))
	f = W
	l = r
	goto k
l:
	if s == 0 {
		goto y
	}
	X = 1
	if uint32(i) <= uint32(X) {
		goto z
	}
	A = i
A:
	if 2 <= uint32(f) {
		goto B
	}
	Y = A
C:
	Z = e + 8
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = Y
	u = aO
	v = Z
	goto m
y:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = aN
	D = s
	E = j
	F = k
	goto r
z:
	A = X
	goto A
B:
	t = A
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < 0 {
		N = i
		O = t
		P = f
		Q = l
		R = j
		S = k
		goto b
	}
	B = t << 1
	if uint32(B) < uint32(f) {
		t = B
		goto D
	}
	Y = B
	goto C
n:
	m.StepsLeft = b - 1
	aQ = Fn5858(m, u, o, i)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ai = i
		aj = o
		ak = f
		al = l
		am = u
		an = v
		ao = 0
		goto c
	}
	C = aQ
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = o
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h == 0 {
		G = w
		H = D
		I = f
		J = l
		K = E
		L = F
		goto a
	}
	base.MemoryCopy(m, w+l, x, h)
	goto t
u:
	m.StepsLeft = b
	return
v:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto E
	}
	ac = ab
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	ad = ab
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	T = ac
J:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = S
		ao = ah
		goto c
	}
	goto w
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = a2
	goto F
O:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = T
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ag
	goto N
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9
	goto H
I:
	bb = *(*int32)(unsafe.Add(a, _consts[78]))
	T = bb
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	bd = Fn12712(m, 25394043, 33, af, T)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == af {
		goto O
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, f, n, z int32
	var A, o, p, ao, ap, aq, ar, as, at, au, q, av, aw, ax, r, s int32
	var t, ay, O, P, az, aA, aB, aC, aD, B, aE, aF, aG, u, j, v int32
	var aH, aI, aJ, aK, aL, aM, aN, Q, aO, aP, R, aQ, S, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, C, a0, a1, a2, a3, a4, c, k, T, a5 int32
	var a6, l, w, a7, U, a8, a9, ba, bb, V, W, d, g, x, D, E int32
	var bc, bd, X, y, Y, Z, be, aa, bf, bg, ab, F, bh, ac, bi, G int32
	var H, I, J, K, L, N, bj, bk, bl, bm, bn, bo, h, bp, bq, br int32
	i = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	f = l0
	n = l1
	z = i
	A = i
	o = i
	p = i
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	q = i
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	r = f
	s = n
	t = z
i:
	ay = m.G1
	O = 0
	if base.B2i32(ay == O)|base.B2i32(q == O) != 0 {
		goto j
	}
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	c = r
	k = s
	T = t
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	l = T
	w = A
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	d = k
	g = l
	x = w
	D = o
	E = p
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	Z = x
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	ab = g
w:
	F = ab
x:
	bh = m.G1
	if bh == 0 {
		goto y
	}
z:
	m.StepsLeft = b
	return
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ai
	n = an
	z = aj
	A = ak
	o = al
	p = am
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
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
	q = au
	goto g
h:
	if n != 0 {
		c = f
		k = n
		T = z
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+200)))
	ax = *(*int32)(unsafe.Add(a, uint32(f+204)))
	r = ax
	s = f + 416
	t = aw
	goto i
j:
	P = 0
	az = m.G1
	if az == 2 {
		goto A
	}
	u = s
	j = t
	v = r
B:
	aH = m.G1
	if aH == 2 {
		goto C
	}
	Q = P
D:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto E
	}
	R = base.B2i32(uint32(j) <= uint32(v))
F:
	if base.B2i32(aO == 0)&R == 0 {
		goto G
	}
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
b:
	a3 = m.G1
	if a3 == 1 {
		G = r
		H = s
		I = t
		J = A
		K = o
		L = p
		N = 0
		goto a
	}
	goto k
A:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	u = aE
	j = aF
	v = aG
	goto B
J:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = u
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	goto b
C:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto D
E:
	R = P
	goto F
G:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(Q == S) != 0 {
		goto K
	}
L:
	aS = m.G1
	if aS == 0 {
		goto M
	}
	goto H
K:
	m.StepsLeft = b - 1
	Fn12616(m, 25283743, 25299215, 10, 25183238)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto J
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = v - j
	goto b
l:
	m.StepsLeft = b
	return
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+204)))
	l = c + 424
	w = a6 - k
	goto o
p:
	m.StepsLeft = b - 1
	Fn11665(m, l, k, w)
	a = m.M
	b = m.StepsLeft
	U = 1
	a8 = m.G1
	if a8 == U {
		G = c
		H = k
		I = l
		J = w
		K = o
		L = p
		N = U
		goto a
	}
	goto q
r:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+432)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	d = ba
	g = W
	x = base.B2i32(W == 0)
	D = bb
	E = V
	goto s
t:
	if x != 0 {
		Y = x
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	X = g + 8
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(bd-y) < uint32(d) {
		Y = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = d + y
	F = g + y + 12
	goto x
c:
	Z = Y
	goto u
v:
	aa = 1
	m.StepsLeft = b - 1
	bf = Fn11646(m, E, d, aa)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == aa {
		G = c
		H = d
		I = g
		J = Z
		K = D
		L = E
		N = 2
		goto a
	}
	ab = bf
	goto w
y:
	if d != 0 {
		goto N
	}
O:
	ac = c + 416
	bi = *(*int32)(unsafe.Add(a, uint32(c+424)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ac))) = F
	goto z
N:
	base.MemoryCopy(m, F, D, d)
	goto O
}
func Fn12190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, R, S, T, U, V, i, W, X, Y, Z, aa, n, c, C, D int32
	var E, ab, ac, ad, ae, af, ag, ah, F, ai, aj, G, e, j, s, ak int32
	var f, t, k, H, I, u, o, J, v, w, p, q, r, x, y, K int32
	var L, g, d, z, al, am, N, A, an, O, P, ao, ap, Q, B, aq int32
	var ar, as, at, au, av, aw, ax, l, ay, az, aA int32
	h = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	n = l0
	c = l1
	C = h
	D = h
	E = h
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	F = h
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	e = C
	j = E
	s = h
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	L = l2
	g = e
	d = D
	z = j
k:
	al = m.G1
	if al == 0 {
		goto l
	}
m:
	an = m.G1
	O = 0
	if base.B2i32(an == O)|base.B2i32(F == O) != 0 {
		goto n
	}
	Q = g
o:
	B = Q
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = W
	c = aa
	C = X
	D = Y
	E = Z
	goto e
u:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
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
	F = ah
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = G
	j = aj
	s = base.B2i32(G != 0)
	goto i
j:
	if e == 0 {
		goto v
	}
	if l2 == 0 {
		goto w
	}
	f = e
	t = 0
	k = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 9 {
		goto y
	}
	I = t&-8 + 8
	if uint32(I) <= uint32(l2) {
		u = I
		goto b
	}
	x = f
	y = k
c:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = base.B2i32(K == 0)
	g = K
	d = x
	z = y
	goto k
a:
	if r == 0 {
		goto r
	}
	x = p
	y = q
	goto c
v:
	p = e
	q = j
	r = s
	goto a
w:
	p = e
	q = j
	r = s
	goto a
z:
	p = v
	q = w
	r = J
	goto a
b:
	o = 1
	J = base.B2i32(f != o)
	v = f - o
	w = k + o
	if f == o {
		p = v
		q = w
		r = J
		goto a
	}
	if uint32(u) < uint32(l2) {
		f = v
		t = u
		k = w
		goto x
	}
	goto z
A:
	u = t + 1
	goto b
y:
	if H == 32 {
		goto A
	}
	x = f
	y = k
	goto c
l:
	if L != 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = g + 8
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(uint32(am-A) < uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(N))) = d + A
		B = g + A + 12
		goto p
	}
B:
	goto m
n:
	P = 1
	m.StepsLeft = b - 1
	ao = Fn11646(m, n, d, P)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == P {
		goto u
	}
	Q = ao
	goto o
q:
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b
	return
C:
	base.MemoryCopy(m, B, z, d)
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 27899768
	goto t
}
func Fn12315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, ai, aj, r, ak, x, al, am, y, an, ao int32
	var s, ap, t, z, aq, A, B, c, ar, C, as, d, e, h, l, D int32
	var n, o, E, F, G, H, I, u, p, q, J, k, K, L, at, au int32
	var N, av, aw, ax, ay, O, az, aA, P, aB, aC, f, aD, Q, R, aE int32
	var aF, aG, aH, aI, aJ, aK, S, aL, aM, aN, aO, aP, aQ, aR, T, aS int32
	var aT, i, v, aU, U, aV, aW, aX, aY, aZ, a0, a1, a2, V, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, W, bb, bc, bd, be, bf, bg, bh, X, bi int32
	var bj, bk, bl, bm, bn, bo, Y, bp, bq, j, w, br, Z, bs, bt, bu int32
	var bv, bw, bx, by, bz, aa, bA, bB, bC, bD, bE, ab, bF, bG, ac, bH int32
	var bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	_, _ = aV, bs
	g = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	r = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	y = l2
j:
	an = m.G1
	if an == 0 {
		goto k
	}
l:
	aD = m.G1
	Q = 0
	if base.B2i32(aD == Q)|base.B2i32(r == Q) != 0 {
		goto m
	}
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
c:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	m.StepsLeft = b
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = aj
	goto h
i:
	x = 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x))))
	y = (al ^ am) & l2
	goto j
k:
	if y != 0 {
		f = g
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	s = base.I32_rotl(ao-126, int32(31))
	if 9 < uint32(s) {
		goto e
	}
	if int32(base.Ui32(int32(833))>>(uint(s)%32))&1 == 0 {
		goto e
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	t = base.I32_rotl(ap-126, int32(31))
	if 9 < uint32(t) {
		goto c
	}
	if int32(base.Ui32(int32(833))>>(uint(t)%32))&1 == 0 {
		goto c
	}
	z = 2
	aq = *(*int32)(unsafe.Add(a, uint32(s<<(uint(z)%32))+uint32(_consts[79])))
	A = aq + l0
	B = 4
	c = *(*int32)(unsafe.Add(a, uint32(A+B)))
	ar = *(*int32)(unsafe.Add(a, uint32(t<<(uint(z)%32))+uint32(_consts[79])))
	C = ar + l1
	as = *(*int32)(unsafe.Add(a, uint32(C+B)))
	if c != as {
		f = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if 17 <= uint32(c) {
		goto s
	}
	if 8 <= uint32(c) {
		goto t
	}
	if 4 <= uint32(c) {
		goto u
	}
	if 2 <= uint32(c) {
		goto v
	}
	P = 1
	if c != P {
		f = P
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = base.B2i32(aB == aC)
a:
	m.StepsLeft = b
	return f
e:
	goto l
s:
	h = 0
	if 32 <= uint32(c) {
		goto w
	}
	u = h
x:
	p = c - 8
	if uint32(p) <= uint32(u) {
		goto f
	}
	q = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e+q)))
	bV = *(*int64)(unsafe.Add(a, uint32(d+q)))
	if bU == bV {
		goto z
	}
	K = 0
A:
	m.StepsLeft = b
	return K
b:
	K = k
	goto A
w:
	l = h
	D = c
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = d + l
	bM = *(*int64)(unsafe.Add(a, uint32(n)))
	o = e + l
	bN = *(*int64)(unsafe.Add(a, uint32(o)))
	if bM != bN {
		k = h
		goto b
	}
	E = 8
	bO = *(*int64)(unsafe.Add(a, uint32(n+E)))
	bP = *(*int64)(unsafe.Add(a, uint32(o+E)))
	if bO != bP {
		k = h
		goto b
	}
	F = 16
	bQ = *(*int64)(unsafe.Add(a, uint32(n+F)))
	bR = *(*int64)(unsafe.Add(a, uint32(o+F)))
	if bQ != bR {
		k = h
		goto b
	}
	G = 24
	bS = *(*int64)(unsafe.Add(a, uint32(n+G)))
	bT = *(*int64)(unsafe.Add(a, uint32(o+G)))
	if bS != bT {
		k = h
		goto b
	}
	H = 32
	I = D - H
	if 31 < uint32(I) {
		l = l + H
		D = I
		goto B
	}
	u = c & -32
	goto x
f:
	bW = *(*int64)(unsafe.Add(a, uint32(e+p)))
	bX = *(*int64)(unsafe.Add(a, uint32(d+p)))
	k = base.B2i32(bW == bX)
	goto b
z:
	J = q + 8
	if uint32(J) < uint32(p) {
		q = J
		goto y
	}
	goto f
t:
	bY = *(*int64)(unsafe.Add(a, uint32(e)))
	bZ = *(*int64)(unsafe.Add(a, uint32(d)))
	if bY != bZ {
		f = g
		goto a
	}
	L = c - 8
	b0 = *(*int64)(unsafe.Add(a, uint32(e+L)))
	b1 = *(*int64)(unsafe.Add(a, uint32(L+d)))
	m.StepsLeft = b
	return base.B2i32(b0 == b1)
u:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != au {
		f = g
		goto a
	}
	N = c - 4
	av = *(*int32)(unsafe.Add(a, uint32(e+N)))
	aw = *(*int32)(unsafe.Add(a, uint32(N+d)))
	m.StepsLeft = b
	return base.B2i32(av == aw)
v:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ax != ay {
		f = g
		goto a
	}
	O = c - 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(e+O))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(O+d))))
	m.StepsLeft = b
	return base.B2i32(az == aA)
m:
	R = 0
	aE = m.G1
	if aE == 2 {
		goto C
	}
	S = R
D:
	aL = m.G1
	if aL == 2 {
		goto E
	}
	T = R
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	v = S
H:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(T == U) != 0 {
		goto I
	}
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
L:
	a8 = m.G1
	if a8 == 1 {
		ac = 0
		goto d
	}
	goto n
C:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	S = aK
	goto D
M:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + V
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = v
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + V
	goto L
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	T = aR
	goto F
G:
	aT = m.G0
	i = aT - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 165
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25257498
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299285
	*(*int32)(unsafe.Add(a, uint32(i))) = 25374025
	v = i
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn12706(m, 28487104, 25402922, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto M
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	W = 0
	bb = m.G1
	if bb == 2 {
		goto N
	}
	X = W
O:
	bi = m.G1
	if bi == 2 {
		goto P
	}
	Y = W
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	w = X
S:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(Y == Z) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
W:
	ab = 1
	bF = m.G1
	if bF == ab {
		ac = ab
		goto d
	}
	goto q
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	X = bh
	goto O
X:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + aa
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = w
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + aa
	goto W
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Y = bo
	goto Q
R:
	bq = m.G0
	j = bq - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 165
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 25257498
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25299285
	*(*int32)(unsafe.Add(a, uint32(j))) = 25374025
	w = j
	goto S
T:
	m.StepsLeft = b - 1
	bs = Fn12706(m, 28487104, 25402922, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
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
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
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
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5677(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12361(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4623(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[7])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12360(m, E, l, n, c, z, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5863(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5297(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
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
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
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
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5677(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12361(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4623(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[7])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12362(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5863(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5297(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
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
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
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
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5677(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12361(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4623(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[7])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12370(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5863(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5297(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, az, j, k int32
	var N, B, u, C, O, aA, aB, aC, aD, aE, aF, aG, h, aH, aI, D int32
	var e, E, aJ, P, Q, aK, aL, aM, aN, aO, aP, aQ, F, aR, aS, aT int32
	var aU, aV, aW, aX, aY, R, S, aZ, a0, v, a1, a2, a3, a4, a5, a6 int32
	var T, a7, a8, a9, ba, bb, U, bc, c, bd, w, be, bf, V, bg, d int32
	var bh, bi, bj, bk, l, x, n, bl, W, bm, bn, bo, bp, bq, X, br int32
	var bs, y, Y, bt, G, bu, bv, bw, bx, by, bz, bA, bB, Z, bC, bD int32
	var H, bE, aa, bF, bG, I, bH, bI, bJ, bK, bL, bM, ab, bN, bO, bP int32
	var ac, bQ, z, bR, ad, bS, bT, bU, bV, bW, bX, ae, af, bY, J, ag int32
	var bZ, ah, b0, b1, ai, aj, ak, b2, b3, b4, K, A, b5, al, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, L, ce, cf, cg, ch, ci, cj, ck, cl, am int32
	var cm, cn, co, cp, cq, cr, cs, an, ct, cu, cv, cw, cx, cy, cz, cA int32
	var o, p, q, r, s, t, cB, cC, cD, cE, cF, cG, g, cH, cI, cJ int32
	i = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	h = i
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	e = N
	E = O
k:
	aJ = m.G1
	P = 0
	if base.B2i32(aJ == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	w = e + 12
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	K = l
	A = c
y:
	b5 = m.G1
	if K != 0 {
		goto z
	}
	al = 1
A:
	if al != 0 {
		goto B
	}
C:
	cA = m.G1
	if cA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 28
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+24))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = at
	k = az
	N = au
	B = av
	u = ax
	C = aw
	O = ay
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = t
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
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
	h = aG
	goto i
j:
	aI = m.G0
	D = aI - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aK = m.G1
	if aK == 2 {
		goto E
	}
	F = Q
F:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aR == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	F = aQ
	goto F
L:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + T
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = F
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + T
	U = 0
	goto b
G:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	R = aY
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aZ = Fn5677(m, S, 52)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == S {
		goto L
	}
	v = aZ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	bf = Fn12361(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bg = m.G1
	if bg == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bf
	goto q
r:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bi
	x = bk
	n = bj
	goto s
t:
	W = 0
	bm = m.G1
	if bm == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bt = m.G1
	if bt != 0 {
		goto O
	}
	G = 0
P:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bu == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	ac = 0
	goto c
M:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(X)))
	bs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = br
	Y = bs
	goto N
O:
	G = Y
	goto P
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = bB
	goto R
S:
	m.StepsLeft = b - 1
	bC = Fn4623(m, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto V
	}
	H = bC
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	if bF <= aa {
		I = 0
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[7])))
	I = bG
d:
	ac = I
	goto c
v:
	ad = 1
	m.StepsLeft = b - 1
	Fn12360(m, E, l, n, c, z, ad)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ad {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bU - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ae = 0
	af = c + 32
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY != 0 {
		goto Y
	}
	ak = 0
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, b2, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b4 == 0)
	A = b3
	goto y
X:
	bX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, bX)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, bV, bW)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ae
	ag = ae
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ah = bZ + J
	b0 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	Fn5863(m, b0, b1<<3)
	a = m.M
	b = m.StepsLeft
	ai = ag + 1
	aj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ai) < uint32(aj) {
		J = J + 12
		ag = ai
		goto aa
	}
	ak = aj * 12
	goto Z
z:
	al = b5
	goto A
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	goto C
ab:
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	L = A
af:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	am = 0
ah:
	if base.B2i32(ce == 0)|base.B2i32(am == 0) != 0 {
		goto ai
	}
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
al:
	cy = m.G1
	if cy == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	L = cd
	goto af
am:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + an
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = L
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + an
	goto al
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	am = cl
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5297(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, aP, aQ, o, p int32
	var ab, N, B, O, ac, aR, aS, aT, aU, aV, aW, aX, i, aY, aZ, P int32
	var e, Q, a0, ad, ae, a1, a2, a3, a4, a5, a6, a7, R, a8, a9, ba int32
	var bb, bc, bd, be, bf, af, ag, bg, bh, C, bi, bj, bk, bl, bm, bn int32
	var ah, bo, bp, bq, br, bs, ai, bt, c, bu, D, bv, bw, aj, bx, d int32
	var by, bz, bA, bB, q, E, r, bC, ak, bD, bE, bF, bG, bH, al, bI int32
	var bJ, F, am, bK, S, bL, bM, bN, bO, bP, bQ, bR, bS, an, bT, bU int32
	var T, bV, ao, bW, bX, U, bY, bZ, b0, b1, b2, b3, ap, b4, b5, b6 int32
	var aq, b7, G, b8, ar, b9, ca, cb, cc, cd, j, ce, cf, cg, ch, ci int32
	var cj, s, V, t, H, W, X, ck, cl, cm, cn, co, cp, cq, u, cr int32
	var as, cs, ct, k, cu, cv, at, cw, g, cx, cy, cz, cA, cB, cC, cD int32
	var cE, I, J, K, cF, cG, cH, cI, cJ, cK, l, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, au, av, cU, Y, aw, cV, ax, cW, cX, ay, az, aA int32
	var cY, cZ, c0, Z, L, c1, aB, c2, c3, c4, c5, c6, c7, c8, c9, aa int32
	var da, db, dc, dd, de, df, dg, dh, aC, di, dj, dk, dl, dm, dn, do int32
	var aD, dp, dq, dr, ds, dt, du, dv, dw, v, w, x, y, z, A, dx int32
	var dy, dz, dA, dB, dC, h, dD, dE, dF int32
	var aE int64
	_ = cy
	n = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	o = l0
	p = l1
	ab = l2
	N = n
	B = n
	O = n
	ac = n
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	i = n
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	e = ab
	Q = ac
m:
	a0 = m.G1
	ad = 0
	if base.B2i32(a0 == ad)|base.B2i32(i == ad) != 0 {
		goto n
	}
	c = N
o:
	bu = m.G1
	if bu != 0 {
		goto p
	}
	D = e + 12
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	d = p
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	q = o
	E = B
	r = D
u:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	G = E
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	Z = q
	L = c
A:
	c1 = m.G1
	if Z != 0 {
		goto B
	}
	aB = 1
C:
	if aB != 0 {
		goto D
	}
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aK
	p = aQ
	ab = aL
	N = aM
	B = aO
	O = aN
	ac = aP
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = A
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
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
	i = aX
	goto k
l:
	aZ = m.G0
	P = aZ - 16
	m.G0 = P
	e = P
	Q = P + 4
	goto m
n:
	ae = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	R = ae
H:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	af = ae
J:
	if base.B2i32(a8 == 0)|base.B2i32(af == 0) != 0 {
		goto K
	}
	C = R
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		v = o
		w = p
		x = N
		y = B
		z = O
		A = 0
		goto a
	}
	c = ai
	goto o
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	R = a7
	goto H
N:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ah
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = R
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ah
	ai = 0
	goto c
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	af = bf
	goto J
K:
	ag = 1
	m.StepsLeft = b - 1
	bg = Fn5677(m, ag, 52)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == ag {
		goto N
	}
	C = bg
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1
	ai = C
	goto c
p:
	D = O
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn12361(m, o, p, c, D)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		v = o
		w = p
		x = c
		y = B
		z = D
		A = aj
		goto a
	}
	d = bw
	goto s
t:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = bz
	E = bB
	r = bA
	goto u
v:
	ak = 0
	bD = m.G1
	if bD == 2 {
		goto O
	}
	F = E
	am = ak
P:
	bK = m.G1
	if bK != 0 {
		goto Q
	}
	S = 0
R:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto S
	}
	an = ak
T:
	if base.B2i32(bL == 0)|base.B2i32(an == 0) != 0 {
		goto U
	}
	T = F
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		v = q
		w = d
		x = c
		y = E
		z = r
		A = 2
		goto a
	}
	G = aq
	goto w
X:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = S
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aq = 0
	goto d
O:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	F = bI
	am = bJ
	goto P
Q:
	S = am
	goto R
S:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	an = bS
	goto T
U:
	m.StepsLeft = b - 1
	bT = Fn4623(m, F)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto X
	}
	T = bT
	goto V
W:
	if T < 0 {
		U = S
		goto e
	}
	ao = T & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	if bW <= ao {
		U = 0
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[7])))
	U = bX
e:
	aq = U
	goto d
x:
	ar = 0
	b9 = m.G1
	if b9 == 2 {
		goto Y
	}
	s = Q
	V = q
	t = r
	H = c
	W = G
	X = ar
Z:
	ck = m.G1
	if ck == 2 {
		goto aa
	}
	u = ar
ab:
	cr = m.G1
	as = 0
	if base.B2i32(cr == as)|base.B2i32(u == as) != 0 {
		goto ac
	}
	k = X
ad:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	g = t
af:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(u == 2) != 0 {
		goto ag
	}
ah:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(u == 3) != 0 {
		goto ai
	}
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
f:
	cO = m.G1
	if cO == 1 {
		v = q
		w = d
		x = c
		y = G
		z = r
		A = 3
		goto a
	}
	goto y
Y:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = ce
	V = cj
	t = cf
	H = cg
	W = ch
	X = ci
	goto Z
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = K
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	goto f
aa:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto ab
ac:
	m.StepsLeft = b - 1
	cs = Fn11647(m)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		I = t
		J = X
		K = 0
		goto b
	}
	k = cs
	goto ad
ae:
	m.StepsLeft = b - 1
	cv = Fn12014(m, k, V, t, H)
	a = m.M
	b = m.StepsLeft
	at = 1
	cw = m.G1
	if cw == at {
		I = t
		J = k
		K = at
		goto b
	}
	g = cv
	goto af
ag:
	m.StepsLeft = b - 1
	cy = Fn12016(m, g)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		I = g
		J = k
		K = 2
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn12363(m, s, g, H, W)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		I = g
		J = k
		K = 3
		goto b
	}
	goto aj
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if cD == 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn12015(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11649(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
al:
	m.StepsLeft = b - 1
	cE = Fn11969(m, g)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		goto an
	}
	aE = 25769803776
ao:
	*(*int64)(unsafe.Add(a, uint32(s))) = aE
	goto am
an:
	aE = 0
	goto ao
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch cQ - 2 {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
g:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	au = 0
	av = c + 32
	cU = *(*int32)(unsafe.Add(a, uint32(av)))
	if cU != 0 {
		goto ar
	}
	aA = 0
as:
	cY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, cY, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = base.B2i32(c0 == 0)
	L = cZ
	goto A
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, cT)
	a = m.M
	b = m.StepsLeft
	goto g
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, cR, cS)
	a = m.M
	b = m.StepsLeft
	goto g
ar:
	Y = au
	aw = au
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ax = cV + Y
	cW = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	Fn5863(m, cW, cX<<3)
	a = m.M
	b = m.StepsLeft
	ay = aw + 1
	az = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(ay) < uint32(az) {
		Y = Y + 12
		aw = ay
		goto at
	}
	aA = az * 12
	goto as
B:
	aB = c1
	goto C
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 4) != 0 {
		goto au
	}
av:
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	goto E
au:
	c3 = m.G1
	if c3 == 2 {
		goto ax
	}
	aa = L
ay:
	da = m.G1
	db = m.G1
	if db == 2 {
		goto az
	}
	aC = 0
aA:
	if base.B2i32(da == 0)|base.B2i32(aC == 0) != 0 {
		goto aB
	}
aC:
	dj = m.G1
	if dj == 0 {
		goto aD
	}
aE:
	du = m.G1
	if du == 1 {
		v = Z
		w = d
		x = L
		y = G
		z = r
		A = 4
		goto a
	}
	goto av
ax:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aa = c9
	goto ay
aF:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + aD
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + aD
	goto aE
az:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5297(m, aa, 6, 10)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = e + 16
	m.StepsLeft = b
	return L
}
func Fn12354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, j, k int32
	var N, B, u, C, O, az, aA, aB, aC, aD, aE, aF, h, aG, aH, D int32
	var e, E, aI, P, Q, aJ, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, R, S, aY, aZ, v, a0, a1, a2, a3, a4, a5 int32
	var T, a6, a7, a8, a9, ba, U, bb, c, bc, w, bd, be, V, bf, d int32
	var bg, bh, bi, bj, l, x, n, bk, W, bl, bm, bn, bo, bp, X, bq int32
	var br, y, Y, bs, G, bt, bu, bv, bw, bx, by, bz, bA, Z, bB, bC int32
	var H, bD, aa, bE, bF, I, bG, bH, bI, bJ, bK, bL, ab, bM, bN, bO int32
	var ac, bP, z, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, J, af, bY int32
	var ag, bZ, b0, ah, ai, aj, b1, b2, b3, K, A, b4, ak, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, cf, cg, ch, ci, cj, ck, al, cl int32
	var cm, cn, co, cp, cq, cr, am, cs, ct, cu, cv, cw, cx, cy, cz, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, g, cG, cH, cI int32
	i = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	j = l0
	k = l1
	N = l2
	B = i
	u = i
	C = i
	O = i
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	h = i
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	e = N
	E = O
k:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	bc = m.G1
	if bc != 0 {
		goto n
	}
	w = e + 12
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = l
	A = c
y:
	b4 = m.G1
	if K != 0 {
		goto z
	}
	ak = 1
A:
	if ak != 0 {
		goto B
	}
C:
	cz = m.G1
	if cz == 0 {
		goto D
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
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = as
	k = ay
	N = at
	B = au
	u = aw
	C = av
	O = ax
	goto g
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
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
	h = aF
	goto i
j:
	aH = m.G0
	D = aH - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	F = Q
F:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aQ == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = m.G1
	if bb == 1 {
		o = j
		p = k
		q = B
		r = u
		s = C
		t = 0
		goto a
	}
	c = U
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = aP
	goto F
L:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + T
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = F
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + T
	U = 0
	goto b
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	R = aX
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aY = Fn5677(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == S {
		goto L
	}
	v = aY
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	U = v
	goto b
n:
	w = C
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn12361(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bf = m.G1
	if bf == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bh
	x = bj
	n = bi
	goto s
t:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bs = m.G1
	if bs != 0 {
		goto O
	}
	G = 0
P:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bt == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bP = m.G1
	if bP == 1 {
		o = l
		p = d
		q = c
		r = x
		s = n
		t = 2
		goto a
	}
	z = ac
	goto u
V:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	ac = 0
	goto c
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	br = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bq
	Y = br
	goto N
O:
	G = Y
	goto P
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Z = bA
	goto R
S:
	m.StepsLeft = b - 1
	bB = Fn4623(m, y)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto V
	}
	H = bB
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	if bE <= aa {
		I = 0
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[7])))
	I = bF
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn12372(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = l
		p = d
		q = c
		r = z
		s = n
		t = 3
		goto a
	}
	goto w
x:
	bT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bT - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn5863(m, d, 32)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX != 0 {
		goto Y
	}
	aj = 0
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5863(m, b1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b3 == 0)
	A = b2
	goto y
X:
	bW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11676(m, bW)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5863(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	goto e
Y:
	J = ad
	af = ad
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ag = bY + J
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	Fn5863(m, bZ, b0<<3)
	a = m.M
	b = m.StepsLeft
	ah = af + 1
	ai = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ah) < uint32(ai) {
		J = J + 12
		af = ah
		goto aa
	}
	aj = ai * 12
	goto Z
z:
	ak = b4
	goto A
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	goto C
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	L = A
af:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(cd == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cx = m.G1
	if cx == 1 {
		o = K
		p = d
		q = A
		r = z
		s = n
		t = 4
		goto a
	}
	goto ac
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto af
am:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + am
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = L
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + am
	goto al
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	al = ck
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5297(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = e + 16
	m.StepsLeft = b
	return A
}
func Fn12751(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, e, z, f, A, n, g, B, h, c, o, p, q, r, i, s int32
	var t, u, j, v, w, C, d, x, k, l int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y == 0 {
		goto d
	}
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if z == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		d = f
		goto b
	}
	n = 3
	g = l0 + n
	if g&n == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
a:
	o = c - 5
	p = c - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	i = p + q
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = i
		goto e
	}
	u = r
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if C != 0 {
		u = w
		j = j + v
		goto f
	}
	d = w
b:
	x = d - l0
g:
	k = x + 1
	m.StepsLeft = a - 1
	l = Fn12768(m, k)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, l, l0, k)
c:
	m.StepsLeft = a
	return l
d:
	x = 0
	goto g
}
