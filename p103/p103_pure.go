package p103

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p93"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, e, v, w, c, f, x, y, g, z int32
	var A, B, C, D, E, F, d, G, h, H, I, J, K, L, N, O int32
	var P, i, j, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, k, ah, ai, aj, ak, al, am, l, an, ao, ap, n int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	_ = Q
	o = m.G1
	if o == 2 {
		goto e
	}
	e = 0
f:
	v = m.G1
	if v == 0 {
		goto g
	}
h:
	y = m.G1
	g = 0
	if base.B2i32(y == g)|base.B2i32(e == g) != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
k:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	e = u
	goto f
g:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w == 0 {
		*(*int32)(unsafe.Add(a, _consts[0])) = 1
		c = 18818400
		*(*int32)(unsafe.Add(a, _consts[1])) = c
		*(*int32)(unsafe.Add(a, _consts[2])) = 0
		f = 16777216
		*(*int32)(unsafe.Add(a, _consts[3])) = f
		*(*int32)(unsafe.Add(a, _consts[4])) = f
		*(*int32)(unsafe.Add(a, _consts[5])) = c
		*(*int32)(unsafe.Add(a, _consts[6])) = c
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*int32)(unsafe.Add(a, _consts[8])) = x
		*(*int32)(unsafe.Add(a, _consts[9])) = 8388608
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = m.G1
	if z == 2 {
		goto l
	}
	d = 0
m:
	G = m.G1
	h = 0
	if base.B2i32(G == h)|base.B2i32(d == h) != 0 {
		goto n
	}
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	goto j
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	goto a
l:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	d = F
	goto m
n:
	H = m.G1
	I = m.G1
	if I == 2 {
		goto s
	}
	i = 0
t:
	if base.B2i32(H == 0)|base.B2i32(i == 0) != 0 {
		goto u
	}
c:
	X = m.G1
	if X == 1 {
		n = 0
		goto b
	}
	goto o
v:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	goto c
s:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto t
u:
	j = 1
	m.StepsLeft = b - 1
	Q = Fn8059(m, j, 0, 18818280)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == j {
		goto v
	}
	goto c
p:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto w
	}
	k = 0
x:
	if base.B2i32(Z == 0)|base.B2i32(k == 0) != 0 {
		goto y
	}
d:
	l = 1
	an = m.G1
	if an == l {
		n = l
		goto b
	}
	goto q
z:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	goto d
w:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	k = ag
	goto x
y:
	m.StepsLeft = b - 1
	Fn8080(m)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto z
	}
	goto d
r:
	ap = m.G0
	*(*int32)(unsafe.Add(a, _consts[10])) = ap
	goto a
}
func Fn82(m *base.Module, l0 int32) int32 {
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
	if p == 17161200 {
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
	Fn2371(m, i, 17161200)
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
	Fn2372(m, d, 16818215)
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
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	q = am
	goto w
x:
	m.StepsLeft = c - 1
	Fn2345(m, q, 16779849, 0)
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
func Fn168(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	if u == 17161264 {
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
	Fn2371(m, t, 17161264)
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
	Fn2455(m, c)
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
	Fn2372(m, c, 16852670)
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
func Fn324(m *base.Module, l0 int32) int32 {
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
	if q == 17163796 {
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
	Fn2371(m, j, 17163796)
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
	Fn2372(m, c, 16855314)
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
func Fn325(m *base.Module, l0 int32) int32 {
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
	if q == 17163796 {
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
	Fn2371(m, j, 17163796)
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
	Fn2372(m, c, 16855314)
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
func Fn326(m *base.Module, l0 int32) int32 {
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
	if q == 17163796 {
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
	Fn2371(m, j, 17163796)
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
	Fn2372(m, c, 16855314)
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
func Fn437(m *base.Module, l0 int32) int32 {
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
	ae = 17172224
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
	bV = 17172268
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
	bQ = 17172264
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
	bL = 17172264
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
	bG = 17172260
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
	bB = 17172260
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
	bw = 17172256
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
	br = 17172256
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
	bm = 17172252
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
	bh = 17172252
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
	bc = 17172248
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
	a7 = 17172248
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
	a2 = 17172244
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
	aX = 17172244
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
	aS = 17172240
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
	aN = 17172240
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
	aD = 17172232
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
	aI = 17172236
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
	at = 17172232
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
	ay = 17172236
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
	ao = 17172228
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
	aj = 17172228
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
	Z = 17172224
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
func Fn552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, z, ab, ac, A, B, C, D, ad, ae, E int64
	var F, i, G, d, H, I, n, J, o, p, af, K, j, L, k, q int32
	var N, O, ag, ah, r, s, ai, P, Q, e, f, c, R, g, S, T int32
	var U, l, t, V, W, X, Y, aj, u, v, ak, Z, aa, w, h int32
	x = 0
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if F < i {
		h = 0
		goto a
	}
	G = 1
	d = i - G
	H = d << 2
	I = l0 + H
	n = 20
	J = *(*int32)(unsafe.Add(b, uint32(I+n)))
	o = l1 + n
	p = o + H
	af = *(*int32)(unsafe.Add(b, uint32(p)))
	K = af + G
	j = base.I32_div_u_s(J, K)
	L = l0 + n
	if uint32(J) < uint32(K) {
		f = F
		c = d
		goto b
	}
	k = L
	q = o
	y = x
	z = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int64(*(*uint32)(unsafe.Add(b, uint32(k))))
	ac = int64(*(*uint32)(unsafe.Add(b, uint32(q))))
	A = ac*base.I64_extend_i32_u(j) + z
	B = ab - (y + A&4294967295)
	*(*uint32)(unsafe.Add(b, uint32(k))) = uint32(B)
	N = 4
	C = 32
	O = q + N
	if uint32(O) <= uint32(p) {
		k = k + N
		q = O
		y = int64(uint64(B)>>(uint(C)%64)) & 1
		z = int64(uint64(A) >> (uint(C) % 64))
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(I+20)))
	if ag != 0 {
		goto g
	}
	if i < 3 {
		goto h
	}
	r = d
	s = i<<2 + 16
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0+s-4)))
	if ai != 0 {
		e = r
		goto c
	}
	P = r - 1
	Q = s - 4
	if 24 < Q {
		r = P
		s = Q
		goto i
	}
	e = P
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	f = e
	c = e
b:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if R == f {
		goto j
	}
	if f < R {
		h = j
		goto a
	}
d:
	l = L
	t = o
	D = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int64(*(*uint32)(unsafe.Add(b, uint32(l))))
	ae = int64(*(*uint32)(unsafe.Add(b, uint32(t))))
	E = ad - (D + ae)
	*(*uint32)(unsafe.Add(b, uint32(l))) = uint32(E)
	V = 4
	W = t + V
	if uint32(W) <= uint32(p) {
		l = l + V
		t = W
		D = int64(uint64(E)>>32) & 1
		goto k
	}
	X = j + 1
	Y = c << 2
	aj = *(*int32)(unsafe.Add(b, uint32(l0+Y+20)))
	if aj != 0 {
		h = X
		goto a
	}
	if c < 2 {
		w = c
		goto e
	}
	u = Y + 20
	v = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0+u-4)))
	if ak != 0 {
		w = v
		goto e
	}
	Z = v - 1
	aa = u - 4
	if 24 < aa {
		u = aa
		v = Z
		goto l
	}
	w = Z
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = w
	h = X
a:
	m.StepsLeft = a
	return h
g:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = ah
	c = d
	goto b
h:
	e = d
	goto c
j:
	g = f<<2 + 16
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0+g)))
	T = *(*int32)(unsafe.Add(b, uint32(l1+g)))
	if S != T {
		goto n
	}
	U = 4
	if 24 < g+U {
		g = g - U
		goto m
	}
	goto d
n:
	if uint32(T) <= uint32(S) {
		goto d
	}
	h = j
	goto a
}
func Fn715(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a7, a8, a9, ba, bb, I, bc, bd, be, ai, aj, ak, bf, bg, bh int32
	var bi, bj, bk, bl, k, bm, bn, i, al, am, l, c, s, an, bo, bp int32
	var ao, J, bq, br, bs, bt, bu, K, bv, bw, bx, n, ap, aq, by, bz int32
	var bA, bB, bC, bD, bE, ar, bF, as, bG, t, u, bH, at, L, bI, bJ int32
	var e, bK, N, au, bL, av, aw, bM, bN, bO, bP, bQ, bR, O, bS, bT int32
	var bU, ax, bV, ay, P, bW, az, o, j, aA, bX, bY, Q, bZ, b0, b1 int32
	var b2, b3, R, b4, b5, b6, p, aB, aC, b7, b8, b9, ca, cb, cc, cd int32
	var aD, ce, aE, cf, v, w, cg, aF, S, ch, ci, f, cj, T, aG, ck int32
	var aH, aI, cl, cm, cn, co, cp, cq, U, cr, cs, ct, aJ, aK, cu, aL int32
	var V, cv, aM, q, aN, cw, aO, cx, W, cy, cz, cA, cB, cC, X, cD int32
	var cE, cF, r, aP, aQ, cG, cH, cI, cJ, cK, cL, cM, aR, cN, aS, cO int32
	var x, y, cP, aT, Y, cQ, cR, g, cS, Z, aU, cT, aV, aW, cU, cV int32
	var cW, cX, cY, cZ, aa, c0, c1, c2, aX, c3, aY, ab, c4, z, c5, ac int32
	var c6, c7, c8, c9, da, A, db, dc, dd, de, h, B, aZ, ad, df, dg int32
	var dh, di, dj, dk, dl, ae, dm, dn, C, do, a0, dp, dq, d, dr, af int32
	var ds, dt, a1, du, dv, a2, dw, a3, a4, a5, dx, dy, dz, dA, dB, dC int32
	var D, dD, dE, dF, ag, dG, a6, dH, E, F, G, dI, dJ, dK, dL, dM int32
	var dN, ah, dO, dP, dQ int32
	H = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	ai = l0
	aj = H
	ak = H
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	k = H
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	l = ai
	c = aj
	s = ak
m:
	an = 1
	bo = m.G1
	if bo|s == 0 {
		P = l<<(uint(an)%32) | an
		goto n
	}
	bp = m.G1
	ao = 0
	if base.B2i32(bp == ao)|base.B2i32(k == ao) != 0 {
		goto o
	}
	ay = l
p:
	P = ay
n:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	o = P
	j = s
r:
	aA = 1
	bX = m.G1
	if bX|j == 0 {
		V = o<<(uint(aA)%32) | aA
		goto s
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	aL = o
u:
	V = aL
s:
	cv = m.G1
	if cv != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = aM
	aN = base.B2i32(aM+1073741824 < 0)
w:
	cw = m.G1
	if aN|cw == 0 {
		goto x
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	aY = q
z:
	ab = aY
A:
	c4 = m.G1
	if c4 == 0 {
		goto B
	}
	z = ab
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	a6 = z
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	bd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	be = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ai = bc
	aj = be
	ak = bd
	goto i
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = G
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = F
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 12
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	k = bl
	goto k
l:
	bn = m.G0
	i = bn - 32
	m.G0 = i
	al = 0
	*(*int32)(unsafe.Add(a, uint32(i+28))) = al
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 5
	am = *(*int32)(unsafe.Add(a, uint32(i)+28))
	l = am
	c = i
	s = base.B2i32(am+1073741824 < al)
	goto m
o:
	J = 0
	bq = m.G1
	if bq == 2 {
		goto G
	}
	n = l
	ap = J
	aq = J
H:
	by = m.G1
	if by == 2 {
		goto I
	}
	ar = J
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	t = ap
	u = aq
L:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(ar == at) != 0 {
		goto M
	}
	e = t
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		E = l
		F = s
		G = 0
		goto a
	}
	ay = ax
	goto p
G:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	bw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	n = bv
	ap = bw
	aq = bx
	goto H
P:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = u
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	ax = 0
	goto d
I:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = bE
	goto J
K:
	as = n >> 31
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
	t = bG
	u = as ^ n - as
	goto L
M:
	L = 1
	m.StepsLeft = b - 1
	bI = Fn1604(m, t, L, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == L {
		goto P
	}
	e = bI
	goto N
O:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N&16384 != 0 {
		goto Q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = u
	av = N
	aw = 1
R:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aw
	if n < 0 {
		goto S
	}
T:
	ax = e
	goto d
Q:
	au = N&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = au
	aw = u
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = av & -8193
	goto T
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = az
	j = base.B2i32(az+1073741824 < 0)
	goto r
t:
	Q = 0
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	p = o
	aB = Q
	aC = Q
V:
	b7 = m.G1
	if b7 == 2 {
		goto W
	}
	aD = Q
X:
	ce = m.G1
	if ce == 0 {
		goto Y
	}
	v = aB
	w = aC
Z:
	cg = m.G1
	aF = 0
	if base.B2i32(cg == aF)|base.B2i32(aD == aF) != 0 {
		goto aa
	}
	f = v
ab:
	cj = m.G1
	if cj == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	cu = m.G1
	if cu == aK {
		E = o
		F = j
		G = aK
		goto a
	}
	aL = aJ
	goto u
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	p = b4
	aB = b5
	aC = b6
	goto V
ad:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aJ = 0
	goto e
W:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aD = cd
	goto X
Y:
	aE = p >> 31
	cf = *(*int32)(unsafe.Add(a, _consts[13]))
	v = cf
	w = aE ^ p - aE
	goto Z
aa:
	S = 1
	m.StepsLeft = b - 1
	ch = Fn1604(m, v, S, S)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == S {
		goto ad
	}
	f = ch
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T&16384 != 0 {
		goto ae
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = w
	aH = T
	aI = 1
af:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aI
	if p < 0 {
		goto ag
	}
ah:
	aJ = f
	goto e
ae:
	aG = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	aH = aG
	aI = w
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = aH & -8193
	goto ah
v:
	q = V
	aN = j
	goto w
x:
	aO = 1
	ab = q<<(uint(aO)%32) | aO
	goto A
y:
	W = 0
	cy = m.G1
	if cy == 2 {
		goto ai
	}
	r = q
	aP = W
	aQ = W
aj:
	cG = m.G1
	if cG == 2 {
		goto ak
	}
	aR = W
al:
	cN = m.G1
	if cN == 0 {
		goto am
	}
	x = aP
	y = aQ
an:
	cP = m.G1
	aT = 0
	if base.B2i32(cP == aT)|base.B2i32(aR == aT) != 0 {
		goto ao
	}
	g = x
ap:
	cS = m.G1
	if cS == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		E = q
		F = j
		G = 2
		goto a
	}
	aY = aX
	goto z
ai:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	cE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	r = cD
	aP = cE
	aQ = cF
	goto aj
ar:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	aX = 0
	goto f
ak:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aR = cM
	goto al
am:
	aS = r >> 31
	cO = *(*int32)(unsafe.Add(a, _consts[13]))
	x = cO
	y = aS ^ r - aS
	goto an
ao:
	Y = 1
	m.StepsLeft = b - 1
	cQ = Fn1604(m, x, Y, Y)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == Y {
		goto ar
	}
	g = cQ
	goto ap
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z&16384 != 0 {
		goto as
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	aV = Z
	aW = 1
at:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aW
	if r < 0 {
		goto au
	}
av:
	aX = g
	goto f
as:
	aU = Z&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	aV = aU
	aW = y
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(g))) = aV & -8193
	goto av
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	z = c + 8
	goto C
D:
	ac = 0
	c6 = m.G1
	if c6 == 2 {
		goto aw
	}
	h = 3
	B = z
	aZ = ac
	ad = ac
ax:
	df = m.G1
	if df == 2 {
		goto ay
	}
	ae = ac
az:
	dm = m.G1
	if dm == 0 {
		goto aA
	}
	C = aZ
aB:
	do = m.G1
	a0 = 0
	if base.B2i32(do == a0)|base.B2i32(ae == a0) != 0 {
		goto aC
	}
	d = C
aD:
	dr = m.G1
	if dr != 0 {
		goto aE
	}
	af = base.B2i32(h <= 0)
aF:
	ds = m.G1
	if ds == 0 {
		goto aG
	}
aH:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ae == 1) != 0 {
		goto aI
	}
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
b:
	dw = m.G1
	if dw == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dG = m.G1
	if dG == 1 {
		E = z
		F = j
		G = 3
		goto a
	}
	a6 = ag
	goto E
aw:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	de = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = db
	B = de
	aZ = dc
	ad = dd
	goto ax
g:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a5
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a4
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	ag = 0
	goto c
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ae = dl
	goto az
aA:
	dn = *(*int32)(unsafe.Add(a, _consts[12]))
	C = dn
	goto aB
aC:
	m.StepsLeft = b - 1
	dp = Fn1414(m, C, h)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a3 = C
		a4 = ad
		a5 = 0
		goto g
	}
	d = dp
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
	Fn1418(m, d, 0, h, B, d)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	du = m.G1
	if du == a1 {
		a3 = d
		a4 = af
		a5 = a1
		goto g
	}
	goto aJ
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2&-4161537 | h<<15
	ag = d
	goto c
aL:
	ag = d
	goto c
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return a6
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	Z = Fn4221(m, l, 32, 92)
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
func Fn797(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, b, j, N int32
	var O, s, t, an, ao, ap, aq, ar, as, at, k, au, P, Q, u, h int32
	var av, R, aw, ax, d, ay, v, az, S, l, aA, T, aB, aC, w, aD int32
	var aE, aF, x, y, z, aG, n, A, i, o, aH, U, aI, aJ, aK, aL int32
	var aM, p, aN, aO, aP, aQ, q, B, C, V, aR, aS, aT, aU, aV, aW int32
	var aX, W, aY, aZ, D, a0, X, a1, a2, Y, a3, a4, a5, a6, a7, a8 int32
	var a9, r, ba, bb, bc, Z, aa, bd, E, be, bf, bg, F, G, bh, ab int32
	var bi, bj, bk, bl, bm, bn, H, I, J, K, L, bo, bp, bq, br, bs int32
	var bt, f, bu, bv, bw int32
	_ = bi
	g = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	b = l0
	j = l1
	N = g
	O = g
	s = g
	t = g
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	k = g
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	u = N
	h = O
j:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(k == R) != 0 {
		goto k
	}
	d = j
l:
	ay = m.G1
	if ay != 0 {
		goto m
	}
	v = base.B2i32(d == 0)
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	n = d
	A = v
	i = s
	o = t
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	E = n
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	F = E
	G = A
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
a:
	bn = m.G1
	if bn == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ah
	j = am
	N = ai
	O = aj
	s = ak
	t = al
	goto f
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = c
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto h
i:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	u = P
	h = Q
	goto j
k:
	m.StepsLeft = c - 1
	aw = Fn885(m, b, j)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		H = j
		I = u
		J = s
		K = t
		L = 0
		goto b
	}
	d = aw
	goto l
m:
	v = u
	goto n
o:
	if v != 0 {
		goto a
	}
	S = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != aA {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(T != l)
	if T != l {
		x = aB
		y = S
		z = 0
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w + aF
	x = w
	y = aE
	z = aC
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	n = aG
	A = x
	i = y
	o = z
	goto p
z:
	x = l
	y = S
	z = 0
	goto c
q:
	U = 0
	aI = m.G1
	if aI == 2 {
		goto A
	}
	q = 16830370
	B = 21
	C = n
	V = U
B:
	aR = m.G1
	if aR == 2 {
		goto C
	}
	W = U
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	D = V
F:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(W == X) != 0 {
		goto G
	}
	Y = q
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = 1
	bd = m.G1
	if bd == aa {
		H = n
		I = A
		J = i
		K = o
		L = aa
		goto b
	}
	E = Z
	goto r
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aN
	B = aO
	C = aP
	V = aQ
	goto B
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	Z = 0
	goto d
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
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	D = aZ
	goto F
G:
	m.StepsLeft = c - 1
	a1 = Fn5881(m, D, q, B, C)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto J
	}
	Y = a1
	goto H
I:
	Z = Y
	goto d
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	bg = *(*int32)(unsafe.Add(a, _consts[15]))
	F = bg
	G = bf
	goto t
u:
	ab = 1
	m.StepsLeft = c - 1
	bi = Fn6978(m, G, F, ab, h)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == ab {
		H = F
		I = G
		J = i
		K = o
		L = 2
		goto b
	}
	goto v
w:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	bm = bl | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(bm)
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	goto a
x:
	m.G0 = h + 16
	goto y
}
func Fn1032(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = Fn4254(m, g)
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
	Fn5918(m, c)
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
	j = 17279996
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
	Fn2371(m, A, j)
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
	Fn2372(m, e, L)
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
	Fn2455(m, n)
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
	bF = *(*int32)(unsafe.Add(a, _consts[16]))
	E = bF
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16834645, 0)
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
	bZ = Fn2444(m, F, O)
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
	Fn2474(m, Q)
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
func Fn1089(m *base.Module, l0 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	t = a8
	K = a9
	L = ba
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
	g = 17280060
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
	Fn2371(m, x, g)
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
	Fn2372(m, d, P)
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
	ck = Fn1919(m, D)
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
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	if cn <= aH {
		T = 0
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(aH<<4)+uint32(_consts[18])))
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
	cQ = Fn5954(m, F, V, W, aM)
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
	dl = *(*int32)(unsafe.Add(a, _consts[13]))
	G = dl
	H = aU ^ o - aU
	goto aI
aJ:
	aa = 1
	m.StepsLeft = b - 1
	dn = Fn1604(m, G, aa, aa)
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
	dD = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = dD
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16794769, 0)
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
func Fn1112(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aR, aS, aT, aU, aV, n, aW, aX, aY, aZ, o, P, Q, af, a0 int32
	var f, a1, a2, a3, a4, a5, a6, a7, i, a8, ag, p, a9, ba, bb, bc int32
	var bd, q, be, bf, bg, bh, d, g, j, ah, bi, bj, bk, bl, bm, bn int32
	var bo, R, bp, h, bq, br, ai, aj, ak, r, s, bs, S, al, bt, am int32
	var bu, bv, bw, an, bx, ao, t, u, by, bz, T, bA, ap, bB, bC, aq int32
	var ar, as, at, bD, bE, bF, bG, bH, bI, v, bJ, bK, bL, au, bM, c int32
	var bN, av, w, e, bO, bP, x, bQ, bR, aw, bS, bT, bU, ax, bV, bW int32
	var y, z, U, ay, az, bX, bY, aA, k, A, bZ, V, b0, b1, b2, b3 int32
	var b4, B, b5, b6, b7, b8, C, W, aB, aC, b9, ca, cb, cc, cd, ce int32
	var cf, aD, cg, ch, ci, X, Y, cj, aE, ck, cl, aF, cm, cn, co, cp int32
	var cq, cr, cs, D, ct, cu, cv, aG, aH, cw, E, cx, cy, F, cz, cA int32
	var cB, cC, cD, cE, aI, cF, cG, Z, G, cH, cI, cJ, cK, cL, cM, cN int32
	var aa, cO, aJ, cP, cQ, ab, cR, cS, aK, cT, aL, aM, cU, cV, cW, cX int32
	var cY, cZ, aN, c0, c1, c2, c3, ac, ad, H, c4, aO, aP, aQ, c5, c6 int32
	var ae, c7, c8, c9, I, J, K, L, N, da, db, dc, dd, de, df, O int32
	var dg, dh, di int32
	_ = cS
	l = 0
	aR = m.G1
	if aR == 2 {
		goto i
	}
	o = l0
	P = l
	Q = l
	af = l
j:
	a0 = m.G1
	if a0 != 0 {
		goto k
	}
	f = 2
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	i = l
n:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(i == ag) != 0 {
		goto o
	}
	c = o
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	w = P
	e = Q
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	x = w
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	k = x
	A = f
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	E = A
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	F = c
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	ac = F
	ad = k
	H = E
c:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	aO = ac
	aP = ad
	aQ = H
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	ae = aO
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = N
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(O))) = I
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = aW
	P = aX
	Q = aY
	af = aZ
	goto j
k:
	f = af
	goto l
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto n
o:
	p = 0
	a9 = m.G1
	if a9 == 2 {
		goto J
	}
	d = o
	g = 17280060
	j = p
	ah = p
K:
	bi = m.G1
	if bi == 2 {
		goto L
	}
	R = p
M:
	bp = m.G1
	if bp != 0 {
		goto N
	}
	h = base.B2i32(d == 0)
O:
	bq = m.G1
	if bq == 0 {
		goto P
	}
	ak = p
	r = j
	s = h
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
S:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(R == am) != 0 {
		goto T
	}
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
W:
	bw = m.G1
	if bw == 0 {
		goto X
	}
	t = r
	u = s
b:
	by = m.G1
	if by == 0 {
		goto Y
	}
	T = g
Z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(R == 1) != 0 {
		goto aa
	}
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		I = o
		J = P
		K = f
		L = Q
		N = 0
		goto a
	}
	c = au
	goto p
J:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = be
	g = bf
	j = bh
	ah = bg
	goto K
e:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = at
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	au = 0
	goto d
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	R = bo
	goto M
N:
	h = ah
	goto O
P:
	if h != 0 {
		t = j
		u = h
		goto b
	}
	if d&3 != 0 {
		t = j
		u = h
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br&31 != 12 {
		t = j
		u = h
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aj = ai & -2
	ak = aj
	r = ai
	s = aj
	goto Q
R:
	S = ak
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == S {
		goto W
	}
	al = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if al != 0 {
		S = al
		goto ad
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2371(m, s, g)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aq = g
		ar = r
		as = s
		at = 0
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	an = d + 20
	if r&1 != 0 {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bx
af:
	au = ao
	goto d
ae:
	ao = an
	goto af
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	T = bz
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2372(m, d, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bB = m.G1
	if bB == ap {
		aq = T
		ar = t
		as = u
		at = ap
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = base.B2i32(av == 2)
	e = av
	goto r
s:
	if w != 0 {
		aO = c
		aP = w
		aQ = f
		goto D
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	x = base.B2i32(bP&1 == 0)
	goto t
u:
	if x != 0 {
		ac = c
		ad = x
		H = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if bS == 1 {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	y = aw + ax
	z = bW + ax
ah:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U < y {
		ac = c
		ad = z
		H = f
		goto c
	}
	ay = e + 16
	if z < U {
		goto ai
	}
	az = U
aj:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bX&32 != 0 {
		goto ak
	}
	aA = ay
al:
	k = az - y
	A = aA + y
	goto v
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	y = aw
	z = bU
	goto ah
ai:
	az = z
	goto aj
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bY
	goto al
w:
	V = 0
	b0 = m.G1
	if b0 == 2 {
		goto am
	}
	C = A
	W = k
	aB = V
	aC = V
an:
	b9 = m.G1
	if b9 == 2 {
		goto ao
	}
	aD = V
ap:
	cg = m.G1
	if cg == 0 {
		goto aq
	}
	X = aB
	Y = aC
ar:
	cj = m.G1
	aE = 0
	if base.B2i32(cj == aE)|base.B2i32(aD == aE) != 0 {
		goto as
	}
	aF = C
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = 1
	cw = m.G1
	if cw == aH {
		I = c
		J = k
		K = A
		L = e
		N = aH
		goto a
	}
	E = aG
	goto x
am:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = b5
	W = b6
	aB = b8
	aC = b7
	goto an
av:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = X
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aG = 0
	goto f
ao:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aD = cf
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, _consts[19]))
	ci = *(*int32)(unsafe.Add(a, _consts[14]))
	X = ci
	Y = ch
	goto ar
as:
	m.StepsLeft = b - 1
	ck = Fn5881(m, X, C, W, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto av
	}
	aF = ck
	goto at
au:
	aG = aF
	goto f
y:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = cy
	goto z
A:
	cA = m.G1
	if cA == 2 {
		goto aw
	}
	Z = E
	G = F
ax:
	cH = m.G1
	if cH == 2 {
		goto ay
	}
	aa = 0
az:
	cO = m.G1
	aJ = 0
	if base.B2i32(cO == aJ)|base.B2i32(aa == aJ) != 0 {
		goto aA
	}
	ab = G
aB:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(aa == 1) != 0 {
		goto aC
	}
g:
	c3 = m.G1
	if c3 == 1 {
		I = F
		J = k
		K = E
		L = e
		N = 2
		goto a
	}
	goto B
aw:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)))
	cG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Z = cF
	G = cG
	goto ax
h:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aM
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Z
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	goto g
ay:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aa = cN
	goto az
aA:
	m.StepsLeft = b - 1
	cP = Fn1919(m, G)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aL = G
		aM = 0
		goto h
	}
	ab = cP
	goto aB
aC:
	m.StepsLeft = b - 1
	cS = Fn1948(m, Z, ab)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cT = m.G1
	if cT == aK {
		aL = ab
		aM = aK
		goto h
	}
	goto g
C:
	m.StepsLeft = b
	return H
E:
	c6 = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = c6
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		I = ae
		J = aP
		K = aQ
		L = e
		N = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 17280060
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
	Fn2371(m, E, i)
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
	Fn2372(m, d, R)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	S = b2
	goto aq
ar:
	m.StepsLeft = b - 1
	b4 = Fn1414(m, S, I)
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
	cl = Fn1114(m, A, J)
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
	co = Fn1428(m, l, K)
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
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = ct
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16794769, 0)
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
func Fn1130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	bq = *(*int32)(unsafe.Add(a, _consts[14]))
	R = bq
	S = bp
	goto J
K:
	m.StepsLeft = b - 1
	bs = Fn5881(m, R, y, Q, S)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[13]))
	A = b1
	B = as ^ s - as
	goto V
W:
	W = 1
	m.StepsLeft = b - 1
	b3 = Fn1604(m, A, W, W)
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
	ci = Fn1114(m, q, C)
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
	co = Fn3127(m, ac, n, ab)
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
func Fn1236(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, K, L, N, O, P, f, Q, R, S, T, U, b, g, k, z int32
	var s, V, W, X, Y, Z, aa, ab, l, ac, e, A, ad, ae, B, C int32
	var D, E, af, ag, n, h, ah, F, G, ai, aj, d, ak, H, o, al int32
	var am, I, an, p, ao, ap, aq, t, q, ar, as, at, J, i, au, u int32
	var v, w, x, y, av, aw, ax, ay, az, aA, j, aB, aC, aD int32
	r = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	b = l0
	g = l1
	k = 16921337
	z = r
	s = 56
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = r
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	e = z
	A = r
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	n = k
	h = s
j:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(l == F) != 0 {
		goto k
	}
	d = n
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	o = e
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	p = h
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	t = g
	q = o
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	J = q
v:
	i = J
a:
	au = m.G1
	if au == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = Q
	g = R
	k = S
	z = U
	s = T
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = y
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = c
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = ab
	goto f
g:
	e = -6
	A = base.B2i32(k == 0)
	goto h
i:
	if A != 0 {
		i = e
		goto a
	}
	if s != 56 {
		i = e
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae != 49 {
		i = e
		goto a
	}
	if b == 0 {
		goto x
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == B {
		goto y
	}
	E = C
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		goto A
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = E
	h = ag
	goto j
x:
	m.StepsLeft = c
	return -2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = 812
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = D
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 813
	goto B
k:
	G = 1
	m.StepsLeft = c - 1
	ai = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, h, G, 7120)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == G {
		u = g
		v = n
		w = e
		x = h
		y = 0
		goto b
	}
	d = ai
	goto l
m:
	if d != 0 {
		H = 0
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = H
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16180
		o = H
		goto n
	}
	m.StepsLeft = c
	return -4
o:
	m.StepsLeft = c - 1
	am = Fn1235(m, b, g)
	a = m.M
	c = m.StepsLeft
	I = 1
	an = m.G1
	if an == I {
		u = g
		v = d
		w = o
		x = h
		y = I
		goto b
	}
	p = am
	goto p
q:
	if p == 0 {
		i = o
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = aq
	q = ap
	goto r
s:
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, t, d)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = t
		v = d
		w = q
		x = p
		y = 2
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	J = p
	goto v
w:
	m.StepsLeft = c
	return i
}
func Fn1268(m *base.Module, l0 int32) int32 {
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
	if v == 17887224 {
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
	Fn2371(m, e, 17887224)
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
	Fn1342(m, s)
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
	Fn2372(m, h, 16834528)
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
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	t = at
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, t, 16780507, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[21]))
	y = ay
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16798448, 0)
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
func Fn1331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bs, bt, bu, bv, bw, G, bx, by, bz, bA, f, aC, H, af, bB int32
	var bC, bD, bE, bF, bG, bH, e, bI, bJ, aD, ag, aE, bK, bL, I, bM int32
	var s, bN, aF, J, bO, bP, bQ, bR, bS, ah, bT, bU, bV, c, t, aG int32
	var bW, bX, bY, bZ, b0, b1, b2, u, b3, g, b4, b5, aH, aI, aJ, h int32
	var i, b6, ai, aK, b7, aL, b8, b9, ca, aM, cb, v, aN, w, x, cc int32
	var aO, cd, ce, aP, aj, ak, cf, cg, K, ch, ci, cj, aQ, aR, aS, ck int32
	var cl, al, cm, cn, co, L, N, O, P, cp, cq, cr, cs, ct, cu, am int32
	var cv, cw, cx, aT, cy, Q, cz, an, cA, cB, R, cC, cD, aU, aV, S int32
	var cE, aW, aX, cF, cG, aY, cH, aZ, T, U, cI, cJ, cK, a0, cL, y int32
	var cM, V, cN, cO, cP, cQ, cR, ao, cS, cT, cU, d, z, a1, cV, cW int32
	var cX, cY, cZ, c0, c1, A, c2, j, c3, c4, a2, a3, a4, k, l, c5 int32
	var ap, a5, c6, a6, c7, c8, c9, a7, da, B, a8, C, D, db, a9, dc int32
	var dd, ba, aq, ar, de, df, W, dg, dh, di, bb, bc, bd, dj, dk, as int32
	var dl, dm, dn, X, Y, Z, aa, do, dp, dq, dr, ds, dt, at, du, dv int32
	var dw, be, dx, ab, dy, bf, dz, dA, ac, dB, au, bg, dC, bh, bi, dD int32
	var dE, av, bj, dF, bk, dG, dH, bl, dI, aw, dJ, E, dK, dL, dM, dN int32
	var dO, n, dP, dQ, dR, dS, dT, dU, ad, ax, ay, az, aA, bm, dV, dW int32
	var dX, dY, dZ, d0, d1, bn, d2, d3, aB, d4, bo, d5, d6, bp, d7, d8 int32
	var d9, ea, eb, ec, ed, o, ee, ef, eg, bq, eh, br, ei, p, q, r int32
	var ej, ek, el, em, en, eo, ae, ep, eq, er int32
	F = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	f = l0
	aC = F
	H = F
	af = F
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	e = F
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	I = aC
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	s = I
p:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(e == aF) != 0 {
		goto q
	}
	Q = H
r:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	R = Q
t:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto u
	}
	aU = base.B2i32(R == 2)
v:
	if base.B2i32(cC == 0)&aU == 0 {
		goto w
	}
	au = s
	bg = R
x:
	dC = m.G1
	if dC == 0 {
		goto y
	}
	bh = au
	bi = bg
z:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	aw = bh
B:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 5) != 0 {
		goto C
	}
	br = f
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	by = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f = bx
	aC = by
	H = bA
	af = bz
	goto j
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = r
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = f
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto l
m:
	bJ = m.G0
	aD = 16
	ag = bJ - aD
	m.G0 = ag
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aE
	bK = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bL = Fn6941(m, bK)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aD
	I = base.B2i32(base.B2i32(bL != 0) == 0)
	goto n
o:
	if I != 0 {
		bh = I
		bi = H
		goto z
	}
	s = 2
	goto p
q:
	J = 0
	bO = m.G1
	if bO == 2 {
		goto F
	}
	c = f
	t = J
	aG = J
G:
	bW = m.G1
	if bW == 2 {
		goto H
	}
	u = J
I:
	b3 = m.G1
	if b3 != 0 {
		goto J
	}
	g = base.B2i32(c == 0)
K:
	b4 = m.G1
	if b4 == 0 {
		goto L
	}
	aJ = J
	h = t
	i = g
M:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
O:
	b7 = m.G1
	aL = 0
	if base.B2i32(b7 == aL)|base.B2i32(u == aL) != 0 {
		goto P
	}
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	w = h
	x = i
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(u == 1) != 0 {
		goto U
	}
V:
	ce = m.G1
	if ce == 0 {
		goto W
	}
	aP = c
	aj = w
	ak = x
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	K = aP
Z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 2) != 0 {
		goto aa
	}
ab:
	cj = m.G1
	if cj == 0 {
		goto ac
	}
	aQ = K
	aR = aj
	aS = ak
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	al = aQ
af:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(u == 3) != 0 {
		goto ag
	}
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		p = s
		q = H
		r = 0
		goto a
	}
	Q = aT
	goto r
F:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ah)))
	bU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = bT
	t = bV
	aG = bU
	goto G
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = P
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = L
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = N
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aT = 0
	goto f
H:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	u = b2
	goto I
J:
	g = aG
	goto K
L:
	if g != 0 {
		w = t
		x = g
		goto d
	}
	if c&3 != 0 {
		w = t
		x = g
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&31 != 12 {
		w = t
		x = g
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = aH & -2
	aJ = aI
	h = aH
	i = aI
	goto M
N:
	ai = aJ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 17887312 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aK != 0 {
		ai = aK
		goto aj
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn2371(m, i, 17887312)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		L = c
		N = h
		O = i
		P = 0
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aM = c + 20
	if h&1 == 0 {
		goto ak
	}
	v = aM
al:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN&1 == 0 {
		aP = v
		aj = h
		ak = i
		goto X
	}
	if aN&64 != 0 {
		aQ = v
		aR = h
		aS = i
		goto ad
	}
	aT = v
	goto f
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = cb
	goto al
U:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16861593)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cd = m.G1
	if cd == aO {
		L = c
		N = w
		O = x
		P = aO
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cg = *(*int32)(unsafe.Add(a, _consts[23]))
	K = cg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		L = K
		N = aj
		O = ak
		P = 2
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	al = cl
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		L = al
		N = aR
		O = aS
		P = 3
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = 1
	m.StepsLeft = b - 1
	cA = Fn1372(m, Q, an, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == an {
		p = s
		q = Q
		r = an
		goto a
	}
	R = cA
	goto t
u:
	aU = af
	goto v
w:
	aV = s
	S = R
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto an
	}
	T = aV
	U = S
ao:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 2) != 0 {
		goto ap
	}
	a0 = T
aq:
	cL = m.G1
	if cL != 0 {
		goto ar
	}
	y = 2
as:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 3) != 0 {
		goto at
	}
	ab = U
au:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 4) != 0 {
		goto av
	}
	ac = ab
aw:
	dB = m.G1
	if base.B2i32(dB == 0)&base.B2i32(ac != 2) != 0 {
		aV = y
		S = ac
		goto am
	}
	au = y
	bg = ac
	goto x
an:
	aW = S + 16
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	cF = base.B2i32(aX&32 == 0)
	if aX&32 == 0 {
		goto ax
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = cG
ay:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = 1
	T = cH<<(uint(aZ)%32) | aZ
	U = cF
	goto ao
ax:
	aY = aW
	goto ay
ap:
	m.StepsLeft = b - 1
	cJ = Fn7129(m, T)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		p = T
		q = U
		r = 2
		goto a
	}
	a0 = cJ
	goto aq
ar:
	y = a0
	goto as
at:
	V = 0
	cN = m.G1
	if cN == 2 {
		goto az
	}
	d = f
	z = V
	a1 = V
aA:
	cV = m.G1
	if cV == 2 {
		goto aB
	}
	A = V
aC:
	c2 = m.G1
	if c2 != 0 {
		goto aD
	}
	j = base.B2i32(d == 0)
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	a4 = V
	k = z
	l = j
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
aI:
	c6 = m.G1
	a6 = 0
	if base.B2i32(c6 == a6)|base.B2i32(A == a6) != 0 {
		goto aJ
	}
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	C = k
	D = l
e:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(A == 1) != 0 {
		goto aO
	}
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
	ba = d
	aq = C
	ar = D
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	W = ba
aT:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(A == 2) != 0 {
		goto aU
	}
aV:
	di = m.G1
	if di == 0 {
		goto aW
	}
	bb = W
	bc = aq
	bd = ar
aX:
	dj = m.G1
	if dj == 0 {
		goto aY
	}
	as = bb
aZ:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(A == 3) != 0 {
		goto a0
	}
a1:
	dn = m.G1
	if dn == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		p = y
		q = U
		r = 3
		goto a
	}
	ab = be
	goto au
az:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = cS
	z = cU
	a1 = cT
	goto aA
c:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aa
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(at))) = X
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = Y
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	be = 0
	goto g
aB:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	A = c1
	goto aC
aD:
	j = a1
	goto aE
aF:
	if j != 0 {
		C = z
		D = j
		goto e
	}
	if d&3 != 0 {
		C = z
		D = j
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c4&31 != 12 {
		C = z
		D = j
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = a2 & -2
	a4 = a3
	k = a2
	l = a3
	goto aG
aH:
	ap = a4
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17887312 {
		goto aM
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if a5 != 0 {
		ap = a5
		goto a3
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2371(m, l, 17887312)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		X = d
		Y = k
		Z = l
		aa = 0
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	a7 = d + 20
	if k&1 == 0 {
		goto a4
	}
	B = a7
a5:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a8&1 == 0 {
		ba = B
		aq = k
		ar = l
		goto aR
	}
	if a8&64 != 0 {
		bb = B
		bc = k
		bd = l
		goto aX
	}
	be = B
	goto g
a4:
	da = *(*int32)(unsafe.Add(a, uint32(a7)))
	B = da
	goto a5
aO:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16861593)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dc = m.G1
	if dc == a9 {
		X = d
		Y = C
		Z = D
		aa = a9
		goto c
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	df = *(*int32)(unsafe.Add(a, _consts[23]))
	W = df
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		X = W
		Y = aq
		Z = ar
		aa = 2
		goto c
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dk = *(*int32)(unsafe.Add(a, _consts[21]))
	as = dk
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		X = as
		Y = bc
		Z = bd
		aa = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bf = 1
	m.StepsLeft = b - 1
	dz = Fn1372(m, ab, bf, 2)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bf {
		p = y
		q = ab
		r = 4
		goto a
	}
	ac = dz
	goto aw
y:
	m.StepsLeft = b
	return au
A:
	dE = m.G0
	av = dE - 16
	m.G0 = av
	bj = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dF = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	bk = Fn6958(m, dF)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto a6
	}
	bl = 0
a7:
	m.G0 = av + 16
	m.StepsLeft = b - 1
	dI = Fn6298(m, bl)
	a = m.M
	b = m.StepsLeft
	aw = dI
	goto B
a6:
	dG = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+32)))
	bl = dH
	goto a7
C:
	E = 0
	dK = m.G1
	if dK == 2 {
		goto a8
	}
	ad = f
	ax = aw
	ay = E
	az = E
	aA = E
	bm = E
a9:
	dV = m.G1
	if dV == 2 {
		goto ba
	}
	bn = E
bb:
	d2 = m.G1
	if d2 == 0 {
		goto bc
	}
	aB = bm
bd:
	d4 = m.G1
	bo = 0
	if base.B2i32(d4 == bo)|base.B2i32(bn == bo) != 0 {
		goto be
	}
	bp = ad
bf:
	d7 = m.G1
	if d7 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		p = aw
		q = bi
		r = 5
		goto a
	}
	br = bq
	goto D
a8:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ad = dP
	ax = dQ
	ay = dR
	az = dS
	aA = dT
	bm = dU
	goto a9
bh:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aB
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 24
	bq = 0
	goto h
ba:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bn = d1
	goto bb
bc:
	m.StepsLeft = b - 1
	d3 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	aB = d3
	goto bd
be:
	m.StepsLeft = b - 1
	d5 = Fn2194(m, ad, ax, ay, az, aA, aB)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto bh
	}
	bp = d5
	goto bf
bg:
	bq = bp
	goto h
E:
	m.StepsLeft = b
	return br
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, j, f, k, v int32
	var w, aL, aM, aN, aO, aP, aQ, aR, l, aS, W, x, aT, aU, aV, aW int32
	var aX, g, aY, aZ, a0, a1, a2, y, z, n, X, Y, a3, a4, a5, a6 int32
	var a7, a8, a9, Z, ba, bb, A, aa, bc, bd, be, B, C, bf, ab, bg int32
	var bh, ac, bi, bj, bk, bl, bm, bn, bo, h, bp, bq, br, ad, bs, d int32
	var bt, ae, bu, af, bv, o, b, D, bw, E, bx, by, bz, bA, bB, ag int32
	var bC, bD, ah, F, bE, bF, bG, bH, bI, bJ, bK, ai, bL, bM, G, bN int32
	var aj, bO, bP, p, bQ, ak, bR, bS, H, I, bT, bU, bV, bW, bX, bY int32
	var al, bZ, b0, b1, am, an, b2, J, b3, b4, ao, ap, b5, K, b6, b7 int32
	var b8, b9, ca, aq, cb, cc, ar, as, cd, ce, cf, cg, ch, ci, cj, at int32
	var ck, cl, q, cm, L, au, cn, co, N, O, r, cp, av, cq, cr, P int32
	var cs, aw, ct, cu, ax, s, cv, cw, cx, cy, cz, cA, cB, ay, cC, cD int32
	var cE, Q, cF, az, cG, R, S, T, U, V, cH, cI, cJ, cK, cL, cM int32
	var i, cN, cO, cP int32
	var aA, t int64
	u = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	j = l0
	f = l1
	k = l2
	v = u
	w = u
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	l = u
i:
	aS = m.G1
	W = 0
	if base.B2i32(aS == W)|base.B2i32(l == W) != 0 {
		goto j
	}
	d = v
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	b = j
	D = w
m:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	J = D
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	ap = f
q:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(l == 2) != 0 {
		goto r
	}
	az = k
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aG
	f = aK
	k = aH
	v = aI
	w = aJ
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = V
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = c
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto i
j:
	x = 0
	aT = m.G1
	if aT == 2 {
		goto u
	}
	y = j
	z = 152
	n = 17887312
	X = x
	Y = x
v:
	a3 = m.G1
	if a3 == 2 {
		goto w
	}
	Z = x
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	B = X
	C = Y
z:
	bf = m.G1
	ab = 0
	if base.B2i32(bf == ab)|base.B2i32(Z == ab) != 0 {
		goto A
	}
	ac = n
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		R = j
		S = f
		T = v
		U = w
		V = 0
		goto a
	}
	d = ad
	goto k
u:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	y = aY
	z = aZ
	n = a0
	X = a2
	Y = a1
	goto v
D:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	ad = 0
	goto d
w:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Z = a9
	goto x
y:
	bb = m.G0
	A = bb - 16
	m.G0 = A
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	bc = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+328)))
	B = be
	C = A
	goto z
A:
	m.StepsLeft = c - 1
	bg = Fn2826(m, B, y, z, n)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto D
	}
	ac = bg
	goto B
C:
	m.G0 = C + 16
	ad = ac
	goto d
l:
	ae = d + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	af = bu & 1
	if af == 0 {
		goto E
	}
	o = ae
F:
	aA = 8589934592
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	b = o
	D = af
	goto m
E:
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = bv
	goto F
n:
	E = 0
	bx = m.G1
	if bx == 2 {
		goto G
	}
	ah = E
	F = E
H:
	bE = m.G1
	if bE == 2 {
		goto I
	}
	ai = E
J:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	G = ah
L:
	bN = m.G1
	aj = 0
	if base.B2i32(bN == aj)|base.B2i32(ai == aj) != 0 {
		goto M
	}
	p = F
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b2 = m.G1
	if b2 == an {
		R = b
		S = f
		T = d
		U = D
		V = an
		goto a
	}
	J = am
	goto o
G:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bC
	F = bD
	goto H
P:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = F
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	am = 0
	goto e
I:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ai = bK
	goto J
K:
	bM = *(*int32)(unsafe.Add(a, _consts[24]))
	G = bM
	goto L
M:
	m.StepsLeft = c - 1
	bO = Fn2825(m, G, 24, 18007488)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto P
	}
	p = bO
	goto N
O:
	ak = p + 20
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if bR&1 == 0 {
		goto Q
	}
	H = ak
R:
	I = H + 16
	*(*int32)(unsafe.Add(a, uint32(H+20))) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = I
	am = p
	goto e
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(ak)))
	H = bS
	goto R
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 908
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 909
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4 | 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = ao
	goto q
r:
	K = 0
	b6 = m.G1
	if b6 == 2 {
		goto S
	}
	ar = K
	as = K
T:
	cd = m.G1
	if cd == 2 {
		goto U
	}
	at = K
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	q = as
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	O = ar
	r = q
Z:
	cp = m.G1
	av = 0
	if base.B2i32(cp == av)|base.B2i32(at == av) != 0 {
		goto aa
	}
	P = O
ab:
	cs = m.G1
	if cs == 0 {
		goto ac
	}
	ax = r
ad:
	s = ax
b:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = m.G1
	if cF == 1 {
		R = b
		S = ap
		T = d
		U = J
		V = 2
		goto a
	}
	az = Q
	goto s
S:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	cc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = cc
	as = cb
	goto T
af:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = r
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = O
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	Q = 0
	goto c
U:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	at = cj
	goto V
W:
	cl = *(*int32)(unsafe.Add(a, _consts[25]))
	q = cl
	goto X
Y:
	if q != 0 {
		s = q
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(0 <= L) {
		O = L
		r = 0
		goto Z
	}
	au = L & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	if au < cn {
		goto ag
	}
	N = 0
ah:
	*(*int32)(unsafe.Add(a, _consts[25])) = N
	Q = N
	goto c
ag:
	co = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[18])))
	N = co
	goto ah
aa:
	m.StepsLeft = c - 1
	cq = Fn1965(m)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto af
	}
	P = cq
	goto ab
ac:
	if P < 0 {
		s = r
		goto b
	}
	aw = P & 16777215
	ct = *(*int32)(unsafe.Add(a, _consts[17]))
	if ct <= aw {
		s = 0
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[18])))
	ax = cu
	goto ad
ae:
	Q = s
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	m.StepsLeft = c
	return d
}
func Fn1371(m *base.Module, l0 int32, l1 int32) {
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
	a7 = Fn1399(m, c, 8, w)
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
	bG = Fn5882(m, C, j)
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
	Fn5915(m, D, j)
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
	bP = Fn5975(m, F, k, ab)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[27]))
	H = b6
	goto v
w:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	I = c
	J = H
	K = 16872958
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
	co = Fn2375(m, J, K)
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
	cs = *(*int32)(unsafe.Add(a, _consts[28]))
	r = cs
	goto ay
az:
	m.StepsLeft = b - 1
	cu = Fn5943(m, q)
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
	cx = Fn6853(m, l, r, N)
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
	Fn2474(m, l)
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
	cO = *(*int32)(unsafe.Add(a, _consts[29]))
	S = cO
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16814689, 0)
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
	cT = *(*int32)(unsafe.Add(a, _consts[30]))
	am = cT
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16814576, 0)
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
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ac, ad, ae, af, ag, g, ah, ai, aj, ak, al, c, e, w, F int32
	var G, am, an, ao, ap, aq, ar, as, h, at, au, H, x, i, av, l int32
	var aw, y, I, z, ax, J, K, ay, az, A, aA, n, L, N, O, P int32
	var B, j, aB, o, aC, Q, aD, aE, aF, aG, aH, aI, aJ, d, aK, aL int32
	var aM, aN, aO, aP, aQ, R, aR, S, aS, aT, aU, T, aV, aW, U, V int32
	var aX, aY, aZ, a0, a1, a2, W, a3, a4, a5, a6, a7, X, Y, a8, p int32
	var a9, ba, Z, f, q, C, bb, bc, aa, bd, be, bf, ab, D, bg, bh int32
	var E, bi, bj, bk, bl, r, s, t, u, bm, bn, bo, bp, bq, br, k int32
	var bs, bt, bu int32
	v = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	c = l0
	e = l1
	w = l2
	F = v
	G = v
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	h = v
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	x = F
	i = G
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	l = x
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	z = l
n:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(h == J) != 0 {
		goto o
	}
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	A = z
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	N = c
	O = e
t:
	P = N
	B = O
	j = A
u:
	aB = m.G1
	if aB == 0 {
		goto v
	}
	o = P
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	p = B
y:
	a9 = m.G1
	if a9 == 0 {
		goto z
	}
	Z = p
A:
	f = o
	q = Z
	C = j
B:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto C
	}
	aa = base.B2i32(f&1 == 0)
D:
	if bb|aa != 0 {
		goto E
	}
	D = f >> 1
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	E = D
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
a:
	bl = m.G1
	if bl == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ah
	e = al
	w = ai
	F = aj
	G = ak
	goto f
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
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
	h = as
	goto h
i:
	au = m.G0
	H = au - 16
	m.G0 = H
	x = base.B2i32(c == 0)
	i = H
	goto j
k:
	if x != 0 {
		goto a
	}
	l = base.B2i32(c <= 0)
	goto l
m:
	if l != 0 {
		I = l
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	switch c - 1 {
	case 0:
		P = c
		B = e
		j = y
		goto u
	case 1:
		A = y
		goto r
	default:
		I = y
	}
N:
	z = I
	goto n
o:
	K = 1
	m.StepsLeft = b - 1
	Fn6954(m, c, K, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == K {
		r = c
		s = e
		t = z
		u = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = base.B2i32(n != 2)
	if n != 2 {
		f = n
		q = L
		C = A
		goto B
	}
	N = n
	O = L
	goto t
v:
	if j == 2 {
		goto a
	}
	o = j
	goto w
x:
	Q = 0
	aD = m.G1
	if aD == 2 {
		goto O
	}
	d = o
P:
	aK = m.G1
	if aK == 2 {
		goto Q
	}
	R = Q
R:
	aR = m.G1
	if aR != 0 {
		goto S
	}
	S = base.B2i32(d == 0)
T:
	aS = m.G1
	if aS == 0 {
		goto U
	}
V:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(R == T) != 0 {
		goto W
	}
	U = d
X:
	V = U
Y:
	aX = m.G1
	if aX == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	a8 = m.G1
	if a8 == Y {
		r = o
		s = B
		t = j
		u = Y
		goto b
	}
	p = X
	goto y
O:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = aJ
	goto P
aa:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + W
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = d
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + W
	X = 0
	goto c
Q:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aQ
	goto R
S:
	S = Q
	goto T
U:
	if S != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 == 5 {
		V = d
		goto Y
	}
d:
	goto V
W:
	m.StepsLeft = b - 1
	aV = Fn4449(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto aa
	}
	U = aV
	goto X
Z:
	X = V
	goto c
z:
	ba = base.B2i32(p != 2)
	if p != 2 {
		goto a
	}
	Z = ba
	goto A
C:
	aa = q
	goto D
E:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
	ab = f
ac:
	D = ab
	goto F
ab:
	m.StepsLeft = b - 1
	be = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		r = f
		s = q
		t = C
		u = 2
		goto b
	}
	ab = be
	goto ac
G:
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	E = bh
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16806376, i)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		r = E
		s = q
		t = C
		u = 3
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = i + 16
	goto M
}
func Fn1512(m *base.Module, l0 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = S
	aP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aQ = Fn6941(m, aP)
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
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	aT = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn6958(m, aT)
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
	aW = Fn6298(m, k)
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
	D = 949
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
	bh = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	E = bh
	goto J
K:
	m.StepsLeft = b - 1
	bj = Fn2194(m, o, A, B, C, D, E)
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
	bE = Fn7129(m, N)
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
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, aQ, aR, L, g int32
	var N, af, n, o, p, aS, aT, aU, aV, aW, aX, aY, h, aZ, a0, q int32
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
	N = l2
	af = l
	n = l
	o = 1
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
	B = n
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
	N = aN
	af = aO
	n = aP
	o = aM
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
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
		I = n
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
	bk = Fn4447(m, e, 5, 16845851, 3377)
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
		I = n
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
	bT = Fn1919(m, u)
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
		bZ = *(*int32)(unsafe.Add(a, _consts[31]))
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
	x = Fn1926(m, j)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if bX != 1 {
		z = x
		goto f
	}
	m.StepsLeft = b - 1
	bY = Fn1916(m, x)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		z = x
		goto f
	}
	goto ap
ag:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16795006, 0)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[32]))
	T = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16808549, i)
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
	if o != 0 {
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
	co = Fn1633(m, B, A, C, 0, g, 7)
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
	Z = base.B2i32(o == 0)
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
	cL = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = cL
	ae = ac
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16957545, ae)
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
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aF, aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, d, x, G, Z int32
	var H, aP, aQ, aR, aS, aT, aU, aV, I, aW, aX, aa, k, aY, ab, aZ int32
	var a0, a1, a2, a3, a4, a5, e, a6, a7, a8, a9, ba, bb, bc, ac, bd int32
	var ad, ae, be, bf, bg, af, J, bh, bi, bj, bk, bl, K, bm, bn, bo int32
	var y, z, p, bp, bq, br, bs, bt, bu, bv, f, bw, ag, L, bx, by int32
	var A, bz, bA, ah, bB, c, bC, bD, q, bE, ai, bF, bG, bH, aj, l int32
	var bI, bJ, N, bK, ak, al, B, bL, bM, bN, C, bO, r, O, bP, bQ int32
	var bR, s, bS, bT, P, bU, bV, bW, Q, bX, am, an, ao, bY, bZ, b0 int32
	var ap, D, b1, g, h, i, j, b2, b3, b4, b5, b6, b7, R, b8, b9 int32
	var ca, aq, cb, S, cc, n, cd, ar, t, E, ce, as, T, cf, at, au int32
	var cg, ch, ci, cj, ck, av, cl, cm, cn, co, cp, U, cq, V, cr, cs int32
	var aw, u, F, ct, ax, W, cu, ay, X, az, Y, cv, aA, cw, cx, aB int32
	var aC, aD, aE, cy, cz, cA, cB, cC, cD, v, cE, cF, cG int32
	w = 0
	aF = m.G1
	if aF == 2 {
		goto k
	}
	d = l0
	x = l1
	G = l2
	Z = w
	H = w
l:
	aP = m.G1
	if aP == 2 {
		goto m
	}
	I = w
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	k = Z
p:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(I == ab) != 0 {
		goto q
	}
	V = x
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	az = d
	Y = H
t:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(I == 1) != 0 {
		goto u
	}
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	m.StepsLeft = b
	return
k:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aK
	x = aO
	G = aL
	Z = aM
	H = aN
	goto l
f:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aD
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return
m:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = aV
	goto n
o:
	aX = m.G0
	aa = aX - 16
	m.G0 = aa
	k = aa
	goto p
q:
	aZ = m.G1
	if aZ == 2 {
		goto x
	}
	e = x
y:
	a6 = m.G1
	if a6 == 2 {
		goto z
	}
	ac = w
A:
	bd = m.G1
	if bd != 0 {
		goto B
	}
	ad = e
C:
	ae = 0
	be = m.G1
	if be == ae {
		goto D
	}
E:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(ac == af) != 0 {
		goto F
	}
	S = e
G:
	cc = m.G1
	if cc == 0 {
		U = S
		goto d
	}
	n = S
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		aB = d
		aC = x
		aD = H
		aE = 0
		goto f
	}
	V = U
	goto r
x:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	e = a5
	goto y
J:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + av
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = e
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + av
	U = 0
	goto d
z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ac = bc
	goto A
B:
	ad = 1
	goto C
D:
	if ad == ae {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 4 {
		n = e
		goto H
	}
g:
	goto E
F:
	J = 0
	bh = m.G1
	if bh == 2 {
		goto K
	}
	y = e
	z = J
	p = J
L:
	bp = m.G1
	if bp == 2 {
		goto M
	}
	f = J
N:
	bw = m.G1
	ag = 0
	if base.B2i32(bw == ag)|base.B2i32(f == ag) != 0 {
		goto O
	}
	A = y
P:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 1) != 0 {
		goto Q
	}
	c = A
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	q = z
T:
	bE = m.G1
	if q != 0 {
		goto U
	}
	ai = 1
V:
	if ai != 0 {
		goto W
	}
	l = q
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	N = p
Z:
	bK = m.G1
	if bK|N == 0 {
		goto aa
	}
	B = N
ab:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 3) != 0 {
		goto ac
	}
	C = l
ad:
	bO = m.G1
	if bO == 0 {
		goto ae
	}
	r = C
	O = B
af:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 4) != 0 {
		goto ag
	}
	s = O
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	P = r
aj:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 5) != 0 {
		goto ak
	}
	Q = P
al:
	bX = m.G1
	if Q != 0 {
		goto am
	}
	am = 1
an:
	if am == 0 {
		D = c
		goto e
	}
	an = Q
	ao = s
ao:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 6) != 0 {
		goto ap
	}
	ap = c
aq:
	D = ap
e:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cb = m.G1
	if cb == 1 {
		goto J
	}
	S = aq
	goto G
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	y = bm
	z = bo
	p = bn
	goto L
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = j
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	aq = 0
	goto h
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	f = bv
	goto N
O:
	L = 0
	m.StepsLeft = b - 1
	bx = Fn7065(m, y, 2865, L, L)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = y
		h = z
		i = p
		j = L
		goto a
	}
	A = bx
	goto P
Q:
	m.StepsLeft = b - 1
	bA = Fn5940(m, A)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bB = m.G1
	if bB == ah {
		g = A
		h = z
		i = p
		j = ah
		goto a
	}
	c = bA
	goto R
S:
	m.StepsLeft = b - 1
	bD = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	q = bD
	goto T
U:
	ai = bE
	goto V
W:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto as
	}
	aj = q
at:
	l = aj
	goto X
as:
	m.StepsLeft = b - 1
	bG = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		g = c
		h = q
		i = p
		j = 2
		goto a
	}
	aj = bG
	goto at
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	N = base.B2i32(bJ != 1)
	goto Z
aa:
	m.StepsLeft = b - 1
	ak = Fn1916(m, l)
	a = m.M
	b = m.StepsLeft
	al = base.B2i32(ak == 0)
	if ak == 0 {
		r = l
		O = al
		goto af
	}
	B = al
	goto ab
ac:
	m.StepsLeft = b - 1
	bM = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = c
		h = l
		i = B
		j = 3
		goto a
	}
	C = bM
	goto ad
ae:
	if C == 0 {
		an = C
		ao = B
		goto ao
	}
	D = c
	goto e
ag:
	m.StepsLeft = b - 1
	bQ = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = c
		h = r
		i = O
		j = 4
		goto a
	}
	s = bQ
	goto ah
ai:
	bT = base.B2i32(r == s)
	if r == s {
		D = c
		goto e
	}
	P = bT
	goto aj
ak:
	m.StepsLeft = b - 1
	bV = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = c
		h = P
		i = s
		j = 5
		goto a
	}
	Q = bV
	goto al
am:
	am = bX
	goto an
ap:
	m.StepsLeft = b - 1
	bZ = Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = c
		h = an
		i = ao
		j = 6
		goto a
	}
	ap = bZ
	goto aq
ar:
	aq = D
	goto h
I:
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	t = n + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if E == 0 {
		goto au
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if ce&8220 != 0 {
		goto av
	}
	at = E
aw:
	au = at
ax:
	U = au
	goto d
i:
	switch n {
	case 0:
		t = 18652948
		goto b
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if n&1 != 0 {
		goto aA
	}
	ar = 18654428
aB:
	t = ar
	goto b
az:
	t = 18652944
	goto b
ay:
	t = 18652940
	goto b
aA:
	ar = 18652876
	goto aB
au:
	au = 0
	goto ax
av:
	as = E
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(as+20)))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cf&8220 != 0 {
		as = T
		goto aC
	}
	at = T
	goto aw
s:
	cs = *(*int32)(unsafe.Add(a, _consts[11]))
	if d == 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	u = d + 4
c:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if F == 0 {
		goto aD
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if ct&8220 != 0 {
		goto aE
	}
	ay = F
aF:
	X = ay
aG:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	az = X
	Y = cs
	goto t
j:
	switch d {
	case 0:
		u = 18652948
		goto c
	default:
	case 2:
		goto aH
	case 6:
		goto aI
	}
	if d&1 != 0 {
		goto aJ
	}
	aw = 18654428
aK:
	u = aw
	goto c
aI:
	u = 18652944
	goto c
aH:
	u = 18652940
	goto c
aJ:
	aw = 18652876
	goto aK
aD:
	X = 0
	goto aG
aE:
	ax = F
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if cu&8220 != 0 {
		ax = W
		goto aL
	}
	ay = W
	goto aF
u:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16809453, k)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cw = m.G1
	if cw == aA {
		aB = az
		aC = V
		aD = Y
		aE = aA
		goto f
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1868(m *base.Module, l0 int32) int32 {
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
	ax = Fn4234(m, b)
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
	aV = Fn6891(m, l, x, y, P, y)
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
func Fn1925(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, L, N, O, P, Q, q, R, S, T, b, g, w, U, V, W int32
	var X, Y, Z, aa, r, ab, k, ac, ad, x, y, ae, s, af, l, ag int32
	var d, ah, t, ai, aj, z, ak, al, j, h, A, B, am, C, an, ao int32
	var n, ap, D, E, aq, ar, as, e, f, at, o, au, av, F, aw, u int32
	var ax, G, ay, az, H, p, aA, I, J, K, aB, aC, aD, aE, aF, aG int32
	var v, aH, aI, aJ int32
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	b = l0
	g = i
	w = i
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	r = i
g:
	ab = m.G1
	if ab != 0 {
		goto h
	}
	k = base.B2i32(b == 0)
i:
	ac = m.G1
	ad = m.G1
	if ad != 0 {
		goto j
	}
	if k != 0 {
		e = g
		f = k
		goto a
	}
	x = b & 3
	if x != 0 {
		e = g
		f = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = base.B2i32(y&31 != 12)
	if y&31 != 12 {
		e = g
		f = ae
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = base.B2i32(s&-2 != 17888848)
	if s&-2 != 17888848 {
		e = g
		f = af
		goto a
	}
	l = b + 20
	if s&1 == 0 {
		goto k
	}
	d = l
l:
	if d != 0 {
		goto m
	}
	t = 0
n:
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	if t < ai {
		goto o
	}
	z = i
p:
	if z != d {
		e = d
		f = l
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+68)))
	al = *(*int32)(unsafe.Add(a, uint32(ak&16777215<<4)+uint32(_consts[35])))
	j = d
	h = l
	A = al
q:
	if A != 0 {
		goto r
	}
	B = 1
s:
	if B != 0 {
		goto t
	}
	E = j
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	e = E
	f = h
a:
	at = m.G1
	if at != 0 {
		goto w
	}
	o = 0
x:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	u = b
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	H = o
B:
	p = H
b:
	aA = m.G1
	if aA == 0 {
		goto C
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
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = R
	g = T
	w = S
	goto e
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = K
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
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
	r = aa
	goto g
h:
	k = w
	goto i
j:
	j = g
	h = k
	A = i
	goto q
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ag
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(d+68)))
	t = ah & 16777215
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[18])))
	z = aj
	goto p
r:
	B = ac
	goto s
t:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(r == C) != 0 {
		goto D
	}
	n = j
E:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)&base.B2i32(n < D) != 0 {
		e = n
		f = h
		goto a
	}
	E = n
	goto u
D:
	m.StepsLeft = c - 1
	an = Fn1918(m, j)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		I = j
		J = h
		K = 0
		goto c
	}
	n = an
	goto E
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if ar&1 != 0 {
		p = h
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c
	return as
w:
	o = f
	goto x
y:
	m.StepsLeft = c - 1
	av = Fn1924(m, b)
	a = m.M
	c = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		I = e
		J = o
		K = F
		goto c
	}
	u = av
	goto z
A:
	if u < 0 {
		p = o
		goto b
	}
	G = u & 16777215
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	if ay <= G {
		p = 0
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[18])))
	H = az
	goto B
C:
	m.StepsLeft = c
	return p
}
func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, h, I, u int32
	var J, K, L, bf, bg, bh, bi, bj, bk, bl, p, bm, an, N, bn, bo int32
	var bp, bq, br, O, bs, bt, bu, c, P, ao, bv, bw, bx, by, bz, bA int32
	var bB, ap, bC, bD, aq, i, bE, ar, as, bF, bG, e, bH, bI, bJ, Q int32
	var at, R, au, av, aw, ax, ay, j, az, aA, aB, aC, bK, bL, bM, bN int32
	var bO, bP, S, bQ, bR, bS, aD, bT, d, bU, aE, T, bV, U, aF, V int32
	var aG, bW, v, bX, W, bY, bZ, aH, b0, aI, b1, aJ, k, q, b2, w int32
	var b3, X, x, b4, Y, b5, aK, b6, Z, b7, aa, b8, b9, aL, ab, aM int32
	var ca, cb, aN, y, cc, z, cd, ce, cf, cg, ch, l, ci, cj, ck, cl int32
	var cm, cn, ac, A, ad, r, ae, aO, co, cp, cq, cr, cs, ct, cu, af int32
	var cv, cw, f, ag, B, ah, s, cx, aP, ai, cy, aQ, aR, cz, cA, aj int32
	var cB, aS, ak, al, cC, cD, aT, cE, aU, cF, aV, aW, aX, aY, cG, cH int32
	var cI, cJ, cK, cL, n, cM, cN, cO, aZ, cP, a0, cQ, a1, a2, am, cR int32
	var a3, cS, cT, C, D, E, F, G, cU, cV, cW, cX, cY, cZ, o, c0 int32
	var c1, c2 int32
	var H int64
	t = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	h = l0
	I = l1
	u = l2
	J = t
	K = t
	L = t
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	p = t
k:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(p == an) != 0 {
		goto l
	}
	d = J
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	k = K
	q = L
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	w = h
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	x = w
s:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	Z = x
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	aa = Z
b:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	y = aa
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	a0 = y
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	am = a0
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a9
	I = be
	u = ba
	J = bb
	K = bc
	L = bd
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = G
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	p = bl
	goto k
l:
	N = 0
	bn = m.G1
	if bn == 2 {
		goto F
	}
	c = 1
	P = N
	ao = N
G:
	bv = m.G1
	if bv == 2 {
		goto H
	}
	ap = N
I:
	bC = m.G1
	if bC == 0 {
		goto J
	}
	i = ao
K:
	bE = m.G1
	ar = 0
	if base.B2i32(bE == ar)|base.B2i32(ap == ar) != 0 {
		goto L
	}
	e = P
M:
	bH = m.G1
	if bH == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		C = h
		D = J
		E = K
		F = L
		G = 0
		goto a
	}
	d = aD
	goto m
F:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	bt = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = bs
	P = bu
	ao = bt
	goto G
O:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = as
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	aD = 0
	goto c
H:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ap = bB
	goto I
J:
	bD = m.G0
	aq = bD - 16
	m.G0 = aq
	i = aq
	goto K
L:
	as = 0
	m.StepsLeft = b - 1
	bF = Fn1414(m, as, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto O
	}
	e = bF
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI&32 != 0 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	Q = bJ
Q:
	if c == 0 {
		goto d
	}
	at = c & 7
	if at == 0 {
		goto R
	}
	R = Q
	au = at
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
	av = R + 4
	aw = au - 1
	if aw != 0 {
		R = av
		au = aw
		goto S
	}
	ax = av
	ay = c & -8
T:
	if uint32(c) < 8 {
		goto d
	}
	j = ax
	az = ay
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = H
	*(*int64)(unsafe.Add(a, uint32(j+24))) = H
	*(*int64)(unsafe.Add(a, uint32(j+16))) = H
	aA = 8
	*(*int64)(unsafe.Add(a, uint32(j+aA))) = H
	aB = az - aA
	if aB != 0 {
		j = j + 32
		az = aB
		goto U
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC&8192 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
W:
	m.G0 = i + 16
	aD = e
	goto c
P:
	Q = e + 12
	goto Q
R:
	ax = Q
	ay = c
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = aC&-4161537 | c<<15
	goto W
n:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE&2048 != 0 {
		goto X
	}
	T = 0
	bV = m.G0
	U = bV - 16
	m.G0 = U
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF == T {
		goto Y
	}
	v = aF
Z:
	if v != 0 {
		goto aa
	}
ab:
	W = v
e:
	m.StepsLeft = b - 1
	bY = Fn2800(m, W)
	a = m.M
	b = m.StepsLeft
	aH = bY
ac:
	m.StepsLeft = b - 1
	Fn2895(m, aH, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = b0
ad:
	if aI&8192 != 0 {
		goto ae
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aJ = b1
af:
	k = aJ
	q = base.B2i32(2 <= uint32(h))
	goto o
X:
	aI = aE
	goto ad
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(v+328)))
	aH = bZ
	goto ac
Y:
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	if V == 0 {
		W = T
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if aG == 0 {
		W = T
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	v = bW
	goto Z
aa:
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	if bX == 0 {
		goto ag
	}
	goto ab
ae:
	aJ = d + 12
	goto af
p:
	if q != 0 {
		am = h
		goto B
	}
	w = base.B2i32(h == 0)
	goto q
r:
	if w != 0 {
		aa = w
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if X == 2 {
		aa = X
		goto b
	}
	x = X
	goto s
t:
	Y = 0
	m.StepsLeft = b - 1
	b5 = Fn1997(m, u, x, Y, Y, Y)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b6 = m.G1
	if b6 == aK {
		C = x
		D = d
		E = k
		F = q
		G = aK
		goto a
	}
	Z = b5
	goto u
v:
	m.StepsLeft = b
	return Z
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	b9 = m.G0
	aL = 16
	ab = b9 - aL
	m.G0 = ab
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aM
	ca = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	cb = Fn6941(m, ca)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aL
	if cb != 0 {
		goto ah
	}
	aN = 1323
ai:
	y = aN
	goto x
ah:
	aN = 1322
	goto ai
y:
	z = 0
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	ac = u
	A = 3169
	ad = z
	r = y
	ae = d
	aO = z
ak:
	co = m.G1
	if co == 2 {
		goto al
	}
	af = z
am:
	cv = m.G1
	if cv == 0 {
		goto an
	}
	B = ac
	ah = ad
	s = aO
ao:
	cx = m.G1
	if B != 0 {
		goto ap
	}
	aP = 1
aq:
	ai = 0
	cy = m.G1
	if base.B2i32(cy == ai)|base.B2i32(af == ai) != 0 {
		goto ar
	}
	aQ = ai
as:
	if aQ != 0 {
		goto at
	}
	aj = ah
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	ak = B
	al = A
aw:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	aU = r
ay:
	cF = m.G1
	if cF == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		C = y
		D = d
		E = k
		F = q
		G = 2
		goto a
	}
	a0 = aZ
	goto z
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ac = ci
	A = cj
	ad = ck
	r = cl
	ae = cm
	aO = cn
	goto ak
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aY
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	aZ = 0
	goto f
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	af = cu
	goto am
an:
	cw = m.G0
	f = cw - 32
	m.G0 = f
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	B = base.B2i32(r == ag)
	ah = ag
	s = f
	goto ao
ap:
	aP = cx
	goto aq
ar:
	aQ = aP
	goto as
at:
	aR = 0
	m.StepsLeft = b - 1
	cz = Fn4766(m, r, ae, aR, -1)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aV = B
		aW = A
		aX = ah
		aY = aR
		goto g
	}
	aj = cz
	goto au
av:
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aS
	ak = s + 8
	al = aS
	goto aw
ax:
	m.StepsLeft = b - 1
	cD = Fn7136(m, 4055, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cE = m.G1
	if cE == aT {
		aV = ak
		aW = al
		aX = aj
		aY = aT
		goto g
	}
	aU = cD
	goto ay
az:
	m.G0 = s + 32
	aZ = aU
	goto f
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 10 {
		goto aA
	}
	a2 = a1
aB:
	m.StepsLeft = b
	return a2
aA:
	a2 = 2
	goto aB
C:
	a3 = 1
	m.StepsLeft = b - 1
	Fn6954(m, am, 0, a3)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == a3 {
		C = am
		D = d
		E = k
		F = q
		G = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, h, I, u int32
	var J, K, L, bf, bg, bh, bi, bj, bk, bl, p, bm, an, N, bn, bo int32
	var bp, bq, br, O, bs, bt, bu, c, P, ao, bv, bw, bx, by, bz, bA int32
	var bB, ap, bC, bD, aq, i, bE, ar, as, bF, bG, e, bH, bI, bJ, Q int32
	var at, R, au, av, aw, ax, ay, j, az, aA, aB, aC, bK, bL, bM, bN int32
	var bO, bP, S, bQ, bR, bS, aD, bT, d, bU, aE, T, bV, U, aF, V int32
	var aG, bW, v, bX, W, bY, bZ, aH, b0, aI, b1, aJ, k, q, b2, w int32
	var b3, X, x, b4, aK, Y, b5, b6, Z, b7, aa, b8, b9, aL, ab, aM int32
	var ca, cb, aN, y, cc, z, cd, ce, cf, cg, ch, l, ci, cj, ck, cl int32
	var cm, cn, ac, A, ad, r, ae, aO, co, cp, cq, cr, cs, ct, cu, af int32
	var cv, cw, f, ag, B, ah, s, cx, aP, ai, cy, aQ, aR, cz, cA, aj int32
	var cB, aS, ak, al, cC, cD, aT, cE, aU, cF, aV, aW, aX, aY, cG, cH int32
	var cI, cJ, cK, cL, n, cM, cN, cO, aZ, cP, a0, cQ, a1, a2, am, cR int32
	var a3, cS, cT, C, D, E, F, G, cU, cV, cW, cX, cY, cZ, o, c0 int32
	var c1, c2 int32
	var H int64
	t = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	h = l0
	I = l1
	u = l2
	J = t
	K = t
	L = t
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	p = t
k:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(p == an) != 0 {
		goto l
	}
	d = J
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	k = K
	q = L
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	w = h
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	x = w
s:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	Z = x
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	aa = Z
b:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	y = aa
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	a0 = y
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	am = a0
B:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = a9
	I = be
	u = ba
	J = bb
	K = bc
	L = bd
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = G
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 24
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	p = bl
	goto k
l:
	N = 0
	bn = m.G1
	if bn == 2 {
		goto F
	}
	c = 1
	P = N
	ao = N
G:
	bv = m.G1
	if bv == 2 {
		goto H
	}
	ap = N
I:
	bC = m.G1
	if bC == 0 {
		goto J
	}
	i = ao
K:
	bE = m.G1
	ar = 0
	if base.B2i32(bE == ar)|base.B2i32(ap == ar) != 0 {
		goto L
	}
	e = P
M:
	bH = m.G1
	if bH == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		C = h
		D = J
		E = K
		F = L
		G = 0
		goto a
	}
	d = aD
	goto m
F:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	bt = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = bs
	P = bu
	ao = bt
	goto G
O:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = as
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	aD = 0
	goto c
H:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ap = bB
	goto I
J:
	bD = m.G0
	aq = bD - 16
	m.G0 = aq
	i = aq
	goto K
L:
	as = 0
	m.StepsLeft = b - 1
	bF = Fn1414(m, as, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto O
	}
	e = bF
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI&32 != 0 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	Q = bJ
Q:
	if c == 0 {
		goto d
	}
	at = c & 7
	if at == 0 {
		goto R
	}
	R = Q
	au = at
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
	av = R + 4
	aw = au - 1
	if aw != 0 {
		R = av
		au = aw
		goto S
	}
	ax = av
	ay = c & -8
T:
	if uint32(c) < 8 {
		goto d
	}
	j = ax
	az = ay
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = H
	*(*int64)(unsafe.Add(a, uint32(j+24))) = H
	*(*int64)(unsafe.Add(a, uint32(j+16))) = H
	aA = 8
	*(*int64)(unsafe.Add(a, uint32(j+aA))) = H
	aB = az - aA
	if aB != 0 {
		j = j + 32
		az = aB
		goto U
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC&8192 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
W:
	m.G0 = i + 16
	aD = e
	goto c
P:
	Q = e + 12
	goto Q
R:
	ax = Q
	ay = c
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e))) = aC&-4161537 | c<<15
	goto W
n:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE&2048 != 0 {
		goto X
	}
	T = 0
	bV = m.G0
	U = bV - 16
	m.G0 = U
	aF = *(*int32)(unsafe.Add(a, _consts[36]))
	if aF == T {
		goto Y
	}
	v = aF
Z:
	if v != 0 {
		goto aa
	}
ab:
	W = v
e:
	m.StepsLeft = b - 1
	bY = Fn2800(m, W)
	a = m.M
	b = m.StepsLeft
	aH = bY
ac:
	m.StepsLeft = b - 1
	Fn2895(m, aH, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = b0
ad:
	if aI&8192 != 0 {
		goto ae
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aJ = b1
af:
	k = aJ
	q = base.B2i32(2 <= uint32(h))
	goto o
X:
	aI = aE
	goto ad
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(v+328)))
	aH = bZ
	goto ac
Y:
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	if V == 0 {
		W = T
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if aG == 0 {
		W = T
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	v = bW
	goto Z
aa:
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	if bX == 0 {
		goto ag
	}
	goto ab
ae:
	aJ = d + 12
	goto af
p:
	if q != 0 {
		am = h
		goto B
	}
	w = base.B2i32(h == 0)
	goto q
r:
	if w != 0 {
		aa = w
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if X == 2 {
		aa = X
		goto b
	}
	x = X
	goto s
t:
	aK = 0
	Y = 1
	m.StepsLeft = b - 1
	b5 = Fn1997(m, u, x, aK, Y, aK)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == Y {
		C = x
		D = d
		E = k
		F = q
		G = Y
		goto a
	}
	Z = b5
	goto u
v:
	m.StepsLeft = b
	return Z
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = 10
	b9 = m.G0
	aL = 16
	ab = b9 - aL
	m.G0 = ab
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aM
	ca = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	cb = Fn6941(m, ca)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aL
	if cb != 0 {
		goto ah
	}
	aN = 1325
ai:
	y = aN
	goto x
ah:
	aN = 1324
	goto ai
y:
	z = 0
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	ac = u
	A = 3169
	ad = z
	r = y
	ae = d
	aO = z
ak:
	co = m.G1
	if co == 2 {
		goto al
	}
	af = z
am:
	cv = m.G1
	if cv == 0 {
		goto an
	}
	B = ac
	ah = ad
	s = aO
ao:
	cx = m.G1
	if B != 0 {
		goto ap
	}
	aP = 1
aq:
	ai = 0
	cy = m.G1
	if base.B2i32(cy == ai)|base.B2i32(af == ai) != 0 {
		goto ar
	}
	aQ = ai
as:
	if aQ != 0 {
		goto at
	}
	aj = ah
au:
	cB = m.G1
	if cB == 0 {
		goto av
	}
	ak = B
	al = A
aw:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
	aU = r
ay:
	cF = m.G1
	if cF == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		C = y
		D = d
		E = k
		F = q
		G = 2
		goto a
	}
	a0 = aZ
	goto z
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ac = ci
	A = cj
	ad = ck
	r = cl
	ae = cm
	aO = cn
	goto ak
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aY
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = s
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	aZ = 0
	goto f
al:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	af = cu
	goto am
an:
	cw = m.G0
	f = cw - 32
	m.G0 = f
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
	B = base.B2i32(r == ag)
	ah = ag
	s = f
	goto ao
ap:
	aP = cx
	goto aq
ar:
	aQ = aP
	goto as
at:
	aR = 0
	m.StepsLeft = b - 1
	cz = Fn4766(m, r, ae, aR, -1)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aV = B
		aW = A
		aX = ah
		aY = aR
		goto g
	}
	aj = cz
	goto au
av:
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aS
	ak = s + 8
	al = aS
	goto aw
ax:
	m.StepsLeft = b - 1
	cD = Fn7136(m, 4055, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cE = m.G1
	if cE == aT {
		aV = ak
		aW = al
		aX = aj
		aY = aT
		goto g
	}
	aU = cD
	goto ay
az:
	m.G0 = s + 32
	aZ = aU
	goto f
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 10 {
		goto aA
	}
	a2 = a1
aB:
	m.StepsLeft = b
	return a2
aA:
	a2 = 2
	goto aB
C:
	a3 = 1
	m.StepsLeft = b - 1
	Fn6954(m, am, 0, a3)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == a3 {
		C = am
		D = d
		E = k
		F = q
		G = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, bv, bw, bx, by, D, bz, bA, bB, bC, aD, c, d, p, bD, bE int32
	var bF, bG, bH, bI, bJ, j, bK, E, bL, bM, bN, aE, V, bO, bP, bQ int32
	var bR, bS, F, bT, bU, bV, bW, h, G, aF, W, bX, bY, bZ, b0, b1 int32
	var b2, b3, X, b4, b5, H, b6, aG, b7, b8, e, b9, Y, ca, cb, aH int32
	var cc, cd, aI, ce, aJ, aK, aL, cf, cg, ch, ci, cj, ck, I, cl, cm int32
	var cn, Z, co, aM, f, cp, cq, i, cr, cs, aN, aO, ct, k, cu, cv int32
	var cw, cx, cy, J, cz, cA, cB, cC, aa, aP, aQ, aR, cD, cE, cF, cG int32
	var cH, cI, cJ, ab, cK, cL, aS, K, ac, cM, aT, aU, aV, l, n, aW int32
	var ad, L, aX, cN, aY, cO, ae, aZ, N, q, af, ag, r, s, ah, ai int32
	var cP, a0, a1, cQ, cR, O, a2, cS, aj, cT, P, ak, cU, cV, a3, cW int32
	var a4, a5, a6, cX, cY, cZ, c0, c1, c2, Q, c3, c4, c5, a7, a8, c6 int32
	var al, c7, am, c8, a9, c9, t, ba, da, db, dc, an, dd, ao, de, g int32
	var df, dg, dh, di, dj, u, dk, dl, dm, dn, do, ap, aq, bb, bc, bd int32
	var dp, dq, dr, ds, dt, du, dv, ar, dw, dx, be, as, at, dy, bf, bg int32
	var bh, bi, o, au, av, aw, bj, dz, bk, dA, ax, bl, R, ay, az, v int32
	var aA, dB, bm, bn, dC, dD, S, dE, T, dF, bo, dG, bp, dH, bq, br int32
	var dI, dJ, dK, dL, dM, dN, w, dO, dP, dQ, bs, dR, bt, x, dS, dT int32
	var aB, dU, dV, aC, dW, dX, dY, dZ, y, z, A, B, C, d0, d1, d2 int32
	var d3, d4, d5, U, d6, d7, d8 int32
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
	E = 2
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
	aM = E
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
	x = bt
h:
	dS = m.G1
	if dS == 0 {
		goto O
	}
P:
	aB = x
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
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aD = bz
	c = bA
	d = bB
	p = bC
	goto p
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = C
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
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
	E = aD
	goto t
u:
	switch d {
	case 0:
		f = E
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
	V = 0
	bO = m.G1
	if bO == 2 {
		goto V
	}
	h = d
	G = p
	aF = V
	W = V
W:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	X = V
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	H = aF
aa:
	b6 = m.G1
	aG = 0
	if base.B2i32(b6 == aG)|base.B2i32(X == aG) != 0 {
		goto ab
	}
	e = H
ac:
	b9 = m.G1
	if b9 != 0 {
		goto ad
	}
	Y = base.B2i32(h <= 0)
ae:
	ca = m.G1
	if ca == 0 {
		goto af
	}
ag:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(X == 1) != 0 {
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
		y = E
		z = c
		A = d
		B = p
		C = 0
		goto a
	}
	aM = Z
	goto x
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = bT
	G = bW
	aF = bU
	W = bV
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
	I = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aK
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	Z = 0
	goto e
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	X = b3
	goto Y
Z:
	b5 = *(*int32)(unsafe.Add(a, _consts[12]))
	H = b5
	goto aa
ab:
	m.StepsLeft = b - 1
	b7 = Fn1414(m, H, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aJ = H
		aK = W
		aL = 0
		goto j
	}
	e = b7
	goto ac
ad:
	Y = W
	goto ae
af:
	if Y != 0 {
		goto d
	}
	if G == 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1418(m, e, 0, h, G, e)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cc = m.G1
	if cc == aH {
		aJ = e
		aK = Y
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
	Z = e
	goto e
ak:
	Z = e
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
		x = al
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
	aa = f
	aP = k
	aQ = k
	aR = k
ao:
	cD = m.G1
	if cD == 2 {
		goto ap
	}
	ab = k
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
	l = aa
	n = aP
	aW = k
	ad = aQ
	L = aR
	aX = k
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	ah = l
	ai = n
au:
	cP = m.G1
	a0 = 0
	if base.B2i32(cP == a0)|base.B2i32(ab == a0) != 0 {
		goto av
	}
aw:
	cR = m.G1
	if cR == 0 {
		goto ax
	}
	O = ah
	a2 = ai
ay:
	cS = m.G1
	if cS != 0 {
		goto az
	}
	aj = L + 12
aA:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ab == 1) != 0 {
		goto aB
	}
	a3 = O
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
		y = f
		z = c
		A = d
		B = i
		C = a8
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
	J = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aa = cz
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
	Q = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ad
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
	ab = cJ
	goto aq
ar:
	cL = m.G0
	aS = 16
	K = cL - aS
	m.G0 = K
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aa
	cM = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(cM+aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = aU & 2147418113
	l = aT
	n = aV
	aW = base.B2i32(aV == 858980353)
	ad = ac
	L = K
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
	N = l
	q = n
aF:
	if q == 858980353 {
		r = N
		s = q
		goto b
	}
	af = base.B2i32(q == 1145307137)
	if q == 1145307137 {
		r = N
		s = af
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(N-4)))
	if ag != 0 {
		O = ag
		a2 = af
		goto ay
	}
	r = ag
	s = af
b:
	ah = r
	ai = s
	goto au
aE:
	aY = l
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aY-4)))
	ae = cO & -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aZ&2 == 0 {
		aY = ae
		goto aG
	}
	N = ae
	q = aZ & 2147418113
	goto aF
av:
	a1 = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, a1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a4 = ah
		a5 = ai
		a6 = a1
		goto l
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aj = a2
	goto aA
aB:
	P = 1
	ak = 0
	m.StepsLeft = b - 1
	cU = Fn7128(m, ad, O, P, aj, ak, ak, ak, P)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == P {
		a4 = O
		a5 = aj
		a6 = P
		goto l
	}
	a3 = cU
	goto aC
aD:
	m.G0 = L + 16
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
		x = an
		goto h
	}
	ao = an
	goto L
aH:
	m.StepsLeft = b - 1
	db = Fn7129(m, f)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		y = f
		z = c
		A = t
		B = i
		C = 2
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
	S = aA
aU:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ar == 1) != 0 {
		goto aV
	}
	bp = S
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
		y = f
		z = c
		A = ao
		B = i
		C = 3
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
	w = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = au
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
	at = *(*int32)(unsafe.Add(a, _consts[22]))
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
	R = o
	ay = av
aZ:
	if ay == 858980353 {
		v = R
		goto c
	}
	if ay == 1145307137 {
		v = R
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(R-4)))
	if az != 0 {
		S = az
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
	R = ax
	ay = bl & 2147418113
	goto aZ
aR:
	bn = 0
	m.StepsLeft = b - 1
	Fn6967(m, 16832027, 2, bn)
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
	T = 0
	m.StepsLeft = b - 1
	dF = Fn7128(m, au, S, ap, aq, T, T, T, T)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dG = m.G1
	if dG == bo {
		bq = S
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
	if x&-3 == 0 {
		goto a1
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dT == 0 {
		goto i
	}
	goto P
a1:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 1
	aB = x
	goto g
Q:
	dV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aC = dV
	goto R
S:
	m.StepsLeft = b - 1
	dX = Fn1428(m, aC, f)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		y = f
		z = aC
		A = aB
		B = i
		C = 4
		goto a
	}
	goto i
T:
	m.StepsLeft = b
	return 2
}
func Fn2163(m *base.Module, l0 int32) int32 {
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
	if r == 17888916 {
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
	Fn2371(m, i, 17888916)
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
	Fn2372(m, c, 16820554)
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
	Fn2345(m, s, 16820463, 0)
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
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aU = Fn2488(m, D, E)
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
	if F == 17888916 {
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
	Fn2371(m, j, 17888916)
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
	bo = *(*int32)(unsafe.Add(a, _consts[22]))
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
	br = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bw = Fn2153(m, n, -1, s, Q, Q, Q)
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
	bB = Fn2164(m, n, -1, R, 0)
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
	Fn2474(m, S)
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
	Fn2372(m, o, 16820554)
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
	Fn2345(m, aj, 16820463, 0)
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
func Fn2313(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 17889304 {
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
	Fn2371(m, p, 17889304)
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
	a5 = Fn4774(m, v, I, J, K, af)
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
	Fn2372(m, k, 16778228)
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
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, e, y, z, J int32
	var K, ak, al, am, an, ao, ap, aq, f, ar, as, A, o, c, at, h int32
	var au, L, N, av, aw, ax, ay, az, p, aA, aB, aC, aD, q, B, C int32
	var D, aE, aF, aG, aH, aI, aJ, aK, aL, O, P, aM, aN, Q, aO, aP int32
	var aQ, aR, aS, aT, aU, r, aV, aW, aX, R, aY, d, aZ, a0, s, a1 int32
	var a2, S, a3, t, a4, T, E, a5, a6, U, F, V, a7, u, v, a8 int32
	var a9, ba, W, G, H, bb, bc, w, bd, be, bf, X, Y, Z, bg, bh int32
	var I, bi, bj, bk, i, j, k, l, bl, bm, bn, bo, bp, bq, n, br int32
	var bs, bt int32
	x = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	e = l0
	y = l1
	z = l2
	J = x
	K = x
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	f = x
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	o = J
	c = K
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	h = o
j:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(f == L) != 0 {
		goto k
	}
	d = e
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	s = h
n:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	t = s
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
r:
	T = d
	E = t
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	u = T
	v = c
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	W = u
	G = E
	H = v
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	w = W
A:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	X = w
	Y = G
	Z = H
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	I = X
G:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	m.StepsLeft = b
	return
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = af
	y = aj
	z = ag
	J = ah
	K = ai
	goto d
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = l
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	m.StepsLeft = b
	return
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
	A = as - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	o = base.B2i32(e == 2)
	c = A
	goto h
i:
	if o != 0 {
		T = e
		E = o
		goto s
	}
	h = c + 16
	goto j
k:
	N = 0
	av = m.G1
	if av == 2 {
		goto K
	}
	q = e
	B = 3617
	C = N
	D = h
L:
	aE = m.G1
	aF = m.G1
	if aF == 2 {
		goto M
	}
	O = N
N:
	if base.B2i32(aE == 0)|base.B2i32(O == 0) != 0 {
		goto O
	}
	Q = q
P:
	aO = m.G1
	if aO == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		i = e
		j = h
		k = c
		l = 0
		goto a
	}
	d = R
	goto l
K:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aA
	B = aB
	C = aC
	D = aD
	goto L
R:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	R = 0
	goto b
M:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto N
O:
	P = 0
	m.StepsLeft = b - 1
	aM = Fn6990(m, q, B, C, D, 10, P)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto R
	}
	Q = aM
	goto P
Q:
	R = Q
	goto b
m:
	if d == 10 {
		W = d
		G = h
		H = c
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[41]))
	s = a0
	goto n
o:
	m.StepsLeft = b - 1
	a2 = Fn4428(m, d, s)
	a = m.M
	b = m.StepsLeft
	S = 1
	a3 = m.G1
	if a3 == S {
		i = d
		j = s
		k = c
		l = S
		goto a
	}
	t = a2
	goto p
q:
	if t == 0 {
		X = d
		Y = t
		Z = c
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto r
t:
	a6 = m.G0
	U = 16
	F = a6 - U
	m.G0 = F
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = V
	m.G0 = F + U
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = V
	v = a7
	goto u
v:
	m.StepsLeft = b - 1
	Fn2487(m, u, y, v, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		i = u
		j = E
		k = v
		l = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bc = *(*int32)(unsafe.Add(a, _consts[31]))
	w = bc
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16877640, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		i = w
		j = G
		k = H
		l = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bh = *(*int32)(unsafe.Add(a, _consts[31]))
	I = bh
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16877672, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		i = I
		j = Y
		k = Z
		l = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a3, a4, a5, a6, a7, h, a8, a9, ba, bb, bc, r, s, t, K int32
	var u, bd, be, bf, bg, bh, bi, bj, v, bk, am, c, bl, bm, bn, bo int32
	var bp, i, bq, br, bs, bt, bu, an, ao, ap, L, w, bv, bw, bx, by int32
	var bz, bA, bB, x, bC, bD, aq, bE, bF, j, y, z, bG, ar, bH, as int32
	var bI, bJ, N, bK, A, bL, at, B, bM, bN, au, bO, k, bP, av, aw int32
	var O, P, bQ, bR, bS, ax, bT, ay, bU, Q, R, S, T, bV, bW, bX int32
	var bY, bZ, b0, l, b1, b2, b3, az, b4, n, b5, d, b6, b7, b8, b9 int32
	var ca, aA, cb, cc, aB, aC, cd, ce, cf, cg, ch, ci, cj, aD, ck, cl int32
	var U, C, cm, cn, aE, aF, aG, D, V, aH, aI, co, W, aJ, cp, aK int32
	var X, Y, cq, aL, aM, cr, cs, E, ct, cu, cv, cw, cx, cy, cz, aN int32
	var cA, cB, cC, aO, aP, cD, Z, cE, cF, aa, aQ, o, aR, aS, aT, cG int32
	var aU, aV, aW, aX, p, aY, e, ab, F, f, G, cH, H, aZ, ac, I int32
	var ad, cI, cJ, cK, a0, cL, cM, a1, J, ae, af, cN, a2, cO, ag, ah int32
	var ai, aj, ak, al, cP, cQ, cR, cS, cT, cU, q, cV, cW, cX int32
	g = 0
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	r = l0
	s = g
	t = g
	K = g
	u = g
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	v = g
m:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(v == am) != 0 {
		goto n
	}
	n = K
o:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(v == 1) != 0 {
		goto p
	}
	Z = r
q:
	cE = m.G1
	cF = m.G1
	if cF != 0 {
		goto r
	}
	aa = base.B2i32(Z == 0)
s:
	if aa != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ == 0 {
		goto e
	}
	o = Z
	aR = s
	aS = aa
	aT = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = m.G1
	if cG == 0 {
		goto w
	}
	ab = o
	F = aR
	f = aS
	G = aT
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	ac = ab
	I = F
	ad = f
z:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 2) != 0 {
		goto A
	}
	a0 = ac
B:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	a1 = a0
D:
	J = a1
	ae = I
	af = ad
f:
	cN = m.G1
	if J != 0 {
		goto E
	}
	a2 = 1
F:
	if a2 == 0 {
		o = J
		aR = ae
		aS = af
		aT = G
		goto v
	}
e:
	cO = m.G1
	if cO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = a8
	s = a9
	t = bc
	K = ba
	u = bb
	goto k
b:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = al
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ak
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	m.StepsLeft = b
	return 0
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	v = bj
	goto m
n:
	c = 0
	bl = m.G1
	if bl == 2 {
		goto H
	}
	an = c
	ao = c
	ap = c
	L = c
	w = c
I:
	bv = m.G1
	if bv == 2 {
		goto J
	}
	x = c
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	j = an
	y = ao
	z = ap
M:
	bG = m.G1
	if y != 0 {
		goto N
	}
	ar = 1
O:
	if ar != 0 {
		goto P
	}
	A = j
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	B = y
S:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
	k = A
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	O = B
	P = w
W:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(x == 2) != 0 {
		goto X
	}
	ax = L
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
aa:
	ay = k
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G1
	if b4 == 1 {
		ag = r
		ah = s
		ai = t
		aj = K
		ak = u
		al = 0
		goto b
	}
	n = az
	goto o
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	an = bq
	ao = br
	ap = bs
	L = bu
	w = bt
	goto I
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = T
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	az = 0
	goto g
J:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	x = bB
	goto K
L:
	bD = m.G0
	aq = bD - 16
	m.G0 = aq
	bE = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	bF = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	j = bE
	y = base.B2i32(bF == 0)
	z = aq
	goto M
N:
	ar = bG
	goto O
P:
	bH = m.G1
	as = 0
	if base.B2i32(bH == as)|base.B2i32(x == as) != 0 {
		goto ad
	}
	N = j
ae:
	bK = m.G1
	if bK == 0 {
		ay = N
		goto ab
	}
	A = N
	goto Q
ad:
	m.StepsLeft = b - 1
	bI = Fn2815(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		Q = j
		R = y
		S = w
		T = 0
		goto c
	}
	N = bI
	goto ae
R:
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = at
	B = at
	goto S
T:
	m.StepsLeft = b - 1
	bN = Fn2814(m, B, A, 7, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bO = m.G1
	if bO == au {
		Q = A
		R = B
		S = w
		T = au
		goto c
	}
	k = bN
	goto U
V:
	av = k + 20
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = k + 12
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	O = av
	P = aw
	goto W
X:
	m.StepsLeft = b - 1
	bR = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Q = k
		R = O
		S = P
		T = 2
		goto c
	}
	ax = bR
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	goto aa
ac:
	m.G0 = z + 16
	az = ay
	goto g
p:
	d = 0
	b6 = m.G1
	if b6 == 2 {
		goto af
	}
	aB = d
	aC = d
ag:
	cd = m.G1
	if cd == 2 {
		goto ah
	}
	aD = d
ai:
	ck = m.G1
	if ck == 0 {
		goto aj
	}
	aG = d
	D = aB
	V = aC
	aH = d
	aI = d
ak:
	co = m.G1
	if co == 0 {
		goto al
	}
	Y = D
am:
	cq = m.G1
	aL = 0
	if base.B2i32(cq == aL)|base.B2i32(aD == aL) != 0 {
		goto an
	}
ao:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	E = Y
d:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = 1
	cD = m.G1
	if cD == aP {
		ag = r
		ah = s
		ai = t
		aj = n
		ak = u
		al = aP
		goto b
	}
	Z = aO
	goto q
af:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	cc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = cc
	aC = cb
	goto ag
ar:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = Y
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aO = 0
	goto h
ah:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aD = cj
	goto ai
aj:
	cl = m.G0
	U = cl - 16
	m.G0 = U
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = C
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	cn = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aE = cm + cn<<2
	aF = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aG = aF
	D = 0
	V = U
	aH = aE
	aI = base.B2i32(uint32(aE) <= uint32(aF))
	goto ak
al:
	if aI != 0 {
		E = D
		goto d
	}
	W = aG
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cp&128 == 0 {
		goto at
	}
	aK = W + 28
	if uint32(aK) < uint32(aH) {
		W = aK
		goto as
	}
	E = D
	goto d
at:
	m.StepsLeft = b - 1
	X = Fn6960(m, aJ)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		E = X
		goto d
	}
	Y = X
	goto am
an:
	aM = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16864058, aM)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ar
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.G0 = V + 16
	aO = E
	goto h
r:
	aa = t
	goto s
t:
	aQ = cE
	goto u
w:
	aU = o + 12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto e
	}
	aW = o + 8
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX&2097152 == 0 {
		e = aW
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	if p == 0 {
		goto i
	}
	if p&3 != 0 {
		goto i
	}
	e = p + 4
a:
	ab = base.B2i32(aX&524288 == 0)
	F = e
	f = aV
	G = aU
	goto x
i:
	switch p {
	case 0:
		e = 18652948
		goto a
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if p&1 != 0 {
		goto aw
	}
	aY = 18654428
ax:
	e = aY
	goto a
av:
	e = 18652944
	goto a
au:
	e = 18652940
	goto a
aw:
	aY = 18652876
	goto ax
y:
	if ab == 0 {
		goto ay
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = base.B2i32(H == 2)
	if H == 2 {
		J = f
		ae = H
		af = aZ
		goto f
	}
	ac = f
	I = H
	ad = aZ
	goto z
ay:
	J = f
	ae = F
	af = f
	goto f
A:
	m.StepsLeft = b - 1
	cJ = Fn1428(m, n, I)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ag = ac
		ah = I
		ai = ad
		aj = n
		ak = G
		al = 2
		goto b
	}
	a0 = cJ
	goto B
C:
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = cM
	goto D
E:
	a2 = cN
	goto F
G:
	m.StepsLeft = b
	return n
}
func Fn2578(m *base.Module, l0 int32, l1 int32) int32 {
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
	bE = Fn6292(m, 16842056, 7)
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
	bI = Fn7116(m, d, l, ao, ao, d)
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
	bM = Fn5960(m, y)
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
	bR = Fn2635(m, z)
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
	co = Fn4410(m, e)
	a = m.M
	b = m.StepsLeft
	W = co
	goto at
au:
	aA = 1
	m.StepsLeft = b - 1
	cq = Fn5886(m, W, e, aA)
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
	cW = Fn4410(m, f)
	a = m.M
	b = m.StepsLeft
	Y = cW
	goto aG
aH:
	aM = 1
	m.StepsLeft = b - 1
	cY = Fn5886(m, Y, f, aM)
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
	df = Fn6445(m, 1677, G, -1, 0, 4)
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
	I = 16823313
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
	dA = Fn2451(m, I, ac, ad)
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
	Fn2474(m, af)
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
func Fn2740(m *base.Module, l0 int32) int32 {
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
	if y == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	C = *(*int64)(unsafe.Add(a, uint32(q)))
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
	as = Fn1640(m, w)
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
	Fn2372(m, h, 16795558)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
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
func Fn2741(m *base.Module, l0 int32) int32 {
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
	if y == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	as = Fn1640(m, w)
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
	Fn2372(m, h, 16795558)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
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
func Fn2743(m *base.Module, l0 int32) int32 {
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
	if y == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	as = Fn1640(m, w)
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
	Fn2372(m, h, 16795558)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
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
func Fn2746(m *base.Module, l0 int32) int32 {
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
	if y == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	as = Fn1640(m, w)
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
	Fn2372(m, h, 16795558)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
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
func Fn2747(m *base.Module, l0 int32) int32 {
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
	if C == 17890920 {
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
	Fn2371(m, j, 17890920)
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
		aZ = *(*int32)(unsafe.Add(a, _consts[13]))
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
	a1 = Fn1604(m, u, 2, Z)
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
	Fn2372(m, k, 16795558)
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
	bl = *(*int32)(unsafe.Add(a, _consts[31]))
	I = bl
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16795563, 0)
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
func Fn2749(m *base.Module, l0 int32) int32 {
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
	if y == 17890920 {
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
	Fn2371(m, g, 17890920)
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
	as = Fn1640(m, w)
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
	Fn2372(m, h, 16795558)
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
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	B = az
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16795563, 0)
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
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ar = Fn2812(m, l, i, g, h, k, t)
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
	Fn2813(m, b)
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
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, w, h int32
	var x, n, G, H, I, aj, ak, al, am, an, ao, ap, i, aq, y, ar int32
	var z, c, J, f, as, o, at, K, au, A, B, av, L, aw, ax, ay int32
	var az, aA, aB, aC, p, aD, aE, aF, aG, aH, aI, aJ, aK, N, C, aL int32
	var aM, O, aN, aO, aP, aQ, aR, aS, P, aT, aU, aV, aW, aX, Q, aY int32
	var q, aZ, a0, R, j, a1, a2, S, a3, D, a4, T, k, g, a5, U int32
	var a6, a7, a8, r, a9, ba, V, W, bb, bc, E, bd, be, bf, s, bg int32
	var F, bh, bi, t, u, v, bj, bk, bl, bm, bn, bo, e, bp, bq, br int32
	_ = be
	l = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	w = l0
	h = l1
	x = l2
	n = l3
	G = l
	H = l
	I = l
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = l
i:
	aq = m.G1
	if aq != 0 {
		goto j
	}
	y = base.B2i32(w == h)
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	z = H
m:
	c = w
	J = y
	f = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = m.G1
	if as != 0 {
		goto o
	}
	o = base.B2i32(c == 0)
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	B = o
r:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(i == L) != 0 {
		goto s
	}
	q = B
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	R = q
v:
	j = R
b:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	D = j
x:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	k = D
	g = f
z:
	a5 = m.G1
	U = 0
	if g&base.B2i32(a5 == U) == U {
		goto A
	}
	W = k
B:
	bb = m.G1
	if bb == 0 {
		goto C
	}
	E = W
D:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	s = g
c:
	bg = m.G1
	if bg == 0 {
		goto G
	}
d:
	bi = m.G1
	if bi == 0 {
		goto H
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
	w = ac
	h = ai
	x = ad
	n = ae
	G = af
	H = ag
	I = ah
	goto g
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = v
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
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
	y = G
	goto k
l:
	if y != 0 {
		goto d
	}
	z = n + 4
	goto m
o:
	o = J
	goto p
q:
	if o != 0 {
		j = o
		goto b
	}
	K = c & 3
	if K != 0 {
		j = K
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = au & 1
	if A != 0 {
		j = A
		goto b
	}
	B = A
	goto r
s:
	aw = m.G1
	if aw == 2 {
		goto I
	}
	p = c
J:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto K
	}
	N = 0
L:
	if base.B2i32(aD == 0)|base.B2i32(N == 0) != 0 {
		goto M
	}
	O = p
N:
	aN = m.G1
	if aN == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G1
	if aY == 1 {
		t = B
		u = f
		v = 0
		goto a
	}
	q = Q
	goto t
I:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	p = aC
	goto J
P:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + P
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + P
	Q = 0
	goto e
K:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	N = aK
	goto L
M:
	C = 0
	m.StepsLeft = b - 1
	aL = Fn5014(m, p, 3028, C, C)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto P
	}
	O = aL
	goto N
O:
	Q = base.B2i32(O == 0)
	goto e
u:
	a0 = base.B2i32(q == 0)
	if q == 0 {
		s = f
		goto c
	}
	R = a0
	goto v
w:
	m.StepsLeft = b - 1
	a2 = Fn2832(m, c)
	a = m.M
	b = m.StepsLeft
	S = 1
	a3 = m.G1
	if a3 == S {
		t = j
		u = f
		v = S
		goto a
	}
	D = a2
	goto x
y:
	if D != 0 {
		s = f
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	k = T
	g = base.B2i32(T == 0)
	goto z
A:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 2) != 0 {
		goto Q
	}
	r = k
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	V = r
T:
	W = V
	goto B
Q:
	m.StepsLeft = b - 1
	a7 = Fn4428(m, c, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = k
		u = g
		v = 2
		goto a
	}
	r = a7
	goto R
S:
	ba = base.B2i32(r == 0)
	if r == 0 {
		s = g
		goto c
	}
	V = ba
	goto T
C:
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	E = bc
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn1428(m, E, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		t = E
		u = g
		v = 3
		goto a
	}
	goto F
G:
	F = c + x
	bh = base.B2i32(h != F)
	if h != F {
		c = F
		J = bh
		f = s
		goto n
	}
	goto d
H:
	m.StepsLeft = b
	return 0
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var o, p, N, q, r, h, b, s, O, P, f, t, u, g, v, w int32
	var x, y, z, c, A, d, i, Q, j, R, S, B, C, T, D, k int32
	var E, F, G, H, I, U, J, V, K, W, X, L, l, n int32
	var Y int64
	if uint32(l3) <= uint32(l2) {
		n = l2
		goto a
	}
	o = l0 + 468
	p = l0 + 464
	N = base.I32_div_s(l1-l0-24, int32(11))
	q = l1 + 80
	r = l1 + 84
	h = l2
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == 0 {
		n = h
		goto a
	}
	s = b + 40
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P - 1
	f = b + 28
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = t & 231
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l1
	Y = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = Y
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(g)
	v = 4
	w = *(*int32)(unsafe.Add(a, uint32(b+44)))
	x = w + v
	y = base.I32_rem_u_s(x, g)
	if y != 0 {
		goto c
	}
	z = 0
d:
	c = z + x
	*(*int32)(unsafe.Add(a, uint32(b+v))) = c
	A = b + 18
	d = base.I32_div_u_s(w-c+65536, g)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(d)
	i = 0
	base.MemoryFill(m, b+60, i, int32(256))
	base.MemoryFill(m, b+2108, i, int32(512))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	j = d * Q
	if t&32 == i {
		goto e
	}
	B = d
	C = u
f:
	T = C & 223
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	D = 52
	k = b + D
	*(*int32)(unsafe.Add(a, uint32(k))) = l1 + 56
	E = l1 + 60
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(d)
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G
	H = 4
	*(*int32)(unsafe.Add(a, uint32(c+H))) = c + j
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	I = l1 + D
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	J = l1 + H
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = V + K
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = W + K
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	L = 65535
	*(*int32)(unsafe.Add(a, uint32(r))) = X + B&L
	l = d&L + h
	if uint32(l) < uint32(l3) {
		h = l
		goto b
	}
	n = l
a:
	m.StepsLeft = e
	return n
c:
	z = g - y
	goto d
e:
	if j != 0 {
		goto g
	}
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	B = S
	C = R
	goto f
g:
	base.MemoryFill(m, c, int32(0), j)
	goto h
}
func Fn3066(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	r = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[37]))
	if ap == 0 {
		goto C
	}
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	F = ar + 616
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if as != 0 {
		G = F
		goto z
	}
	goto x
y:
	at = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn3067(m, c, h)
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
	Fn3067(m, c, h)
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
func Fn3215(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, at, au, av, aw, ax, d, ay, az, aA, aB, aC, aD, aE, i, z int32
	var X, l, A, n, o, aF, aG, aH, aI, aJ, aK, aL, p, aM, aN, Y int32
	var B, Z, aO, aP, q, aQ, aR, C, aa, aS, ab, aT, aU, r, ac, ad int32
	var ae, aV, af, ag, s, D, aW, ah, t, aX, aY, aZ, a0, a1, f, a2 int32
	var a3, a4, a5, a6, a7, u, E, F, G, H, ai, a8, a9, ba, bb, bc int32
	var bd, be, aj, bf, bg, I, bh, ak, bi, bj, al, bk, bl, bm, bn, bo int32
	var bp, bq, g, br, bs, bt, am, bu, J, bv, h, K, L, bw, N, bx int32
	var by, an, bz, j, bA, ao, v, O, k, ap, w, bB, aq, bC, bD, ar int32
	var bE, x, bF, bG, bH, as, bI, y, bJ, P, Q, R, S, T, U, V int32
	var W, bK, bL, bM, bN, bO, bP, e, bQ, bR, bS int32
	c = 0
	at = m.G1
	if at == 2 {
		goto d
	}
	i = l0
	z = c
	X = c
	l = c
	A = c
	n = c
	o = c
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	p = c
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	q = X
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	s = z
	D = q
k:
	aW = m.G1
	ah = 0
	if base.B2i32(aW == ah)|base.B2i32(p == ah) != 0 {
		goto l
	}
	J = i
m:
	bv = m.G1
	if bv == 0 {
		y = J
		goto a
	}
	h = J
	K = s
	L = D
n:
	bw = m.G1
	if bw != 0 {
		goto o
	}
	N = 0
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	j = n
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	ao = K
	v = L
	O = o
t:
	k = ao
	ap = l
	w = N
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto v
	}
	x = ap
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
	as = x
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	y = h
a:
	bJ = m.G1
	if bJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 28
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ay
	z = az
	X = aA
	l = aE
	A = aB
	n = aC
	o = aD
	goto e
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = W
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
	m.StepsLeft = b
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = aL
	goto g
h:
	aN = m.G0
	Y = 16
	B = aN - Y
	m.G0 = B
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	aO = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aP = Fn6941(m, aO)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + Y
	q = base.B2i32(aP != 0)
	goto i
j:
	if q != 0 {
		h = i
		K = z
		L = q
		goto n
	}
	aR = m.G0
	C = aR - 16
	m.G0 = C
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	aS = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn6958(m, aS)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto B
	}
	r = 0
C:
	m.G0 = C + 16
	ac = 0
	ad = base.B2i32(r&1 == ac)
	if ad == ac {
		goto D
	}
	m.StepsLeft = b - 1
	aV = Fn6298(m, r)
	a = m.M
	b = m.StepsLeft
	af = ad
	ag = aV
E:
	s = ag
	D = af
	goto k
B:
	aT = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+32)))
	r = aU
	goto C
D:
	ae = r << 8
	af = ae
	ag = ae | 14
	goto E
l:
	t = 0
	aX = m.G1
	if aX == 2 {
		goto F
	}
	u = i
	E = s
	F = t
	G = t
	H = 2082
	ai = t
G:
	a8 = m.G1
	if a8 == 2 {
		goto H
	}
	aj = t
I:
	bf = m.G1
	if bf == 0 {
		goto J
	}
	I = ai
K:
	bh = m.G1
	ak = 0
	if base.B2i32(bh == ak)|base.B2i32(aj == ak) != 0 {
		goto L
	}
	al = u
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		P = i
		Q = s
		R = D
		S = l
		T = A
		U = n
		V = o
		W = 0
		goto b
	}
	J = am
	goto m
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = a2
	E = a3
	F = a4
	G = a5
	H = a6
	ai = a7
	goto G
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	am = 0
	goto c
H:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	aj = be
	goto I
J:
	m.StepsLeft = b - 1
	bg = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	I = bg
	goto K
L:
	m.StepsLeft = b - 1
	bi = Fn2194(m, u, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto O
	}
	al = bi
	goto M
N:
	am = al
	goto c
o:
	N = A
	goto p
q:
	m.StepsLeft = b - 1
	by = Fn3157(m, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bz = m.G1
	if bz == an {
		P = h
		Q = K
		R = L
		S = l
		T = N
		U = n
		V = o
		W = an
		goto b
	}
	j = by
	goto r
s:
	ao = 0
	v = j + 12
	O = j + 20
	goto t
v:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if aq&8192 == 0 {
		goto P
	}
	if uint32(int32(uint32(aq)>>15)&127) <= uint32(k) {
		y = h
		goto a
	}
	ar = v
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(ar+w)))
	x = bE
	goto w
P:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if bC <= k {
		y = h
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = bD
	goto Q
x:
	m.StepsLeft = b - 1
	bG = Fn7129(m, x)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		P = h
		Q = k
		R = v
		S = x
		T = w
		U = j
		V = O
		W = 2
		goto b
	}
	as = bG
	goto y
z:
	k = k + 1
	ap = as
	w = w + 4
	goto u
A:
	m.StepsLeft = b
	return y
}
func Fn3216(m *base.Module, l0 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = az
	A = aA
	W = aB
	l = aF
	n = aC
	o = aD
	p = aE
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
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	aP = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	aQ = Fn6941(m, aP)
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
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	aT = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aa = Fn6958(m, aT)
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
	aW = Fn6298(m, s)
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
	H = 2082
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
	bh = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	I = bh
	goto I
J:
	m.StepsLeft = b - 1
	bj = Fn2194(m, v, E, F, G, H, I)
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
	by = Fn3282(m)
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
	bG = Fn7129(m, y)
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
func Fn3279(m *base.Module, l0 int32, l1 int32) int32 {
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
	var ai, cb, B, cc, cd, ce, cf, cg, O, ch, ci, cj, ck, f, aU, l int32
	var aV, cl, cm, cn, co, cp, cq, cr, aW, cs, aX, r, aj, ak, ct, cu int32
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
	bJ = Fn1919(m, I)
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
	bM = *(*int32)(unsafe.Add(a, _consts[17]))
	if bM <= ay {
		ad = 0
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[18])))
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
	aU = B
	l = 1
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
	r = aU
	aj = B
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
	ci = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+8))
	f = ch
	aU = ck
	l = cj
	aV = ci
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
	r = f + 16
	aj = aX & 8192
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
	Fn5875(m, f, C, a4, l)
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
	cT = *(*int32)(unsafe.Add(a, _consts[11]))
	S = cT
	T = i + 16
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16808520, T)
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
	cY = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = cY
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16852090, i)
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
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, S, T, U, V, W, q, X, Y, Z, c, r, F, aa, ab, ac int32
	var ad, ae, af, ag, d, ah, j, ai, s, e, aj, G, t, ak, H, al int32
	var am, k, an, ao, n, o, ap, aq, I, ar, u, as, f, l, at, au int32
	var av, J, v, aw, ax, p, ay, az, aA, w, x, aB, y, aC, aD, aE int32
	var aF, aG, K, aH, aI, L, N, aJ, aK, aL, aM, aN, aO, aP, O, aQ int32
	var aR, z, P, A, B, aS, Q, aT, aU, aV, aW, aX, aY, aZ, a0, R int32
	var a1, a2, a3, a4, a5, a6, C, a7, a8, a9, g, h, i, ba, bb, bc int32
	var bd, be, bf, D, bg, bh, bi int32
	E = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	r = l1
	F = E
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	d = E
g:
	ah = m.G1
	if ah != 0 {
		goto h
	}
	j = base.B2i32(c == 0)
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	e = j
k:
	aj = m.G1
	if e != 0 {
		goto l
	}
	G = 1
m:
	t = 0
	ak = m.G1
	if base.B2i32(ak == t)|base.B2i32(d == t) != 0 {
		goto n
	}
	H = t
o:
	if H != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	n = c
	o = e
s:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	u = n
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	f = u
	l = o
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	J = f
	v = l
z:
	aw = m.G1
	if aw == 0 {
		goto A
	}
	p = J
B:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	w = p
	x = v
F:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	C = w
J:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	a9 = m.G1
	if a9 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = X
	r = Z
	F = Y
	goto e
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = i
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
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
	d = ag
	goto g
h:
	j = F
	goto i
j:
	if j != 0 {
		f = c
		l = j
		goto b
	}
	if c&3 != 0 {
		f = c
		l = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		f = c
		l = s
		goto b
	}
	e = base.B2i32(s&16415 != 16389)
	goto k
l:
	G = aj
	goto m
n:
	H = G
	goto o
p:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		g = c
		h = e
		i = 0
		goto a
	}
	goto q
r:
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k == 0 {
		J = k
		v = e
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if an < 0 {
		w = k
		x = e
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, _consts[47]))
	n = k
	o = ao
	goto s
t:
	m.StepsLeft = b - 1
	aq = Fn3394(m, o, r, 0, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	ar = m.G1
	if ar == I {
		g = n
		h = o
		i = I
		goto a
	}
	u = aq
	goto u
v:
	m.StepsLeft = b
	return u
w:
	m.StepsLeft = b - 1
	Fn2455(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		g = f
		h = l
		i = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
	p = ax
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		g = p
		h = v
		i = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	y = 0
	aC = m.G1
	if aC == 2 {
		goto N
	}
	L = y
	N = y
O:
	aJ = m.G1
	if aJ == 2 {
		goto P
	}
	O = y
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
	A = L
	B = N
S:
	aS = m.G1
	Q = 0
	if base.B2i32(aS == Q)|base.B2i32(O == Q) != 0 {
		goto T
	}
U:
	aU = m.G1
	if aU == 0 {
		goto V
	}
c:
	a4 = m.G1
	if a4 == 1 {
		g = w
		h = x
		i = 4
		goto a
	}
	goto H
N:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aI
	N = aH
	goto O
W:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(R))) = B
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = A
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto c
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto Q
R:
	aR = m.G0
	z = aR - 16
	m.G0 = z
	P = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	A = P
	B = z
	goto S
T:
	m.StepsLeft = b - 1
	Fn6440(m, A)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto W
	}
	goto U
V:
	m.G0 = B + 16
	goto c
I:
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
	C = a6
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, C, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = C
		h = x
		i = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ae, af, ag, ah, ai, w, aj, ak, al, am, d, K, k, L, an int32
	var ao, ap, aq, ar, as, at, g, au, N, x, e, av, O, h, P, aw int32
	var i, ax, D, ay, y, l, az, Q, R, aA, aB, z, S, T, U, n int32
	var o, f, c, aC, A, V, W, E, p, aD, aE, X, aF, F, aG, aH int32
	var q, Y, aI, aJ, aK, aL, aM, Z, G, B, H, I, aN, aa, ab, ac int32
	var ad, aO, aP, J, aQ, aR, aS, r, s, t, u, v, aT, aU, aV, aW int32
	var aX, aY, C, aZ, a0, a1 int32
	j = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	d = l0
	K = j
	k = j
	L = j
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	g = j
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	x = K
	e = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	h = x
	P = j
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	y = h
	l = k
m:
	az = m.G1
	Q = 0
	if base.B2i32(az == Q)|base.B2i32(g == Q) != 0 {
		goto n
	}
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	T = d
	U = e
q:
	n = T
	o = y
	f = l
	c = U
b:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	E = n
	p = o
s:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	F = E
u:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto v
	}
	q = base.B2i32(F == 0)
w:
	if q != 0 {
		goto x
	}
	Y = 1
y:
	if Y != 0 {
		goto z
	}
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM != 0 {
		goto D
	}
	Z = c
E:
	G = q
	B = Z
	H = f
	I = c
c:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	aa = G
	ab = B
	ac = H
	ad = I
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	J = aa
I:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	aS = m.G1
	if aS == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	al = *(*int32)(unsafe.Add(a, uint32(w)+8))
	am = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d = aj
	K = ak
	k = am
	L = al
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = v
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	g = at
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = base.B2i32(N == 0)
	e = N
	goto i
j:
	if x != 0 {
		aa = d
		ab = x
		ac = k
		ad = e
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	h = O
	P = base.B2i32(O == 0)
	goto k
l:
	if P != 0 {
		n = d
		o = h
		f = k
		c = e
		goto b
	}
	if d == h {
		n = d
		o = h
		f = k
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ax = base.B2i32(i == 0)
	if i == 0 {
		n = d
		o = ax
		f = i
		c = e
		goto b
	}
	D = 0
	ay = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ay < D {
		n = d
		o = D
		f = i
		c = e
		goto b
	}
	y = D
	l = i
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	Fn3407(m, l, R)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == R {
		r = d
		s = y
		t = l
		u = e
		v = 0
		goto a
	}
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	S = base.B2i32(z == 0)
	if z == 0 {
		G = S
		B = y
		H = l
		I = z
		goto c
	}
	T = S
	U = z
	goto q
r:
	A = 0
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = base.B2i32(V < A)
	if V < A {
		G = W
		B = A
		H = f
		I = c
		goto c
	}
	E = W
	p = A
	goto s
t:
	m.StepsLeft = b - 1
	aE = Fn6465(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aF = m.G1
	if aF == X {
		r = E
		s = p
		t = f
		u = c
		v = X
		goto a
	}
	F = aE
	goto u
v:
	q = F
	goto w
x:
	Y = aG
	goto y
z:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	goto A
M:
	m.StepsLeft = b - 1
	Fn3410(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = q
		s = p
		t = f
		u = c
		v = 2
		goto a
	}
	goto N
B:
	m.StepsLeft = b - 1
	Fn3407(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		r = q
		s = p
		t = f
		u = c
		v = 3
		goto a
	}
	goto C
D:
	Z = p
	goto E
F:
	m.StepsLeft = b
	return B
H:
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	J = aP
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = J
		s = ab
		t = ac
		u = ad
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3611(m *base.Module, l0 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bi = Fn3673(m, u, o, ae)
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
	bm = Fn2502(m, 3355, d, 3356, v)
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
	*(*int32)(unsafe.Add(a, _consts[48])) = 0 - c>>1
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
	bQ = Fn4279(m, w, ao)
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
	ca = Fn6455(m, q, 2135, f, 0)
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
	ce = Fn6455(m, q, 2135, A, au)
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
func Fn3614(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, g, C, D, E, F, G, H, I, i int32
	var J, K, c, L, j, N, O, P, Q, R, S, T, d, U, V, W int32
	var X, Y, Z, aa, ab, k, ac, ad, ae, af, ag, ah, ai, e, aj, ak int32
	var al, am, an, ao, ap, aq, l, ar, as, n, at, au, av, aw, ax, ay int32
	var o, az, aA, aB, aC, aD, p, aE, f, aF, q, r, aG, aH, aI, aJ int32
	var aK, s, aL, aM, aN, aO, aP, h, aQ, t, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ, a0, a1 int32
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	i = 0
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	c = g
h:
	L = m.G1
	j = 0
	if base.B2i32(L == j)|base.B2i32(i == j) != 0 {
		goto i
	}
	t = c
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
l:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + u
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + u
	m.StepsLeft = b
	return 0
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = K
	goto h
i:
	N = m.G1
	if N == 2 {
		goto m
	}
	d = c
n:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto o
	}
	k = 0
p:
	if base.B2i32(U == 0)|base.B2i32(k == 0) != 0 {
		goto q
	}
	f = d
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = m.G1
	if aQ == 1 {
		goto l
	}
	t = h
	goto j
m:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto n
t:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + s
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + s
	h = 0
	goto a
o:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto p
q:
	ac = m.G1
	if ac == 2 {
		goto u
	}
	e = d
v:
	aj = m.G1
	ak = m.G1
	if ak == 2 {
		goto w
	}
	l = 0
x:
	if base.B2i32(aj == 0)|base.B2i32(l == 0) != 0 {
		goto y
	}
	n = e
z:
	at = m.G1
	if at == 0 {
		p = n & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = m.G1
	if aE == 1 {
		goto t
	}
	f = p
	goto r
u:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto v
A:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + o
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + o
	p = 0
	goto b
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto x
y:
	m.StepsLeft = b - 1
	ar = m.Wasi_snapshot_preview1.Fd_sync(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto A
	}
	n = ar
	goto z
s:
	q = 0
	if f == q {
		h = q
		goto a
	}
	if f == 76 {
		goto B
	}
	r = f
C:
	*(*int32)(unsafe.Add(a, _consts[48])) = r
	h = -1
	goto a
B:
	r = 28
	goto C
k:
	m.StepsLeft = b
	return t
}
func Fn3615(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, g, C, D, E, F, G, H, I, i int32
	var J, K, c, L, j, N, O, P, Q, R, S, T, d, U, V, W int32
	var X, Y, Z, aa, ab, k, ac, ad, ae, af, ag, ah, ai, e, aj, ak int32
	var al, am, an, ao, ap, aq, l, ar, as, n, at, au, av, aw, ax, ay int32
	var o, az, aA, aB, aC, aD, p, aE, f, aF, q, r, aG, aH, aI, aJ int32
	var aK, s, aL, aM, aN, aO, aP, h, aQ, t, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ, a0, a1 int32
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	i = 0
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	c = g
h:
	L = m.G1
	j = 0
	if base.B2i32(L == j)|base.B2i32(i == j) != 0 {
		goto i
	}
	t = c
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto d
l:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + u
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + u
	m.StepsLeft = b
	return 0
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	c = K
	goto h
i:
	N = m.G1
	if N == 2 {
		goto m
	}
	d = c
n:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto o
	}
	k = 0
p:
	if base.B2i32(U == 0)|base.B2i32(k == 0) != 0 {
		goto q
	}
	f = d
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aQ = m.G1
	if aQ == 1 {
		goto l
	}
	t = h
	goto j
m:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto n
t:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + s
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + s
	h = 0
	goto a
o:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ab
	goto p
q:
	ac = m.G1
	if ac == 2 {
		goto u
	}
	e = d
v:
	aj = m.G1
	ak = m.G1
	if ak == 2 {
		goto w
	}
	l = 0
x:
	if base.B2i32(aj == 0)|base.B2i32(l == 0) != 0 {
		goto y
	}
	n = e
z:
	at = m.G1
	if at == 0 {
		p = n & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = m.G1
	if aE == 1 {
		goto t
	}
	f = p
	goto r
u:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = ai
	goto v
A:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + o
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + o
	p = 0
	goto b
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto x
y:
	m.StepsLeft = b - 1
	ar = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto A
	}
	n = ar
	goto z
s:
	q = 0
	if f == q {
		h = q
		goto a
	}
	if f == 76 {
		goto B
	}
	r = f
C:
	*(*int32)(unsafe.Add(a, _consts[48])) = r
	h = -1
	goto a
B:
	r = 8
	goto C
k:
	m.StepsLeft = b
	return t
}
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	aE = *(*int32)(unsafe.Add(a, _consts[31]))
	y = aE
	goto W
X:
	J = 0
	m.StepsLeft = b - 1
	Fn2345(m, y, 16819254, J)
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
	Fn3691(m, c, r)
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
	be = Fn4279(m, t, O)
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
	Fn3691(m, c, u)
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
	Fn2455(m, c)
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
	bz = *(*int32)(unsafe.Add(a, _consts[11]))
	A = bz
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, A, 16949624, 0)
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
func Fn3771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, aj, ak, al, am, c, an, ao, ap, aq, ar, as, at, l, h int32
	var K, L, N, O, P, au, av, aw, ax, ay, az, aA, v, aB, Q, w int32
	var R, x, y, n, z, j, k, d, aC, S, A, i, aD, o, B, p int32
	var T, q, U, C, V, r, s, D, aE, W, X, aF, aG, e, aH, t int32
	var Y, Z, u, aa, E, F, aI, ab, G, H, I, J, aJ, ac, aK, aL int32
	var ad, ae, af, ag, ah, aM, aN, aO, aP, aQ, aR, f, aS, aT, aU int32
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	l = l0
	h = l1
	K = g
	L = g
	N = g
	O = g
	P = g
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	v = g
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	n = K
	z = L
	j = N
	k = O
	d = P
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	A = n
	i = z
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	r = A
	s = i
	D = j
l:
	aE = m.G1
	W = 0
	if base.B2i32(aE == W)|base.B2i32(v == W) != 0 {
		goto m
	}
	e = r
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	Y = D
	Z = d
p:
	u = e
	aa = s
	E = Y
	F = Z
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	G = u
	H = aa
	I = E
	J = F
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = an
	h = at
	K = ao
	L = ap
	N = aq
	O = ar
	P = as
	goto d
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ah
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 28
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
	v = aA
	goto f
g:
	Q = 4
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(w+Q)))
	x = (R + w + 12) & 3
	if x != 0 {
		goto v
	}
	y = 0
w:
	n = base.B2i32(uint32(y^2147483647) <= uint32(h))
	z = x
	j = R
	k = w
	d = y
	goto h
v:
	y = Q - x
	goto w
i:
	if n != 0 {
		G = n
		H = z
		I = j
		J = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	A = base.B2i32(uint32(S) < uint32(d+(h+j)))
	i = S
	goto j
k:
	if A == 0 {
		goto x
	}
	o = h + 7
	B = base.B2i32(uint32(o) <= uint32(i))
	if B == 0 {
		goto y
	}
	C = i
	V = B
z:
	r = C + 12
	s = C
	D = V
	goto l
x:
	u = k
	aa = i
	E = j
	F = d
	goto q
y:
	p = i
	T = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1073741823 <= uint32(p) {
		G = o
		H = p
		I = T
		J = d
		goto a
	}
	q = p << 1
	U = base.B2i32(uint32(q) < uint32(o))
	if uint32(q) < uint32(o) {
		p = q
		T = U
		goto A
	}
	C = q
	V = U
	goto z
m:
	X = 1
	m.StepsLeft = b - 1
	aF = Fn2889(m, r, X)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == X {
		ad = r
		ae = s
		af = D
		ag = d
		ah = 0
		goto b
	}
	e = aF
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	Y = t
	Z = t
	goto p
r:
	ab = E + F
	*(*int32)(unsafe.Add(a, uint32(u+4))) = ab + h
	m.StepsLeft = b
	return u + ab + 12
s:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aK = m.G1
	if aK == ac {
		ad = G
		ae = H
		af = I
		ag = J
		ah = ac
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3924(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, J, K, L, N, O, f, P, Q, R, S, T, U, V, l, i int32
	var v, w, x, y, z, W, X, Y, Z, aa, ab, ac, o, ad, ae, d int32
	var A, b, p, B, C, D, j, k, e, q, af, ag, ah, n, r, s int32
	var t, u, ai, E, aj, ak, al, am, F, G, an, H, ao, ap, I, aq int32
	var ar, as, at, au, av, g, aw, ax, ay int32
	_ = aj
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	l = l0
	i = l1
	v = h
	w = h
	x = h
	y = h
	z = h
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = h
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = v
	r = w
	s = x
	t = y
	u = z
h:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(o == E) != 0 {
		goto i
	}
j:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto k
	}
	F = base.B2i32(n <= 0)
l:
	if F != 0 {
		goto m
	}
	G = 1
n:
	if G != 0 {
		goto o
	}
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = P
	i = Q
	v = R
	w = S
	x = V
	y = T
	z = U
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = I
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 28
	m.StepsLeft = c
	return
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
	d = ae - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A&32768 == 0 {
		goto s
	}
	b = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if 128 <= uint32(b) {
		goto t
	}
	p = b
u:
	j = p
	k = p
	e = 0
a:
	q = 1
	af = (k<<(uint(q)%32) | q) << (uint(e) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-e+15))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = j
	r = ah
	s = d + (e ^ -1) + 16
	t = d
	u = e + q
	goto h
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(b)
	B = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		j = b
		k = B
		e = 1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(B)
	C = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		j = b
		k = C
		e = 2
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(C)
	D = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		j = b
		k = D
		e = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(D)
	j = b
	k = 0
	e = 4
	goto a
s:
	p = int32(uint32(A)>>16) & 15
	goto u
i:
	m.StepsLeft = c - 1
	aj = Fn5919(m, r, s, u)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		I = 0
		goto b
	}
	goto j
k:
	F = n
	goto l
m:
	G = al
	goto n
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	goto p
v:
	m.StepsLeft = c - 1
	Fn3086(m, i, 2440, l)
	a = m.M
	c = m.StepsLeft
	H = 1
	ao = m.G1
	if ao == H {
		I = H
		goto b
	}
	goto w
q:
	m.G0 = t + 16
	goto r
}
func Fn3985(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var c, N, O, P, Q, R, d, S, T, U, V, W, X, Y, b, t int32
	var u, v, w, x, y, Z, aa, ab, ac, ad, ae, af, z, ag, k, ah int32
	var l, ai, A, B, C, aj, ak, al, am, g, D, an, h, E, F, G int32
	var H, i, n, o, p, q, r, ao, I, ap, aq, J, ar, s, K, L int32
	var as, at, au, av, aw, ax, ay, az, e, aA, aB, aC int32
	var j int64
	c = 0
	N = m.G1
	if N == 2 {
		goto a
	}
	b = l0
	t = c
	u = c
	v = c
	w = c
	x = c
	y = c
b:
	Z = m.G1
	if Z == 2 {
		goto c
	}
	z = c
d:
	ag = m.G1
	if ag == 0 {
		goto e
	}
	i = t
	n = u
	o = v
	p = w
	q = x
	r = y
f:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(z == I) != 0 {
		goto g
	}
	J = i
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 28
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = S
	t = T
	u = Y
	v = U
	w = V
	x = W
	y = X
	goto b
j:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
	m.StepsLeft = f
	return 0
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = af
	goto d
e:
	j = *(*int64)(unsafe.Add(a, uint32(b+16)))
	k = base.I32_wrap_i64(j)
	if k&1 == 0 {
		goto k
	}
	l = base.I32_wrap_i64(int64(uint64(j) >> 56))
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	A = 0
	if A < l {
		goto m
	}
	B = A
n:
	C = B << 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+86))))
	if aj&128 == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+80)))
	am = *(*int32)(unsafe.Add(a, uint32(al+24)))
	g = am
p:
	D = int32(uint32(g+31) >> 5)
	if j&1 == 0 {
		goto q
	}
	h = base.I32_wrap_i64(int64(uint64(j) >> 56))
r:
	E = 0
	if E < h {
		goto s
	}
	F = E
t:
	G = 0
	if G < h {
		goto u
	}
	H = G
v:
	i = g + H
	n = g + D + F
	o = C
	p = g
	q = ai - C
	r = D
	goto f
k:
	ah = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = ah
	goto l
m:
	B = l + 1
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b+88)))
	g = ak & 8191
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(k+12)))
	h = an
	goto r
s:
	F = h + 1
	goto t
u:
	H = h + 1
	goto v
g:
	m.StepsLeft = f - 1
	ap = Fn2965(m, q, n, 4, i)
	a = m.M
	f = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto j
	}
	J = ap
	goto h
i:
	s = J + o
	K = r << 2
	if K != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	L = b + 86
	as = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	at = as | 64
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(at)
	m.StepsLeft = f
	return s
w:
	base.MemoryFill(m, p<<2+s, int32(0), K)
	goto x
}
func Fn4022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, as, at, au, av, aw, l, ax, ay, az, aA, aB, e, T, U, V int32
	var W, aC, aD, aE, aF, aG, aH, aI, X, aJ, aK, Y, aL, A, h, f int32
	var aM, aN, Z, B, aa, ab, aO, ac, aP, C, d, s, i, aQ, ad, D int32
	var ae, aR, E, F, af, ag, aS, t, G, u, aT, ah, ai, aU, aV, aW int32
	var aX, aY, H, aZ, a0, a1, v, g, aj, a2, a3, a4, a5, a6, a7, a8 int32
	var w, a9, ba, I, c, bb, ak, J, bc, al, bd, be, x, bf, bg, bh int32
	var y, bi, bj, am, bk, K, bl, z, L, bm, bn, bo, an, bp, N, O int32
	var P, bq, br, bs, bt, bu, bv, Q, bw, bx, by, ao, bz, R, bA, n int32
	var o, p, bB, S, bC, j, bD, ap, q, bE, bF, bG, aq, ar, bH, bI int32
	var bJ, bK, bL, bM, bN, r, bO, bP, bQ int32
	k = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	e = l0
	T = k
	U = k
	V = k
	W = k
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	X = k
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	A = U
	h = V
	f = W
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	Z = A
m:
	B = e
	aa = T
	ab = Z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if aO == 0 {
		goto o
	}
	d = B
	s = aa
	i = ab
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	t = d
	G = s
	u = i
r:
	aT = m.G1
	ah = 0
	if base.B2i32(aT == ah)|base.B2i32(X == ah) != 0 {
		goto s
	}
	R = t
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	n = R
	o = G
	p = u
a:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	ap = n
w:
	q = ap
b:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	aq = q
y:
	ar = aq
z:
	bH = m.G1
	if bH == 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = ax
	T = aB
	U = aA
	V = ay
	W = az
	goto g
B:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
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
	X = aI
	goto i
j:
	aK = m.G0
	Y = aK - 16
	m.G0 = Y
	aL = *(*int32)(unsafe.Add(a, _consts[49]))
	A = base.B2i32(e == 0)
	h = Y
	f = aL
	goto k
l:
	if A != 0 {
		q = e
		goto b
	}
	aN = base.B2i32(e == f)
	if e == f {
		q = e
		goto b
	}
	Z = aN
	goto m
o:
	ac = B + 4
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = *(*int32)(unsafe.Add(a, uint32(aP+32)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	d = C
	s = base.B2i32(C == 0)
	i = ac
	goto p
q:
	if s != 0 {
		n = d
		o = s
		p = i
		goto a
	}
	ad = d & 3
	if ad != 0 {
		n = d
		o = ad
		p = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 5 {
		n = d
		o = D
		p = i
		goto a
	}
	ae = d + 16
	if D&8192 != 0 {
		goto C
	}
	E = ae
D:
	m.StepsLeft = b - 1
	F = Fn8207(m, E, 16951075)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		n = d
		o = F
		p = i
		goto a
	}
	af = F + 4
	ag = E - af
	aS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = ag + aS
	G = ag
	u = af
	goto r
C:
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = aR
	goto D
s:
	ai = 0
	aU = m.G1
	if aU == 2 {
		goto E
	}
	v = u
	g = t
	aj = ai
F:
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	w = ai
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	c = aj
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	J = v
L:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(w == al) != 0 {
		goto M
	}
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	x = J
d:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	y = x
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(w == 1) != 0 {
		goto R
	}
	K = y
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	z = K
	L = g
U:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(w == 2) != 0 {
		goto V
	}
	an = z
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bz = m.G1
	if bz == 1 {
		goto B
	}
	R = ao
	goto t
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = aZ
	g = a1
	aj = a0
	goto F
c:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = P
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ao = 0
	goto e
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	w = a8
	goto H
I:
	ba = m.G0
	I = ba - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 1610612736
	c = I
	goto J
K:
	if v != 0 {
		x = v
		goto d
	}
	ak = 16976656
	if g == 0 {
		x = ak
		goto d
	}
	J = ak
	goto L
M:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		N = J
		O = g
		P = 0
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	bg = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bh)
	y = c + 4
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn5883(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bk = m.G1
	if bk == am {
		N = y
		O = g
		P = am
		goto c
	}
	K = bj
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	z = c + 4
	L = c + 30
	goto U
V:
	m.StepsLeft = b - 1
	bn = Fn5867(m, 18654384, z, L)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		N = z
		O = L
		P = 2
		goto c
	}
	an = bn
	goto W
X:
	m.G0 = c + 32
	ao = an
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	ar = R
	goto z
v:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S+86))))
	if bC&32 == 0 {
		q = S
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(S+104)))
	if j == 0 {
		q = j
		goto b
	}
	bD = base.B2i32(j != f)
	if j != f {
		B = j
		aa = o
		ab = bD
		goto n
	}
	ap = j
	goto w
x:
	bF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+32)))
	aq = bG
	goto y
A:
	m.G0 = h + 16
	m.StepsLeft = b
	return ar
}
func Fn4098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ad, ae, af, ag, ah, g, ai, aj, ak, al, am, d, I, h, J int32
	var i, an, ao, ap, aq, ar, as, at, e, au, av, K, aw, u, v, ax int32
	var ay, C, D, L, N, O, az, P, Q, w, aA, R, S, aB, aC, j int32
	var aD, k, E, aE, T, c, aF, F, aG, aH, x, aI, aJ, aK, l, y int32
	var n, aL, aM, aN, z, aO, U, aP, aQ, aR, aS, aT, aU, aV, aW, G int32
	var aX, aY, aZ, a0, a1, a2, a3, V, a4, W, a5, H, a6, X, a7, a8 int32
	var a9, ba, bb, bc, bd, Y, be, bf, bg, bh, bi, bj, bk, A, Z, aa int32
	var ab, bl, bm, bn, ac, B, bo, o, p, q, r, s, bp, bq, br, bs int32
	var bt, bu, t, bv, bw, bx int32
	f = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	d = l0
	I = f
	h = f
	J = f
	i = f
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	e = f
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	u = I
	v = J
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	w = u
k:
	aA = m.G1
	R = 0
	if base.B2i32(aA == R)|base.B2i32(e == R) != 0 {
		goto l
	}
	j = d
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	k = j
	E = w
c:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	c = E
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	x = k
r:
	aI = m.G1
	if aI == 0 {
		goto s
	}
	l = x
	y = h
	n = i
t:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	z = y
v:
	aO = m.G1
	if z != 0 {
		goto w
	}
	U = 1
x:
	if U == 0 {
		B = l
		goto b
	}
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	A = l
	Z = c
	aa = z
	ab = n
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	ac = A
D:
	B = ac
b:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = ai
	I = aj
	h = am
	J = ak
	i = al
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	e = at
	goto g
h:
	av = m.G0
	K = av - 16
	m.G0 = K
	aw = *(*int32)(unsafe.Add(a, _consts[36]))
	u = aw
	v = K
	goto i
j:
	if u != 0 {
		k = d
		E = u
		goto c
	}
	ay = m.G0
	C = 16
	D = ay - C
	m.G0 = D
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L+28)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	az = *(*int32)(unsafe.Add(a, uint32(N+C)))
	P = *(*int32)(unsafe.Add(a, uint32(az+32)))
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
	aB = Fn5044(m, d, S)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == S {
		o = d
		p = w
		q = h
		r = i
		s = 0
		goto a
	}
	j = aB
	goto m
n:
	if j&1 == 0 {
		A = j
		Z = w
		aa = h
		ab = i
		goto B
	}
	B = j >> 1
	goto b
o:
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = T
	c = T
	goto p
q:
	F = 1
	m.StepsLeft = b - 1
	aG = Fn4093(m, c, k, F, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == F {
		o = k
		p = c
		q = h
		r = i
		s = F
		goto a
	}
	x = aG
	goto r
s:
	if x != 6 {
		B = x
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+76)))
	aK = *(*int32)(unsafe.Add(a, _consts[50]))
	l = 6
	y = aJ
	n = aK
	goto t
u:
	m.StepsLeft = b - 1
	aM = Fn4428(m, y, n)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		o = l
		p = c
		q = y
		r = n
		s = 2
		goto a
	}
	z = aM
	goto v
w:
	U = aO
	goto x
y:
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	G = c
G:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	V = 0
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	H = G
K:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(V == X) != 0 {
		goto L
	}
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
O:
	bj = m.G1
	if bj == 1 {
		o = l
		p = c
		q = z
		r = n
		s = 3
		goto a
	}
	goto z
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	G = aW
	goto G
P:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + Y
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + Y
	goto O
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = a3
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(W+16))) = 6
	a5 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	H = a5
	goto K
L:
	m.StepsLeft = b - 1
	Fn8012(m, H)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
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
	bm = Fn4254(m, A)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		o = A
		p = Z
		q = aa
		r = ab
		s = 4
		goto a
	}
	ac = bm
	goto D
E:
	m.G0 = v + 16
	m.StepsLeft = b
	return B
}
func Fn4149(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, e, f, K, L int32
	var N, ak, al, am, an, ao, ap, aq, g, ar, as, y, at, au, O, j int32
	var d, u, av, P, aw, ax, ay, az, Q, h, aA, R, aB, aC, c, aD int32
	var aE, S, aF, aG, T, k, l, aH, aI, aJ, z, aK, aL, aM, aN, aO int32
	var v, aP, aQ, aR, aS, A, B, U, V, aT, aU, aV, aW, aX, aY, aZ int32
	var W, a0, a1, w, a2, C, D, E, a3, X, Y, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, x, bd, be, bf, bg, bh, bi, bj, Z, F, bk, G int32
	var H, I, bl, bm, J, bn, bo, bp, n, o, p, q, r, bq, br, bs int32
	var bt, bu, bv, s, bw, bx, by int32
	_, _ = aE, a4
	t = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = l0
	f = l1
	K = t
	L = t
	N = t
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	g = t
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	j = K
	d = L
	u = N
j:
	av = m.G1
	P = 0
	if base.B2i32(av == P)|base.B2i32(g == P) != 0 {
		goto k
	}
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	h = j
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	c = e
p:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	k = f
	l = d
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Z = c
z:
	F = Z
b:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	G = F
	H = k
	I = l
c:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	J = G
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	m.StepsLeft = b
	return
e:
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
	e = af
	f = aj
	K = ag
	L = ah
	N = ai
	goto f
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = r
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = u
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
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
	g = aq
	goto h
i:
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	y = e + 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if at&32 != 0 {
		goto G
	}
	O = y
H:
	j = y
	d = as
	u = O
	goto j
G:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	O = au
	goto H
k:
	m.StepsLeft = b - 1
	Fn4143(m, d, f)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		n = e
		o = f
		p = j
		q = d
		r = 0
		goto a
	}
	goto l
m:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ay&32 != 0 {
		goto I
	}
	Q = j
J:
	h = base.B2i32(Q != u)
	goto n
I:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = az
	goto J
o:
	if h != 0 {
		G = e
		H = f
		I = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aB = base.B2i32(d != R)
	if d != R {
		G = aB
		H = f
		I = d
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	c = aC
	goto p
q:
	m.StepsLeft = b - 1
	aE = Fn5919(m, c, u, d)
	a = m.M
	b = m.StepsLeft
	S = 1
	aF = m.G1
	if aF == S {
		n = c
		o = f
		p = h
		q = d
		r = S
		goto a
	}
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	k = base.B2i32(T == 0)
	l = T
	goto t
u:
	if k != 0 {
		F = c
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aI < 1024 {
		F = c
		goto b
	}
	goto v
w:
	z = 0
	aK = m.G1
	if aK == 2 {
		goto K
	}
	A = l
	B = c
	U = z
	V = z
L:
	aT = m.G1
	if aT == 2 {
		goto M
	}
	W = z
N:
	a0 = m.G1
	if a0 == 0 {
		goto O
	}
	C = B
	D = U
	E = V
P:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(W == X) != 0 {
		goto Q
	}
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		n = c
		o = k
		p = h
		q = l
		r = 2
		goto a
	}
	goto x
K:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	A = aP
	B = aQ
	U = aS
	V = aR
	goto L
T:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = D
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	goto d
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	W = aZ
	goto N
O:
	a1 = m.G0
	w = a1 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = B
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	C = a2
	D = w + 12
	E = w
	goto P
Q:
	Y = 1
	m.StepsLeft = b - 1
	a4 = Fn7065(m, A, C, Y, D)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == Y {
		goto T
	}
	goto R
S:
	m.G0 = E + 16
	goto d
y:
	m.StepsLeft = b - 1
	bi = Fn5882(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		n = c
		o = k
		p = h
		q = l
		r = 3
		goto a
	}
	Z = bi
	goto z
A:
	m.StepsLeft = b
	return
B:
	bm = *(*int32)(unsafe.Add(a, _consts[51]))
	J = bm
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16822679, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = J
		o = H
		p = h
		q = I
		r = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4180(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = Fn1919(m, e)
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
	bg = Fn4447(m, g, 5, 16845851, 3377)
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
	bl = Fn5968(m, w, o)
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
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bo != 0 {
		K = am
		goto ab
	}
	y = am
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16852035, 0)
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
	Fn2345(m, K, 16821241, 0)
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
	bH = Fn1920(m, N)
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
func Fn4234(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, ay, az, aA, aB, aC, F, aD, aE, aF, b, W, X, aG, aH, aI int32
	var aJ, aK, aL, aM, f, aN, aO, Y, l, d, aP, aQ, n, aR, Z, aa int32
	var aS, aT, aU, aV, aW, G, aX, aY, aZ, g, H, ab, a0, a1, a2, a3 int32
	var a4, a5, a6, ac, a7, h, a8, ad, ae, a9, ba, o, bb, af, bc, bd int32
	var p, be, bf, bg, bh, bi, bj, I, bk, bl, bm, J, bn, q, bo, ag int32
	var ah, bp, bq, ai, aj, br, bs, r, bt, ak, bu, bv, bw, bx, by, K int32
	var bz, bA, bB, i, L, al, bC, bD, bE, bF, bG, bH, bI, am, bJ, j int32
	var bK, an, ao, bL, bM, s, bN, ap, bO, bP, t, bQ, bR, bS, bT, bU int32
	var bV, N, bW, bX, bY, O, aq, bZ, u, b0, ar, b1, e, b2, v, b3 int32
	var b4, b5, b6, b7, b8, w, b9, ca, cb, cc, x, P, Q, R, cd, ce int32
	var cf, cg, ch, ci, cj, ck, as, at, cl, cm, au, cn, co, cp, cq, cr int32
	var cs, ct, y, cu, cv, cw, av, cx, k, cy, aw, S, z, cz, T, ax int32
	var cA, cB, U, cC, cD, cE, A, B, C, D, cF, cG, cH, cI, cJ, cK int32
	var V, cL, cM, cN int32
	E = 0
	ay = m.G1
	if ay == 2 {
		goto i
	}
	b = l0
	W = E
	X = E
j:
	aG = m.G1
	if aG == 2 {
		goto k
	}
	f = E
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	l = W
	d = X
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	n = l
p:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(f == Z) != 0 {
		goto q
	}
	q = n
r:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	ah = q
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	r = ah
v:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	u = r
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	e = u
a:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	v = e
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	k = v
C:
	cy = m.G1
	if cy != 0 {
		goto D
	}
	if k == 10 {
		T = b
		ax = k
		goto E
	}
	aw = base.B2i32(k&-3 != 0)
F:
	S = k
	z = aw
g:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	T = z
	ax = S
E:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	U = d
I:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = aD
	W = aF
	X = aE
	goto j
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = D
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = C
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	m.StepsLeft = c
	return 0
k:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	f = aM
	goto l
m:
	aO = m.G0
	Y = aO - 16
	m.G0 = Y
	l = base.B2i32(b&1 == 0)
	d = Y
	goto n
o:
	if l != 0 {
		ah = l
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	n = aQ
	goto p
q:
	aa = 0
	aS = m.G1
	if aS == 2 {
		goto M
	}
	g = n
	H = 60
	ab = aa
N:
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	ac = aa
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	h = ab
R:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ac == ad) != 0 {
		goto S
	}
	o = g
T:
	bb = m.G1
	if bb == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		A = b
		B = n
		C = d
		D = 0
		goto b
	}
	q = J
	goto r
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g = aX
	H = aY
	ab = aZ
	goto N
V:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ae
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	J = 0
	goto c
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ac = a6
	goto P
Q:
	if g != 0 {
		h = 0
		goto R
	}
	J = 1
	goto c
S:
	ae = 0
	m.StepsLeft = c - 1
	a9 = Fn6971(m, g, H, ae)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto V
	}
	o = a9
	goto T
U:
	if o == 0 {
		p = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if af == 0 {
		p = h
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bc&15 == 7 {
		p = h
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(uint32(bd)>>20) & 1
d:
	J = p
	goto c
s:
	ag = base.B2i32(q == 0)
	if q == 0 {
		e = ag
		goto a
	}
	S = ag
	z = int32(uint32(b) >> 31)
	goto g
u:
	bq = base.B2i32(b == 0)
	if b == 0 {
		e = bq
		goto a
	}
	ai = b & 2
	if ai != 0 {
		e = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	br = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		e = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	r = bs
	goto v
w:
	ak = 0
	bu = m.G1
	if bu == 2 {
		goto W
	}
	i = r
	L = 60
	al = ak
X:
	bC = m.G1
	if bC == 2 {
		goto Y
	}
	am = ak
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	j = al
ab:
	bK = m.G1
	an = 0
	if base.B2i32(bK == an)|base.B2i32(am == an) != 0 {
		goto ac
	}
	s = i
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = 1
	bZ = m.G1
	if bZ == aq {
		A = b
		B = r
		C = d
		D = aq
		goto b
	}
	u = O
	goto x
W:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	i = bz
	L = bA
	al = bB
	goto X
af:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	O = 0
	goto e
Y:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	am = bI
	goto Z
aa:
	if i != 0 {
		j = 0
		goto ab
	}
	O = 1
	goto e
ac:
	ao = 0
	m.StepsLeft = c - 1
	bL = Fn6971(m, i, L, ao)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto af
	}
	s = bL
	goto ad
ae:
	if s == 0 {
		t = j
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ap == 0 {
		t = j
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bO&15 == 7 {
		t = j
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(uint32(bP)>>20) & 1
f:
	O = t
	goto e
y:
	ar = base.B2i32(u == 0)
	if u == 0 {
		e = ar
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	S = ar
	z = base.B2i32(b1&32 == 0)
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	v = d + 12
	goto A
B:
	b4 = m.G1
	if b4 == 2 {
		goto ag
	}
	x = b
	P = 60
	Q = 1
	R = v
ah:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto ai
	}
	as = 0
aj:
	if base.B2i32(cd == 0)|base.B2i32(as == 0) != 0 {
		goto ak
	}
	au = x
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cx = m.G1
	if cx == 1 {
		A = b
		B = v
		C = d
		D = 2
		goto b
	}
	k = av
	goto C
ag:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = b9
	P = ca
	Q = cb
	R = cc
	goto ah
an:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = at
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	av = 0
	goto h
ai:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	as = ck
	goto aj
ak:
	at = 0
	m.StepsLeft = c - 1
	cl = Fn6990(m, x, P, Q, R, 10, at)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto an
	}
	au = cl
	goto al
am:
	av = au
	goto h
D:
	aw = b
	goto F
G:
	m.G0 = d + 16
	m.StepsLeft = c
	return z
H:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = cB
	goto I
J:
	m.StepsLeft = c - 1
	Fn1830(m, T, U, 16825143)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		A = T
		B = ax
		C = U
		D = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4269(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = Fn4270(m, g, c)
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
	aG = Fn1672(m, e, c)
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
	u = 2596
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
	a3 = Fn2852(m, v)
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
	a6 = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	H = a6
	goto R
S:
	m.StepsLeft = b - 1
	a8 = Fn6480(m, u, C, G, D, 0, H)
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
	bn = Fn6978(m, c, 42, ad, w)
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
	br = Fn6978(m, f, 45, ae, d)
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
func Fn4296(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	an = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bx = Fn6977(m, A, h, 140, B)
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
	if bC != 2718 {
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
	bE = Fn6978(m, h, 140, R, k)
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
	F = 2596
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
	cd = Fn2852(m, G)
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
	cg = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	Z = cg
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn6480(m, F, U, Y, V, 0, Z)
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
	cw = *(*int32)(unsafe.Add(a, _consts[55]))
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
	cz = Fn6292(m, 16815624, 5)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = aa
	goto aw
G:
	aJ = 0
	m.StepsLeft = b - 1
	cD = Fn6978(m, q, H, aJ, aJ)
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
	cW = *(*int32)(unsafe.Add(a, _consts[53]))
	af = cW
	goto aC
aD:
	aO = 0
	m.StepsLeft = b - 1
	Fn2345(m, af, 16921984, aO)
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
func Fn4319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aL, aM, aN, aO, aP, p, aQ, aR, aS, aT, d, q, r, ac, aU int32
	var aV, aW, aX, aY, aZ, a0, h, a1, a2, ad, i, a3, ae, I, a4, a5 int32
	var a6, a7, a8, J, a9, ba, bb, c, af, ag, bc, bd, be, bf, bg, bh int32
	var bi, j, bj, bk, ah, K, k, bl, bm, ai, aj, ak, s, bn, al, bo int32
	var bp, L, bq, g, am, br, an, bs, f, l, bt, bu, ao, bv, t, bw int32
	var N, u, bx, by, bz, ap, O, aq, bA, P, ar, bB, bC, Q, bD, bE int32
	var bF, v, w, x, bG, bH, bI, bJ, bK, bL, R, bM, bN, bO, as, bP int32
	var e, bQ, bR, bS, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, at, au, b6, b7, av, b8, b9, ca, cb, cc, cd, aw, ce, cf int32
	var cg, ch, ci, ax, ay, cj, z, ck, cl, cm, cn, co, cp, az, cq, cr int32
	var S, T, cs, ct, cu, cv, cw, cx, cy, cz, aA, cA, cB, cC, cD, cE int32
	var cF, cG, aB, cH, cI, cJ, cK, cL, cM, A, cN, U, n, cO, V, aC int32
	var cP, cQ, W, aD, cR, cS, X, aE, cT, cU, aF, B, cV, Y, Z, aG int32
	var o, C, cW, aH, aa, cX, aI, aJ, aK, ab, cY, cZ, c0, D, E, F int32
	var c1, c2, c3, c4, c5, c6, G, c7, c8, c9 int32
	H = 0
	aL = m.G1
	if aL == 2 {
		goto k
	}
	d = l0
	q = l1
	r = H
	ac = H
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	h = H
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	i = ac
p:
	a3 = m.G1
	ae = 0
	if base.B2i32(a3 == ae)|base.B2i32(h == ae) != 0 {
		goto q
	}
	e = q
r:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	z = r
t:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	aK = e
	ab = z
x:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aQ
	q = aT
	r = aS
	ac = aR
	goto l
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = F
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	h = a0
	goto n
o:
	a2 = m.G0
	ad = a2 - 16
	m.G0 = ad
	i = ad
	goto p
q:
	I = 0
	a4 = m.G1
	if a4 == 2 {
		goto B
	}
	c = q
	af = I
	ag = I
C:
	bc = m.G1
	if bc == 2 {
		goto D
	}
	j = I
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	K = af
	k = ag
G:
	bl = m.G1
	if bl|K == 0 {
		goto H
	}
	s = K
I:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(j == al) != 0 {
		goto J
	}
	L = c
K:
	bq = m.G1
	if bq == 0 {
		O = L
		aq = s
		goto L
	}
	g = L
	am = s
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	f = g
	l = am
d:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
	t = l
P:
	bw = m.G1
	if base.B2i32(bw == 0)&base.B2i32(t == 2) != 0 {
		P = f
		ar = t
		goto Q
	}
	N = f
	u = t
R:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 2) != 0 {
		goto S
	}
	ap = N
T:
	O = ap
	aq = u
L:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	P = O
	ar = aq
Q:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	Q = P
W:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
Y:
	bF = m.G1
	if bF == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bP = m.G1
	if bP == 1 {
		D = q
		E = r
		F = 0
		goto a
	}
	e = as
	goto r
B:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c = a9
	af = bb
	ag = ba
	goto C
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = x
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	as = 0
	goto e
D:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	j = bi
	goto E
F:
	bk = m.G0
	ah = bk - 16
	m.G0 = ah
	K = base.B2i32(c&255 == 14)
	k = ah
	goto G
H:
	bm = base.B2i32(c == 0)
	if c == 0 {
		f = c
		l = bm
		goto d
	}
	ai = c & 3
	if ai != 0 {
		f = c
		l = ai
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = base.B2i32(aj&31 != 20)
	if aj&31 != 20 {
		g = c
		am = ak
		goto M
	}
	s = ak
	goto I
J:
	m.StepsLeft = b - 1
	bo = Fn6285(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		v = c
		w = s
		x = 0
		goto b
	}
	L = bo
	goto K
N:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = base.B2i32(an&31 != 5)
	if an&31 != 5 {
		f = g
		l = bs
		goto d
	}
	N = g
	u = g
	goto R
O:
	m.StepsLeft = b - 1
	bu = Fn4449(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		v = f
		w = l
		x = ao
		goto b
	}
	t = bu
	goto P
S:
	m.StepsLeft = b - 1
	by = Fn6294(m, u)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		v = N
		w = u
		x = 2
		goto b
	}
	ap = by
	goto T
U:
	m.G0 = k + 16
	as = O
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	Q = bC
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16845794, k)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		v = Q
		w = ar
		x = 3
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	y = d
ab:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	at = 0
ad:
	if base.B2i32(bY == 0)|base.B2i32(at == 0) != 0 {
		goto ae
	}
	av = y
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 1
	cj = m.G1
	if cj == ay {
		D = e
		E = r
		F = ay
		goto a
	}
	z = ax
	goto t
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	y = bX
	goto ab
ah:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aw
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aw
	ax = 0
	goto f
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	at = b5
	goto ad
ae:
	au = 1
	m.StepsLeft = b - 1
	b6 = Fn1784(m, y, au, 10)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == au {
		goto ah
	}
	av = b6
	goto af
ag:
	ax = av
	goto f
u:
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	S = e
	T = z
aj:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	aA = 0
al:
	if base.B2i32(cs == 0)|base.B2i32(aA == 0) != 0 {
		goto am
	}
g:
	cK = m.G1
	if cK == 1 {
		D = e
		E = z
		F = 2
		goto a
	}
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(az)))
	cr = *(*int32)(unsafe.Add(a, uint32(az)+4))
	S = cr
	T = cq
	goto aj
an:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = T
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = S
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 8
	goto g
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aA = cz
	goto al
am:
	m.StepsLeft = b - 1
	Fn7073(m, T, S)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto an
	}
	goto g
w:
	cM = *(*int32)(unsafe.Add(a, _consts[31]))
	A = 0
	cN = m.G0
	U = cN - 16
	if 174 < uint32(e) {
		goto ao
	}
	n = e
ap:
	if n == 0 {
		Y = A
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(cO) <= uint32(n) {
		Y = A
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	aC = V + 20
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if cP&1 == 0 {
		goto aq
	}
	W = aC
ar:
	aD = int32(uint32(n) >> 9)
	cR = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cR) <= uint32(aD) {
		B = A
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = *(*int32)(unsafe.Add(a, uint32(cS+aD<<2)))
	if X == 0 {
		B = A
		goto i
	}
	aE = X + 20
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if cT&1 != 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cU
at:
	B = aF + n&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
	if B == 0 {
		goto au
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B+4)))
	Y = cV
h:
	Z = Y
av:
	if d == 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	o = d + 4
c:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 0 {
		goto aw
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if cW&8220 != 0 {
		goto ax
	}
	aI = C
ay:
	aJ = aI
az:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aK = Z
	ab = cM
	goto x
ao:
	n = int32(uint32(e) >> 4)
	goto ap
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	W = cQ
	goto ar
as:
	aF = aE
	goto at
au:
	Z = 0
	goto av
j:
	switch d {
	case 0:
		o = 18652948
		goto c
	default:
	case 2:
		goto aA
	case 6:
		goto aB
	}
	if d&1 != 0 {
		goto aC
	}
	aG = 18654428
aD:
	o = aG
	goto c
aB:
	o = 18652944
	goto c
aA:
	o = 18652940
	goto c
aC:
	aG = 18652876
	goto aD
aw:
	aJ = 0
	goto az
ax:
	aH = C
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cX&8220 != 0 {
		aH = aa
		goto aE
	}
	aI = aa
	goto ay
y:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16958430, i)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		D = aK
		E = ab
		F = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4338(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, az, aA, aB, aC, aD, F, aE, aF, aG, b, W, X, aH, aI, aJ int32
	var aK, aL, aM, aN, f, aO, aP, Y, l, d, aQ, aR, n, aS, Z, aa int32
	var aT, aU, aV, aW, aX, G, aY, aZ, a0, g, H, ab, a1, a2, a3, a4 int32
	var a5, a6, a7, ac, a8, h, a9, ad, ae, ba, bb, o, bc, af, bd, be int32
	var p, bf, bg, bh, bi, bj, bk, I, bl, bm, bn, J, bo, q, bp, ag int32
	var ah, bq, br, ai, aj, bs, bt, r, bu, ak, bv, bw, bx, by, bz, K int32
	var bA, bB, bC, i, L, al, bD, bE, bF, bG, bH, bI, bJ, am, bK, j int32
	var bL, an, ao, bM, bN, s, bO, ap, bP, bQ, t, bR, bS, bT, bU, bV int32
	var bW, N, bX, bY, bZ, O, aq, b0, u, b1, ar, b2, e, b3, v, b4 int32
	var b5, b6, b7, b8, b9, w, ca, cb, cc, cd, x, P, Q, R, ce, cf int32
	var cg, ch, ci, cj, ck, cl, as, at, cm, cn, au, co, cp, cq, cr, cs int32
	var ct, cu, y, cv, cw, cx, av, cy, k, cz, aw, S, z, cA, ax, T int32
	var ay, cB, cC, U, cD, cE, cF, A, B, C, D, cG, cH, cI, cJ, cK int32
	var cL, V, cM, cN, cO int32
	E = 0
	az = m.G1
	if az == 2 {
		goto i
	}
	b = l0
	W = E
	X = E
j:
	aH = m.G1
	if aH == 2 {
		goto k
	}
	f = E
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	l = W
	d = X
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	n = l
p:
	aS = m.G1
	Z = 0
	if base.B2i32(aS == Z)|base.B2i32(f == Z) != 0 {
		goto q
	}
	q = n
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	ah = q
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	r = ah
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	u = r
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	e = u
a:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	v = e
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	k = v
C:
	cz = m.G1
	if cz != 0 {
		goto D
	}
	if k == 10 {
		T = b
		ay = k
		goto E
	}
	aw = base.B2i32(k&-3 != 0)
F:
	S = k
	z = aw
g:
	cA = m.G1
	if cA == 0 {
		goto G
	}
	T = z
	ay = S
E:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	U = d
I:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	cF = m.G1
	if cF == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	aF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = aE
	W = aG
	X = aF
	goto j
b:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = D
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = C
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	m.StepsLeft = c
	return 0
k:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto l
m:
	aP = m.G0
	Y = aP - 16
	m.G0 = Y
	l = base.B2i32(b&1 == 0)
	d = Y
	goto n
o:
	if l != 0 {
		ah = l
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	n = aR
	goto p
q:
	aa = 0
	aT = m.G1
	if aT == 2 {
		goto M
	}
	g = n
	H = 60
	ab = aa
N:
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	ac = aa
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	h = ab
R:
	a9 = m.G1
	ad = 0
	if base.B2i32(a9 == ad)|base.B2i32(ac == ad) != 0 {
		goto S
	}
	o = g
T:
	bc = m.G1
	if bc == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		A = b
		B = n
		C = d
		D = 0
		goto b
	}
	q = J
	goto r
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g = aY
	H = aZ
	ab = a0
	goto N
V:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	J = 0
	goto c
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ac = a7
	goto P
Q:
	if g != 0 {
		h = 0
		goto R
	}
	J = 1
	goto c
S:
	ae = 0
	m.StepsLeft = c - 1
	ba = Fn6971(m, g, H, ae)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto V
	}
	o = ba
	goto T
U:
	if o == 0 {
		p = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if af == 0 {
		p = h
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bd&15 == 7 {
		p = h
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(uint32(be)>>20) & 1
d:
	J = p
	goto c
s:
	ag = base.B2i32(q == 0)
	if q == 0 {
		e = ag
		goto a
	}
	S = ag
	z = int32(uint32(b) >> 31)
	goto g
u:
	br = base.B2i32(b == 0)
	if b == 0 {
		e = br
		goto a
	}
	ai = b & 2
	if ai != 0 {
		e = ai
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = base.B2i32(aj&31 != 10)
	if aj&31 != 10 {
		e = bs
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	r = bt
	goto v
w:
	ak = 0
	bv = m.G1
	if bv == 2 {
		goto W
	}
	i = r
	L = 60
	al = ak
X:
	bD = m.G1
	if bD == 2 {
		goto Y
	}
	am = ak
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	j = al
ab:
	bL = m.G1
	an = 0
	if base.B2i32(bL == an)|base.B2i32(am == an) != 0 {
		goto ac
	}
	s = i
ad:
	bO = m.G1
	if bO == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = 1
	b0 = m.G1
	if b0 == aq {
		A = b
		B = r
		C = d
		D = aq
		goto b
	}
	u = O
	goto x
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	i = bA
	L = bB
	al = bC
	goto X
af:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ao
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = j
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	O = 0
	goto e
Y:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	am = bJ
	goto Z
aa:
	if i != 0 {
		j = 0
		goto ab
	}
	O = 1
	goto e
ac:
	ao = 0
	m.StepsLeft = c - 1
	bM = Fn6971(m, i, L, ao)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto af
	}
	s = bM
	goto ad
ae:
	if s == 0 {
		t = j
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ap == 0 {
		t = j
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bP&15 == 7 {
		t = j
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	t = int32(uint32(bQ)>>20) & 1
f:
	O = t
	goto e
y:
	ar = base.B2i32(u == 0)
	if u == 0 {
		e = ar
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	S = ar
	z = base.B2i32(b2&32 == 0)
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	v = d + 12
	goto A
B:
	b5 = m.G1
	if b5 == 2 {
		goto ag
	}
	x = b
	P = 60
	Q = 1
	R = v
ah:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	as = 0
aj:
	if base.B2i32(ce == 0)|base.B2i32(as == 0) != 0 {
		goto ak
	}
	au = x
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cy = m.G1
	if cy == 1 {
		A = b
		B = v
		C = d
		D = 2
		goto b
	}
	k = av
	goto C
ag:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = ca
	P = cb
	Q = cc
	R = cd
	goto ah
an:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = at
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	av = 0
	goto h
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	as = cl
	goto aj
ak:
	at = 0
	m.StepsLeft = c - 1
	cm = Fn6990(m, x, P, Q, R, 10, at)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto an
	}
	au = cm
	goto al
am:
	av = au
	goto h
D:
	aw = b
	goto F
G:
	m.G0 = d + 16
	if z != 0 {
		goto ao
	}
	ax = 0
ap:
	m.StepsLeft = c
	return ax
ao:
	ax = 6
	goto ap
H:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = cC
	goto I
J:
	m.StepsLeft = c - 1
	Fn1830(m, T, U, 16825143)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		A = T
		B = ay
		C = U
		D = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4353(m *base.Module, l0 int32, l1 int32) int32 {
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
	aZ = Fn1653(m, d, c)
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
	ad = ac
	aA = az
	aB = az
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
	p = ad
	e = aA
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
	ad = a9
	aA = cr
	aB = cs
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
	p = ae
	e = U
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	ct = Fn8148(m, e, p+8)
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
	bm = Fn1649(m, V)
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
	bp = Fn1619(m, y)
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
	bs = Fn1653(m, o, z)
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
	bI = Fn4239(m, h, d, 60)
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
	b4 = Fn1656(m, A, T, 2)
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
func Fn4413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, d, p, X, Y, aM int32
	var aN, aO, aP, aQ, aR, aS, h, aT, aU, q, Z, e, aa, G, aV, ab int32
	var aW, ac, H, ad, aX, ae, af, I, i, aY, ag, J, aZ, a0, a1, a2 int32
	var a3, ah, a4, a5, g, ai, a6, a7, a8, a9, ba, bb, bc, K, bd, aj int32
	var r, ak, be, s, bf, al, bg, bh, L, bi, j, am, bj, bk, N, bl int32
	var bm, an, bn, ao, bo, ap, aq, ar, bp, bq, br, bs, bt, bu, as, bv int32
	var bw, bx, O, by, c, bz, at, P, bA, t, u, bB, Q, bC, bD, au int32
	var bE, f, av, aw, bF, ax, k, v, bG, ay, R, bH, az, aA, w, S int32
	var bI, bJ, bK, x, T, U, bL, aB, V, W, y, bM, l, z, A, bN int32
	var aC, bO, bP, B, C, D, E, bQ, bR, bS, bT, bU, bV, F, bW, bX int32
	var bY int32
	n = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	d = l0
	p = l1
	X = n
	Y = n
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	h = n
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = X
	aa = n
	G = Y
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	I = p
	i = G
o:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(h == ag) != 0 {
		goto p
	}
	c = I
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	t = d
	u = i
s:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	au = t
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	w = au
	S = u
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	x = w
	T = c
	U = S
A:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)&base.B2i32(x < aB) != 0 {
		l = x
		z = T
		A = U
		goto c
	}
	V = x
	W = T
	y = U
e:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	l = V
	z = W
	A = y
c:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bP = m.G1
	if bP == 0 {
		goto E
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
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aI
	p = aJ
	X = aL
	Y = aK
	goto i
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = E
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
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
	h = aS
	goto k
l:
	aU = m.G0
	q = aU - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 2849
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Z
	e = q
	aa = base.B2i32(d <= 0)
	G = Z
	goto m
n:
	if aa != 0 {
		x = d
		T = p
		U = G
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d<<2+p-4)))
	aW = m.G0
	ac = 16
	H = aW - ac
	m.G0 = H
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ad
	aX = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	ae = Fn6940(m, aX)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + ac
	af = base.B2i32(ae == 0)
	if ae == 0 {
		l = d
		z = af
		A = ab
		goto c
	}
	I = af
	i = ab
	goto o
p:
	J = 0
	aZ = m.G1
	if aZ == 2 {
		goto F
	}
	g = i
	ai = J
G:
	a6 = m.G1
	if a6 == 2 {
		goto H
	}
	K = J
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	r = ai
	ak = J
K:
	be = m.G1
	if be == 0 {
		goto L
	}
	s = r
M:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(K == al) != 0 {
		goto N
	}
	L = g
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	j = L
	am = s
Q:
	bj = m.G1
	if bj == 0 {
		goto R
	}
	N = am
S:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(K == 1) != 0 {
		goto T
	}
	ao = j
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		B = d
		C = I
		D = i
		E = 0
		goto a
	}
	c = O
	goto q
F:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = a4
	ai = a5
	goto G
f:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ar
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	O = 0
	goto d
H:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	K = bc
	goto I
J:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	r = aj
	ak = aj & 32768
	goto K
L:
	if ak != 0 {
		j = g
		am = r
		goto Q
	}
	s = int32(uint32(r)>>16) & 15
	goto M
N:
	m.StepsLeft = b - 1
	bg = Fn3097(m, g, s)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ap = g
		aq = s
		ar = 0
		goto f
	}
	L = bg
	goto O
P:
	O = L
	goto d
R:
	bk = *(*int32)(unsafe.Add(a, uint32(j+28)))
	N = bk
	goto S
T:
	m.StepsLeft = b - 1
	bm = Fn3097(m, j, N)
	a = m.M
	b = m.StepsLeft
	an = 1
	bn = m.G1
	if bn == an {
		ap = j
		aq = N
		ar = an
		goto f
	}
	ao = bm
	goto U
V:
	O = ao
	goto d
r:
	at = d - 1
	if at != 0 {
		l = at
		z = c
		A = i
		goto c
	}
	P = 2
	bA = base.B2i32(c == P)
	if c == P {
		V = bA
		W = c
		y = P
		goto e
	}
	t = e + 12
	u = e + 8
	goto s
t:
	Q = 1
	m.StepsLeft = b - 1
	bC = Fn1828(m, c, t, Q, u)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == Q {
		B = t
		C = c
		D = u
		E = Q
		goto a
	}
	au = bC
	goto u
v:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = base.I32_rotl(f, int32(31))
	if uint32(av) <= 5 {
		goto W
	}
X:
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	k = f + 4
b:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		goto Y
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if bG&8220 != 0 {
		goto Z
	}
	az = v
aa:
	aA = az
ab:
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	w = bF
	S = f
	goto w
W:
	aw = int32(1) << (uint(av) % 32) & 43
	if aw != 0 {
		V = aw
		W = c
		y = f
		goto e
	}
	goto X
g:
	switch f {
	case 0:
		k = 18652948
		goto b
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if f&1 != 0 {
		goto ae
	}
	ax = 18654428
af:
	k = ax
	goto b
ad:
	k = 18652944
	goto b
ac:
	k = 18652940
	goto b
ae:
	ax = 18652876
	goto af
Y:
	aA = 0
	goto ab
Z:
	ay = v
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bH&8220 != 0 {
		ay = R
		goto ag
	}
	az = R
	goto aa
x:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16959852, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		B = w
		C = c
		D = S
		E = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
C:
	aC = 0
	m.StepsLeft = b - 1
	Fn6954(m, l, aC, aC)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		B = l
		C = z
		D = A
		E = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4443(m *base.Module, l0 int32, l1 int32) int32 {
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
	bZ = Fn6310(m, E)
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
	K = as
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
	L = J
	N = at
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
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ar = ca
	a7 = cb
	as = cd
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
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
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
	co = Fn5965(m, J)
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
	ct = Fn1921(m, L)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cu = m.G1
	if cu == ba {
		au = L
		av = K
		aw = N
		ax = ba
		goto c
	}
	O = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	cw = Fn6288(m, K, N, O, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		au = O
		av = K
		aw = N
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
	V = az
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	W = U
	X = aA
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
	cR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ay = cQ
	bf = cR
	az = cT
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
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aC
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
	c4 = Fn5965(m, U)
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
	c9 = Fn1921(m, W)
	a = m.M
	b = m.StepsLeft
	bi = 1
	da = m.G1
	if da == bi {
		aB = W
		aC = V
		aD = X
		aE = bi
		goto d
	}
	Y = c9
	goto au
av:
	m.StepsLeft = b - 1
	dc = Fn6288(m, V, X, Y, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aB = Y
		aC = V
		aD = X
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
	dL = Fn5867(m, 18620560, ac, bp)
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
	Fn2365(m, 16833444, 0)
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
	Fn2365(m, 16833444, 0)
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
	dY = Fn6285(m, z)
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
	ai = 17900688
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
	bw = 16976656
	if j == 0 {
		ak = bw
		goto m
	}
	aR = bw
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	ez = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	eA = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(eA)
	al = c + 4
	goto a8
a9:
	m.StepsLeft = b - 1
	eC = Fn5883(m, al)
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
	eG = Fn5867(m, 18654384, am, aT)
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
	fa = Fn2384(m, an, a0, a1)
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
	Fn2474(m, a3)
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
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bG = Fn6310(m, A)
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
	G = ah
V:
	b7 = m.G1
	if b7 == 0 {
		goto W
	}
	H = F
	I = ai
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
	bS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ag = bR
	aS = bS
	ah = bU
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
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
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
	b5 = Fn5965(m, F)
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
	ca = Fn1921(m, H)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cb = m.G1
	if cb == aV {
		aj = H
		ak = G
		al = I
		am = aV
		goto c
	}
	J = ca
	goto Z
aa:
	m.StepsLeft = b - 1
	cd = Fn6288(m, G, I, J, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aj = J
		ak = G
		al = I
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
	cM = Fn5867(m, 18620560, O, a1)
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
	Fn2365(m, 16833444, 0)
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
	Fn2365(m, 16833444, 0)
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
	cZ = Fn6285(m, w)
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
	Fn6851(m, T)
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
	dv = Fn6854(m, T, aw, U)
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
	W = 17900816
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
	bc = 16976656
	if i == 0 {
		Y = bc
		goto l
	}
	aC = bc
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d6
	d7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(d7)
	Z = c + 4
	goto aW
aX:
	m.StepsLeft = b - 1
	d9 = Fn5883(m, Z)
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
	ed = Fn5867(m, 18654384, aa, aE)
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
	eH = Fn2384(m, ab, aL, aM)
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
	Fn2474(m, aO)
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
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	z = 16832218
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
	bb = Fn3384(m, t)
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
	bk = Fn2344(m, G, H, E, D, v, z, s)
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
	bA = Fn4221(m, w, 47, 76)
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
func Fn4823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, bc, bd, be, bf, l, bg, bh, bi, bj, bk, u, v, ax, T int32
	var w, bl, bm, bn, bo, bp, bq, br, x, bs, bt, ay, i, bu, az, aA int32
	var bv, bw, bx, by, bz, aB, bA, bB, c, aC, bC, bD, bE, bF, bG, bH int32
	var bI, n, bJ, y, bK, aD, aE, bL, bM, U, aF, bN, V, W, z, X int32
	var bO, aG, aH, bP, bQ, A, bR, aI, bS, bT, aJ, bU, B, bV, bW, C int32
	var bX, bY, bZ, D, b0, b1, b2, E, b3, F, G, H, b4, b5, b6, b7 int32
	var b8, b9, aK, ca, cb, cc, aL, cd, d, ce, I, f, cf, aM, Y, cg int32
	var ch, ci, cj, ck, J, cl, cm, cn, co, g, K, L, Z, cp, cq, cr int32
	var cs, ct, cu, cv, aa, cw, aN, cx, cy, e, cz, ab, cA, cB, aO, cC int32
	var cD, aP, cE, aQ, aR, aS, cF, cG, cH, cI, cJ, cK, N, cL, cM, cN int32
	var ac, aT, cO, ad, cP, cQ, aU, ae, aV, af, cR, aW, cS, o, p, cT int32
	var O, aX, ag, cU, P, cV, cW, cX, cY, cZ, j, c0, c1, c2, c3, c4 int32
	var c5, ah, Q, ai, q, aj, aY, c6, c7, c8, c9, da, db, dc, ak, dd int32
	var de, h, al, R, am, r, df, aZ, an, dg, a0, a1, dh, di, ao, dj int32
	var a2, ap, aq, dk, dl, a3, dm, a4, dn, a5, a6, a7, a8, do, dp, dq int32
	var dr, ds, dt, k, du, dv, dw, a9, dx, S, dy, ba, dz, dA, ar, dB int32
	var dC, as, at, au, av, aw, dD, dE, dF, dG, dH, dI, s, dJ, dK, dL int32
	t = 0
	bb = m.G1
	if bb == 2 {
		goto l
	}
	u = l0
	v = l1
	ax = t
	T = t
	w = t
m:
	bl = m.G1
	if bl == 2 {
		goto n
	}
	x = t
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	i = ax
q:
	bu = m.G1
	az = 0
	if base.B2i32(bu == az)|base.B2i32(x == az) != 0 {
		goto r
	}
	d = v
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	I = u
	f = T
u:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
	ad = w
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	O = I
	aX = d
	ag = f
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(x == 2) != 0 {
		goto z
	}
	S = O
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = bg
	v = bk
	ax = bh
	T = bi
	w = bj
	goto m
c:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aw
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = av
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	m.StepsLeft = b
	return 0
n:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	x = br
	goto o
p:
	bt = m.G0
	ay = bt - 16
	m.G0 = ay
	i = ay
	goto q
r:
	aA = 0
	bv = m.G1
	if bv == 2 {
		goto C
	}
	c = v
	aC = aA
D:
	bC = m.G1
	if bC == 2 {
		goto E
	}
	n = aA
F:
	bJ = m.G1
	if bJ != 0 {
		goto G
	}
	y = base.B2i32(c == 0)
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	X = y
J:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(n == aG) != 0 {
		goto K
	}
	A = X
L:
	bR = m.G1
	if A != 0 {
		goto M
	}
	aI = 1
N:
	if aI == 0 {
		E = c
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	B = c
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	C = A
R:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	D = B
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	E = D
d:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cd = m.G1
	if cd == 1 {
		as = u
		at = v
		au = T
		av = w
		aw = 0
		goto c
	}
	d = aL
	goto s
C:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	c = bA
	aC = bB
	goto D
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = H
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = G
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aL = 0
	goto h
E:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	n = bI
	goto F
G:
	y = aC
	goto H
I:
	if y != 0 {
		z = y
		goto e
	}
	aD = c & 3
	if aD != 0 {
		z = aD
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = base.B2i32(aE&31 != 12)
	if aE&31 != 12 {
		z = bL
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = bM & -2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17997472 {
		E = c
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aF != 0 {
		U = aF
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = bN & -2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 17997600 {
		E = c
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if W != 0 {
		V = W
		goto Z
	}
	z = W
e:
	X = z
	goto J
K:
	aH = 1
	m.StepsLeft = b - 1
	bP = Fn7084(m, c, 3569, aH)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aH {
		F = c
		G = X
		H = 0
		goto a
	}
	A = bP
	goto L
M:
	aI = bR
	goto N
O:
	m.StepsLeft = b - 1
	bT = Fn5890(m, 16877742, 27)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bU = m.G1
	if bU == aJ {
		F = c
		G = A
		H = aJ
		goto a
	}
	B = bT
	goto P
Q:
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	C = bW
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn2349(m, C, B)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		F = B
		G = C
		H = 2
		goto a
	}
	D = bY
	goto T
U:
	m.StepsLeft = b - 1
	Fn2474(m, D)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		F = D
		G = C
		H = 3
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aL = E
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	I = i + 8
	f = 512
	goto u
v:
	aM = 2
	Y = 0
	cg = m.G1
	if cg == aM {
		goto aa
	}
	g = aM
	K = I
	L = Y
	Z = Y
ab:
	cp = m.G1
	if cp == 2 {
		goto ac
	}
	aa = Y
ad:
	cw = m.G1
	aN = 0
	if base.B2i32(cw == aN)|base.B2i32(aa == aN) != 0 {
		goto ae
	}
	e = L
af:
	cz = m.G1
	if cz != 0 {
		goto ag
	}
	ab = base.B2i32(g <= 0)
ah:
	cA = m.G1
	if cA == 0 {
		goto ai
	}
aj:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aa == 1) != 0 {
		goto ak
	}
al:
	cD = m.G1
	if cD == 0 {
		goto am
	}
f:
	cE = m.G1
	if cE == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = 1
	cO = m.G1
	if cO == aT {
		as = I
		at = d
		au = f
		av = w
		aw = aT
		goto c
	}
	ad = ac
	goto w
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = co
	K = cm
	L = cl
	Z = cn
	goto ab
i:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aS
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	ac = 0
	goto g
ac:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aa = cv
	goto ad
ae:
	m.StepsLeft = b - 1
	cx = Fn1414(m, L, g)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aQ = L
		aR = Z
		aS = 0
		goto i
	}
	e = cx
	goto af
ag:
	ab = Z
	goto ah
ai:
	if ab != 0 {
		goto f
	}
	if K == 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1418(m, e, 0, g, K, e)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cC = m.G1
	if cC == aO {
		aQ = e
		aR = ab
		aS = aO
		goto i
	}
	goto al
am:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if aP&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e+12))) = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP&-4161537 | g<<15
	ac = e
	goto g
an:
	ac = e
	goto g
x:
	if d == 0 {
		o = d
		p = f
		goto b
	}
	if d&3 != 0 {
		o = d
		p = f
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ&31 != 12 {
		o = d
		p = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ae = aU & -2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17997472 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aV != 0 {
		ae = aV
		goto ao
	}
	o = d
	p = f
b:
	cT = *(*int32)(unsafe.Add(a, _consts[58]))
	O = cT
	aX = o
	ag = p
	goto y
ap:
	af = d + 20
	if aU&1 != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	aW = cR
ar:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	o = af
	p = cS & 512
	goto b
aq:
	aW = af
	goto ar
z:
	P = 0
	cV = m.G1
	if cV == 2 {
		goto as
	}
	ah = O
	Q = 3185
	ai = P
	q = 2922
	aj = ad
	aY = P
at:
	c6 = m.G1
	if c6 == 2 {
		goto au
	}
	ak = P
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	R = ah
	am = ai
	r = aY
ax:
	df = m.G1
	if R != 0 {
		goto ay
	}
	aZ = 1
az:
	an = 0
	dg = m.G1
	if base.B2i32(dg == an)|base.B2i32(ak == an) != 0 {
		goto aA
	}
	a0 = an
aB:
	if a0 != 0 {
		goto aC
	}
	ao = am
aD:
	dj = m.G1
	if dj == 0 {
		goto aE
	}
	ap = R
	aq = Q
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ak == 1) != 0 {
		goto aG
	}
	a4 = q
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dx = m.G1
	if dx == 1 {
		as = O
		at = aX
		au = ag
		av = ad
		aw = 2
		goto c
	}
	S = a9
	goto A
as:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ah = c0
	Q = c1
	ai = c2
	q = c3
	aj = c4
	aY = c5
	goto at
k:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a8
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	a9 = 0
	goto j
au:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ak = dc
	goto av
aw:
	de = m.G0
	h = de - 32
	m.G0 = h
	al = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	R = base.B2i32(q == al)
	am = al
	r = h
	goto ax
ay:
	aZ = df
	goto az
aA:
	a0 = aZ
	goto aB
aC:
	a1 = 0
	m.StepsLeft = b - 1
	dh = Fn4766(m, q, aj, a1, -1)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a5 = R
		a6 = Q
		a7 = am
		a8 = a1
		goto k
	}
	ao = dh
	goto aD
aE:
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a2
	ap = r + 8
	aq = a2
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn7136(m, 4055, ap, ao, aq)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dm = m.G1
	if dm == a3 {
		a5 = ap
		a6 = aq
		a7 = ao
		a8 = a3
		goto k
	}
	a4 = dl
	goto aH
aI:
	m.G0 = r + 32
	a9 = a4
	goto j
B:
	ba = S + 20
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if dz&1 == 0 {
		goto aJ
	}
	ar = ba
aK:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	dC = ag | dB&65023
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dC)
	m.G0 = i + 16
	m.StepsLeft = b
	return S
aJ:
	dA = *(*int32)(unsafe.Add(a, uint32(ba)))
	ar = dA
	goto aK
}
func Fn4861(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ai, aj, ak, al, am, g, an, ao, ap, aq, ar, as, h, N, O int32
	var P, Q, v, at, au, av, aw, ax, ay, az, p, aA, aB, i, R, aC int32
	var S, aD, w, T, aE, j, U, aF, V, aG, x, W, q, c, e, y int32
	var aH, aI, aJ, r, s, aK, X, z, aL, aM, aN, aO, aP, n, aQ, aR int32
	var aS, aT, aU, A, B, t, Y, Z, aV, aW, aX, aY, aZ, a0, a1, aa int32
	var a2, a3, C, ab, a4, a5, a6, D, E, a7, ac, a8, a9, ad, ba, bb int32
	var bc, bd, be, bf, bg, o, bh, bi, bj, ae, bk, d, bl, af, bm, bn int32
	var F, k, u, bo, bp, ag, bq, br, G, bs, bt, bu, bv, ah, bw, H int32
	var I, J, K, L, bx, by, bz, bA, bB, bC, l, bD, bE, bF int32
	var bG, bH int64
	f = 0
	ai = m.G1
	if ai == 2 {
		goto h
	}
	h = l0
	N = f
	O = f
	P = f
	Q = f
	v = f
i:
	at = m.G1
	if at == 2 {
		goto j
	}
	p = f
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	q = N
	c = O
	e = P
	y = Q
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	r = h
	s = y
o:
	aK = m.G1
	X = 0
	if base.B2i32(aK == X)|base.B2i32(p == X) != 0 {
		goto p
	}
	d = q
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	k = r
	u = v
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
a:
	br = m.G1
	if br == 0 {
		goto w
	}
	G = c
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
b:
	bv = m.G1
	if bv == 0 {
		goto B
	}
C:
	ah = d
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = an
	N = as
	O = ao
	P = ap
	Q = aq
	v = ar
	goto i
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = L
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = K
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return 0
j:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	p = az
	goto k
l:
	if h == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	if R&31 == 5 {
		w = i
		goto G
	}
d:
	if R&8192 != 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i+20)))
	S = aC
I:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	w = aD
G:
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T+84))))
	if aE&64 != 0 {
		x = 2
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(T+28)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if j == 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	if U&31 == 5 {
		x = j
		goto e
	}
f:
	if U&8192 != 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j+20)))
	V = aF
K:
	aG = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = aG
e:
	W = 2
	q = W
	c = w
	e = x
	y = base.B2i32(w != W)
	goto m
F:
	m.StepsLeft = b
	return 2
H:
	S = i + 12
	goto I
J:
	V = j + 12
	goto K
n:
	if base.B2i32(y == 0)&base.B2i32(e == 2) != 0 {
		ah = q
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	r = aJ
	s = aI
	goto o
p:
	z = 0
	aL = m.G1
	if aL == 2 {
		goto L
	}
	A = r
	B = 24
	t = 17997408
	Y = z
	Z = z
M:
	aV = m.G1
	if aV == 2 {
		goto N
	}
	aa = z
O:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
	D = Y
	E = Z
Q:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(aa == ac) != 0 {
		goto R
	}
	ad = t
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = m.G1
	if bk == 1 {
		H = r
		I = q
		J = c
		K = v
		L = 0
		goto c
	}
	d = ae
	goto q
L:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	A = aQ
	B = aR
	t = aS
	Y = aU
	Z = aT
	goto M
U:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	ae = 0
	goto g
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	aa = a1
	goto O
P:
	a3 = m.G0
	C = a3 - 16
	m.G0 = C
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+328)))
	D = a6
	E = C
	goto Q
R:
	m.StepsLeft = b - 1
	a8 = Fn2826(m, D, A, B, t)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto U
	}
	ad = a8
	goto S
T:
	m.G0 = E + 16
	ae = ad
	goto g
r:
	af = d + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bm&1 == 0 {
		goto V
	}
	F = af
W:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	k = F
	u = base.B2i32(c == 0)
	goto s
V:
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	F = bn
	goto W
t:
	if u != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		H = k
		I = d
		J = c
		K = u
		L = ag
		goto c
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = e
	G = base.B2i32(e == 0)
	goto x
y:
	if G != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn2819(m, d, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		H = k
		I = d
		J = G
		K = u
		L = 2
		goto c
	}
	goto b
B:
	bG = *(*int64)(unsafe.Add(a, uint32(s+44)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(s+52)))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = bH
	goto C
E:
	m.StepsLeft = b
	return ah
}
func Fn4974(m *base.Module, l0 int32, l1 int32) {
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
	Fn2867(m, c, s)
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
	Fn2867(m, c, w)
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
	Fn2867(m, c, p)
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
	Fn7227(m, c, d)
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
	Fn7225(m, c, z)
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
	Fn7227(m, c, d)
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
func Fn4982(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bu, bv, bw, bx, by, h, bz, bA, bB, bC, bD, bE, c, aO, aP int32
	var aQ, aR, aS, bF, bG, bH, bI, bJ, bK, bL, aT, bM, aU, bN, Y, Z int32
	var bO, aV, aW, aX, aY, x, aa, bP, bQ, y, z, bR, ab, bS, aZ, ac int32
	var ad, a0, bT, j, bU, bV, A, bW, B, bX, ae, bY, a1, af, ag, a2 int32
	var bZ, k, b0, b1, C, b2, b3, d, e, b4, D, b5, ah, b6, a3, ai int32
	var aj, a4, b7, l, b8, b9, E, ca, F, cb, ak, cc, a5, al, am, a6 int32
	var cd, n, ce, cf, G, cg, H, ch, an, ci, a7, ao, ap, a8, cj, o int32
	var ck, cl, I, cm, J, cn, aq, co, a9, ar, as, ba, cp, p, cq, cr int32
	var K, cs, L, ct, at, cu, bb, au, av, bc, cv, q, cw, cx, N, cy int32
	var O, cz, aw, cA, bd, ax, ay, be, cB, r, cC, cD, P, cE, az, Q int32
	var cF, bf, cG, cH, cI, cJ, cK, cL, cM, s, cN, cO, cP, cQ, cR, cS int32
	var cT, bg, cU, cV, bh, cW, cX, cY, cZ, c0, c1, c2, bi, c3, c4, c5 int32
	var c6, c7, aA, c8, bj, c9, f, da, aB, bk, db, dc, R, dd, aC, de int32
	var bl, aD, aE, bm, df, t, dg, dh, S, di, T, dj, aF, dk, bn, aG int32
	var aH, bo, dl, u, dm, dn, U, do, bp, V, dp, aI, dq, bq, aJ, aK int32
	var br, dr, v, ds, dt, W, du, dv, aL, dw, bs, aM, aN, bt, dx, w int32
	var dy, dz, X, dA, dB, dC, dD, dE, dF, dG, i, dH, dI, dJ int32
	g = 0
	bu = m.G1
	if bu == 2 {
		goto B
	}
	c = l0
	aO = g
	aP = g
	aQ = g
	aR = g
	aS = g
C:
	bF = m.G1
	if bF == 2 {
		goto D
	}
	aT = g
E:
	bM = m.G1
	if bM == 0 {
		goto F
	}
	Y = aO
	Z = aS
G:
	bO = m.G1
	if bO == 0 {
		goto H
	}
	aV = aQ
	aW = aR
I:
	aX = Y
	aY = aP
	x = aV
	aa = aW
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if bP == 0 {
		goto K
	}
	d = aX
	e = aY
L:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	Q = e
N:
	cF = m.G1
	bf = 0
	if base.B2i32(cF == bf)|base.B2i32(aT == bf) != 0 {
		goto O
	}
	bj = Q
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
R:
	f = bj
a:
	da = m.G1
	if da == 0 {
		goto S
	}
A:
	dc = m.G1
	if dc == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
B:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = bz
	aO = bA
	aP = bE
	aQ = bB
	aR = bC
	aS = bD
	goto C
V:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = 0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return
D:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aT = bL
	goto E
F:
	aU = c + 8
	bN = *(*int32)(unsafe.Add(a, uint32(aU)))
	Y = base.B2i32(bN == 0)
	Z = aU
	goto G
H:
	if Y != 0 {
		goto A
	}
	aV = 24
	aW = 0
	goto I
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + bQ
	z = *(*int32)(unsafe.Add(a, uint32(y-12)))
	bR = m.G0
	ab = bR - 16
	m.G0 = ab
	if z == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	if bS != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn8210(m, z)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = ab + 16
	B = *(*int32)(unsafe.Add(a, uint32(y-8)))
	bX = m.G0
	ae = bX - 16
	m.G0 = ae
	if B == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	if bY != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn8210(m, B)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = ae + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(y-24)))
	d = y
	e = b3 - 1
	goto L
W:
	aZ = *(*int32)(unsafe.Add(a, _consts[36]))
	if aZ == 0 {
		goto Y
	}
	j = aZ
Z:
	if j == 0 {
		A = j
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[37]))
	if bU != 0 {
		A = j
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+328)))
	m.StepsLeft = b - 1
	Fn2890(m, bV, z)
	a = m.M
	b = m.StepsLeft
	goto n
b:
	m.StepsLeft = b - 1
	bW = Fn2800(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, bW, z)
	a = m.M
	b = m.StepsLeft
	goto n
Y:
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	ad = 0
	if ac == ad {
		A = ad
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if a0 == 0 {
		A = ad
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	j = bT
	goto Z
X:
	a1 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a1 == 0 {
		goto aa
	}
	k = a1
ab:
	if k == 0 {
		C = k
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b0 != 0 {
		C = k
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+328)))
	m.StepsLeft = b - 1
	Fn2890(m, b1, B)
	a = m.M
	b = m.StepsLeft
	goto o
c:
	m.StepsLeft = b - 1
	b2 = Fn2800(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, b2, B)
	a = m.M
	b = m.StepsLeft
	goto o
aa:
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	ag = 0
	if af == ag {
		C = ag
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if a2 == 0 {
		C = ag
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	k = bZ
	goto ab
M:
	switch e {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
		f = e
		goto a
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		f = az
		goto a
	}
	Q = az
	goto N
ac:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = m.G0
	aw = cz - 16
	m.G0 = aw
	if O == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, _consts[46]))
	if cA != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn8210(m, O)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = aw + 16
	f = e
	goto a
ah:
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ct = m.G0
	at = ct - 16
	m.G0 = at
	if L == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, _consts[46]))
	if cu != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn8210(m, L)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = at + 16
	f = e
	goto a
ag:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cn = m.G0
	aq = cn - 16
	m.G0 = aq
	if J == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, _consts[46]))
	if co != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn8210(m, J)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = aq + 16
	f = e
	goto a
af:
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ch = m.G0
	an = ch - 16
	m.G0 = an
	if H == 0 {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, _consts[46]))
	if ci != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn8210(m, H)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = an + 16
	f = e
	goto a
ae:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	if F == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, _consts[46]))
	if cc != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn8210(m, F)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = ak + 16
	f = e
	goto a
ad:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = m.G0
	ah = b5 - 16
	m.G0 = ah
	if D == 0 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if b6 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn8210(m, D)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = ah + 16
	f = e
	goto a
an:
	a3 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a3 == 0 {
		goto ao
	}
	l = a3
ap:
	if l == 0 {
		E = l
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b8 != 0 {
		E = l
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn2890(m, b9, D)
	a = m.M
	b = m.StepsLeft
	goto u
d:
	m.StepsLeft = b - 1
	ca = Fn2800(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, ca, D)
	a = m.M
	b = m.StepsLeft
	goto u
ao:
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	aj = 0
	if ai == aj {
		E = aj
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if a4 == 0 {
		E = aj
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	l = b7
	goto ap
am:
	a5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a5 == 0 {
		goto aq
	}
	n = a5
ar:
	if n == 0 {
		G = n
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, _consts[37]))
	if ce != 0 {
		G = n
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn2890(m, cf, F)
	a = m.M
	b = m.StepsLeft
	goto t
e:
	m.StepsLeft = b - 1
	cg = Fn2800(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, cg, F)
	a = m.M
	b = m.StepsLeft
	goto t
aq:
	al = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	am = 0
	if al == am {
		G = am
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if a6 == 0 {
		G = am
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	n = cd
	goto ar
al:
	a7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a7 == 0 {
		goto as
	}
	o = a7
at:
	if o == 0 {
		I = o
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, _consts[37]))
	if ck != 0 {
		I = o
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn2890(m, cl, H)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	m.StepsLeft = b - 1
	cm = Fn2800(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, cm, H)
	a = m.M
	b = m.StepsLeft
	goto s
as:
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		I = ap
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if a8 == 0 {
		I = ap
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	o = cj
	goto at
ak:
	a9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a9 == 0 {
		goto au
	}
	p = a9
av:
	if p == 0 {
		K = p
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, _consts[37]))
	if cq != 0 {
		K = p
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn2890(m, cr, J)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	m.StepsLeft = b - 1
	cs = Fn2800(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, cs, J)
	a = m.M
	b = m.StepsLeft
	goto r
au:
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	as = 0
	if ar == as {
		K = as
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if ba == 0 {
		K = as
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	p = cp
	goto av
aj:
	bb = *(*int32)(unsafe.Add(a, _consts[36]))
	if bb == 0 {
		goto aw
	}
	q = bb
ax:
	if q == 0 {
		N = q
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, _consts[37]))
	if cw != 0 {
		N = q
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn2890(m, cx, L)
	a = m.M
	b = m.StepsLeft
	goto q
h:
	m.StepsLeft = b - 1
	cy = Fn2800(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, cy, L)
	a = m.M
	b = m.StepsLeft
	goto q
aw:
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	av = 0
	if au == av {
		N = av
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if bc == 0 {
		N = av
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	q = cv
	goto ax
ai:
	bd = *(*int32)(unsafe.Add(a, _consts[36]))
	if bd == 0 {
		goto ay
	}
	r = bd
az:
	if r == 0 {
		P = r
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, _consts[37]))
	if cC != 0 {
		P = r
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn2890(m, cD, O)
	a = m.M
	b = m.StepsLeft
	goto p
i:
	m.StepsLeft = b - 1
	cE = Fn2800(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, cE, O)
	a = m.M
	b = m.StepsLeft
	goto p
ay:
	ax = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	ay = 0
	if ax == ay {
		P = ay
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if be == 0 {
		P = ay
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(be+12)))
	r = cB
	goto az
O:
	cG = m.G1
	if cG == 2 {
		goto aA
	}
	s = Q
aB:
	cN = m.G1
	if cN == 2 {
		goto aC
	}
	bg = 0
aD:
	cU = m.G1
	if cU|s == 0 {
		goto aE
	}
	cV = m.G1
	bh = 0
	if base.B2i32(cV == bh)|base.B2i32(bg == bh) != 0 {
		goto aF
	}
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c8 = m.G1
	if c8 == 1 {
		goto V
	}
	bj = aA
	goto P
aA:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	s = cM
	goto aB
aI:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + bi
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = s
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + bi
	aA = 0
	goto v
aC:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bg = cT
	goto aD
aE:
	aA = 0
	goto v
aF:
	m.StepsLeft = b - 1
	Fn3406(m, s)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aI
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2893(m, s)
	a = m.M
	b = m.StepsLeft
	aA = 1
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto R
S:
	aB = aa + 1
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	db = base.B2i32(uint32(aB) < uint32(bk))
	if uint32(aB) < uint32(bk) {
		aX = db
		aY = f
		x = x + 56
		aa = aB
		goto J
	}
	goto A
T:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = m.G0
	aC = dd - 16
	m.G0 = aC
	if R == 0 {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, _consts[46]))
	if de != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn8210(m, R)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = aC + 16
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dj = m.G0
	aF = dj - 16
	m.G0 = aF
	if T == 0 {
		goto x
	}
	dk = *(*int32)(unsafe.Add(a, _consts[46]))
	if dk != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn8210(m, T)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = aF + 16
	bp = 16
	V = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	dp = m.G0
	aI = dp - bp
	m.G0 = aI
	if V == 0 {
		goto y
	}
	dq = *(*int32)(unsafe.Add(a, _consts[46]))
	if dq != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn8210(m, V)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = aI + 16
	dv = m.G0
	aL = dv - 16
	m.G0 = aL
	if c == 0 {
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, _consts[46]))
	if dw != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn8210(m, c)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = aL + 16
	goto U
aJ:
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
	if bl == 0 {
		goto aN
	}
	t = bl
aO:
	if t == 0 {
		S = t
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, _consts[37]))
	if dg != 0 {
		S = t
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dh, R)
	a = m.M
	b = m.StepsLeft
	goto w
j:
	m.StepsLeft = b - 1
	di = Fn2800(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, di, R)
	a = m.M
	b = m.StepsLeft
	goto w
aN:
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	aE = 0
	if aD == aE {
		S = aE
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if bm == 0 {
		S = aE
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	t = df
	goto aO
aK:
	bn = *(*int32)(unsafe.Add(a, _consts[36]))
	if bn == 0 {
		goto aP
	}
	u = bn
aQ:
	if u == 0 {
		U = u
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, _consts[37]))
	if dm != 0 {
		U = u
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dn, T)
	a = m.M
	b = m.StepsLeft
	goto x
k:
	m.StepsLeft = b - 1
	do = Fn2800(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, do, T)
	a = m.M
	b = m.StepsLeft
	goto x
aP:
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		U = aH
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bo == 0 {
		U = aH
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	u = dl
	goto aQ
aL:
	bq = *(*int32)(unsafe.Add(a, _consts[36]))
	if bq == 0 {
		goto aR
	}
	v = bq
aS:
	if v == 0 {
		W = v
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, _consts[37]))
	if ds != 0 {
		W = v
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dt, V)
	a = m.M
	b = m.StepsLeft
	goto y
l:
	m.StepsLeft = b - 1
	du = Fn2800(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, du, V)
	a = m.M
	b = m.StepsLeft
	goto y
aR:
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aJ
	aK = 0
	if aJ == aK {
		W = aK
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if br == 0 {
		W = aK
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(br+12)))
	v = dr
	goto aS
aM:
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	if bs == 0 {
		goto aT
	}
	w = bs
aU:
	if w == 0 {
		X = w
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, _consts[37]))
	if dy != 0 {
		X = w
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dz, c)
	a = m.M
	b = m.StepsLeft
	goto z
m:
	m.StepsLeft = b - 1
	dA = Fn2800(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dA, c)
	a = m.M
	b = m.StepsLeft
	goto z
aT:
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aM
	aN = 0
	if aM == aN {
		X = aN
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if bt == 0 {
		X = aN
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	w = dx
	goto aU
}
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, aB, v int32
	var k, c, P, Q, R, S, w, aC, aD, aE, aF, aG, aH, aI, l, aJ int32
	var T, U, V, aK, n, h, g, i, aL, x, W, aM, o, p, j, aN int32
	var X, aO, aP, aQ, aR, aS, y, aT, aU, aV, q, z, A, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, Y, Z, a4, a5, aa, a6, a7, a8, a9, ba, bb int32
	var bc, B, bd, be, bf, ab, bg, C, bh, bi, ac, bj, r, s, t, bk int32
	var bl, bm, bn, bo, bp, D, bq, br, bs, u, E, F, bt, bu, bv, bw int32
	var bx, by, bz, bA, ad, ae, bB, bC, af, bD, bE, bF, bG, bH, bI, bJ int32
	var G, bK, bL, bM, ag, ah, bN, H, bO, ai, aj, ak, al, bP, bQ, I int32
	var bR, bS, bT, am, bU, bV, bW, an, ao, bX, J, K, L, N, O, bY int32
	var bZ, b0, b1, b2, b3, e, b4, b5, b6 int32
	f = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	v = l0
	k = l1
	c = l2
	P = f
	Q = f
	R = f
	S = f
	w = f
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	l = f
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	n = P
	h = Q
	g = R
	i = S
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	o = n
	p = h
	j = w
k:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(l == X) != 0 {
		goto l
	}
	C = o
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	r = C
	s = p
	t = g
o:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	H = t
q:
	bO = m.G1
	if bO == 0 {
		goto r
	}
s:
	ai = r
	aj = s
	ak = H
	al = j
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	I = aj
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	am = k
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 32
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = au
	k = aB
	c = av
	P = ax
	Q = aw
	R = ay
	S = az
	w = aA
	goto e
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = O
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto g
h:
	T = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = c + 16
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	n = base.B2i32(U != aK)
	h = U
	g = V
	i = T
	goto i
j:
	if n != 0 {
		ai = n
		aj = h
		ak = g
		al = w
		goto t
	}
	if h != 0 {
		goto z
	}
	x = 4
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	W = c + 4
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	o = x
	p = W
	j = aM
	goto k
z:
	x = h << 1
	goto A
l:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	q = j
	z = o
	A = 4
C:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto D
	}
	Y = 0
E:
	if base.B2i32(aW == 0)|base.B2i32(Y == 0) != 0 {
		goto F
	}
	aa = q
G:
	a6 = m.G1
	if a6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		J = o
		K = p
		L = g
		N = j
		O = 0
		goto a
	}
	C = ab
	goto m
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 12
	aS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	q = aT
	z = aU
	A = aV
	goto C
I:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	ab = 0
	goto b
D:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Y = a3
	goto E
F:
	Z = 0
	m.StepsLeft = b - 1
	a4 = Fn2965(m, q, z, A, Z)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto I
	}
	aa = a4
	goto G
H:
	ab = aa
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = c + 8
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = bj
	s = ac
	t = bi
	goto o
p:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	u = r
	E = t
	F = 4
K:
	bt = m.G1
	bu = m.G1
	if bu == 2 {
		goto L
	}
	ad = 0
M:
	if base.B2i32(bt == 0)|base.B2i32(ad == 0) != 0 {
		goto N
	}
	af = u
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = 1
	bN = m.G1
	if bN == ah {
		J = r
		K = s
		L = t
		N = j
		O = ah
		goto a
	}
	H = ag
	goto q
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	u = bq
	E = br
	F = bs
	goto K
Q:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ae
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ag = 0
	goto c
L:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ad = bA
	goto M
N:
	ae = 0
	m.StepsLeft = b - 1
	bB = Fn2965(m, u, E, F, ae)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto Q
	}
	af = bB
	goto O
P:
	ag = af
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	goto s
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bQ
	goto v
w:
	m.StepsLeft = b - 1
	bS = Fn5031(m, I, k)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		J = ai
		K = I
		L = ak
		N = al
		O = 2
		goto a
	}
	am = bS
	goto x
y:
	bV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	an = 2
	*(*int32)(unsafe.Add(a, uint32(bV+bW<<(uint(an)%32)))) = v
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(bX+ao<<(uint(an)%32)))) = am
	m.StepsLeft = b
	return 0
}
func Fn5085(m *base.Module, l0 int32) int32 {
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
	bK = Fn7129(m, 2)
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
	cd = Fn4449(m, c, 5, 16845851, 3377)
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
	ch = Fn6297(m, F)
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
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16845794, o)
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
	cA = Fn6285(m, H)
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
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f = cL
	ai = cM
	aj = cN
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
	cW = Fn2944(m, 16)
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
	c1 = Fn2827(m, an, K)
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
	Fn6329(m, as, au, at)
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
func Fn5127(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aI, aJ, aK, aL, aM, F, aN, aO, aP, j, S, T, aQ, aR, aS int32
	var aT, aU, aV, aW, e, aX, aY, U, aZ, q, d, a0, V, r, a1, a2 int32
	var a3, a4, a5, s, a6, a7, a8, a9, t, W, X, Y, ba, bb, bc, bd int32
	var be, bf, bg, Z, bh, bi, aa, bj, G, f, bk, ab, ac, bl, bm, bn int32
	var ad, ae, af, ag, bo, bp, ah, ai, u, H, bq, aj, br, bs, I, bt int32
	var bu, ak, al, J, bv, bw, bx, by, bz, bA, bB, v, bC, bD, bE, am int32
	var bF, k, bG, an, bH, K, bI, bJ, w, bK, bL, x, bM, y, bN, bO int32
	var bP, bQ, bR, l, bS, bT, bU, bV, bW, z, A, ao, ap, aq, bX, bY int32
	var bZ, b0, b1, b2, b3, L, b4, b5, N, ar, as, b6, b7, at, au, b8 int32
	var n, B, O, b9, av, ca, aw, cb, cc, P, cd, Q, ce, cf, ax, cg int32
	var ch, ci, ay, az, cj, ck, cl, aA, aB, cm, cn, co, cp, cq, cr, o int32
	var cs, ct, cu, cv, aC, c, cw, cx, C, cy, aD, cz, cA, cB, aE, cC int32
	var cD, aF, D, cE, aG, cF, cG, E, cH, cI, cJ, cK, aH, cL, cM, g int32
	var h, i, cN, cO, cP, cQ, cR, cS, R, cT, cU, cV int32
	_ = cf
	p = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	j = p
	S = p
	T = p
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	e = p
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	q = S
	d = T
k:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(e == V) != 0 {
		goto l
	}
	k = q
m:
	bG = m.G1
	if k != 0 {
		goto n
	}
	an = 1
o:
	if an != 0 {
		goto p
	}
	aC = j
	c = k
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	C = aC
s:
	cy = m.G1
	if C != 0 {
		goto t
	}
	aD = 1
u:
	if aD != 0 {
		goto v
	}
w:
	cM = m.G1
	if cM == 0 {
		goto x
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
	F = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	aO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = aN
	S = aP
	T = aO
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = i
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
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
	e = aW
	goto i
j:
	aY = m.G0
	U = aY - 32
	m.G0 = U
	aZ = *(*int32)(unsafe.Add(a, _consts[60]))
	q = aZ
	d = U
	goto k
l:
	r = 0
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	t = q
	W = r
	X = r
	Y = r
z:
	ba = m.G1
	if ba == 2 {
		goto A
	}
	Z = r
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	G = W
	f = Y
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	u = G
	H = X
F:
	bq = m.G1
	aj = 0
	if base.B2i32(bq == aj)|base.B2i32(Z == aj) != 0 {
		goto G
	}
	I = u
H:
	bt = m.G1
	if bt == 0 {
		goto I
	}
	al = I
J:
	J = al
b:
	bv = m.G1
	if bv == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		g = j
		h = q
		i = 0
		goto a
	}
	k = am
	goto m
y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a6
	W = a7
	X = a9
	Y = a8
	goto z
L:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	am = 0
	goto c
A:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	Z = bg
	goto B
C:
	bi = m.G0
	aa = bi - 16
	m.G0 = aa
	bj = *(*int32)(unsafe.Add(a, _consts[36]))
	G = bj
	f = aa
	goto D
E:
	if G == 0 {
		goto M
	}
N:
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ad == 10 {
		goto O
	}
	ae = ad
P:
	J = ae
	goto b
Q:
	af = *(*int32)(unsafe.Add(a, _consts[36]))
	if af != 0 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	bo = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	ah = bp
S:
	ai = *(*int32)(unsafe.Add(a, uint32(ah+288)))
	if ai == 0 {
		J = 0
		goto b
	}
	u = f + 4
	H = ai
	goto F
M:
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+32)))
	if bl != bn {
		goto Q
	}
	goto N
O:
	ae = 0
	goto P
R:
	ah = af
	goto S
G:
	m.StepsLeft = b - 1
	br = Fn5818(m, H, t, u)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto L
	}
	I = br
	goto H
I:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I != 0 {
		goto T
	}
	ak = 0
U:
	al = ak
	goto J
T:
	ak = bu
	goto U
K:
	m.G0 = f + 16
	am = J
	goto c
n:
	an = bG
	goto o
p:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
	w = k
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	x = j
Y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
aa:
	aC = x
	c = w
	goto q
V:
	K = 1
	m.StepsLeft = b - 1
	bI = Fn2827(m, K, 2508)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == K {
		g = j
		h = k
		i = K
		goto a
	}
	w = bI
	goto W
X:
	bL = *(*int32)(unsafe.Add(a, _consts[60]))
	x = bL
	goto Y
Z:
	y = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	z = x
	A = w
	ao = y
	ap = y
	aq = y
ac:
	bX = m.G1
	if bX == 2 {
		goto ad
	}
	L = y
ae:
	b4 = m.G1
	if b4 == 0 {
		goto af
	}
	n = ao
	B = ap
	O = aq
ag:
	b9 = m.G1
	if n != 0 {
		goto ah
	}
	av = 1
ai:
	if av != 0 {
		goto aj
	}
	Q = n
ak:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(L == 1) != 0 {
		goto al
	}
am:
	ch = m.G1
	if ch == 0 {
		goto an
	}
d:
	cv = m.G1
	if cv == 1 {
		g = x
		h = w
		i = 2
		goto a
	}
	goto aa
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = bS
	A = bW
	ao = bT
	ap = bU
	aq = bV
	goto ac
e:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aB
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = O
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	goto d
ad:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	L = b3
	goto ae
af:
	b5 = m.G0
	N = b5 - 16
	m.G0 = N
	ar = *(*int32)(unsafe.Add(a, _consts[36]))
	if ar != 0 {
		goto ao
	}
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = as
	b6 = *(*int32)(unsafe.Add(a, uint32(as+28)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	at = b7
ap:
	au = at + 288
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	n = b8
	B = N
	O = au
	goto ag
ao:
	at = ar
	goto ap
ah:
	av = b9
	goto ai
aj:
	ca = m.G1
	aw = 0
	if base.B2i32(ca == aw)|base.B2i32(L == aw) != 0 {
		goto aq
	}
	P = n
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
at:
	Q = P
	goto ak
aq:
	m.StepsLeft = b - 1
	cb = Fn5808(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aA = n
		aB = 0
		goto e
	}
	P = cb
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	goto at
al:
	m.StepsLeft = b - 1
	cf = Fn5821(m, Q, z, A)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cg = m.G1
	if cg == ax {
		aA = Q
		aB = ax
		goto e
	}
	goto am
an:
	ci = *(*int32)(unsafe.Add(a, _consts[36]))
	if ci == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = A
aw:
	m.G0 = B + 16
	goto d
au:
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(az+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(az+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+32)))
	if cj != cl {
		goto aw
	}
	goto av
r:
	cx = *(*int32)(unsafe.Add(a, uint32(c+2500)))
	C = cx
	goto s
t:
	aD = cy
	goto u
v:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 3) != 0 {
		goto ax
	}
	aE = C
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
	D = aE
aA:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 4) != 0 {
		goto aB
	}
	E = D
aC:
	cH = m.G1
	if cH == 0 {
		goto aD
	}
aE:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 5) != 0 {
		goto aF
	}
	aH = E
aG:
	cL = m.G1
	if cL == 0 {
		goto aH
	}
aI:
	goto w
ax:
	m.StepsLeft = b - 1
	cA = Fn5129(m, d, 16, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = C
		h = c
		i = 3
		goto a
	}
	aE = cA
	goto ay
az:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cD) <= 1 {
		goto aJ
	}
	aF = 4
aK:
	D = aF
	goto aA
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	aF = 5
	goto aK
aB:
	aG = 4
	m.StepsLeft = b - 1
	cF = Fn1626(m, d, D, aG, 0, 66)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = D
		h = c
		i = aG
		goto a
	}
	E = cF
	goto aC
aD:
	base.MemoryFill(m, d, int32(0), int32(16))
	goto aE
aF:
	m.StepsLeft = b - 1
	cJ = Fn5130(m, 17999076, c, E)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = E
		h = c
		i = 5
		goto a
	}
	aH = cJ
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	goto aI
x:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn5251(m *base.Module, l0 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	s = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = Fn4428(m, c, s)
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
	bh = Fn5960(m, y)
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
	Fn5964(m, z)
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
	bs = Fn1633(m, B, A, C, 0, h, 7)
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
	Fn1638(m, D)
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
	bN = Fn6978(m, K, 3489, as, as)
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
	bR = *(*int32)(unsafe.Add(a, _consts[61]))
	N = bR
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn4428(m, n, N)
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
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	aa = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 16819083, 0)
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
func Fn5318(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ai, aj, ak, al, am, i, an, ao, ap, aq, b, G, H, e, ar int32
	var as, at, au, av, aw, ax, s, ay, I, f, d, az, aA, aB, t, aC int32
	var J, aD, u, v, K, L, aE, N, g, w, aF, aG, aH, O, P, aI int32
	var aJ, Q, j, x, k, l, aK, R, aL, aM, aN, aO, aP, y, aQ, aR int32
	var aS, n, z, o, aT, aU, aV, aW, aX, aY, aZ, A, a0, S, a1, a2 int32
	var p, a3, T, a4, a5, U, V, a6, a7, a8, a9, ba, bb, B, bc, bd int32
	var be, W, bf, X, C, q, D, E, bg, Y, Z, aa, ab, bh, bi, F int32
	var bj, ac, bk, bl, ad, ae, af, ag, ah, bm, bn, bo, bp, bq, br, r int32
	var bs, bt, bu int32
	h = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	b = l0
	G = h
	H = h
	e = h
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	s = h
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	f = G
	d = H
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	j = b
	x = f
	k = d
	l = e
l:
	aK = m.G1
	R = 0
	if base.B2i32(aK == R)|base.B2i32(s == R) != 0 {
		goto m
	}
	X = x
n:
	C = j
	q = X
	D = k
	E = l
a:
	bg = m.G1
	if bg == 0 {
		goto o
	}
	Y = C
	Z = q
	aa = D
	ab = E
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	F = Y
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	b = an
	G = ao
	H = ap
	e = aq
	goto f
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ah
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	m.StepsLeft = c
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	s = ax
	goto h
i:
	I = 2
	f = I
	d = base.B2i32(b == I)
	goto j
k:
	if d != 0 {
		C = b
		q = f
		D = d
		E = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aA == 0 {
		Y = b
		Z = f
		aa = d
		ab = e
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aB & 8192
	if t != 0 {
		goto v
	}
	J = b + 36
w:
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if aD == -1 {
		C = b
		q = f
		D = d
		E = e
		goto a
	}
	u = b + 36
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	K = v << 2
	L = v
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t != 0 {
		goto y
	}
	N = u
z:
	g = K - 4
	w = L - 1
	if 0 < w {
		goto A
	}
B:
	if w <= 0 {
		goto C
	}
	if t != 0 {
		goto D
	}
	O = u
	P = u + v<<2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P+g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g+O)))
	j = aJ - Q
	x = g
	k = aI
	l = Q
	goto l
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b+44)))
	J = aC
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	N = aE
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(N+g)))
	if aF == -1 {
		K = g
		L = w
		goto x
	}
	goto B
C:
	m.StepsLeft = c
	return 2
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	O = aG
	P = aH
	goto E
m:
	aL = m.G1
	if aL == 2 {
		goto F
	}
	n = k
	z = l
	o = j
G:
	aT = m.G1
	if aT == 2 {
		goto H
	}
	A = 0
I:
	a0 = m.G1
	S = 0
	if base.B2i32(a0 == S)|base.B2i32(A == S) != 0 {
		goto J
	}
	p = o
K:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(A == 1) != 0 {
		goto L
	}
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
		ad = j
		ae = x
		af = k
		ag = l
		ah = 0
		goto b
	}
	X = W
	goto n
F:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	n = aQ
	z = aR
	o = aS
	goto G
d:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	W = 0
	goto c
H:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	A = aZ
	goto I
J:
	m.StepsLeft = c - 1
	a1 = Fn5976(m, n, z, o)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		U = o
		V = 0
		goto d
	}
	p = a1
	goto K
L:
	m.StepsLeft = c - 1
	Fn5962(m, p, n)
	a = m.M
	c = m.StepsLeft
	T = 1
	a4 = m.G1
	if a4 == T {
		U = p
		V = T
		goto d
	}
	goto M
N:
	W = p
	goto c
o:
	m.StepsLeft = c
	return q
q:
	bi = *(*int32)(unsafe.Add(a, _consts[31]))
	F = bi
	goto r
s:
	m.StepsLeft = c - 1
	Fn2345(m, F, 16887532, 0)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bk = m.G1
	if bk == ac {
		ad = F
		ae = Z
		af = aa
		ag = ab
		ah = ac
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, X, Y, Z, aa, ab, j, ac, ad, ae, g, k, l, af, ag, ah int32
	var ai, aj, ak, al, n, am, z, an, ao, ap, aq, ar, d, as, at, au int32
	var av, aw, c, A, o, B, p, ax, ay, az, aA, aB, aC, aD, q, aE int32
	var C, aF, aG, aH, D, r, s, aI, E, F, aJ, aK, aL, aM, aN, G int32
	var aO, aP, h, H, aQ, t, aR, aS, aT, aU, aV, aW, aX, aY, I, aZ int32
	var a0, u, a1, J, a2, a3, v, a4, a5, a6, a7, a8, a9, K, ba, bb int32
	var bc, L, bd, i, be, bf, N, bg, O, bh, P, Q, bi, bj, bk, bl int32
	var bm, bn, e, bo, bp, bq, R, br, w, bs, bt, bu, bv, bw, bx, by int32
	var bz, x, bA, bB, bC, bD, bE, bF, bG, bH, S, bI, bJ, bK, bL, bM int32
	var bN, bO, T, bP, bQ, bR, bS, bT, U, bU, bV, V, W, bW, bX, bY int32
	var bZ, b0, b1, y, b2, b3, b4 int32
	f = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	g = l0
	k = l1
	l = l2
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	n = f
i:
	am = m.G1
	z = 0
	if base.B2i32(am == z)|base.B2i32(n == z) != 0 {
		goto j
	}
	w = g
k:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	m.StepsLeft = b
	return
f:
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
	goto g
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = W
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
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
	n = al
	goto i
j:
	an = m.G1
	if an == 2 {
		goto o
	}
	c = g
	A = f
	o = k
	B = f
	p = l
p:
	ax = m.G1
	if ax == 2 {
		goto q
	}
	q = f
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	r = A
	s = B
t:
	aI = m.G1
	E = 0
	if base.B2i32(aI == E)|base.B2i32(q == E) != 0 {
		goto u
	}
	i = c
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	O = i
x:
	bh = m.G1
	if bh == 0 {
		R = O
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		V = g
		W = 0
		goto a
	}
	w = R
	goto k
o:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = as
	A = au
	o = aw
	B = av
	p = at
	goto p
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	R = 0
	goto b
q:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = aD
	goto r
s:
	C = c + 16
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&32 != 0 {
		goto y
	}
	D = C
z:
	r = D
	s = aF
	goto t
y:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aH
	goto z
u:
	F = 0
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	h = c
	H = F
B:
	aQ = m.G1
	if aQ != 0 {
		goto C
	}
	t = 0
D:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto E
	}
	I = F
F:
	if base.B2i32(aR == 0)|base.B2i32(I == 0) != 0 {
		goto G
	}
	u = h
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		P = c
		Q = 0
		goto c
	}
	i = L
	goto v
J:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	L = 0
	goto d
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = aO
	H = aP
	goto B
C:
	t = H
	goto D
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto F
G:
	m.StepsLeft = b - 1
	aZ = Fn1919(m, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto J
	}
	u = aZ
	goto H
I:
	if u < 0 {
		v = t
		goto e
	}
	J = u & 16777215
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a2 <= J {
		v = 0
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[18])))
	v = a3
e:
	L = v
	goto d
w:
	m.StepsLeft = b - 1
	bf = Fn5320(m, r, s, i, o, p)
	a = m.M
	b = m.StepsLeft
	N = 1
	bg = m.G1
	if bg == N {
		P = i
		Q = N
		goto c
	}
	O = bf
	goto x
l:
	bt = m.G1
	if bt == 2 {
		goto K
	}
	x = w
L:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto M
	}
	S = 0
N:
	if base.B2i32(bA == 0)|base.B2i32(S == 0) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
R:
	U = 1
	bU = m.G1
	if bU == U {
		V = w
		W = U
		goto a
	}
	goto m
K:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	x = bz
	goto L
S:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + T
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = x
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + T
	goto R
M:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	S = bH
	goto N
O:
	m.StepsLeft = b - 1
	Fn2486(m, x, 6, 10)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5382(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, b, n int32
	var U, o, V, h, i, az, aA, aB, aC, aD, aE, aF, p, aG, W, X int32
	var z, j, aH, Y, aI, aJ, d, aK, k, aL, A, aM, aN, aO, Z, aa int32
	var ab, ac, ad, l, q, r, s, aP, aQ, aR, t, u, aS, aT, aU, aV int32
	var aW, aX, B, aY, aZ, a0, v, C, w, a1, a2, a3, a4, a5, a6, a7 int32
	var D, a8, ae, a9, ba, x, bb, af, bc, bd, ag, ah, be, bf, bg, bh int32
	var bi, bj, E, bk, bl, bm, ai, aj, bn, ak, al, am, F, bo, G, y int32
	var H, I, J, K, bp, bq, L, br, bs, bt, N, O, P, Q, R, S int32
	var T, bu, bv, bw, bx, by, bz, f, bA, bB, bC int32
	g = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	b = l0
	n = l1
	U = g
	o = g
	V = g
	h = g
	i = g
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	p = g
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	z = U
	j = V
j:
	aH = m.G1
	Y = 0
	if base.B2i32(aH == Y)|base.B2i32(p == Y) != 0 {
		goto k
	}
	d = n
l:
	aK = m.G1
	if aK != 0 {
		goto m
	}
	k = base.B2i32(d < 0)
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	l = k
	q = o
	r = h
	s = i
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	t = b
	u = d
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	ak = q
t:
	al = t
	am = u
	F = ak
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	G = al
	y = am
	H = l
	I = F
	J = r
	K = s
b:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	L = G
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = as
	n = ay
	U = at
	o = au
	V = av
	h = aw
	i = ax
	goto f
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = T
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 28
	m.StepsLeft = c
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	p = aF
	goto h
i:
	W = m.G0
	X = W - 16
	m.G0 = X
	z = W
	j = X
	goto j
k:
	m.StepsLeft = c - 1
	aI = Fn5298(m, b, n)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		N = b
		O = n
		P = z
		Q = o
		R = h
		S = i
		T = 0
		goto a
	}
	d = aI
	goto l
m:
	k = z
	goto n
o:
	if k != 0 {
		G = b
		y = d
		H = k
		I = o
		J = h
		K = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if A <= d {
		G = b
		y = d
		H = k
		I = A
		J = h
		K = i
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aM&32 != 0 {
		goto B
	}
	Z = b + 36
	aa = Z
	ab = Z + A<<2
C:
	ac = 2
	ad = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ac)%32)+aa)))
	l = ad
	q = ac
	r = ab
	s = base.B2i32(ad < 0)
	goto p
B:
	aN = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aa = aN
	ab = aO
	goto C
q:
	if s != 0 {
		al = b
		am = d
		F = q
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r+d<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	t = aR
	u = aQ - l
	goto r
s:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	v = t
	C = l
	w = u
E:
	a1 = m.G1
	if a1 == 2 {
		goto F
	}
	D = 0
G:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(D == ae) != 0 {
		goto H
	}
	x = w
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(D == 1) != 0 {
		goto J
	}
K:
	bd = m.G1
	if bd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bn = m.G1
	if bn == aj {
		N = t
		O = u
		P = l
		Q = q
		R = r
		S = s
		T = aj
		goto a
	}
	ak = ai
	goto t
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	v = aY
	C = aZ
	w = a0
	goto E
d:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ah
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ag
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	ai = 0
	goto c
F:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	D = a7
	goto G
H:
	m.StepsLeft = c - 1
	a9 = Fn5976(m, v, C, w)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ag = w
		ah = 0
		goto d
	}
	x = a9
	goto I
J:
	m.StepsLeft = c - 1
	Fn5962(m, x, v)
	a = m.M
	c = m.StepsLeft
	af = 1
	bc = m.G1
	if bc == af {
		ag = x
		ah = af
		goto d
	}
	goto K
L:
	ai = x
	goto c
v:
	m.G0 = j + 16
	m.StepsLeft = c
	return F
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	bq = *(*int32)(unsafe.Add(a, _consts[62]))
	L = bq
	goto x
y:
	m.StepsLeft = c - 1
	Fn2345(m, L, 16803948, j)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		N = L
		O = y
		P = H
		Q = I
		R = J
		S = K
		T = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ak, al, am, an, ao, i, ap, aq, ar, as, at, J, o, K, L int32
	var N, au, av, aw, ax, ay, az, aA, B, d, O, P, Q, aB, aC, f int32
	var c, g, aD, h, R, aE, aF, p, aG, S, aH, aI, j, aJ, C, T int32
	var aK, q, U, aL, D, aM, e, V, aN, W, r, E, aO, s, t, u int32
	var aP, F, aQ, aR, v, aS, X, Y, Z, G, w, H, I, aT, aa, x int32
	var ab, ac, aU, aV, ad, ae, y, z, A, k, aW, aX, af, ag, ah, ai int32
	var aj, aY, aZ, a0, a1, a2, a3, l, a4, a5, a6 int32
	n = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	J = l0
	o = l1
	K = n
	L = n
	N = n
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	B = n
g:
	d = J
	O = K
	P = L
	Q = N
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto i
	}
	f = O
	c = P
	g = Q
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
l:
	h = d
	R = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = m.G1
	if aE == 0 {
		goto n
	}
	p = R
o:
	aG = m.G1
	S = 0
	if base.B2i32(aG == S)|base.B2i32(B == S) != 0 {
		goto p
	}
	j = p
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	T = h
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	q = T
	U = j
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	e = q
	V = U
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	s = V
	t = c
	u = g
y:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(B == 1) != 0 {
		goto z
	}
	v = t
A:
	aS = m.G1
	if aS == 0 {
		goto B
	}
	Y = s
	Z = v
C:
	G = e
	w = Y
	H = Z
	I = u
b:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	aa = G
	x = w
	ab = H
	ac = I
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	ae = ab
G:
	y = aa
	z = x
	A = ae
	k = ac
a:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = ap
	o = at
	K = aq
	L = ar
	N = as
	goto e
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aj
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ai
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto g
i:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 0
	c = aC - 5
	g = 8
	goto j
k:
	switch c {
	case 0:
		y = d
		z = f
		A = c
		k = g
		goto a
	case 1:
		e = d
		V = f
		goto w
	case 2:
		q = d
		U = f
		goto u
	case 3, 4:
	default:
		G = d
		w = f
		H = c
		I = g
		goto b
	}
	goto l
n:
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	p = aF
	goto o
p:
	m.StepsLeft = b - 1
	aH = Fn5424(m, p, o)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		af = h
		ag = p
		ah = c
		ai = g
		aj = 0
		goto c
	}
	j = aH
	goto q
r:
	if j != 0 {
		G = h
		w = j
		H = c
		I = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if C != 0 {
		h = C
		R = j
		goto m
	}
	T = C
	goto s
t:
	m.StepsLeft = b
	return 0
v:
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if base.I32_popcnt(D) != 1 {
		goto I
	}
	aM = base.B2i32(uint32(base.I32_ctz(D)-10) < 4)
	if uint32(base.I32_ctz(D)-10) < 4 {
		y = q
		z = aM
		A = c
		k = 8
		goto a
	}
	m.StepsLeft = b
	return 0
I:
	m.StepsLeft = b
	return 0
x:
	W = 24
	r = e + 4
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E&128 == 0 {
		y = e
		z = r
		A = E
		k = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E | 8
	aO = *(*int32)(unsafe.Add(a, uint32(e+24)))
	s = r
	t = aO
	u = W
	goto y
z:
	F = 1
	m.StepsLeft = b - 1
	aQ = Fn5432(m, t, o, F)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == F {
		af = e
		ag = s
		ah = t
		ai = u
		aj = F
		goto c
	}
	v = aQ
	goto A
B:
	X = base.B2i32(v <= 0)
	if v <= 0 {
		aa = e
		x = s
		ab = X
		ac = u
		goto E
	}
	Y = -221
	Z = X
	goto C
D:
	m.StepsLeft = b
	return w
F:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = aV & -9
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	ae = ad
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(y+k)))
	d = aX
	O = z
	P = A
	Q = k
	goto h
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aD = Fn8209(m, 44)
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
	aN = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 18031824, c, t)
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
	aS = Fn5539(m, e, j, U, U, h)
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
	Fn5512(m, aX)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8210(m, d)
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
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn8210(m, a1)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5512(m, a0)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, aZ)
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
	Fn8210(m, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, D)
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
	Fn8210(m, C)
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
func Fn5574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, at, au, av, aw, ax, f, ay, az, aA, aB, aC, aD, g, d, c int32
	var o, U, p, aE, aF, aG, aH, aI, aJ, aK, k, aL, aM, V, aN, q int32
	var aO, r, aP, W, s, aQ, G, h, X, Y, Z, aa, H, ab, ac, ad int32
	var I, ae, af, aR, l, ag, ah, t, e, aS, ai, J, aT, aU, aV, aW int32
	var aX, u, aY, aZ, a0, a1, v, K, aj, ak, a2, a3, a4, a5, a6, a7 int32
	var a8, al, a9, ba, bb, L, N, bc, am, bd, be, an, bf, bg, bh, bi int32
	var bj, bk, bl, w, bm, bn, bo, ao, bp, i, bq, br, O, bs, bt, n int32
	var bu, ap, bv, bw, aq, bx, P, by, x, bz, bA, y, bB, ar, bC, bD int32
	var Q, bE, as, bF, R, S, bG, bH, bI, T, bJ, z, A, B, C, D int32
	var E, bK, bL, bM, bN, bO, bP, j, bQ, bR, bS int32
	F = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	g = l0
	d = l1
	c = l2
	o = l3
	U = F
	p = F
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	k = F
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	t = o
	e = U
k:
	aS = m.G1
	ai = 0
	if base.B2i32(aS == ai)|base.B2i32(k == ai) != 0 {
		goto l
	}
	i = t
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	O = c
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	n = O
q:
	bu = m.G1
	if n != 0 {
		goto r
	}
	ap = 1
s:
	if ap != 0 {
		goto t
	}
	x = n
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	y = p
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	Q = x
y:
	bE = m.G1
	if bE == 0 {
		goto z
	}
	R = g
	S = d
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
C:
	bI = m.G1
	if bI == 0 {
		goto D
	}
	T = S
d:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ay
	d = aD
	c = az
	o = aA
	U = aB
	p = aC
	goto g
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	m.StepsLeft = b
	return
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
	aM = m.G0
	V = aM - 32
	m.G0 = V
	if o != 0 {
		goto G
	}
	if c&3 == 0 {
		h = c
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 0 {
		goto H
	}
	q = c + 1
	if q&3 == 0 {
		h = q
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO == 0 {
		l = q
		goto c
	}
	r = c + 2
	if r&3 == 0 {
		h = r
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		l = r
		goto c
	}
	W = 3
	s = c + W
	if s&W == 0 {
		h = s
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		l = s
		goto c
	}
	G = c + 4
	if G&3 != 0 {
		l = G
		goto c
	}
	h = G
b:
	X = h - 5
	Y = h - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	H = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = H
		goto I
	}
	ad = aa
	I = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aR != 0 {
		ad = af
		I = I + ae
		goto J
	}
	l = af
c:
	ag = l - c
K:
	ah = ag
L:
	t = ah
	e = V
	goto k
G:
	ah = o
	goto L
H:
	ag = 0
	goto K
l:
	J = 0
	aT = m.G1
	if aT == 2 {
		goto M
	}
	v = c
	K = t
	aj = J
	ak = J
N:
	a2 = m.G1
	if a2 == 2 {
		goto O
	}
	al = J
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	L = aj
	N = ak
R:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(al == am) != 0 {
		goto S
	}
	an = v
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		z = g
		A = d
		B = c
		C = t
		D = p
		E = 0
		goto a
	}
	i = ao
	goto m
M:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aY
	K = aZ
	aj = a1
	ak = a0
	goto N
V:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ao = 0
	goto e
O:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	al = a8
	goto P
Q:
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	L = bb
	N = ba
	goto R
S:
	m.StepsLeft = b - 1
	bd = Fn5881(m, L, v, K, N)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto V
	}
	an = bd
	goto T
U:
	ao = an
	goto e
n:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.B2i32(br == 0)
	goto o
p:
	if O != 0 {
		T = d
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[63]))
	n = bt
	goto q
r:
	ap = bu
	goto s
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 1) != 0 {
		goto W
	}
	P = n
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	x = P
	goto u
W:
	m.StepsLeft = b - 1
	bw = Fn6292(m, 16822833, 7)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bx = m.G1
	if bx == aq {
		z = g
		A = d
		B = n
		C = i
		D = p
		E = aq
		goto a
	}
	P = bw
	goto X
Y:
	*(*int32)(unsafe.Add(a, _consts[63])) = P
	goto Z
v:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bA
	y = e + 16
	goto w
x:
	ar = 1
	m.StepsLeft = b - 1
	bC = Fn6978(m, i, x, ar, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ar {
		z = g
		A = d
		B = x
		C = i
		D = y
		E = 2
		goto a
	}
	Q = bC
	goto y
z:
	if Q == 1 {
		T = d
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	bF = *(*int32)(unsafe.Add(a, _consts[51]))
	R = bF
	S = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16958607, e)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		z = R
		A = S
		B = Q
		C = i
		D = y
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	m.G0 = e + 32
	goto F
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 16836156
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
	ci = Fn4409(m, ch)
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
		q = 18652948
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
	aR = 18654428
an:
	q = aR
	goto b
al:
	q = 18652944
	goto b
ak:
	q = 18652940
	goto b
am:
	aR = 18652876
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn6783(m, G, ac, 3956)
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
	Fn2345(m, p, 16934746, n)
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
	cH = Fn6292(m, 16886979, 3)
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
	am = *(*int32)(unsafe.Add(a, _consts[22]))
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
	da = Fn7002(m, ah, ai, aj, ak, a8)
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
	w = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn7006(m, ax, aw, bi, as)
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
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 16836156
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
	ci = Fn4409(m, ch)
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
		q = 18652948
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
	aR = 18654428
an:
	q = aR
	goto b
al:
	q = 18652944
	goto b
ak:
	q = 18652940
	goto b
am:
	aR = 18652876
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn6783(m, G, ac, 3956)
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
	Fn2345(m, p, 16934746, n)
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
	cH = Fn6292(m, 16886978, 4)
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
	am = *(*int32)(unsafe.Add(a, _consts[22]))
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
	da = Fn7002(m, ah, ai, aj, ak, a8)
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
	w = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn7006(m, ax, aw, bi, as)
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
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	o = base.B2i32(c == 2)
	p = bW
	Y = 16836156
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
	ci = Fn4409(m, ch)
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
		q = 18652948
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
	aR = 18654428
an:
	q = aR
	goto b
al:
	q = 18652944
	goto b
ak:
	q = 18652940
	goto b
am:
	aR = 18652876
	goto an
ag:
	m.StepsLeft = b - 1
	ck = Fn6783(m, G, ac, 3956)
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
	Fn2345(m, p, 16934746, n)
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
	cH = Fn6292(m, 16822804, 5)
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
	am = *(*int32)(unsafe.Add(a, _consts[22]))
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
	da = Fn7002(m, ah, ai, aj, ak, a8)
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
	w = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn7006(m, ax, aw, bi, as)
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
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	ar = Fn6940(m, aq)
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
	Fn5918(m, d)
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
	Fn5721(m, d, i)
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
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	t = aF
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, t, 16877149, 0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[51]))
	u = aK
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16828728, 0)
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
	Fn2455(m, d)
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
func Fn5906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, _consts[17]))
	if aV <= W {
		G = 0
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[18])))
	G = aW
c:
	p = G
	goto v
w:
	Y = 0
	m.StepsLeft = b - 1
	aY = Fn5881(m, f, Y, g, p)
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
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	br = Fn2812(m, x, u, v, ae, w, N)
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
	Fn2813(m, d)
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
	bN = Fn1948(m, c, n)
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
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = bR
	goto q
r:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16936238, 0)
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
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ab = Fn5930(m, b)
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
func Fn5936(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, g, s, t, c, h, u, v, w, x, y int32
	var z, A, i, B, C, d, D, j, e, E, F, k, G, H, I, J int32
	var K, L, N, l, O, P, Q int32
	f = 0
	n = m.G1
	if n == 2 {
		goto a
	}
	c = l0
	h = f
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	i = f
d:
	B = m.G1
	if B == 0 {
		goto e
	}
	d = h
f:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(i == j) != 0 {
		goto g
	}
	k = c
h:
	G = m.G1
	if G == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = s
	h = t
	goto b
j:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 4
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 8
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
	i = A
	goto d
e:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	d = C
	goto f
g:
	e = 0
	m.StepsLeft = b - 1
	E = Fn5881(m, e, e, c, d)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto j
	}
	k = E
	goto h
i:
	m.StepsLeft = b
	return k
}
func Fn6017(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = Fn1919(m, c)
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
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	if ay <= I {
		u = 0
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[18])))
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
	aJ = Fn1961(m, l, w, x, i)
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
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, E, F, G, H, I, i, J, K, L, N, g, d, e, w, O int32
	var P, Q, R, S, T, U, h, V, W, x, b, y, X, Y, Z, aa int32
	var z, ab, ac, ad, ae, A, f, af, B, s, ag, C, ah, ai, j, aj int32
	var ak, al, k, am, an, ao, t, ap, u, v, aq, ar, as, D, at, l int32
	var n, o, p, au, av, aw, ax, ay, az, q, aA, aB, aC int32
	_ = ab
	r = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	g = l0
	d = l1
	e = l2
	w = r
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	h = r
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	b = w
	y = r
i:
	X = m.G1
	if X == 0 {
		goto j
	}
k:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(h == z) != 0 {
		goto l
	}
b:
	ad = m.G1
	if ad == 0 {
		goto m
	}
	f = e
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	s = g
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	j = s
c:
	aj = m.G1
	if aj == 0 {
		goto t
	}
	k = j
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	t = k
w:
	ap = m.G1
	if ap == 0 {
		goto x
	}
	u = t
	v = d
y:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	D = f
A:
	at = m.G1
	if at == 0 {
		goto B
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
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g = J
	d = K
	e = L
	w = N
	goto e
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	h = U
	goto g
h:
	W = m.G0
	x = W - 32
	m.G0 = x
	b = x
	y = base.B2i32(e == 0)
	goto i
j:
	if y != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+68)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y&16777215<<4)+uint32(_consts[35])))
	if base.B2i32(Z == 0) == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = c - 1
	ab = Fn1918(m, e)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		l = g
		n = d
		o = e
		p = 0
		goto a
	}
	goto b
m:
	if e == 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+68)))
	A = ae & 16777215
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1610612736
	f = A
	goto n
C:
	A = 0
	goto D
o:
	if g != 0 {
		j = g
		goto c
	}
	B = 16976656
	if d == 0 {
		j = B
		goto c
	}
	s = B
	goto p
q:
	m.StepsLeft = c - 1
	Fn2369(m, 16886476, 755, 16810795, 16922430)
	a = m.M
	c = m.StepsLeft
	C = 1
	ah = m.G1
	if ah == C {
		l = s
		n = d
		o = f
		p = C
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f<<22 | -1073733627
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(al)
	k = b + 4
	goto u
v:
	m.StepsLeft = c - 1
	an = Fn5883(m, k)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		l = k
		n = d
		o = f
		p = 2
		goto a
	}
	t = an
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = b + 4
	v = b + 30
	goto y
z:
	m.StepsLeft = c - 1
	ar = Fn5867(m, 18654384, u, v)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		l = u
		n = v
		o = f
		p = 3
		goto a
	}
	D = ar
	goto A
B:
	m.G0 = b + 32
	m.StepsLeft = c
	return D
}
func Fn6332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, c, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var d, r, s, x, y, z, A, B, C, ak, al, am, an, ao, ap, aq int32
	var D, ar, as, t, at, E, F, i, G, j, H, g, I, u, au, J int32
	var h, k, av, aw, v, K, L, ax, l, n, ay, N, az, aA, w, aB int32
	var O, P, aC, o, aD, aE, Q, aF, R, aG, S, T, U, p, q, aH int32
	var V, aI, aJ, aK, aL, aM, aN, e, aO, aP, aQ int32
	f = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	d = l0
	r = l1
	s = l2
	x = f
	y = f
	z = f
	A = f
	B = f
	C = f
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	D = f
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	E = x
	F = y
	i = A
	G = B
	j = C
h:
	H = E
	g = F
	I = z
	u = G
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if au == 0 {
		goto j
	}
	h = H
	k = I
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	l = h
	n = k
m:
	ay = m.G1
	N = 0
	if base.B2i32(ay == N)|base.B2i32(D == N) != 0 {
		goto n
	}
	w = l
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	T = w
	U = n
q:
	p = T
	q = U
b:
	aH = m.G1
	if aH == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 36
	aa = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ab
	r = aj
	s = ac
	x = ad
	y = ae
	z = af
	A = ai
	B = ag
	C = ah
	goto d
s:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 36
	m.StepsLeft = b
	return
e:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = aq
	goto f
g:
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	at = base.B2i32(t <= 0)
	if t <= 0 {
		goto a
	}
	E = at
	F = 0
	i = d + 8
	G = t
	j = d + 12
	goto h
j:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	h = J
	k = base.B2i32(J == 0)
	goto k
l:
	if k != 0 {
		p = h
		q = k
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 2
	K = *(*int32)(unsafe.Add(a, uint32(g+aw<<(uint(v)%32)+h)))
	L = base.B2i32(uint32(K) < uint32(v))
	if uint32(K) < uint32(v) {
		p = h
		q = L
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+g)))
	l = ax
	n = L
	goto m
n:
	m.StepsLeft = b - 1
	az = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l, s)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto s
	}
	w = az
	goto o
p:
	O = w - 1
	switch O {
	case 0:
		goto a
	case 1:
	default:
		p = O
		q = n
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	o = g + (P + aC<<2)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD&1 == 0 {
		goto t
	}
u:
	Q = d + 4
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF - R
	*(*int32)(unsafe.Add(a, uint32(g+P))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	S = aG & R
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	T = o
	U = S
	goto q
t:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aE - 1
	goto u
r:
	V = u - 1
	if V != 0 {
		H = p
		g = g + 4
		I = q
		u = V
		goto i
	}
	goto a
	goto a
}
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aA = Fn3127(m, o, j, 6)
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
	aY = Fn3111(m, C, v, F)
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
	bf = Fn3127(m, e, j, p)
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
	bB = *(*int32)(unsafe.Add(a, _consts[67]))
	z = bB
	goto ae
af:
	m.StepsLeft = b - 1
	bD = Fn2815(m, z, 8, 40)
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
	bS = Fn3127(m, l, c, 6)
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
	bV = Fn3127(m, k, j, l)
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
	bY = Fn3127(m, J, p, ag)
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
func Fn6718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, K, L, N, O, P, j, Q, R, S, k, l, v, T, U, V int32
	var W, X, Y, Z, w, aa, ab, d, e, n, ac, x, ad, ae, af, ag int32
	var ah, f, ai, aj, ak, al, y, o, g, p, am, an, ao, ap, aq, ar int32
	var as, q, at, au, z, r, A, av, aw, s, ax, ay, h, az, B, C int32
	var aA, aB, D, t, aC, aD, E, aE, F, aF, G, H, aG, aH, aI, aJ int32
	var aK, aL, i, aM, aN, aO, I, aP, J, aQ, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ int32
	c = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	k = l0
	l = l1
	v = c
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	w = c
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	e = l
	n = v
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(w == x) != 0 {
		goto i
	}
	J = e
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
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
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = Q
	l = R
	v = S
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
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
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
	w = Z
	goto f
g:
	ab = m.G0
	d = ab - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	e = d + 12
	n = d
	goto h
i:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	y = c
	o = e
	g = 1
	p = k
n:
	am = m.G1
	if am == 2 {
		goto o
	}
	q = c
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	s = y
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	h = s
t:
	az = m.G1
	B = 0
	if base.B2i32(az == B)|base.B2i32(q == B) != 0 {
		goto u
	}
	D = h
v:
	t = D
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	F = g
y:
	aF = m.G1
	if aF == 0 {
		I = F
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = m.G1
	if aP == 1 {
		goto l
	}
	J = I
	goto j
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = ak
	o = al
	g = ai
	p = aj
	goto n
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = H
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	I = 0
	goto a
o:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	q = as
	goto p
q:
	au = m.G0
	z = 16
	r = au - z
	m.G0 = r
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	av = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	aw = Fn6941(m, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + z
	s = base.B2i32(aw != 0)
	goto r
s:
	if s == 0 {
		t = 2
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, _consts[68]))
	h = ay
	goto t
u:
	C = 0
	m.StepsLeft = b - 1
	aA = Fn4769(m, h, C)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		G = h
		H = C
		goto b
	}
	D = aA
	goto v
x:
	m.StepsLeft = b - 1
	aD = Fn4783(m, g, o, p, t, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	aE = m.G1
	if aE == E {
		G = t
		H = E
		goto b
	}
	F = aD
	goto y
k:
	m.G0 = n + 16
	m.StepsLeft = b
	return J
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bt, bu, bv, bw, bx, n, by, bz, bA, bB, bC, j, c, T, o int32
	var aw, bD, bE, bF, bG, bH, bI, bJ, d, bK, bL, p, bM, ax, bN, ay int32
	var k, bO, bP, bQ, bR, bS, q, bT, bU, bV, bW, bX, az, aA, aB, U int32
	var y, bY, bZ, b0, b1, b2, b3, b4, z, b5, b6, aC, b7, b8, r, A int32
	var B, b9, aD, ca, aE, cb, cc, V, cd, C, ce, aF, D, cf, cg, aG int32
	var ch, s, ci, aH, aI, W, X, cj, ck, cl, aJ, cm, aK, cn, Y, Z int32
	var aa, ab, co, cp, cq, cr, cs, ct, t, cu, cv, cw, aL, cx, ac, cy int32
	var e, cz, cA, cB, aM, aN, cC, E, cD, cE, cF, cG, cH, F, cI, cJ int32
	var cK, cL, G, ad, ae, af, cM, cN, cO, cP, cQ, cR, cS, ag, cT, cU int32
	var H, cV, aO, aP, cW, cX, u, cY, cZ, c0, c1, ah, ai, aj, c2, c3 int32
	var aQ, c4, aR, c5, aS, aT, aU, aV, aW, c6, c7, c8, c9, da, db, I int32
	var dc, dd, de, aX, aY, df, ak, dg, J, dh, di, dj, K, dk, aZ, dl int32
	var dm, dn, do, dp, a0, dq, dr, L, a1, ds, dt, du, dv, dw, dx, dy int32
	var a2, dz, dA, a3, v, dB, dC, al, a4, dD, am, a5, an, dE, a6, dF int32
	var dG, ao, dH, dI, dJ, dK, dL, dM, dN, a7, dO, dP, dQ, a8, dR, l int32
	var dS, dT, dU, N, dV, a9, dW, dX, dY, dZ, d0, ba, d1, d2, O, bb int32
	var d3, d4, d5, d6, d7, d8, d9, bc, ea, eb, bd, w, ec, ed, ap, be int32
	var ee, aq, bf, ar, ef, bg, eg, eh, as, ei, ej, ek, el, em, en, eo int32
	var bh, ep, eq, er, bi, es, P, et, bj, eu, ev, ew, ex, ey, bk, ez int32
	var eA, Q, bl, eB, eC, eD, eE, eF, eG, eH, bm, eI, eJ, R, S, eK int32
	var bn, eL, eM, bo, eN, eO, eP, eQ, eR, eS, eT, bp, eU, eV, eW, bq int32
	var eX, br, at, bs, eY, eZ, au, e0, e1, f, g, h, i, e2, e3, e4 int32
	var e5, e6, e7, x, e8, e9, fa int32
	av = 0
	bt = m.G1
	if bt == 2 {
		goto l
	}
	j = l0
	c = l1
	T = l2
	o = l3
	aw = av
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	d = av
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	p = aw
q:
	bM = m.G1
	if p != 0 {
		goto r
	}
	ax = 1
s:
	if ax != 0 {
		goto t
	}
	e = p
u:
	cz = m.G1
	cA = m.G1
	if cA != 0 {
		goto v
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aM = cB
w:
	if aM != 0 {
		goto x
	}
	aN = 1
y:
	if aN != 0 {
		goto z
	}
	J = j
A:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	K = J
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	l = K
E:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
	N = c
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 5) != 0 {
		goto H
	}
	P = N
I:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 6) != 0 {
		goto J
	}
	br = l
K:
	at = br
	bs = P
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	au = bs
N:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 7) != 0 {
		goto O
	}
c:
	m.StepsLeft = b
	return
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = by
	c = bC
	T = bz
	o = bA
	aw = bB
	goto m
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = i
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	m.StepsLeft = b
	return
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	d = bJ
	goto o
p:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	p = base.B2i32(bL != 2)
	goto q
r:
	ax = bM
	goto s
t:
	bN = m.G1
	ay = 0
	if base.B2i32(bN == ay)|base.B2i32(d == ay) != 0 {
		goto P
	}
	ac = p
Q:
	cy = m.G1
	if cy == 0 {
		goto R
	}
S:
	e = ac
	goto u
P:
	k = 0
	bO = m.G1
	if bO == 2 {
		goto T
	}
	az = k
	aA = k
	aB = k
	U = k
	y = k
U:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	z = k
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	r = az
	A = aA
	B = aB
Y:
	b9 = m.G1
	if A != 0 {
		goto Z
	}
	aD = 1
aa:
	if aD != 0 {
		goto ab
	}
	C = r
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
	D = A
ae:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(z == 1) != 0 {
		goto af
	}
	s = C
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
	W = D
	X = y
ai:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(z == 2) != 0 {
		goto aj
	}
	aJ = U
ak:
	cm = m.G1
	if cm == 0 {
		goto al
	}
am:
	aK = s
an:
	cn = m.G1
	if cn == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		f = j
		g = c
		h = p
		i = 0
		goto a
	}
	ac = aL
	goto Q
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	az = bT
	aA = bU
	aB = bV
	U = bX
	y = bW
	goto U
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ab
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = U
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aL = 0
	goto d
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	z = b4
	goto W
X:
	b6 = m.G0
	aC = b6 - 16
	m.G0 = aC
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	b8 = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	r = b7
	A = base.B2i32(b8 == 0)
	B = aC
	goto Y
Z:
	aD = b9
	goto aa
ab:
	ca = m.G1
	aE = 0
	if base.B2i32(ca == aE)|base.B2i32(z == aE) != 0 {
		goto ap
	}
	V = r
aq:
	cd = m.G1
	if cd == 0 {
		aK = V
		goto an
	}
	C = V
	goto ac
ap:
	m.StepsLeft = b - 1
	cb = Fn2815(m, r, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		Y = r
		Z = A
		aa = y
		ab = 0
		goto b
	}
	V = cb
	goto aq
ad:
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	D = aF
	goto ae
af:
	m.StepsLeft = b - 1
	cg = Fn2814(m, D, C, 7, 24)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ch = m.G1
	if ch == aG {
		Y = C
		Z = D
		aa = y
		ab = aG
		goto b
	}
	s = cg
	goto ag
ah:
	aH = s + 20
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = s + 12
	*(*int64)(unsafe.Add(a, uint32(aI))) = 0
	W = aH
	X = aI
	goto ai
aj:
	m.StepsLeft = b - 1
	ck = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		Y = s
		Z = W
		aa = X
		ab = 2
		goto b
	}
	aJ = ck
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	goto am
ao:
	m.G0 = B + 16
	aL = aK
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	goto S
v:
	aM = e
	goto w
x:
	aN = cz
	goto y
z:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 1) != 0 {
		goto ar
	}
	ak = j
as:
	dg = m.G1
	if dg == 0 {
		at = ak
		bs = c
		goto L
	}
	J = ak
	goto A
ar:
	E = 0
	cD = m.G1
	if cD == 2 {
		goto at
	}
	G = c
	ad = E
	ae = E
	af = E
au:
	cM = m.G1
	if cM == 2 {
		goto av
	}
	ag = E
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	H = G
ay:
	cV = m.G1
	aO = 0
	if base.B2i32(cV == aO)|base.B2i32(ag == aO) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	u = H
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	ah = ad
	ai = ae
	aj = af
aE:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ag == 1) != 0 {
		goto aF
	}
	aR = u
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	df = m.G1
	if df == aY {
		f = j
		g = c
		h = e
		i = aY
		goto a
	}
	ak = aX
	goto as
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cI
	ad = cL
	ae = cJ
	af = cK
	goto au
f:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aW
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aT
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	aX = 0
	goto e
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ag = cS
	goto aw
ax:
	if G != 0 {
		u = G
		goto aC
	}
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	H = cU
	goto ay
az:
	aP = 0
	m.StepsLeft = b - 1
	Fn2345(m, H, 16831967, aP)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aS = H
		aT = ad
		aU = ae
		aV = af
		aW = aP
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cZ = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	c0 = Fn8202(m, u)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = c0
	ai = c1
	aj = cZ
	goto aE
aF:
	m.StepsLeft = b - 1
	c3 = Fn5881(m, aj, u, ah, ai)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c4 = m.G1
	if c4 == aQ {
		aS = u
		aT = ah
		aU = ai
		aV = aj
		aW = aQ
		goto f
	}
	aR = c3
	goto aG
aH:
	aX = aR
	goto e
B:
	m.StepsLeft = b - 1
	di = Fn6723(m, J)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		f = J
		g = c
		h = e
		i = 2
		goto a
	}
	K = di
	goto C
D:
	aZ = 0
	dl = m.G1
	if dl == 2 {
		goto aI
	}
	L = K
	a1 = aZ
aJ:
	ds = m.G1
	if ds == 2 {
		goto aK
	}
	a2 = aZ
aL:
	dz = m.G1
	if dz == 0 {
		goto aM
	}
	v = a1
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	an = L
aP:
	dE = m.G1
	a6 = 0
	if base.B2i32(dE == a6)|base.B2i32(a2 == a6) != 0 {
		goto aQ
	}
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
	ao = an
g:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dR = m.G1
	if dR == 1 {
		f = K
		g = c
		h = e
		i = 3
		goto a
	}
	l = a8
	goto E
aI:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(a0)))
	dr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	L = dq
	a1 = dr
	goto aJ
aU:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = an
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = v
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	a8 = 0
	goto h
aK:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a2 = dy
	goto aL
aM:
	dA = m.G0
	a3 = dA - 16
	m.G0 = a3
	v = a3
	goto aN
aO:
	if L == 0 {
		goto aV
	}
	dC = *(*int32)(unsafe.Add(a, uint32(L+68)))
	al = dC & 16777215
	a4 = base.B2i32(255 < uint32(al))
	if a4 == 0 {
		goto aW
	}
	a5 = a4
aX:
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	an = a5
	goto aP
aV:
	ao = 2
	goto g
aW:
	dD = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	am = Fn1438(m, dD, al)
	a = m.M
	b = m.StepsLeft
	if am != 2 {
		ao = am
		goto g
	}
	a5 = am
	goto aX
aQ:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, v)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.G0 = v + 16
	a8 = ao
	goto h
F:
	m.StepsLeft = b - 1
	dT = Fn6723(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		f = l
		g = c
		h = e
		i = 4
		goto a
	}
	N = dT
	goto G
H:
	a9 = 0
	dW = m.G1
	if dW == 2 {
		goto aY
	}
	O = N
	bb = a9
aZ:
	d3 = m.G1
	if d3 == 2 {
		goto a0
	}
	bc = a9
a1:
	ea = m.G1
	if ea == 0 {
		goto a2
	}
	w = bb
a3:
	ec = m.G1
	if ec == 0 {
		goto a4
	}
	ar = O
a5:
	ef = m.G1
	bg = 0
	if base.B2i32(ef == bg)|base.B2i32(bc == bg) != 0 {
		goto a6
	}
a7:
	eh = m.G1
	if eh == 0 {
		goto a8
	}
	as = ar
i:
	ei = m.G1
	if ei == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	es = m.G1
	if es == 1 {
		f = l
		g = N
		h = e
		i = 5
		goto a
	}
	P = bi
	goto I
aY:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	O = d1
	bb = d2
	goto aZ
ba:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ar
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = w
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	bi = 0
	goto j
a0:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bc = d9
	goto a1
a2:
	eb = m.G0
	bd = eb - 16
	m.G0 = bd
	w = bd
	goto a3
a4:
	if O == 0 {
		goto bb
	}
	ed = *(*int32)(unsafe.Add(a, uint32(O+68)))
	ap = ed & 16777215
	be = base.B2i32(255 < uint32(ap))
	if be == 0 {
		goto bc
	}
	bf = be
bd:
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	ar = bf
	goto a5
bb:
	as = 2
	goto i
bc:
	ee = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	aq = Fn1438(m, ee, ap)
	a = m.M
	b = m.StepsLeft
	if aq != 2 {
		as = aq
		goto i
	}
	bf = aq
	goto bd
a6:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, w)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto ba
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.G0 = w + 16
	bi = as
	goto j
J:
	bj = 0
	eu = m.G1
	if eu == 2 {
		goto be
	}
	Q = P
	bl = bj
bf:
	eB = m.G1
	if eB == 2 {
		goto bg
	}
	bm = bj
bh:
	eI = m.G1
	if eI == 0 {
		goto bi
	}
	S = bl
bj:
	eK = m.G1
	bn = 0
	if base.B2i32(eK == bn)|base.B2i32(bm == bn) != 0 {
		goto bk
	}
	bo = Q
bl:
	eN = m.G1
	if eN == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eX = m.G1
	if eX == 1 {
		f = l
		g = P
		h = e
		i = 6
		goto a
	}
	br = bq
	goto K
be:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 8
	ey = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(bk)))
	eA = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	Q = ez
	bl = eA
	goto bf
bn:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = Q
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = S
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 8
	bq = 0
	goto k
bg:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bm = eH
	goto bh
bi:
	eJ = m.G0
	R = eJ - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	S = R
	goto bj
bk:
	m.StepsLeft = b - 1
	eL = Fn1416(m, 2, S)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto bn
	}
	bo = eL
	goto bl
bm:
	m.G0 = S + 16
	bq = bo
	goto k
M:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	au = eZ
	goto N
O:
	m.StepsLeft = b - 1
	Fn1426(m, au, T, at)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		f = at
		g = au
		h = e
		i = 7
		goto a
	}
	goto c
	goto c
}
func Fn6825(m *base.Module, l0 int32, l1 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[56]))
	B = base.B2i32(uint32(bn) <= uint32(c))
	goto P
Q:
	if B != 0 {
		k = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[57]))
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
	bw = Fn6285(m, F)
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
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	if as != 0 {
		t = as
		goto j
	}
	at = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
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
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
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
	Fn2819(m, P, d)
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
func Fn6911(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, z, i, c int32
	var J, aj, K, aW, aX, aY, aZ, a0, a1, a2, j, a3, a4, ak, g, a5 int32
	var al, L, a6, a7, a8, a9, ba, N, bb, bc, bd, p, am, an, be, bf int32
	var bg, bh, bi, bj, bk, ao, bl, bm, bn, O, P, bo, ap, aq, bp, bq int32
	var ar, br, bs, bt, bu, bv, bw, bx, Q, by, bz, bA, as, bB, d, bC int32
	var k, bD, bE, A, bF, bG, bH, bI, bJ, q, bK, bL, bM, bN, bO, r int32
	var l, at, au, R, bP, bQ, bR, bS, bT, bU, bV, B, bW, bX, av, bY int32
	var bZ, S, e, b0, C, b1, aw, b2, b3, D, b4, b5, E, b6, b7, ax int32
	var b8, T, b9, ca, cb, U, V, W, cc, ay, cd, ce, cf, X, Y, Z int32
	var aa, ab, cg, ch, ci, cj, ck, cl, s, cm, cn, co, az, cp, cq, F int32
	var cr, ac, ad, cs, ct, cu, cv, cw, cx, cy, cz, aA, cA, cB, n, aB int32
	var cC, t, aC, G, aD, aE, aF, cD, cE, f, H, cF, cG, aG, cH, ae int32
	var af, cI, ag, aH, cJ, aI, aJ, cK, cL, cM, cN, cO, cP, cQ, cR, I int32
	var cS, cT, cU, cV, cW, ah, cX, cY, aK, ai, cZ, c0, c1, c2, u, v int32
	var w, x, c3, c4, c5, c6, c7, c8, o, c9, da, db int32
	_, _ = cd, c0
	y = 0
	aL = m.G1
	if aL == 2 {
		goto l
	}
	z = l0
	i = l1
	c = l2
	J = y
	aj = y
	K = y
m:
	aW = m.G1
	if aW == 2 {
		goto n
	}
	j = y
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	g = aj
q:
	a5 = m.G1
	al = 0
	if base.B2i32(a5 == al)|base.B2i32(j == al) != 0 {
		goto r
	}
	d = J
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	k = K
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
d:
	cq = m.G1
	if cq != 0 {
		goto y
	}
	F = base.B2i32(c == 0)
z:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	ad = F
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
D:
	I = ad
e:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	ah = I
H:
	cX = m.G1
	if cX == 0 {
		goto I
	}
	ai = ah
J:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
f:
	c2 = m.G1
	if c2 == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = aQ
	i = aV
	c = aR
	J = aT
	aj = aS
	K = aU
	goto m
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = x
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	m.StepsLeft = b
	return
n:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	j = a2
	goto o
p:
	a4 = m.G0
	ak = a4 - 16
	m.G0 = ak
	g = ak
	goto q
r:
	L = 0
	a6 = m.G1
	if a6 == 2 {
		goto N
	}
	p = i
	am = L
	an = L
O:
	be = m.G1
	if be == 2 {
		goto P
	}
	ao = L
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	O = am
	P = an
S:
	bo = m.G1
	ap = 0
	if base.B2i32(bo == ap)|base.B2i32(ao == ap) != 0 {
		goto T
	}
	ar = p
U:
	br = m.G1
	if br == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = m.G1
	if bB == 1 {
		u = i
		v = J
		w = K
		x = 0
		goto a
	}
	d = as
	goto s
N:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	p = bb
	am = bd
	an = bc
	goto O
W:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	as = 0
	goto g
P:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = bk
	goto Q
R:
	m.StepsLeft = b - 1
	bm = Fn8202(m, p)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	O = bm
	P = bn
	goto S
T:
	aq = 0
	m.StepsLeft = b - 1
	bp = Fn6291(m, p, O, P, aq)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto W
	}
	ar = bp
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
	bF = m.G1
	if bF == 2 {
		goto X
	}
	r = 16791170
	l = g
	at = A
	au = A
	R = A
Y:
	bP = m.G1
	if bP == 2 {
		goto Z
	}
	B = A
aa:
	bW = m.G1
	if bW == 0 {
		goto ab
	}
	S = at
	e = au
ac:
	b0 = m.G1
	if b0 == 0 {
		goto ad
	}
	C = S
ae:
	b1 = m.G1
	aw = 0
	if base.B2i32(b1 == aw)|base.B2i32(B == aw) != 0 {
		goto af
	}
	D = C
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	E = R
ai:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(B == 1) != 0 {
		goto aj
	}
	T = l
ak:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
	U = r
	V = T
	W = D
am:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(B == 2) != 0 {
		goto an
	}
h:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
i:
	az = 1
	cp = m.G1
	if cp == az {
		u = i
		v = d
		w = k
		x = az
		goto a
	}
	goto d
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bK
	l = bO
	at = bL
	au = bM
	R = bN
	goto Y
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ab
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	goto i
Z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	B = bV
	goto aa
ab:
	bX = m.G0
	av = bX - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bY = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	S = base.B2i32(bZ == 2)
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
	b2 = Fn7181(m, C)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		X = r
		Y = l
		Z = C
		aa = R
		ab = 0
		goto b
	}
	D = b2
	goto ag
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = b5
	goto ai
aj:
	m.StepsLeft = b - 1
	b7 = Fn2352(m, 0, D, E, r, l)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b8 = m.G1
	if b8 == ax {
		X = r
		Y = l
		Z = D
		aa = E
		ab = ax
		goto b
	}
	T = b7
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	cb = *(*int32)(unsafe.Add(a, _consts[74]))
	U = ca
	V = cb
	W = e + 12
	goto am
an:
	ay = 1
	m.StepsLeft = b - 1
	cd = Fn7065(m, U, V, ay, W)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == ay {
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
	ct = m.G1
	if ct == 2 {
		goto ap
	}
	aA = 0
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
as:
	cJ = m.G1
	aI = 0
	if base.B2i32(cJ == aI)|base.B2i32(aA == aI) != 0 {
		goto at
	}
au:
	cL = m.G1
	if cL == 0 {
		goto av
	}
j:
	cR = m.G1
	if cR == 1 {
		u = ad
		v = d
		w = k
		x = 2
		goto a
	}
	goto D
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aJ
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	goto j
ap:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aA = cz
	goto aq
ar:
	cB = m.G0
	n = cB - 16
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
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	t = cC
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
	aE = *(*int32)(unsafe.Add(a, _consts[36]))
	if aE == 0 {
		goto aA
	}
	f = aE
aB:
	H = *(*int32)(unsafe.Add(a, uint32(f+132)))
	cF = *(*int32)(unsafe.Add(a, uint32(f+136)))
	if H != cF {
		goto aC
	}
	aG = f + 128
	cH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if H != 0 {
		goto aD
	}
	ae = 64
aE:
	m.StepsLeft = b - 1
	af = Fn8212(m, cH, ae<<2)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f+136))) = ae
	*(*int32)(unsafe.Add(a, uint32(aG))) = af
	cI = *(*int32)(unsafe.Add(a, uint32(f+132)))
	ag = cI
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
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	cD = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	f = cE
	goto aB
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(f+128)))
	ag = H
	aH = cG
	goto aF
aD:
	ae = H << 1
	goto aE
at:
	aJ = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778590, aJ)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aw
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn6876(m, z, d, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = I
		v = d
		w = k
		x = 3
		goto a
	}
	goto F
G:
	cV = *(*int32)(unsafe.Add(a, _consts[46]))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+200))))
	ah = base.B2i32(cW&1 == 0)
	goto H
I:
	if ah != 0 {
		goto f
	}
	if d&1 != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cY = Fn6298(m, d)
	a = m.M
	b = m.StepsLeft
	aK = cY
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aK
	ai = g + 12
	goto J
aG:
	aK = d<<8 | 14
	goto aH
K:
	m.StepsLeft = b - 1
	c0 = Fn7039(m, z, 2929, ai)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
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
func Fn6942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, d, G int32
	var H, I, J, K, L, as, at, au, av, aw, ax, ay, j, az, aA, N int32
	var aB, O, n, o, w, x, y, z, aC, P, aD, aE, c, aF, Q, p int32
	var k, aG, R, aH, A, aI, aJ, aK, aL, aM, S, aN, aO, i, T, aP int32
	var aQ, aR, aS, aT, aU, aV, B, aW, U, q, V, aX, r, aY, W, aZ int32
	var a0, C, a1, l, X, a2, a3, D, a4, a5, Y, a6, Z, a7, aa, ab int32
	var ac, a8, a9, ba, bb, bc, bd, ad, be, bf, bg, E, ae, bh, e, bi int32
	var af, bj, bk, F, bl, bm, bn, bo, bp, bq, s, t, u, v, br, bs int32
	var bt, bu, bv, bw, h, bx, by, bz int32
	f = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	d = l0
	G = f
	H = f
	I = f
	J = f
	K = f
	L = f
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	j = f
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	n = G
	o = H
	w = I
	x = J
	y = K
	z = L
j:
	aC = m.G1
	P = 0
	if base.B2i32(aC == P)|base.B2i32(j == P) != 0 {
		goto k
	}
	c = n
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	p = d
	k = o
n:
	aG = m.G1
	if k != 0 {
		goto o
	}
	R = 1
p:
	if R != 0 {
		goto q
	}
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 28
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = al
	G = ar
	H = am
	I = an
	J = ao
	K = ap
	L = aq
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 28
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
	j = ay
	goto h
i:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O & 2097152
	o = aA
	w = N & 7
	x = int32(uint32(N)>>3) & 1
	y = aB
	z = O & 524288
	goto j
k:
	m.StepsLeft = b - 1
	aD = Fn6943(m, o, w, x, y, z, n)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		s = d
		t = n
		u = o
		v = 0
		goto a
	}
	c = aD
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = Q
	k = base.B2i32(Q == 2)
	goto n
o:
	R = aG
	goto p
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	e = p
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	bk = m.G1
	if bk == 0 {
		goto x
	}
	F = k
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
b:
	bo = m.G1
	if bo == 0 {
		goto C
	}
D:
	goto r
t:
	A = 0
	aI = m.G1
	if aI == 2 {
		goto E
	}
	i = p
	T = A
F:
	aP = m.G1
	if aP == 2 {
		goto G
	}
	B = A
H:
	aW = m.G1
	if aW == 0 {
		goto I
	}
	q = T
	V = A
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	r = q
L:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(B == W) != 0 {
		goto M
	}
	C = i
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	l = C
	X = r
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
	D = X
R:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(B == 1) != 0 {
		goto S
	}
	Z = l
T:
	a7 = m.G1
	if a7 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bh = m.G1
	if bh == ae {
		s = p
		t = c
		u = k
		v = ae
		goto a
	}
	e = E
	goto u
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	aO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = aN
	T = aO
	goto F
d:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ac
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	E = 0
	goto c
G:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	B = aV
	goto H
I:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	q = U
	V = U & 32768
	goto J
K:
	if V != 0 {
		l = i
		X = q
		goto P
	}
	r = int32(uint32(q)>>16) & 15
	goto L
M:
	m.StepsLeft = b - 1
	aZ = Fn3097(m, i, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		aa = i
		ab = r
		ac = 0
		goto d
	}
	C = aZ
	goto N
O:
	E = C
	goto c
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	D = a3
	goto R
S:
	m.StepsLeft = b - 1
	a5 = Fn3097(m, l, D)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		aa = l
		ab = D
		ac = Y
		goto d
	}
	Z = a5
	goto T
U:
	E = Z
	goto c
v:
	af = 2
	m.StepsLeft = b - 1
	Fn3086(m, e, 4005, af)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		s = e
		t = c
		u = k
		v = af
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = e
	F = base.B2i32(e == 0)
	goto y
z:
	if F != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn2819(m, c, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = e
		t = c
		u = F
		v = 3
		goto a
	}
	goto b
C:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bp & -1048577
	goto D
s:
	m.StepsLeft = b
	return c
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, i, j, k int32
	var f, V, W, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, z, aX, X int32
	var aY, c, A, aZ, Y, a0, a1, a2, a3, a4, B, a5, a6, a7, C, D int32
	var E, a8, a9, ba, bb, bc, bd, be, Z, bf, n, bg, aa, bh, bi, ab int32
	var bj, bk, bl, bm, bn, bo, bp, F, bq, br, bs, ac, bt, d, bu, ad int32
	var ae, bv, o, G, H, bw, p, bx, h, by, bz, bA, bB, bC, q, bD int32
	var bE, bF, bG, r, af, ag, ah, bH, bI, bJ, bK, bL, bM, bN, ai, bO int32
	var bP, I, aj, ak, al, am, an, bQ, s, bR, ao, t, ap, u, bS, aq int32
	var bT, ar, as, at, au, av, bU, J, K, bV, aw, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, v, b4, b5, b6, ax, b7, ay, b8, L, az, N, b9, O int32
	var ca, cb, cc, cd, w, ce, aA, cf, cg, x, ch, ci, P, cj, aB, ck int32
	var cl, aC, Q, R, S, T, U, cm, cn, co, cp, cq, cr, g, cs, ct int32
	var cu int32
	_ = cb
	y = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	i = l0
	j = l1
	k = l2
	f = l3
	V = y
	W = y
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	l = y
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	c = V
	A = W
l:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(l == Y) != 0 {
		goto m
	}
	d = f
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	o = i
	G = j
	H = k
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	p = o
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	ay = p
u:
	b8 = m.G1
	if b8 != 0 {
		goto v
	}
	L = A + 628
w:
	az = ay
	N = H
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 != 0 {
		goto y
	}
	O = c + 12
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	aA = N
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = aI
	j = aN
	k = aJ
	f = aK
	V = aL
	W = aM
	goto h
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = U
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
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
	l = aU
	goto j
k:
	aW = m.G0
	z = aW - 16
	m.G0 = z
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if f != 0 {
		goto F
	}
G:
	c = z
	A = aX
	goto l
F:
	X = f + 4
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY + 1
	goto G
m:
	a0 = m.G1
	if a0 == 2 {
		goto H
	}
	C = 10
	D = f
	E = 20
I:
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	Z = 0
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
	n = C
M:
	bg = m.G1
	aa = 0
	if base.B2i32(bg == aa)|base.B2i32(Z == aa) != 0 {
		goto N
	}
	ab = n
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		Q = i
		R = j
		S = k
		T = f
		U = 0
		goto a
	}
	d = ac
	goto n
H:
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
	D = a6
	E = a7
	goto I
Q:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ac = 0
	goto b
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = be
	goto K
L:
	n = C<<12 | 256 | 26
	goto M
N:
	m.StepsLeft = b - 1
	bh = Fn2815(m, D, n, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto Q
	}
	ab = bh
	goto O
P:
	ac = ab
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = k
	ad = d + 12
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	ae = d + 8
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	bv = *(*int32)(unsafe.Add(a, _consts[36]))
	o = bv
	G = ae
	H = ad
	goto p
q:
	if o != 0 {
		ay = o
		goto u
	}
	p = c + 8
	goto r
s:
	h = 0
	by = m.G1
	if by == 2 {
		goto R
	}
	r = p
	af = h
	ag = h
	ah = h
S:
	bH = m.G1
	if bH == 2 {
		goto T
	}
	ai = h
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	ao = h
	t = af
	ap = ag
	u = ah
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	K = ap
Y:
	bV = m.G1
	aw = 0
	if base.B2i32(bV == aw)|base.B2i32(ai == aw) != 0 {
		goto Z
	}
c:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
d:
	ax = 1
	b7 = m.G1
	if b7 == ax {
		Q = p
		R = G
		S = H
		T = d
		U = ax
		goto a
	}
	goto t
R:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bD
	af = bG
	ag = bE
	ah = bF
	goto S
ab:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	goto d
T:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ai = bN
	goto U
V:
	bP = m.G0
	I = bP - 16
	m.G0 = I
	aj = *(*int32)(unsafe.Add(a, _consts[46]))
	ak = *(*int32)(unsafe.Add(a, _consts[36]))
	if ak != 0 {
		s = ak
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if an == am {
		s = am
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(an+12)))
	s = bQ
e:
	bR = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	ao = base.B2i32(s != bR)
	t = I
	ap = s
	u = aj
	goto W
X:
	if ao == 0 {
		goto ac
	}
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	if as != 0 {
		J = as
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if av == au {
		J = au
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	J = bU
f:
	K = J
	goto Y
ac:
	aq = u + 48
	bT = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bT + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	goto c
Z:
	m.StepsLeft = b - 1
	Fn7437(m, K, u, r)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ab
	}
	goto c
aa:
	m.G0 = t + 16
	goto d
v:
	L = G
	goto w
y:
	O = az
	goto z
A:
	m.StepsLeft = b - 1
	cb = Fn5831(m, L, d, 4016, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		Q = O
		R = L
		S = N
		T = d
		U = 2
		goto a
	}
	goto B
C:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = base.B2i32(w == 0)
	if w == 0 {
		az = ce
		N = w
		goto x
	}
	aA = w
	goto D
E:
	cg = *(*int32)(unsafe.Add(a, _consts[36]))
	if cg == 0 {
		goto ad
	}
	aC = aA
ae:
	m.G0 = c + 16
	m.StepsLeft = b
	return aC
ad:
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	ch = *(*int32)(unsafe.Add(a, uint32(x+184)))
	ci = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if ch == ci {
	}
	P = x + 48
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	aB = cj - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if ck == 0 {
		goto af
	}
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = cl
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(x+44))) = 0
	goto ag
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2819(m, g, i)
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
	Fn2819(m, g, e)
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
	Fn2819(m, g, r)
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
func Fn7240(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, W, X, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj int32
	var f, ak, w, l, al, am, an, ao, ap, x, aq, ar, n, y, as, at int32
	var au, av, aw, ax, ay, z, az, aA, A, aB, c, B, aC, C, D, aD int32
	var aE, aF, aG, o, aH, E, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, F int32
	var aR, aS, aT, aU, aV, G, aW, aX, aY, aZ, a0, a1, a2, H, a3, a4 int32
	var a5, a6, a7, a8, a9, I, ba, bb, g, bc, J, K, bd, be, L, bf int32
	var bg, bh, bi, bj, bk, N, bl, bm, bn, bo, bp, O, P, bq, p, br int32
	var bs, bt, bu, bv, bw, h, bx, by, bz, bA, q, Q, r, s, bB, bC int32
	var bD, bE, bF, bG, bH, R, bI, bJ, S, i, bK, T, bL, bM, d, bN int32
	var U, bO, bP, t, bQ, bR, bS, bT, bU, bV, bW, j, bX, bY, bZ, b0 int32
	var b1, u, v, b2, b3, b4, b5, b6, V, b7, b8, b9, ca, cb int32
	k = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	e = l0
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	f = k
i:
	ak = m.G1
	w = 0
	if base.B2i32(ak == w)|base.B2i32(f == w) != 0 {
		goto j
	}
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	p = e
m:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 2) != 0 {
		goto n
	}
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto g
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = v
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + V
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = u
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + V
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
	f = aj
	goto i
j:
	l = 0
	al = m.G1
	if al == 2 {
		goto q
	}
	n = 16799708
	y = l
r:
	as = m.G1
	if as == 2 {
		goto s
	}
	z = l
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	c = y
	B = l
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	o = n
x:
	aH = m.G1
	E = 0
	if base.B2i32(aH == E)|base.B2i32(z == E) != 0 {
		goto y
	}
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
b:
	aK = m.G1
	if aK == 0 {
		goto B
	}
c:
	aU = m.G1
	if aU == 1 {
		u = e
		v = 0
		goto a
	}
	goto k
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = aq
	y = ar
	goto r
C:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	goto c
s:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = ay
	goto t
u:
	aA = m.G0
	A = aA - 16
	m.G0 = A
	aB = *(*int32)(unsafe.Add(a, _consts[36]))
	c = A
	B = aB
	goto v
w:
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(D+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	if aD == aF {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	aG = *(*int32)(unsafe.Add(a, _consts[75]))
	o = aG
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, o, 16810140, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = c + 16
	goto c
l:
	G = 0
	aW = m.G1
	if aW == 2 {
		goto D
	}
	H = G
E:
	a3 = m.G1
	if a3 == 2 {
		goto F
	}
	I = G
G:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	g = H
I:
	bc = m.G1
	J = 0
	if base.B2i32(bc == J)|base.B2i32(I == J) != 0 {
		goto J
	}
	L = g
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 1
	bq = m.G1
	if bq == P {
		u = e
		v = P
		goto a
	}
	p = O
	goto m
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	H = a2
	goto E
M:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = K
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + N
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = g
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + N
	O = 0
	goto d
F:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	I = a9
	goto G
H:
	bb = *(*int32)(unsafe.Add(a, _consts[68]))
	g = bb
	goto I
J:
	K = 0
	m.StepsLeft = b - 1
	bd = Fn4769(m, g, K)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto M
	}
	L = bd
	goto K
L:
	O = L
	goto d
n:
	bs = m.G1
	if bs == 2 {
		goto N
	}
	q = 0
	Q = k
	r = p
	s = 1601
O:
	bB = m.G1
	if bB == 2 {
		goto P
	}
	R = k
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	i = Q
S:
	bK = m.G1
	T = 0
	if base.B2i32(bK == T)|base.B2i32(R == T) != 0 {
		goto T
	}
	d = q
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
e:
	b0 = m.G1
	if b0 == 1 {
		u = p
		v = 2
		goto a
	}
	goto o
N:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = bz
	Q = bA
	r = by
	s = bx
	goto O
W:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 16
	goto e
P:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	R = bH
	goto Q
R:
	bJ = m.G0
	S = bJ - 16
	m.G0 = S
	i = S
	goto S
T:
	m.StepsLeft = b - 1
	bL = Fn2944(m, 12)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto W
	}
	d = bL
	goto U
V:
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	bO = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+156)))
	if bP != 0 {
		goto X
	}
	t = 18648112
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	m.G0 = i + 16
	goto e
X:
	t = 18648108
	goto Y
p:
	m.StepsLeft = b
	return 2
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(C))) = 4109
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
	af = Fn7271(m, d, h, e)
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
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 4110
	goto q
r:
	m.StepsLeft = c - 1
	am = Fn7272(m, l, h, e)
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
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 4111
	goto v
w:
	m.StepsLeft = c - 1
	as = Fn7273(m, f, h, e)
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
func Fn7300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto u
v:
	W = 1
	m.StepsLeft = f - 1
	Fn6950(m, t, W)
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
func Fn7306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn6950(m, t, V)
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
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	t = T
	goto u
v:
	V = 1
	m.StepsLeft = f - 1
	Fn6950(m, t, V)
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
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	t = S
	goto u
v:
	U = 1
	m.StepsLeft = f - 1
	Fn6950(m, t, U)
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
func Fn7386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, L, N, O, P, Q, b, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, g, w, c, h, x, y, z, A, B, C int32
	var D, E, F, G, H, ag, ah, ai, aj, ak, al, am, I, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, aB, J, aC, aD, K, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, aN int32
	e = 0
	L = m.G1
	if L == 2 {
		goto a
	}
	g = l0
	w = l1
	c = l2
	h = l3
	x = e
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
b:
	ag = m.G1
	if ag == 2 {
		goto c
	}
	I = e
d:
	an = m.G1
	if an == 0 {
		goto e
	}
	i = w
	j = c
	k = x
	l = y
	n = z
	o = A
	p = B
	q = C
	r = D
	s = E
	t = F
	u = G
	v = H
f:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(I == J) != 0 {
		goto g
	}
	K = g
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 60
	Q = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = R
	w = S
	c = T
	h = U
	x = af
	y = V
	z = W
	A = X
	B = Y
	C = Z
	D = aa
	E = ab
	F = ac
	G = ad
	H = ae
	goto b
j:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 60
	m.StepsLeft = f
	return 0
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = am
	goto d
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = *(*int32)(unsafe.Add(a, uint32(c+20)))
	au = *(*int32)(unsafe.Add(a, uint32(c+24)))
	av = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+40)))
	az = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+48)))
	i = ao
	j = aA
	k = az
	l = ap
	n = aq
	o = ar
	p = as
	q = at
	r = au
	s = av
	t = aw
	u = ax
	v = ay
	goto f
g:
	m.StepsLeft = f - 1
	aC = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, k, j)
	a = m.M
	f = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto j
	}
	K = aC
	goto h
i:
	m.StepsLeft = f
	return K
}
func Fn7486(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[22]))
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
	h = 18012304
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
	Fn2371(m, w, h)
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
	Fn2372(m, e, G)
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
	bj = Fn7451(m, s, f, 4252, 10)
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
	if H == 17997472 {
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
	bq = Fn2944(m, 28)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4252
	*(*int64)(unsafe.Add(a, uint32(d))) = 282020437557249
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	goto w
x:
	m.StepsLeft = b - 1
	Fn7450(m, s, d)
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
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	K = bx
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16885125, 0)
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
func Fn7515(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, c, i, ad, ae int32
	var j, aU, aV, aW, aX, aY, aZ, a0, k, a1, a2, af, e, d, a3, a4 int32
	var ag, ah, O, t, l, a5, u, P, Q, a6, ai, a7, a8, aj, a9, ak int32
	var ba, al, bb, bc, bd, n, o, be, v, bf, bg, bh, bi, bj, w, bk int32
	var bl, bm, bn, R, am, an, ao, bo, bp, bq, br, bs, bt, bu, S, bv int32
	var bw, T, bx, x, y, U, z, by, ap, bz, bA, A, bB, bC, aq, ar int32
	var bD, bE, as, bF, at, au, bG, av, aw, bH, bI, bJ, bK, bL, bM, B int32
	var bN, bO, bP, ax, ay, bQ, C, bR, bS, D, bT, bU, bV, bW, bX, p int32
	var bY, bZ, b0, b1, b2, V, E, az, W, aA, b3, b4, b5, b6, b7, b8 int32
	var b9, X, ca, aB, Y, Z, aa, cb, aC, cc, cd, f, ce, aD, cf, cg int32
	var aE, ab, ch, aF, ci, cj, aG, aH, aI, ck, cl, cm, cn, co, cp, q int32
	var cq, cr, cs, aJ, ct, ac, cu, r, F, G, H, cv, cw, cx, I, J int32
	var K, L, N, cy, cz, cA, cB, cC, cD, s, cE, cF, cG int32
	g = 0
	aK = m.G1
	if aK == 2 {
		goto g
	}
	c = l0
	i = g
	ad = g
	ae = g
	j = g
h:
	aU = m.G1
	if aU == 2 {
		goto i
	}
	k = g
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	e = ad
	d = ae
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	O = i
	t = e
	l = j
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	Q = O
p:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(k == ai) != 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	aj = Q
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	n = aj
	o = t
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	C = l
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ac = c
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	r = ac
	F = n
	G = o
	H = C
b:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = aP
	i = aQ
	ad = aR
	ae = aS
	j = aT
	goto h
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = N
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = L
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return 0
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	k = a0
	goto j
k:
	a2 = m.G0
	af = a2 - 16
	m.G0 = af
	e = base.B2i32(c == 0)
	d = af
	goto l
m:
	if e != 0 {
		r = c
		F = i
		G = e
		H = j
		goto b
	}
	if c&3 != 0 {
		r = c
		F = i
		G = e
		H = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 != 12 {
		r = c
		F = i
		G = e
		H = j
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	O = ah
	t = ah
	l = ag
	goto n
o:
	u = O
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18014652 {
		aj = u
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if P != 0 {
		u = P
		goto G
	}
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, t, 18014652)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		I = c
		J = Q
		K = t
		L = l
		N = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = c + 20
	if l&1 != 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ba
I:
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = bc
	o = bd
	goto v
H:
	al = ak
	goto I
w:
	v = 0
	bf = m.G1
	if bf == 2 {
		goto J
	}
	R = o
	am = v
	an = v
	ao = v
K:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	S = v
M:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	x = R
	y = am
	U = an
	z = ao
O:
	by = m.G1
	ap = 0
	if base.B2i32(by == ap)|base.B2i32(S == ap) != 0 {
		goto P
	}
	A = x
Q:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto R
	}
	aq = base.B2i32(A == 2)
S:
	if aq != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
	au = y
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = 1
	bQ = m.G1
	if bQ == ay {
		I = c
		J = n
		K = o
		L = l
		N = ay
		goto a
	}
	C = ax
	goto x
J:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	R = bk
	am = bn
	an = bl
	ao = bm
	goto K
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aw
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 16
	ax = 0
	goto c
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = bu
	goto M
N:
	bw = m.G0
	T = bw - 16
	m.G0 = T
	m.StepsLeft = b - 1
	bx = Fn4409(m, R)
	a = m.M
	b = m.StepsLeft
	x = bx
	y = 2
	U = T
	z = T + 15
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn6783(m, x, z, 3956)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		av = x
		aw = 0
		goto d
	}
	A = bz
	goto Q
R:
	aq = z
	goto S
T:
	ar = bB
	goto U
V:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(S == 1) != 0 {
		goto Y
	}
	at = y
Z:
	au = at
	goto W
Y:
	m.StepsLeft = b - 1
	bE = Fn5914(m, A)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		av = A
		aw = as
		goto d
	}
	at = bE
	goto Z
X:
	m.G0 = U + 16
	ax = au
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	goto z
A:
	D = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	V = 16913583
	E = d
	az = D
	W = D
	aA = D
ab:
	b3 = m.G1
	if b3 == 2 {
		goto ac
	}
	X = D
ad:
	ca = m.G1
	if ca == 0 {
		goto ae
	}
	Z = az
	aa = aA
af:
	cb = m.G1
	aC = 0
	if base.B2i32(cb == aC)|base.B2i32(X == aC) != 0 {
		goto ag
	}
	f = Z
ah:
	ce = m.G1
	if ce == 0 {
		goto ai
	}
	ab = W
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(X == 1) != 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = m.G1
	if ct == 1 {
		I = c
		J = n
		K = o
		L = C
		N = 2
		goto a
	}
	ac = aJ
	goto B
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = bY
	E = b2
	az = bZ
	W = b0
	aA = b1
	goto ab
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aI
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aa
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	aJ = 0
	goto e
ac:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	X = b9
	goto ad
ae:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = E
	Z = aB
	aa = Y
	goto af
ag:
	m.StepsLeft = b - 1
	cc = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aG = Z
		aH = W
		aI = 0
		goto f
	}
	f = cc
	goto ah
ai:
	aD = f + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cf&32 != 0 {
		goto an
	}
	aE = aD
ao:
	ab = aE
	goto aj
an:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cg
	goto ao
ak:
	m.StepsLeft = b - 1
	Fn5799(m, f, ab, V, E)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ci = m.G1
	if ci == aF {
		aG = f
		aH = ab
		aI = aF
		goto f
	}
	goto al
am:
	m.G0 = aa + 16
	aJ = f
	goto e
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return ac
D:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16823129)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		I = r
		J = F
		K = G
		L = H
		N = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7545(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var f, i, N, O, v, j, w, x, k, aC, aD, aE, aF, aG, aH, aI int32
	var y, aJ, P, p, q, aK, aL, z, aM, Q, R, r, g, h, l, n int32
	var aN, aO, S, T, s, A, U, aP, o, t, u, aQ, V, aR, aS, B int32
	var aT, W, C, X, Y, aU, D, aV, E, F, G, H, I, J, K, aW int32
	var Z, aX, aY, aZ, a0, a1, a2, a3, aa, a4, a5, a6, a7, a8, a9, ba int32
	var ab, bb, bc, L, bd, ac, ad, be, bf, bg, bh, bi, bj, bk, bl, ae int32
	var bm, bn, bo, bp, bq, af, br, bs, ag, ah, ai, aj, ak, al, am, an int32
	var bt, bu, bv, bw, bx, by, d, bz, bA, bB int32
	_ = be
	e = 0
	ao = m.G1
	if ao == 2 {
		goto c
	}
	f = l0
	i = l1
	N = e
	O = e
	v = e
	j = e
	w = e
	x = e
	k = e
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	y = e
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	p = N
	q = O
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	r = i
	g = p
	h = v
	l = w
	n = x
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	o = r
	t = j
	u = k
l:
	aQ = m.G1
	V = 0
	if base.B2i32(aQ == V)|base.B2i32(y == V) != 0 {
		goto m
	}
	B = g
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
p:
	W = o
	C = B
	X = t
	Y = u
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	E = W
	F = C
	G = h
	H = X
	I = l
	J = n
	K = Y
a:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(y == 1) != 0 {
		goto s
	}
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	m.StepsLeft = b
	return
c:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 36
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = at
	i = aB
	N = au
	O = av
	v = aw
	j = ax
	w = ay
	x = az
	k = aA
	goto d
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 36
	m.StepsLeft = b
	return
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	y = aI
	goto f
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	p = base.B2i32(4294967292 <= uint32(P))
	q = P
	goto h
i:
	if p != 0 {
		E = i
		F = p
		G = v
		H = j
		I = w
		J = x
		K = k
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[76]))))
	z = 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(z)%32)))+uint32(_consts[76]))))
	Q = *(*int32)(unsafe.Add(a, uint32(f+z)))
	R = q + z
	r = base.B2i32(uint32(Q) < uint32(R))
	g = Q
	h = R
	l = aL
	n = aM
	goto j
k:
	if r == 0 {
		goto v
	}
	S = 1
	if uint32(g) <= uint32(S) {
		goto w
	}
	T = g
x:
	s = T
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s < 0 {
		E = s
		F = g
		G = h
		H = j
		I = l
		J = n
		K = k
		goto a
	}
	A = s << 1
	if uint32(A) < uint32(h) {
		s = A
		goto y
	}
	U = f + 8
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	o = A
	t = aP
	u = U
	goto l
v:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	W = r
	C = aO
	X = j
	Y = k
	goto q
w:
	T = S
	goto x
m:
	m.StepsLeft = b - 1
	aR = Fn2962(m, t, o, g)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ag = o
		ah = g
		ai = h
		aj = t
		ak = l
		al = n
		am = u
		an = 0
		goto b
	}
	B = aR
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	D = C + q
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(n)
	aV = 30812
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aV)
	m.StepsLeft = b
	return
s:
	Z = 0
	aX = m.G1
	if aX == 2 {
		goto z
	}
	aa = Z
A:
	a4 = m.G1
	if a4 == 2 {
		goto B
	}
	ab = Z
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	L = aa
E:
	bd = m.G1
	ac = 0
	if base.B2i32(bd == ac)|base.B2i32(ab == ac) != 0 {
		goto F
	}
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
I:
	af = 1
	br = m.G1
	if br == af {
		ag = E
		ah = F
		ai = G
		aj = H
		ak = I
		al = J
		am = K
		an = af
		goto b
	}
	goto t
z:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	aa = a3
	goto A
J:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ae
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ae
	goto I
B:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = ba
	goto C
D:
	bc = *(*int32)(unsafe.Add(a, _consts[77]))
	L = bc
	goto E
F:
	ad = 1
	m.StepsLeft = b - 1
	be = Fn8174(m, 16965872, 33, ad, L)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ad {
		goto J
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var f, i, X, Y, r, z, j, s, k, aJ, aK, aL, aM, aN, aO, aP int32
	var A, aQ, Z, p, l, aR, t, aS, aa, ab, u, h, g, n, o, aT int32
	var aU, ac, B, v, C, ad, ae, aV, q, w, x, aW, af, aX, aY, D int32
	var aZ, E, y, F, G, a0, H, I, J, K, L, N, O, a1, P, Q int32
	var R, S, T, U, V, a2, ag, a3, a4, a5, a6, a7, a8, a9, ah, ba int32
	var bb, bc, bd, be, bf, bg, ai, bh, bi, W, bj, aj, ak, bk, bl, bm int32
	var bn, bo, bp, bq, br, al, bs, bt, bu, bv, bw, am, bx, by, an, ao int32
	var ap, aq, ar, as, at, au, bz, bA, bB, bC, bD, bE, d, bF, bG, bH int32
	_ = bk
	e = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	f = l0
	i = l1
	X = e
	Y = e
	r = e
	z = e
	j = e
	s = e
	k = e
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	A = e
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	p = X
	l = Y
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	u = i
	h = p
	g = r
	n = z
	o = s
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	q = u
	w = j
	x = k
m:
	aW = m.G1
	af = 0
	if base.B2i32(aW == af)|base.B2i32(A == af) != 0 {
		goto n
	}
	D = h
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
q:
	E = q
	y = D
	F = w
	G = x
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
t:
	H = E
	I = y
	J = g
	K = n
	L = F
	N = o
	O = G
a:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aA
	i = aI
	X = aB
	Y = aC
	r = aD
	z = aE
	j = aF
	s = aG
	k = aH
	goto e
c:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = at
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 36
	m.StepsLeft = b
	return
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	A = aP
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(Z == 0)
	l = Z
	goto i
j:
	if p != 0 {
		H = i
		I = p
		J = r
		K = z
		L = j
		N = s
		O = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(t^-1) < uint32(l) {
		P = i
		Q = p
		R = r
		S = t
		T = j
		U = s
		V = k
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ab = l + t
	u = base.B2i32(uint32(aa) < uint32(ab))
	h = aa
	g = ab
	n = t
	o = aS
	goto k
l:
	if u == 0 {
		goto y
	}
	ac = 1
	if uint32(h) <= uint32(ac) {
		goto z
	}
	B = h
A:
	if 2 <= uint32(g) {
		goto B
	}
	ad = B
C:
	ae = f + 8
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = ad
	w = aV
	x = ae
	goto m
y:
	aU = *(*int32)(unsafe.Add(a, uint32(f+8)))
	E = u
	y = aU
	F = j
	G = k
	goto r
z:
	B = ac
	goto A
B:
	v = B
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < 0 {
		P = v
		Q = h
		R = g
		S = n
		T = j
		U = o
		V = k
		goto b
	}
	C = v << 1
	if uint32(C) < uint32(g) {
		v = C
		goto D
	}
	ad = C
	goto C
n:
	m.StepsLeft = b - 1
	aX = Fn2962(m, w, q, h)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		an = q
		ao = h
		ap = g
		aq = n
		ar = w
		as = o
		at = x
		au = 0
		goto c
	}
	D = aX
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = q
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if l == 0 {
		H = E
		I = y
		J = g
		K = n
		L = F
		N = o
		O = G
		goto a
	}
	base.MemoryCopy(m, y+n, o, l)
	goto t
u:
	m.StepsLeft = b
	return
v:
	ag = 0
	a3 = m.G1
	if a3 == 2 {
		goto E
	}
	ah = ag
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	ai = ag
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	W = ah
J:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(ai == aj) != 0 {
		goto K
	}
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
N:
	am = 1
	bx = m.G1
	if bx == am {
		an = P
		ao = Q
		ap = R
		aq = S
		ar = T
		as = U
		at = V
		au = am
		goto c
	}
	goto w
E:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ah = a9
	goto F
O:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + al
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = W
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + al
	goto N
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, _consts[77]))
	W = bi
	goto J
K:
	ak = 1
	m.StepsLeft = b - 1
	bk = Fn8174(m, 16965872, 33, ak, W)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == ak {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7749(m *base.Module, l0 int32, l1 int32) {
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
	Fn8100(m, 16873875, 16886133, 10, 16791759)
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
	Fn7543(m, l, k, w)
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
	bf = Fn7533(m, E, d, aa)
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
func Fn7817(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var f, o, S, z, A, B, C, T, D, aC, aD, aE, aF, aG, aH, aI int32
	var p, aJ, aK, q, r, aL, U, V, aM, aN, aO, aP, aQ, W, aR, aS int32
	var s, j, aT, aU, aV, aW, aX, aY, aZ, X, a0, a1, Y, a2, a3, Z int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, aa, be, bf, bg, ab, bh int32
	var k, bi, ac, ad, ae, h, t, g, i, u, bj, bk, af, l, ag, E int32
	var bl, F, bm, bn, ah, ai, n, bo, bp, bq, v, br, bs, bt, bu, bv int32
	var bw, w, bx, by, bz, bA, x, G, H, I, bB, bC, bD, bE, bF, bG int32
	var bH, bI, aj, ak, bJ, bK, al, bL, bM, bN, bO, bP, bQ, bR, y, bS int32
	var bT, bU, am, bV, an, bW, J, K, L, N, O, P, Q, R, bX, bY int32
	var bZ, b0, b1, b2, d, b3, b4, b5 int32
	e = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	f = l0
	o = l1
	S = e
	z = e
	A = e
	B = e
	C = e
	T = e
	D = e
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	p = e
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	q = S
	r = T
j:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(p == U) != 0 {
		goto k
	}
	k = C
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	h = q
	t = z
	g = A
	i = B
	u = D
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	E = t
p:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	ah = h
r:
	ai = E
	n = ah
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	v = f
u:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	an = v
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 36
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = at
	o = aB
	S = au
	z = av
	A = aw
	B = ax
	C = az
	T = ay
	D = aA
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 36
	m.StepsLeft = b
	return
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	p = aI
	goto h
i:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aK
	r = f + 364
	goto j
k:
	V = 0
	aM = m.G1
	if aM == 2 {
		goto z
	}
	s = r
	j = q
A:
	aT = m.G1
	if aT == 2 {
		goto B
	}
	X = V
C:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto D
	}
	Y = base.B2i32(j == 0)
E:
	if a0|Y == 0 {
		goto F
	}
G:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(X == Z) != 0 {
		goto H
	}
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		J = f
		K = q
		L = z
		N = A
		O = B
		P = C
		Q = D
		R = 0
		goto a
	}
	k = ab
	goto l
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	s = aR
	j = aS
	goto A
M:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = j
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
	ab = 0
	goto b
B:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	X = aZ
	goto C
D:
	Y = V
	goto E
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if uint32(j) <= uint32(a2) {
		goto K
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn8100(m, 16848877, 16886418, 310, 16791026)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto M
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ab = a7 + j<<3 - 8
	goto b
m:
	ac = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = ae
	t = base.B2i32(ae == 0)
	g = ac + 1
	i = ac
	u = ad
	goto n
o:
	if t != 0 {
		ag = t
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = h + 8
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(bk-l) < uint32(g) {
		ag = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = l + g
	ai = l
	n = h + l + 12
	goto s
c:
	E = ag
	goto p
q:
	F = 1
	m.StepsLeft = b - 1
	bm = Fn7533(m, u, g, F)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == F {
		J = f
		K = h
		L = E
		N = g
		O = i
		P = k
		Q = u
		R = F
		goto a
	}
	ah = bm
	goto r
t:
	if i != 0 {
		goto N
	}
O:
	bq = 61
	*(*uint8)(unsafe.Add(a, uint32(n+i))) = uint8(bq)
	v = f + 4
	goto u
N:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, n, bp, i)
	goto O
v:
	bs = m.G1
	if bs == 2 {
		goto P
	}
	x = v
	G = r
	H = n
	I = g
Q:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto R
	}
	aj = 0
S:
	if base.B2i32(bB == 0)|base.B2i32(aj == 0) != 0 {
		goto T
	}
	al = x
U:
	bL = m.G1
	if bL == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		J = v
		K = n
		L = ai
		N = g
		O = i
		P = k
		Q = u
		R = 2
		goto a
	}
	an = am
	goto w
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = bx
	G = by
	H = bz
	I = bA
	goto Q
W:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	am = 0
	goto d
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aj = bI
	goto S
T:
	ak = 1
	m.StepsLeft = b - 1
	bJ = Fn7572(m, x, G, H, I, ak)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == ak {
		goto W
	}
	al = bJ
	goto U
V:
	am = al
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	goto y
}
func Fn7843(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ao = Fn7533(m, n, d, P)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 18029704
	goto t
}
func Fn7934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(s<<(uint(z)%32))+uint32(_consts[78])))
	A = aq + l0
	B = 4
	c = *(*int32)(unsafe.Add(a, uint32(A+B)))
	ar = *(*int32)(unsafe.Add(a, uint32(t<<(uint(z)%32))+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16851228
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16886203
	*(*int32)(unsafe.Add(a, uint32(i))) = 16946753
	v = i
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn8169(m, 18622928, 16974679, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto M
	}
	goto J
K:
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
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16851228
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16886203
	*(*int32)(unsafe.Add(a, uint32(j))) = 16946753
	w = j
	goto S
T:
	m.StepsLeft = b - 1
	bs = Fn8169(m, 18622928, 16974679, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, j, k int32
	var N, B, u, C, O, aw, ax, ay, az, aA, aB, aC, h, aD, aE, D int32
	var e, E, aF, P, Q, aG, aH, aI, aJ, aK, aL, aM, F, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, R, S, aV, aW, v, aX, aY, aZ, a0, a1, a2 int32
	var T, a3, a4, a5, a6, a7, U, a8, c, a9, w, ba, bb, V, bc, d int32
	var bd, be, bf, bg, l, x, n, bh, W, bi, bj, bk, bl, bm, X, bn int32
	var bo, y, Y, bp, G, bq, br, bs, bt, bu, bv, bw, bx, Z, by, bz int32
	var H, bA, aa, bB, bC, I, bD, bE, bF, bG, bH, bI, ab, bJ, bK, bL int32
	var ac, bM, z, bN, bO, bP, bQ, bR, bS, ad, ae, bT, J, af, bU, bV int32
	var ag, bW, bX, bY, bZ, K, A, b0, ah, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, L, b9, ca, cb, cc, cd, ce, cf, cg, ai, ch, ci, cj, ck, cl int32
	var cm, cn, aj, co, cp, cq, cr, cs, ct, cu, cv, o, p, q, r, s int32
	var t, cw, cx, cy, cz, cA, cB, g, cC, cD, cE int32
	i = 0
	ak = m.G1
	if ak == 2 {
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
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = i
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	e = N
	E = O
k:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	w = e + 12
o:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	K = l
	A = c
y:
	b0 = m.G1
	if K != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ap
	k = av
	N = aq
	B = ar
	u = at
	C = as
	O = au
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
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
	h = aC
	goto i
j:
	aE = m.G0
	D = aE - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	F = Q
F:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aN == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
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
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	F = aM
	goto F
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + T
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + T
	U = 0
	goto b
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	R = aU
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aV = Fn2827(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == S {
		goto L
	}
	v = aV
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
	bb = Fn7971(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bc = m.G1
	if bc == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bb
	goto q
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = be
	x = bg
	n = bf
	goto s
t:
	W = 0
	bi = m.G1
	if bi == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bp = m.G1
	if bp != 0 {
		goto O
	}
	G = 0
P:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bq == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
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
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	ac = 0
	goto c
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bn
	Y = bo
	goto N
O:
	G = Y
	goto P
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Z = bx
	goto R
S:
	m.StepsLeft = b - 1
	by = Fn1919(m, y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	H = by
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	if bB <= aa {
		I = 0
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[18])))
	I = bC
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn7970(m, E, l, n, c, z, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bQ - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bT != 0 {
		goto Y
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(bZ == 0)
	A = bY
	goto y
X:
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, bS)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, bR)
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
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+J+4)))
	m.StepsLeft = b - 1
	Fn2967(m, bV)
	a = m.M
	b = m.StepsLeft
	ag = af + 1
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ag) < uint32(bW) {
		J = J + 12
		af = ag
		goto aa
	}
	goto Z
z:
	ah = b0
	goto A
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	goto C
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ae
	}
	L = A
af:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ai = 0
ah:
	if base.B2i32(b9 == 0)|base.B2i32(ai == 0) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
al:
	ct = m.G1
	if ct == 1 {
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
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	L = b8
	goto af
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aj
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aj
	goto al
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ai = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2486(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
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
func Fn7951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, j, k int32
	var N, B, u, C, O, aw, ax, ay, az, aA, aB, aC, h, aD, aE, D int32
	var e, E, aF, P, Q, aG, aH, aI, aJ, aK, aL, aM, F, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, R, S, aV, aW, v, aX, aY, aZ, a0, a1, a2 int32
	var T, a3, a4, a5, a6, a7, U, a8, c, a9, w, ba, bb, V, bc, d int32
	var bd, be, bf, bg, l, x, n, bh, W, bi, bj, bk, bl, bm, X, bn int32
	var bo, y, Y, bp, G, bq, br, bs, bt, bu, bv, bw, bx, Z, by, bz int32
	var H, bA, aa, bB, bC, I, bD, bE, bF, bG, bH, bI, ab, bJ, bK, bL int32
	var ac, bM, z, bN, bO, bP, bQ, bR, bS, ad, ae, bT, J, af, bU, bV int32
	var ag, bW, bX, bY, bZ, K, A, b0, ah, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, L, b9, ca, cb, cc, cd, ce, cf, cg, ai, ch, ci, cj, ck, cl int32
	var cm, cn, aj, co, cp, cq, cr, cs, ct, cu, cv, o, p, q, r, s int32
	var t, cw, cx, cy, cz, cA, cB, g, cC, cD, cE int32
	i = 0
	ak = m.G1
	if ak == 2 {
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
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = i
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	e = N
	E = O
k:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	w = e + 12
o:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	K = l
	A = c
y:
	b0 = m.G1
	if K != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ap
	k = av
	N = aq
	B = ar
	u = at
	C = as
	O = au
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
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
	h = aC
	goto i
j:
	aE = m.G0
	D = aE - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	F = Q
F:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aN == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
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
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	F = aM
	goto F
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + T
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + T
	U = 0
	goto b
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	R = aU
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aV = Fn2827(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == S {
		goto L
	}
	v = aV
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
	bb = Fn7971(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bc = m.G1
	if bc == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bb
	goto q
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = be
	x = bg
	n = bf
	goto s
t:
	W = 0
	bi = m.G1
	if bi == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bp = m.G1
	if bp != 0 {
		goto O
	}
	G = 0
P:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bq == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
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
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	ac = 0
	goto c
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bn
	Y = bo
	goto N
O:
	G = Y
	goto P
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Z = bx
	goto R
S:
	m.StepsLeft = b - 1
	by = Fn1919(m, y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	H = by
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	if bB <= aa {
		I = 0
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[18])))
	I = bC
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn7972(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bQ - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bT != 0 {
		goto Y
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(bZ == 0)
	A = bY
	goto y
X:
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, bS)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, bR)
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
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+J+4)))
	m.StepsLeft = b - 1
	Fn2967(m, bV)
	a = m.M
	b = m.StepsLeft
	ag = af + 1
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ag) < uint32(bW) {
		J = J + 12
		af = ag
		goto aa
	}
	goto Z
z:
	ah = b0
	goto A
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	goto C
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ae
	}
	L = A
af:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ai = 0
ah:
	if base.B2i32(b9 == 0)|base.B2i32(ai == 0) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
al:
	ct = m.G1
	if ct == 1 {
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
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	L = b8
	goto af
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aj
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aj
	goto al
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ai = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2486(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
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
func Fn7956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, j, k int32
	var N, B, u, C, O, aw, ax, ay, az, aA, aB, aC, h, aD, aE, D int32
	var e, E, aF, P, Q, aG, aH, aI, aJ, aK, aL, aM, F, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, R, S, aV, aW, v, aX, aY, aZ, a0, a1, a2 int32
	var T, a3, a4, a5, a6, a7, U, a8, c, a9, w, ba, bb, V, bc, d int32
	var bd, be, bf, bg, l, x, n, bh, W, bi, bj, bk, bl, bm, X, bn int32
	var bo, y, Y, bp, G, bq, br, bs, bt, bu, bv, bw, bx, Z, by, bz int32
	var H, bA, aa, bB, bC, I, bD, bE, bF, bG, bH, bI, ab, bJ, bK, bL int32
	var ac, bM, z, bN, bO, bP, bQ, bR, bS, ad, ae, bT, J, af, bU, bV int32
	var ag, bW, bX, bY, bZ, K, A, b0, ah, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, L, b9, ca, cb, cc, cd, ce, cf, cg, ai, ch, ci, cj, ck, cl int32
	var cm, cn, aj, co, cp, cq, cr, cs, ct, cu, cv, o, p, q, r, s int32
	var t, cw, cx, cy, cz, cA, cB, g, cC, cD, cE int32
	i = 0
	ak = m.G1
	if ak == 2 {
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
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = i
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	e = N
	E = O
k:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	w = e + 12
o:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	K = l
	A = c
y:
	b0 = m.G1
	if K != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ap
	k = av
	N = aq
	B = ar
	u = at
	C = as
	O = au
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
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
	h = aC
	goto i
j:
	aE = m.G0
	D = aE - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	F = Q
F:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aN == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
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
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	F = aM
	goto F
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + T
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + T
	U = 0
	goto b
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	R = aU
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aV = Fn2827(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == S {
		goto L
	}
	v = aV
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
	bb = Fn7971(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bc = m.G1
	if bc == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bb
	goto q
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = be
	x = bg
	n = bf
	goto s
t:
	W = 0
	bi = m.G1
	if bi == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bp = m.G1
	if bp != 0 {
		goto O
	}
	G = 0
P:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bq == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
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
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	ac = 0
	goto c
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bn
	Y = bo
	goto N
O:
	G = Y
	goto P
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Z = bx
	goto R
S:
	m.StepsLeft = b - 1
	by = Fn1919(m, y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	H = by
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	if bB <= aa {
		I = 0
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[18])))
	I = bC
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn7980(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bQ - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bT != 0 {
		goto Y
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(bZ == 0)
	A = bY
	goto y
X:
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, bS)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, bR)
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
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+J+4)))
	m.StepsLeft = b - 1
	Fn2967(m, bV)
	a = m.M
	b = m.StepsLeft
	ag = af + 1
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ag) < uint32(bW) {
		J = J + 12
		af = ag
		goto aa
	}
	goto Z
z:
	ah = b0
	goto A
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	goto C
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ae
	}
	L = A
af:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ai = 0
ah:
	if base.B2i32(b9 == 0)|base.B2i32(ai == 0) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
al:
	ct = m.G1
	if ct == 1 {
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
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	L = b8
	goto af
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aj
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aj
	goto al
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ai = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2486(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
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
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, am, an, ao, ap, f, aq, ar, as, at, au, av, aw, j, k int32
	var N, B, u, C, O, ax, ay, az, aA, aB, aC, aD, h, aE, aF, D int32
	var e, E, aG, P, Q, aH, aI, aJ, aK, aL, aM, aN, F, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, R, S, aW, aX, v, aY, aZ, a0, a1, a2, a3 int32
	var T, a4, a5, a6, a7, a8, U, a9, c, ba, w, bb, bc, V, bd, d int32
	var be, bf, bg, bh, l, x, n, bi, W, bj, bk, bl, bm, bn, X, bo int32
	var bp, y, Y, bq, G, br, bs, bt, bu, bv, bw, bx, by, Z, bz, bA int32
	var H, bB, aa, bC, bD, I, bE, bF, bG, bH, bI, bJ, ab, bK, bL, bM int32
	var ac, bN, z, bO, ad, bP, bQ, bR, bS, bT, ae, af, bU, J, ag, bV int32
	var bW, ah, bX, bY, bZ, b0, K, A, b1, ai, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, L, ca, cb, cc, cd, ce, cf, cg, ch, aj, ci, cj, ck, cl int32
	var cm, cn, co, ak, cp, cq, cr, cs, ct, cu, cv, cw, o, p, q, r int32
	var s, t, cx, cy, cz, cA, cB, cC, g, cD, cE, cF int32
	i = 0
	al = m.G1
	if al == 2 {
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
	ax = m.G1
	if ax == 2 {
		goto h
	}
	h = i
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	e = N
	E = O
k:
	aG = m.G1
	P = 0
	if base.B2i32(aG == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	ba = m.G1
	if ba != 0 {
		goto n
	}
	w = e + 12
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bQ = m.G1
	if bQ == 0 {
		goto x
	}
	K = l
	A = c
y:
	b1 = m.G1
	if K != 0 {
		goto z
	}
	ai = 1
A:
	if ai != 0 {
		goto B
	}
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 28
	ap = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aq
	k = aw
	N = ar
	B = as
	u = au
	C = at
	O = av
	goto g
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = t
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 28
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
	h = aD
	goto i
j:
	aF = m.G0
	D = aF - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aH = m.G1
	if aH == 2 {
		goto E
	}
	F = Q
F:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aO == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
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
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = aN
	goto F
L:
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
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + T
	U = 0
	goto b
G:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aW = Fn2827(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == S {
		goto L
	}
	v = aW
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
	bc = Fn7971(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bd = m.G1
	if bd == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bc
	goto q
r:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = bf
	x = bh
	n = bg
	goto s
t:
	W = 0
	bj = m.G1
	if bj == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bq = m.G1
	if bq != 0 {
		goto O
	}
	G = 0
P:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(br == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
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
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	ac = 0
	goto c
M:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	bp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bo
	Y = bp
	goto N
O:
	G = Y
	goto P
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Z = by
	goto R
S:
	m.StepsLeft = b - 1
	bz = Fn1919(m, y)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto V
	}
	H = bz
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	if bC <= aa {
		I = 0
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[18])))
	I = bD
d:
	ac = I
	goto c
v:
	ad = 1
	m.StepsLeft = b - 1
	Fn7970(m, E, l, n, c, z, ad)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ad {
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
	bR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bR - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	ae = 0
	af = c + 32
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if bU != 0 {
		goto Y
	}
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, bY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(b0 == 0)
	A = bZ
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, bT)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, bS)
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
	bV = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+J+4)))
	m.StepsLeft = b - 1
	Fn2967(m, bW)
	a = m.M
	b = m.StepsLeft
	ah = ag + 1
	bX = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ah) < uint32(bX) {
		J = J + 12
		ag = ah
		goto aa
	}
	goto Z
z:
	ai = b1
	goto A
B:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
	goto C
ab:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	L = A
af:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto ag
	}
	aj = 0
ah:
	if base.B2i32(ca == 0)|base.B2i32(aj == 0) != 0 {
		goto ai
	}
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
al:
	cu = m.G1
	if cu == 1 {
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
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	L = b9
	goto af
am:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + ak
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = L
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + ak
	goto al
ag:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aj = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2486(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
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
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, o, p int32
	var ab, N, B, O, ac, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW, P int32
	var e, Q, aX, ad, ae, aY, aZ, a0, a1, a2, a3, a4, R, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, af, ag, bd, be, C, bf, bg, bh, bi, bj, bk int32
	var ah, bl, bm, bn, bo, bp, ai, bq, c, br, D, bs, bt, aj, bu, d int32
	var bv, bw, bx, by, q, E, r, bz, ak, bA, bB, bC, bD, bE, al, bF int32
	var bG, F, am, bH, S, bI, bJ, bK, bL, bM, bN, bO, bP, an, bQ, bR int32
	var T, bS, ao, bT, bU, U, bV, bW, bX, bY, bZ, b0, ap, b1, b2, b3 int32
	var aq, b4, G, b5, ar, b6, b7, b8, b9, ca, j, cb, cc, cd, ce, cf int32
	var cg, s, V, t, H, W, X, ch, ci, cj, ck, cl, cm, cn, u, co int32
	var as, cp, cq, k, cr, cs, at, ct, g, cu, cv, cw, cx, cy, cz, cA int32
	var cB, I, J, K, cC, cD, cE, cF, cG, cH, l, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, au, av, cQ, Y, aw, cR, cS, ax, cT, cU, cV, cW, Z int32
	var L, cX, ay, cY, cZ, c0, c1, c2, c3, c4, c5, aa, c6, c7, c8, c9 int32
	var da, db, dc, dd, az, de, df, dg, dh, di, dj, dk, aA, dl, dm, dn int32
	var do, dp, dq, dr, ds, v, w, x, y, z, A, dt, du, dv, dw, dx int32
	var dy, h, dz, dA, dB int32
	var aB int64
	_ = cv
	n = 0
	aC = m.G1
	if aC == 2 {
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
	aO = m.G1
	if aO == 2 {
		goto j
	}
	i = n
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	e = ab
	Q = ac
m:
	aX = m.G1
	ad = 0
	if base.B2i32(aX == ad)|base.B2i32(i == ad) != 0 {
		goto n
	}
	c = N
o:
	br = m.G1
	if br != 0 {
		goto p
	}
	D = e + 12
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	d = p
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	q = o
	E = B
	r = D
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	G = E
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 3) != 0 {
		goto x
	}
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
	Z = q
	L = c
A:
	cX = m.G1
	if Z != 0 {
		goto B
	}
	ay = 1
C:
	if ay != 0 {
		goto D
	}
E:
	ds = m.G1
	if ds == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = aH
	p = aN
	ab = aI
	N = aJ
	B = aL
	O = aK
	ac = aM
	goto i
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = A
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 28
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
	i = aU
	goto k
l:
	aW = m.G0
	P = aW - 16
	m.G0 = P
	e = P
	Q = P + 4
	goto m
n:
	ae = 0
	aY = m.G1
	if aY == 2 {
		goto G
	}
	R = ae
H:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto I
	}
	af = ae
J:
	if base.B2i32(a5 == 0)|base.B2i32(af == 0) != 0 {
		goto K
	}
	C = R
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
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
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	R = a4
	goto H
N:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ah
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = R
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + ah
	ai = 0
	goto c
I:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto J
K:
	ag = 1
	m.StepsLeft = b - 1
	bd = Fn2827(m, ag, 52)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == ag {
		goto N
	}
	C = bd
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
	bt = Fn7971(m, o, p, c, D)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bu = m.G1
	if bu == aj {
		v = o
		w = p
		x = c
		y = B
		z = D
		A = aj
		goto a
	}
	d = bt
	goto s
t:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(d+4)))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = bw
	E = by
	r = bx
	goto u
v:
	ak = 0
	bA = m.G1
	if bA == 2 {
		goto O
	}
	F = E
	am = ak
P:
	bH = m.G1
	if bH != 0 {
		goto Q
	}
	S = 0
R:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto S
	}
	an = ak
T:
	if base.B2i32(bI == 0)|base.B2i32(an == 0) != 0 {
		goto U
	}
	T = F
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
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
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = S
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	aq = 0
	goto d
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	bG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	F = bF
	am = bG
	goto P
Q:
	S = am
	goto R
S:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	an = bP
	goto T
U:
	m.StepsLeft = b - 1
	bQ = Fn1919(m, F)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto X
	}
	T = bQ
	goto V
W:
	if T < 0 {
		U = S
		goto e
	}
	ao = T & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	if bT <= ao {
		U = 0
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[18])))
	U = bU
e:
	aq = U
	goto d
x:
	ar = 0
	b6 = m.G1
	if b6 == 2 {
		goto Y
	}
	s = Q
	V = q
	t = r
	H = c
	W = G
	X = ar
Z:
	ch = m.G1
	if ch == 2 {
		goto aa
	}
	u = ar
ab:
	co = m.G1
	as = 0
	if base.B2i32(co == as)|base.B2i32(u == as) != 0 {
		goto ac
	}
	k = X
ad:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	g = t
af:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(u == 2) != 0 {
		goto ag
	}
ah:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(u == 3) != 0 {
		goto ai
	}
aj:
	cz = m.G1
	if cz == 0 {
		goto ak
	}
f:
	cL = m.G1
	if cL == 1 {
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
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = cb
	V = cg
	t = cc
	H = cd
	W = ce
	X = cf
	goto Z
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = K
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	goto f
aa:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	u = cn
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn7534(m)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		I = t
		J = X
		K = 0
		goto b
	}
	k = cp
	goto ad
ae:
	m.StepsLeft = b - 1
	cs = Fn7719(m, k, V, t, H)
	a = m.M
	b = m.StepsLeft
	at = 1
	ct = m.G1
	if ct == at {
		I = t
		J = k
		K = at
		goto b
	}
	g = cs
	goto af
ag:
	m.StepsLeft = b - 1
	cv = Fn7721(m, g)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		I = g
		J = k
		K = 2
		goto b
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn7973(m, s, g, H, W)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		I = g
		J = k
		K = 3
		goto b
	}
	goto aj
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if cA == 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn7720(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7536(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
al:
	m.StepsLeft = b - 1
	cB = Fn7689(m, g)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto an
	}
	aB = 25769803776
ao:
	*(*int64)(unsafe.Add(a, uint32(s))) = aB
	goto am
an:
	aB = 0
	goto ao
z:
	cN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch cN - 2 {
	case 0:
		goto ap
	default:
	case 2:
		goto aq
	}
g:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	au = 0
	av = c + 32
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if cQ != 0 {
		goto ar
	}
as:
	cU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, cU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	cV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = base.B2i32(cW == 0)
	L = cV
	goto A
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, cP)
	a = m.M
	b = m.StepsLeft
	goto g
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, cO)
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
	cR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+Y+4)))
	m.StepsLeft = b - 1
	Fn2967(m, cS)
	a = m.M
	b = m.StepsLeft
	ax = aw + 1
	cT = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(ax) < uint32(cT) {
		Y = Y + 12
		aw = ax
		goto at
	}
	goto as
B:
	ay = cX
	goto C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 4) != 0 {
		goto au
	}
av:
	dr = m.G1
	if dr == 0 {
		goto aw
	}
	goto E
au:
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	aa = L
ay:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	az = 0
aA:
	if base.B2i32(c6 == 0)|base.B2i32(az == 0) != 0 {
		goto aB
	}
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
aE:
	dq = m.G1
	if dq == 1 {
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
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aa = c5
	goto ay
aF:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + aA
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aa
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + aA
	goto aE
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	az = dd
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2486(m, aa, 6, 10)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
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
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, f, ap, aq, ar, as, at, au, av, j, k int32
	var N, B, u, C, O, aw, ax, ay, az, aA, aB, aC, h, aD, aE, D int32
	var e, E, aF, P, Q, aG, aH, aI, aJ, aK, aL, aM, F, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, R, S, aV, aW, v, aX, aY, aZ, a0, a1, a2 int32
	var T, a3, a4, a5, a6, a7, U, a8, c, a9, w, ba, bb, V, bc, d int32
	var bd, be, bf, bg, l, x, n, bh, W, bi, bj, bk, bl, bm, X, bn int32
	var bo, y, Y, bp, G, bq, br, bs, bt, bu, bv, bw, bx, Z, by, bz int32
	var H, bA, aa, bB, bC, I, bD, bE, bF, bG, bH, bI, ab, bJ, bK, bL int32
	var ac, bM, z, bN, bO, bP, bQ, bR, bS, ad, ae, bT, J, af, bU, bV int32
	var ag, bW, bX, bY, bZ, K, A, b0, ah, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, L, b9, ca, cb, cc, cd, ce, cf, cg, ai, ch, ci, cj, ck, cl int32
	var cm, cn, aj, co, cp, cq, cr, cs, ct, cu, cv, o, p, q, r, s int32
	var t, cw, cx, cy, cz, cA, cB, g, cC, cD, cE int32
	i = 0
	ak = m.G1
	if ak == 2 {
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
	aw = m.G1
	if aw == 2 {
		goto h
	}
	h = i
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	e = N
	E = O
k:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	c = B
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	w = e + 12
o:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	d = k
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	l = j
	x = u
	n = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	z = x
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 3) != 0 {
		goto v
	}
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	K = l
	A = c
y:
	b0 = m.G1
	if K != 0 {
		goto z
	}
	ah = 1
A:
	if ah != 0 {
		goto B
	}
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+24))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ap
	k = av
	N = aq
	B = ar
	u = at
	C = as
	O = au
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = t
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = E
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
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
	h = aC
	goto i
j:
	aE = m.G0
	D = aE - 16
	m.G0 = D
	e = D
	E = D + 4
	goto k
l:
	Q = 0
	aG = m.G1
	if aG == 2 {
		goto E
	}
	F = Q
F:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto G
	}
	R = Q
H:
	if base.B2i32(aN == 0)|base.B2i32(R == 0) != 0 {
		goto I
	}
	v = F
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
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
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	F = aM
	goto F
L:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + T
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + T
	U = 0
	goto b
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	R = aU
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	aV = Fn2827(m, S, 52)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == S {
		goto L
	}
	v = aV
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
	bb = Fn7971(m, j, k, c, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bc = m.G1
	if bc == V {
		o = j
		p = k
		q = c
		r = u
		s = w
		t = V
		goto a
	}
	d = bb
	goto q
r:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = be
	x = bg
	n = bf
	goto s
t:
	W = 0
	bi = m.G1
	if bi == 2 {
		goto M
	}
	y = x
	Y = W
N:
	bp = m.G1
	if bp != 0 {
		goto O
	}
	G = 0
P:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto Q
	}
	Z = W
R:
	if base.B2i32(bq == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	H = y
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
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
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = G
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	ac = 0
	goto c
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = bn
	Y = bo
	goto N
O:
	G = Y
	goto P
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Z = bx
	goto R
S:
	m.StepsLeft = b - 1
	by = Fn1919(m, y)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	H = by
	goto T
U:
	if H < 0 {
		I = G
		goto d
	}
	aa = H & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	if bB <= aa {
		I = 0
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[18])))
	I = bC
d:
	ac = I
	goto c
v:
	m.StepsLeft = b - 1
	Fn7982(m, E, l, n, c, z)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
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
	bQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch bQ - 2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
e:
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 0
	ae = c + 32
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bT != 0 {
		goto Y
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2967(m, bX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = base.B2i32(bZ == 0)
	A = bY
	goto y
X:
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn7556(m, bS)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2967(m, bR)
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
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+J+4)))
	m.StepsLeft = b - 1
	Fn2967(m, bV)
	a = m.M
	b = m.StepsLeft
	ag = af + 1
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ag) < uint32(bW) {
		J = J + 12
		af = ag
		goto aa
	}
	goto Z
z:
	ah = b0
	goto A
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
ac:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	goto C
ab:
	b2 = m.G1
	if b2 == 2 {
		goto ae
	}
	L = A
af:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ai = 0
ah:
	if base.B2i32(b9 == 0)|base.B2i32(ai == 0) != 0 {
		goto ai
	}
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
al:
	ct = m.G1
	if ct == 1 {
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
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	L = b8
	goto af
am:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aj
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = L
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aj
	goto al
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ai = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2486(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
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
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, F, G, H, I, h, J, K, L, N, i, e, j, s, O int32
	var P, Q, R, S, T, U, q, V, W, t, d, u, X, k, Y, v int32
	var Z, aa, f, ab, l, w, ac, ad, n, ae, af, x, ag, g, ah, y int32
	var ai, r, aj, z, c, ak, A, B, al, am, an, ao, ap, aq, o, ar int32
	var as, at int32
	var C, D int64
	p = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	i = l0
	e = l1
	j = l2
	s = p
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	q = p
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	d = s
	u = p
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	k = e
k:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(q == v) != 0 {
		goto l
	}
	f = k
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	w = f
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
	n = w
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	g = n
s:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	y = g
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
w:
	r = y
b:
	aj = m.G1
	if aj != 0 {
		goto x
	}
	z = -1
y:
	c = z
a:
	ak = m.G1
	if ak == 0 {
		goto z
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
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = J
	e = K
	j = L
	s = N
	goto e
c:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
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
	q = U
	goto g
h:
	W = m.G0
	t = W - 32
	m.G0 = t
	d = t
	u = e - 1
	goto i
j:
	switch u {
	case 0:
		c = e
		goto a
	case 1:
		goto A
	case 2:
	case 3:
		w = e
		goto o
	default:
		y = e
		goto u
	}
	k = d + 8
	goto k
A:
	c = 0
	goto a
l:
	m.StepsLeft = b - 1
	Z = Fn8060(m, i, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = k
		B = 0
		goto c
	}
	f = Z
	goto m
n:
	if f != 0 {
		goto B
	}
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	D = C & 64
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if C&16386 != 0 {
		goto C
	}
	if D != 0 {
		goto D
	}
	c = l | 134217728
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[48])) = f
	r = f
	goto b
C:
	if D == 0 {
		c = l | 67108864
		goto a
	}
	c = l | 335544320
	goto a
D:
	c = l | 268435456
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j + 4
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	n = ad & 4095
	goto q
r:
	m.StepsLeft = b - 1
	af = Fn8061(m, i, n)
	a = m.M
	b = m.StepsLeft
	x = 1
	ag = m.G1
	if ag == x {
		A = n
		B = x
		goto c
	}
	g = af
	goto s
t:
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[48])) = g
		r = g
		goto b
	}
	c = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[48])) = 28
	goto w
x:
	z = r
	goto y
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn8050(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, c, I, J, K, L, l, n, u, v, N int32
	var O, P, Q, R, S, T, w, U, V, o, e, p, f, W, x, X int32
	var Y, Z, aa, ab, g, ac, ad, ae, h, q, r, af, ag, ah, ai, aj int32
	var ak, al, am, y, an, ao, z, ap, aq, ar, as, at, au, av, i, aw int32
	var ax, ay, A, az, j, aA, B, aB, aC, aD, aE, aF, aG, d, aH, aI int32
	var aJ int32
	var aK, s, aL, t, aM, C int64
	k = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	l = l0
	s = l1
	n = l2
	u = k
	v = k
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	w = k
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	e = n
	p = u
	f = v
g:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(w == x) != 0 {
		goto h
	}
	j = e
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 24
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = I
	s = aK
	n = J
	u = L
	v = K
	goto c
k:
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
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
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
	w = T
	goto e
f:
	V = m.G0
	o = V - 16
	m.G0 = o
	e = n & 255
	p = o + 8
	f = o
	goto g
h:
	X = m.G1
	if X == 2 {
		goto l
	}
	h = l
	q = p
	r = e
	t = s
m:
	af = m.G1
	ag = m.G1
	if ag == 2 {
		goto n
	}
	y = 0
o:
	if base.B2i32(af == 0)|base.B2i32(y == 0) != 0 {
		goto p
	}
	z = h
q:
	ap = m.G1
	if ap == 0 {
		A = z & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto k
	}
	j = A
	goto i
l:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int64)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = ac
	q = ae
	r = ad
	t = aL
	goto m
r:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 20
	A = 0
	goto a
n:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	y = am
	goto o
p:
	m.StepsLeft = b - 1
	an = m.Wasi_snapshot_preview1.Fd_seek(m, h, t, r, q)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto r
	}
	z = an
	goto q
j:
	if j != 0 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	C = aM
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
s:
	if j == 76 {
		goto u
	}
	B = j
v:
	*(*int32)(unsafe.Add(a, _consts[48])) = B
	C = -1
	goto t
u:
	B = 70
	goto v
}
