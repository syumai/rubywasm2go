package p153

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p143"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, v, w, x, y, z, A, k, B, C, D, E, F, G, H int32
	var l, I, J, d, e, K, n, o, L, N, O, P, Q, f, R, S int32
	var T, g, c, p, U, V, W, X, Y, Z, aa, q, ab, ac, r, ad int32
	var h, ae, s, af, ag, ah, ai, aj, ak, al, am, an, i, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, t, ay, az, aA, aB, aC int32
	_ = af
	j = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	k = j
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = j
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	e = k
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = A
	goto b
j:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + t
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = e
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + t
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
	l = H
	goto d
e:
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	e = d
	goto f
g:
	o = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	g = 25372005
	c = e
	p = o
l:
	U = m.G1
	if U == 2 {
		goto m
	}
	q = o
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	h = p
p:
	ae = m.G1
	s = 0
	if base.B2i32(ae == s)|base.B2i32(q == s) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 1 {
		goto j
	}
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = R
	c = S
	p = T
	goto l
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	goto t
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = aa
	goto n
o:
	ac = m.G0
	r = ac - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ad
	goto p
q:
	m.StepsLeft = b - 1
	af = Fn12335(m, h, g, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto u
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn237(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, R, S, T, U, i, V, W, X, Y, d, y, z, p, Z int32
	var aa, ab, ac, ad, ae, af, q, ag, ah, A, ai, j, e, aj, B, r int32
	var ak, al, c, am, s, an, ao, C, f, k, ap, D, t, aq, E, l int32
	var ar, F, g, n, as, G, u, at, H, v, I, w, x, au, J, av int32
	var aw, K, ax, L, N, O, P, ay, az, aA, aB, aC, aD, o, aE, aF int32
	var aG int32
	h = 0
	Q = m.G1
	if Q == 2 {
		goto g
	}
	d = l0
	y = h
	z = h
	p = h
h:
	Z = m.G1
	if Z == 2 {
		goto i
	}
	q = h
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	j = y
	e = z
l:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(q == B) != 0 {
		goto m
	}
	c = j
n:
	am = m.G1
	if am != 0 {
		goto o
	}
	s = base.B2i32(c == 0)
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	I = d
	w = c
	x = s
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	K = w
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = V
	y = Y
	z = W
	p = X
	goto h
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
i:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = af
	goto j
k:
	ah = m.G0
	A = ah - 32
	m.G0 = A
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ai
	e = A
	goto l
m:
	r = 0
	m.StepsLeft = b - 1
	ak = Fn10772(m, d, j, r, r)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		L = d
		N = j
		O = p
		P = r
		goto c
	}
	c = ak
	goto n
o:
	s = p
	goto p
q:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 == 5 {
		K = c
		goto v
	}
d:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	f = d + 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto x
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ap&8220 != 0 {
		goto y
	}
	E = k
z:
	l = E
A:
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	g = c + 4
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto B
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if as&8220 != 0 {
		goto C
	}
	H = n
D:
	v = H
E:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25200053
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25250284
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	I = l
	w = v
	x = ar
	goto r
e:
	switch d {
	case 0:
		f = 28505444
		goto a
	default:
	case 2:
		goto F
	case 6:
		goto G
	}
	if d&1 != 0 {
		goto H
	}
	C = 28506972
I:
	f = C
	goto a
G:
	f = 28505440
	goto a
F:
	f = 28505436
	goto a
H:
	C = 28505372
	goto I
x:
	l = 0
	goto A
y:
	D = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(D+20)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aq&8220 != 0 {
		D = t
		goto J
	}
	E = t
	goto z
f:
	switch c {
	case 0:
		g = 28505444
		goto b
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	F = 28506972
N:
	g = F
	goto b
L:
	g = 28505440
	goto b
K:
	g = 28505436
	goto b
M:
	F = 28505372
	goto N
B:
	v = 0
	goto E
C:
	G = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(G+20)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if at&8220 != 0 {
		G = u
		goto O
	}
	H = u
	goto D
s:
	m.StepsLeft = b - 1
	Fn4979(m, x, 25365940, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
		L = I
		N = w
		O = x
		P = J
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = e + 32
	m.StepsLeft = b
	return K
}
func Fn302(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, r, E, F, G, H, I, J, K, d int32
	var L, N, c, O, h, i, P, s, Q, R, e, S, T, t, U, j int32
	var k, V, W, u, X, f, Y, Z, v, aa, l, n, ab, ac, ad, o int32
	var ae, g, af, ag, p, q, ah, ai, aj, ak, al, w, am, an, ao, ap int32
	var aq int32
	x = m.G1
	if x == 2 {
		goto c
	}
	r = l0
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	d = 0
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	c = r
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	i = c
j:
	P = m.G1
	s = 0
	if base.B2i32(P == s)|base.B2i32(d == s) != 0 {
		goto k
	}
	e = i
l:
	S = m.G1
	if S == 0 {
		goto m
	}
	t = e
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	k = t
p:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	f = k
r:
	Y = m.G1
	if Y == 0 {
		goto s
	}
	v = f
t:
	aa = m.G1
	if aa == 0 {
		goto u
	}
	n = v
v:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
	o = n
x:
	ae = m.G1
	if ae == 0 {
		goto y
	}
z:
	g = o
a:
	af = m.G1
	if af == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	r = D
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = q
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + w
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = p
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + w
	m.StepsLeft = b
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto f
g:
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	c = N
	goto h
i:
	switch c - 1 {
	case 0:
		t = c
		goto n
	case 1:
		v = c
		goto t
	default:
	}
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		g = h
		goto a
	}
	i = h
	goto j
k:
	m.StepsLeft = b - 1
	Q = Fn9884(m, 25269705, 4)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		p = i
		q = 0
		goto b
	}
	e = Q
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[6])) = e
	m.StepsLeft = b - 1
	T = Fn9892(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return T
o:
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		g = j
		goto a
	}
	k = j
	goto p
q:
	m.StepsLeft = b - 1
	W = Fn9884(m, 25292477, 9)
	a = m.M
	b = m.StepsLeft
	u = 1
	X = m.G1
	if X == u {
		p = k
		q = u
		goto b
	}
	f = W
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = f
	m.StepsLeft = b - 1
	Z = Fn9892(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return Z
u:
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	if l != 0 {
		g = l
		goto a
	}
	n = l
	goto v
w:
	m.StepsLeft = b - 1
	ac = Fn9884(m, 25250610, 7)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		p = n
		q = 2
		goto b
	}
	o = ac
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = o
	goto z
A:
	m.StepsLeft = b - 1
	ag = Fn9892(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ag
}
func Fn328(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	c = x
	h = U
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn7537(m, d, h)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 25220835
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	j = aa
	goto m
n:
	m.StepsLeft = b - 1
	Fn4979(m, j, 25360131, c)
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
	Fn453(m, o, float64(1), p, q)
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
func Fn359(m *base.Module, l0 int32) int32 {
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
	if p == 25599972 {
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
	Fn5019(m, g, 25599972)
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
	ag = Fn468(m, k)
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
	Fn5020(m, h, 25261108)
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
func Fn375(m *base.Module, l0 int32) int32 {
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
	if p == 25599972 {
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
	Fn5019(m, g, 25599972)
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
	ag = Fn474(m, k)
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
	Fn5020(m, h, 25261108)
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
func Fn376(m *base.Module, l0 int32) int32 {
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
	if p == 25599972 {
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
	Fn5019(m, g, 25599972)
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
	ag = Fn474(m, k)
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
	Fn5020(m, h, 25261108)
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
func Fn509(m *base.Module, l0 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	C = aL
	D = aK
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
	bY = Fn469(m, c)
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
	if base.F64_gt(i, t) == 0 {
		goto y
	}
	at = t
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
	as = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	at = base.F64_sub(base.F64_add(as, base.F64_convert_i32_s(g+1)), base.F64_floor(base.F64_mul(as, float64(0.25))))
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
	be = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(o)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = bd
	Z = bf
	aa = be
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
	b0 = Fn472(m, b)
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
	Fn470(m, z, aB, f+12, f+8, f+ao)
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
func Fn510(m *base.Module, l0 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	C = aL
	D = aK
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
	bY = Fn469(m, c)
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
	if base.F64_gt(i, t) == 0 {
		goto y
	}
	at = t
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
	as = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	at = base.F64_sub(base.F64_add(as, base.F64_convert_i32_s(g+1)), base.F64_floor(base.F64_mul(as, float64(0.25))))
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
	be = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(o)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = bd
	Z = bf
	aa = be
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
	b0 = Fn472(m, b)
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
	Fn470(m, z, aB, f+12, f+8, f+ao)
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
func Fn591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, y, X, Y, d, c, Z, aa, ab, ac, ad int32
	var ae, af, n, ag, z, h, ah, ai, aj, o, A, ak, p, al, am, B int32
	var an, C, D, ao, ap, q, aq, f, ar, E, as, at, au, av, aw, i int32
	var ax, ay, az, aA, r, s, t, F, aB, aC, aD, aE, aF, aG, aH, u int32
	var aI, aJ, g, j, k, e, aK, G, H, aL, aM, aN, aO, v, aP, w int32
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
	if o == 25611680 {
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
	m.StepsLeft = b - 1
	ao = Fn590(m, d, c, D)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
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
	E = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	r = f
	s = c
	t = 42
	F = E
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	u = E
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(u == G) != 0 {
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
	F = aA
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
	H = 1
	m.StepsLeft = b - 1
	Fn7325(m, j, k, H)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == H {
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
	aQ = Fn10772(m, v, t, w, e)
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
func Fn623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, T, U, V, W, X, y, Y, Z, d, c, aa, ab, ac, ad, ae int32
	var af, ag, n, ah, z, h, ai, aj, ak, o, A, al, p, am, an, B int32
	var ao, C, D, E, ap, aq, q, ar, f, as, F, at, au, av, aw, ax int32
	var i, ay, az, aA, aB, r, s, t, G, aC, aD, aE, aF, aG, aH, aI int32
	var u, aJ, aK, g, j, k, e, aL, H, I, aM, aN, aO, aP, v, aQ int32
	var w, aR, aS, J, aT, K, L, aU, aV, aW, aX, aY, aZ, l, a0, a1 int32
	var a2, N, O, a3, P, a4, Q, R, a5, a6, a7, a8, a9, ba, S, bb int32
	var bc, bd int32
	x = 0
	T = m.G1
	if T == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	aa = m.G1
	if aa == 2 {
		goto k
	}
	n = x
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	h = x
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ar = m.G1
	if ar == 0 {
		goto s
	}
	f = q
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	P = f
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = Y
	c = Z
	goto j
c:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
	m.StepsLeft = b
	return 0
k:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	n = ag
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ak & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 25611680 {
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
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	p = al & 31
	am = base.B2i32(p == 10)
	if h|am == 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	B = an & 31
	goto f
q:
	D = 0
	E = 1
	m.StepsLeft = b - 1
	ap = Fn592(m, d, c, D, E)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == E {
		Q = d
		R = D
		goto c
	}
	q = ap
	goto r
s:
	m.StepsLeft = b
	return q
t:
	F = 0
	at = m.G1
	if at == 2 {
		goto x
	}
	r = f
	s = c
	t = 43
	G = F
y:
	aC = m.G1
	if aC == 2 {
		goto z
	}
	u = F
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	j = r
	k = s
	e = G
C:
	aL = m.G1
	H = 0
	if base.B2i32(aL == H)|base.B2i32(u == H) != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	v = j
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	J = k
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = 1
	a3 = m.G1
	if a3 == O {
		Q = f
		R = O
		goto c
	}
	P = N
	goto u
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = ay
	s = az
	t = aA
	G = aB
	goto y
h:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	N = 0
	goto g
z:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto A
B:
	aK = m.G0
	g = aK - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	I = 1
	m.StepsLeft = b - 1
	Fn7325(m, j, k, I)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == I {
		K = j
		L = 0
		goto h
	}
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aP
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aR = Fn10772(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == w {
		K = v
		L = w
		goto h
	}
	J = aR
	goto I
J:
	m.G0 = e + 16
	N = J
	goto g
v:
	m.StepsLeft = b
	return P
}
func Fn624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, y, X, Y, d, c, Z, aa, ab, ac, ad int32
	var ae, af, n, ag, z, h, ah, ai, aj, o, A, ak, p, al, am, B int32
	var an, C, D, ao, ap, q, aq, f, ar, E, as, at, au, av, aw, i int32
	var ax, ay, az, aA, r, s, t, F, aB, aC, aD, aE, aF, aG, aH, u int32
	var aI, aJ, g, j, k, e, aK, G, H, aL, aM, aN, aO, v, aP, w int32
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
	if o == 25611680 {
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
	m.StepsLeft = b - 1
	ao = Fn592(m, d, c, D, -1)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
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
	E = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	r = f
	s = c
	t = 45
	F = E
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	u = E
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(u == G) != 0 {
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
	F = aA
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
	H = 1
	m.StepsLeft = b - 1
	Fn7325(m, j, k, H)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == H {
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
	aQ = Fn10772(m, v, t, w, e)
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
func Fn627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, y, X, Y, d, c, Z, aa, ab, ac, ad int32
	var ae, af, n, ag, z, h, ah, ai, aj, o, A, ak, p, al, am, B int32
	var an, C, D, ao, ap, q, aq, f, ar, E, as, at, au, av, aw, i int32
	var ax, ay, az, aA, r, s, t, F, aB, aC, aD, aE, aF, aG, aH, u int32
	var aI, aJ, g, j, k, e, aK, G, H, aL, aM, aN, aO, v, aP, w int32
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
	if o == 25611680 {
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
	D = 1
	m.StepsLeft = b - 1
	ao = Fn670(m, d, c, D)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == D {
		P = d
		Q = 0
		goto c
	}
	q = ao
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	r = f
	s = c
	t = 47
	F = E
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	u = E
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(u == G) != 0 {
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
	F = aA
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
	H = 1
	m.StepsLeft = b - 1
	Fn7325(m, j, k, H)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == H {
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
	aQ = Fn10772(m, v, t, w, e)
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
func Fn650(m *base.Module, l0 int32) int32 {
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
	Fn575(m, j, h, G, H)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	q = aZ
	r = W ^ f - W
	goto D
E:
	z = 1
	m.StepsLeft = b - 1
	a1 = Fn4117(m, q, z, z)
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
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Q = Fn7305(m, j, 88, 64, 4)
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
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Q = Fn7305(m, j, 6, 64, 4)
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
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, f, k int32
	var l, g, h, i, o, G, H, I, J, K, L, N, p, O, P, j int32
	var Q, q, r, R, S, b, T, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag, ah, ai, aj, ak int64
	n = 0
	u = m.G1
	if u == 2 {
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
	j = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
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
	f = z
	k = A
	l = B
	g = C
	h = D
	i = E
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
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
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
	P = *(*int32)(unsafe.Add(a, uint32(f)+204))
	j = P
	goto f
g:
	r = 4
	m.StepsLeft = e - 1
	R = Fn7305(m, j, r, 64, r)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 1024
	af = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	s = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	m.StepsLeft = e
	return b
}
func Fn1351(m *base.Module, l0 int32) int32 {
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
	if r == 25738536 {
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
	Fn5019(m, g, 25738536)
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
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	t = Fn3937(m, aP, s)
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
	Fn5009(m, 25183922, h)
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
	Fn5020(m, i, 25217162)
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
func Fn1534(m *base.Module, l0 int32) int32 {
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
	e = 25742844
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
	Fn5019(m, s, e)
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
	Fn5020(m, c, K)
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
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	D = bX
	E = av ^ i - av
	goto ad
ae:
	P = 1
	m.StepsLeft = b - 1
	bZ = Fn4117(m, D, P, P)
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
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	T = cf
	goto x
y:
	m.StepsLeft = b - 1
	Fn4979(m, T, 25186551, 0)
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
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	d := m.M
	var l, p, n, e, o, q, b, r, u, s, f, a, c, h, i, t int32
	var j, k int32
	l = *(*int32)(unsafe.Add(d, uint32(l0)))
	p = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(l2) <= uint32(p) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	n = p
	e = l
	o = l3
f:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	q = 1
	*(*int32)(unsafe.Add(d, uint32(l1))) = n + q
	b = int32(*(*uint8)(unsafe.Add(d, uint32(n))))
	r = int32(*(*uint16)(unsafe.Add(d, uint32(b<<(uint(q)%32))+uint32(_consts[11]))))
	if r&1024 == 0 {
		goto c
	}
	if e&540672 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[12]))))
	a = e | 262144
	c = u
a:
	*(*uint8)(unsafe.Add(d, uint32(o))) = uint8(c)
	if a&32768 != 0 {
		goto g
	}
	h = a
h:
	i = o + 1
	t = *(*int32)(unsafe.Add(d, uint32(l1)))
	if uint32(l2) <= uint32(t) {
		j = h
		k = i
		goto b
	}
	if uint32(i) < uint32(l4) {
		n = t
		e = h
		o = i
		goto f
	}
	j = h
	k = i
b:
	*(*int32)(unsafe.Add(d, uint32(l0))) = j
	m.StepsLeft = g
	return k - l3
d:
	j = l
	k = l3
	goto b
e:
	j = l
	k = l3
	goto b
c:
	s = 181
	if b == s {
		a = e
		c = s
		goto a
	}
	if r&64 == 0 {
		goto i
	}
	if e&8192 == 0 {
		goto j
	}
	f = e | 262144
	if uint32(b) <= 223 {
		goto k
	}
l:
	a = f
	c = b - 32
	goto a
i:
	a = e
	c = b
	goto a
j:
	a = e
	c = b
	goto a
m:
	switch b - 131 {
	case 0:
		a = f
		c = 129
		goto a
	default:
	case 31, 48, 59:
		goto n
	case 49:
		goto o
	case 57:
		goto p
	}
	a = f
	c = b - 16
	goto a
k:
	if 25 < uint32((b-97)&255) {
		goto m
	}
	goto l
o:
	a = f
	c = 165
	goto a
p:
	a = f
	c = 163
	goto a
n:
	a = f
	c = b - 1
	goto a
g:
	h = a ^ 57344
	goto h
}
func Fn1717(m *base.Module, l0 int32) int32 {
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
func Fn1726(m *base.Module, l0 int32) {
	a := m.M
	var x, d, e, h, i, y, j, z, A, k, l, f, b, n, o, B int32
	var p, C, D, q, E, g, c, r, s, F, t, G, H, u, v, I int32
	var J, K, w int32
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	e = int32(int64(x) | int64(int32(2)<<(uint(d)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(e)
	if 14 <= d {
		goto a
	}
	f = e
	b = d + 3
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = b
	if 10 <= b {
		goto c
	}
	g = f
	c = b + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = c
	if c == 16 {
		goto e
	}
	if c < 8 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(v+I))) = uint8(g)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	w = K - 8
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = w
f:
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + i
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	l = int32(base.Ui32(int32(2)) >> (uint(16-k) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(l)
	f = l
	b = k - 13
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + o
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n+B))) = uint8(f)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(p+C))) = uint8(D)
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(q)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	g = q
	c = E - 9
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + s
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(g)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(t+G))) = uint8(H)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(u)
	w = u
	goto g
}
func Fn1742(m *base.Module, l0 int32) int32 {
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
	if s == 27704824 {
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
	Fn5019(m, i, 27704824)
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
		aJ = *(*int32)(unsafe.Add(a, _consts[8]))
		o = aJ
		goto H
	}
	O = 1
	u = e<<(uint(O)%32) | O
	goto c
I:
	t = 1
	m.StepsLeft = b - 1
	aL = Fn4117(m, o, t, t)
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
	Fn5020(m, j, 25237900)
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
func Fn1785(m *base.Module, l0 int32, l1 int32) int32 {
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
	if J == 27704912 {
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
	Fn5019(m, g, 27704912)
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
	Fn5020(m, c, 25268933)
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
	bf = *(*int32)(unsafe.Add(a, _consts[16]))
	u = bf
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, u, 25237957, 0)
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
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	N = bk
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, N, 25191493, 0)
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
	bR = Fn7569(m, z, ai, aj)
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
	cn = Fn7372(m, A, aq)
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
	cE = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = cE
	goto t
u:
	m.StepsLeft = b - 1
	Fn4979(m, Q, 25235576, 0)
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
func Fn1901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn1902(m, c)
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
	av = Fn1899(m, c, p, d)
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
func Fn2018(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ah, ai, aj, ak, al, am, an, d, ao, ap, aq, ar, as, at, au int32
	var r, av, z, s, A, aw, ax, B, ay, az, C, aA, h, c, aB, D int32
	var aC, E, aD, t, aE, aF, aG, aH, aI, F, i, aJ, aK, aL, aM, aN int32
	var j, aO, aP, aQ, aR, f, G, H, I, aS, aT, aU, aV, aW, aX, aY int32
	var u, aZ, J, K, v, k, l, a0, L, n, N, a1, a2, e, g, a3 int32
	var O, a4, a5, P, Q, w, R, a6, S, a7, a8, T, x, U, V, W int32
	var X, a9, ba, bb, bc, bd, be, o, bf, bg, bh, bi, bj, bk, Y, bl int32
	var bm, bn, bo, bp, Z, bq, br, y, p, bs, bt, bu, bv, bw, bx, by int32
	var aa, bz, bA, ab, bB, ac, bC, bD, bE, bF, bG, bH, bI, bJ, ad, bK int32
	var bL, bM, ae, bN, bO, af, bP, bQ, bR, bS, bT, ag, bU, bV, bW, bX int32
	var bY int32
	var bZ, b0, b1 int64
	_, _ = ay, aD
	q = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	d = l0
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	r = q
h:
	av = m.G1
	if av != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	s = z
	A = base.B2i32(z == 0)
j:
	aw = m.G1
	if A|aw == 0 {
		goto k
	}
l:
	aI = m.G1
	F = 0
	if base.B2i32(aI == F)|base.B2i32(r == F) != 0 {
		goto m
	}
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
p:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	d = an
	goto f
b:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = af
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ag
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = d
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ag
	m.StepsLeft = b
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	r = au
	goto h
i:
	s = q
	A = q
	goto j
k:
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	B = s - ax
	if uint32(B) <= 131071 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = *(*int32)(unsafe.Add(a, _consts[20]))
	h = aA
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == C {
		goto p
	}
	c = h - 8
	aB = *(*int32)(unsafe.Add(a, uint32(h-4)))
	D = s - aB
	if 131071 < uint32(D) {
		h = c
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(int64(aC) | int64(int32(1)<<(uint(int32(uint32(D)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if c == C {
		goto a
	}
	if E != -1 {
		goto a
	}
	aD = 28479428
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if aE == -1 {
		goto v
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(t)))
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = b1
	*(*int64)(unsafe.Add(a, uint32(c))) = b0
a:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	goto l
t:
	ay = 28479428
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = int32(int64(az) | int64(int32(1)<<(uint(int32(uint32(B)>>12))%32)))
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = aF - 8
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5643(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[20]))
	bZ = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bZ
	goto a
m:
	i = 0
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	f = d
	G = i
	H = i
	I = i
x:
	aS = m.G1
	if aS == 2 {
		goto y
	}
	u = i
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	v = G
	k = H
	l = I
B:
	a0 = m.G1
	if k != 0 {
		goto C
	}
	L = 1
D:
	if L != 0 {
		goto E
	}
	w = v
	R = k
F:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(u == 1) != 0 {
		goto G
	}
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
c:
	bi = m.G1
	if bi == 1 {
		af = 0
		goto b
	}
	goto n
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = aO
	G = aP
	H = aQ
	I = aR
	goto x
d:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = X
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	goto c
y:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = aY
	goto z
A:
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	K = f + 8
	v = J
	k = base.B2i32(J == K)
	l = K
	goto B
C:
	L = a0
	goto D
E:
	n = v
	N = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	e = n
	g = N
L:
	a3 = m.G1
	O = 0
	if base.B2i32(a3 == O)|base.B2i32(u == O) != 0 {
		goto M
	}
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
	Q = g
P:
	w = e
	R = Q
	goto F
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e = a2
	g = n
	goto L
M:
	m.StepsLeft = b - 1
	Fn1893(m, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		V = e
		W = g
		X = 0
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn5643(m, g)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(e != l)
	if e != l {
		n = e
		N = P
		goto J
	}
	Q = P
	goto P
G:
	m.StepsLeft = b - 1
	Fn1893(m, w)
	a = m.M
	b = m.StepsLeft
	S = 1
	a7 = m.G1
	if a7 == S {
		V = w
		W = R
		X = S
		goto d
	}
	goto H
I:
	T = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if T != 0 {
		goto Q
	}
R:
	goto c
Q:
	x = T
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn5643(m, x)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		x = U
		goto S
	}
	goto R
o:
	m.StepsLeft = b
	return
q:
	Y = 0
	bl = m.G1
	if bl == 2 {
		goto T
	}
	y = 25329068
	p = Y
U:
	bs = m.G1
	if bs == 2 {
		goto V
	}
	aa = Y
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
Y:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(aa == ac) != 0 {
		goto Z
	}
aa:
	bD = m.G1
	if bD == 0 {
		goto ab
	}
ac:
	ae = 1
	bN = m.G1
	if bN == ae {
		af = ae
		goto b
	}
	goto r
T:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	br = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	y = bq
	p = br
	goto U
ad:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = p
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto ac
V:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aa = by
	goto W
X:
	bA = m.G0
	ab = bA - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = p
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5007(m, y, p)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn2101(m *base.Module, l0 int32) int32 {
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
	if l == 27705492 {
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
	Fn5019(m, h, 27705492)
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
	Fn2125(m, n)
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
	Fn5020(m, c, 25263425)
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
func Fn2296(m *base.Module, l0 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = R
	y = S
	z = T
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
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = base.B2i32(ac&4 == 0)
	e = ad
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
	ag = Fn2285(m, c)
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
	ap = Fn2286(m, f)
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
	at = Fn2287(m, s)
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
func Fn2365(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2569(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, D, E, F, G, H, l, I, J, K, b, f, r, L, N, O int32
	var P, Q, R, S, n, T, U, o, V, W, p, X, Y, Z, s, aa int32
	var ab, t, u, d, g, v, ac, ad, h, ae, w, af, ag, ah, x, ai int32
	var aj, y, ak, i, al, z, am, j, an, A, e, ao, B, C, ap, aq int32
	var ar, as, at, au, q, av, aw, ax int32
	_ = af
	k = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	b = l0
	f = l1
	r = k
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	n = k
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	o = r
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	d = f
	g = o
	v = k
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	h = g
m:
	ae = m.G1
	w = 0
	if base.B2i32(ae == w)|base.B2i32(n == w) != 0 {
		goto n
	}
o:
	ah = m.G1
	if ah == 0 {
		goto p
	}
q:
	x = h
r:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	i = d
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	j = i
b:
	an = m.G1
	if an == 0 {
		goto v
	}
	A = j
w:
	e = A
a:
	ao = m.G1
	if ao == 0 {
		goto x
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
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b = I
	f = J
	r = K
	goto e
c:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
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
	n = S
	goto g
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	o = U
	goto i
j:
	if o != 0 {
		j = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if W != 0 {
		j = f
		goto b
	}
	p = 14
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if X != 0 {
		e = p
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y == 0 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = t
	g = u
	v = base.B2i32(u == 0)
	goto k
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa < 2 {
		e = p
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if ab == 0 {
		e = p
		goto a
	}
	goto z
l:
	if v != 0 {
		x = g
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ad
	goto m
n:
	m.StepsLeft = c - 1
	af = m.T0[h].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		B = h
		C = 0
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto q
s:
	m.StepsLeft = c - 1
	aj = Fn2584(m, b)
	a = m.M
	c = m.StepsLeft
	y = 1
	ak = m.G1
	if ak == y {
		B = x
		C = y
		goto c
	}
	i = aj
	goto t
u:
	if i != 0 {
		e = i
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(z)
	am = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(am)
	m.StepsLeft = c
	return z
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	A = 0
	goto w
x:
	m.StepsLeft = c
	return e
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, A, B, C, D, E, b, F, G, H, I, J, K, L, N, h int32
	var f, k, i, s, t, u, v, O, P, Q, R, S, T, U, w, V int32
	var W, l, x, X, n, o, p, j, Y, y, Z, aa, q, ab, r, d int32
	var ac, ad, z, ae, af, ag, ah, ai, aj, c, ak, al, am int32
	g = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	h = l0
	f = l1
	k = l2
	i = l3
	s = g
	t = g
	u = g
	v = g
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	w = g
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
	f = G
	k = H
	i = I
	s = N
	t = J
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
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
	Z = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, f, p, i)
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
	if f != ac {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	if f == 1 {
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
func Fn2615(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2678(m *base.Module, l0 int32) int32 {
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
	C = 0
	u = g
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
	r = C
	o = u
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
	C = ar
	u = K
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
	r = as
	o = n + 12
	goto h
i:
	w = 0
	m.StepsLeft = b - 1
	Y = Fn2723(m, h, r, w, o)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 92856
	*(*int32)(unsafe.Add(a, uint32(c))) = 25227700
	k = 11
	goto n
o:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, c)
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
func Fn2865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, a6, a7, a8, a9, ba, s, bb, bc, bd, be, bf, G, H, l, h int32
	var am, bg, bh, bi, bj, bk, bl, bm, I, bn, bo, y, an, bp, z, A int32
	var t, u, ao, ap, bq, br, J, K, bs, aq, ar, L, as, bt, at, au int32
	var bu, B, N, C, O, g, bv, bw, av, P, bx, by, bz, bA, bB, n int32
	var bC, bD, bE, bF, bG, bH, j, e, Q, D, aw, ax, bI, bJ, bK, bL int32
	var bM, bN, bO, R, bP, bQ, ay, v, c, bR, az, bS, aA, bT, bU, S int32
	var bV, aB, aC, bW, T, bX, bY, aD, aE, U, V, bZ, aF, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, aG, aH, aI, b8, b9, ca, cb, cc, cd, o, ce int32
	var cf, cg, ch, ci, cj, W, ck, X, cl, cm, cn, co, cp, p, cq, cr int32
	var cs, ct, cu, cv, k, f, Y, E, aJ, aK, cw, cx, cy, cz, cA, cB int32
	var cC, Z, cD, cE, aL, w, d, cF, aM, cG, aN, cH, cI, aa, cJ, aO int32
	var aP, cK, ab, cL, cM, aQ, aR, ac, ad, cN, aS, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, aT, aU, aV, cW, cX, cY, cZ, c0, c1, q, c2, c3, c4 int32
	var aW, c5, c6, c7, c8, c9, da, aX, aY, db, dc, dd, de, df, dg, x int32
	var dh, di, dj int32
	var aZ, F, ae, r, af, i, a0, a1, dk, dl, dm, dn, a2, do, dp, dq int64
	var a3 int64
	var ag, ah, ai, aj, ak, a4, a5, dr float64
	_ = bt
	al = 0
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	G = l0
	H = l1
	l = l2
	h = l3
	am = al
p:
	bg = m.G1
	if bg == 2 {
		goto q
	}
	I = al
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	C = G
	O = H
	g = am
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
v:
	bw = m.G1
	av = 0
	if base.B2i32(bw == av)|base.B2i32(I == av) != 0 {
		goto w
	}
x:
	ci = m.G1
	if ci == 0 {
		goto b
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	W = C
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(I == 1) != 0 {
		goto B
	}
C:
	c6 = m.G1
	if c6 == 0 {
		goto b
	}
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
b:
	da = m.G1
	if da == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = bb
	H = bc
	l = bd
	h = be
	am = bf
	goto p
d:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aY
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	m.StepsLeft = b
	return 0
q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	I = bm
	goto r
s:
	bo = m.G0
	y = bo - 48
	m.G0 = y
	an = H + l4
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	z = an + bp
	aZ = 0
	if h == 0 {
		goto G
	}
	A = 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	u = base.B2i32(t == 43) | base.B2i32(t == 45)
	ao = u | A
	if uint32(h) <= uint32(ao) {
		goto c
	}
	ap = z + u
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bq != 48 {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if br|32 != 120 {
		goto c
	}
	F = aZ
	J = ao
	ag = float64(1)
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z+J))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[22]))))
	if bs&8 == 0 {
		B = A
		goto a
	}
	if 1152921504606846976 <= uint64(F) {
		goto I
	}
	ae = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(K<<1))>>7)&9+K)&15) | F<<4
	ah = ag
J:
	aq = J + 1
	if uint32(aq) < uint32(h) {
		F = ae
		J = aq
		ag = ah
		goto H
	}
	i = ae
	ak = ah
K:
	if base.F64_gt(ak, float64(1)) == 0 {
		goto L
	}
M:
	a4 = base.F64_mul(ak, base.F64_convert_i64_u(i))
	if t != 45 {
		goto N
	}
	a5 = base.F64_neg(a4)
O:
	*(*float64)(unsafe.Add(a, uint32(y+32))) = a5
	N = 1
e:
	C = N
	O = an
	g = y
	goto t
G:
	N = 2
	goto e
a:
	N = B
	goto e
c:
	if uint32(h) <= uint32(u) {
		B = A
		goto a
	}
	ar = h - u
	r = aZ
	L = z + u
	ai = float64(1)
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((as-58)&255) < 246 {
		B = A
		goto a
	}
	bt = base.B2i32(uint64(r) < 1152921504606846976)
	if uint64(r) < 1152921504606846976 {
		goto Q
	}
	aj = base.F64_mul(ai, float64(10))
R:
	if uint64(r) < 1152921504606846976 {
		goto S
	}
	af = r
T:
	at = 1
	au = ar - at
	if au != 0 {
		ar = au
		r = af
		L = L + at
		ai = aj
		goto P
	}
	i = af
	ak = aj
	goto K
I:
	ae = F
	ah = base.F64_mul(ag, float64(16))
	goto J
Q:
	aj = ai
	goto R
S:
	af = r*10 + base.I64_extend_i32_u(as)&255 - 48
	goto T
f:
	if i == int64(-9223372036854775807-1) {
		goto U
	}
	a0 = 0 - i
V:
	if t != 45 {
		goto W
	}
	a1 = a0
X:
	*(*int64)(unsafe.Add(a, uint32(y+40))) = a1
	B = 0
	goto a
L:
	bu = base.B2i32(t != 45)
	if 0 <= i {
		goto f
	}
	if bu|base.B2i32(i != int64(-9223372036854775807-1)) == 0 {
		goto f
	}
	goto M
N:
	a5 = a4
	goto O
U:
	a0 = i
	goto V
W:
	a1 = i
	goto X
u:
	switch C {
	case 0:
	case 1:
		goto y
	default:
		goto D
	}
	dk = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g))) = dk
	goto v
w:
	P = 0
	bx = m.G1
	if bx == 2 {
		goto Y
	}
	j = 100
	e = l
	Q = 25283240
	D = g
	aw = P
	ax = P
Z:
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	R = P
ab:
	bP = m.G1
	if bP == 0 {
		goto ac
	}
	v = aw
	c = ax
ad:
	bR = m.G1
	if v != 0 {
		goto ae
	}
	az = 1
af:
	if az != 0 {
		goto ag
	}
	aC = v
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	T = aC
aj:
	bX = m.G1
	if bX == 0 {
		goto ak
	}
	U = j
	V = T
al:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(R == 1) != 0 {
		goto am
	}
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
g:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
h:
	b7 = m.G1
	if b7 == 0 {
		goto aq
	}
i:
	ch = m.G1
	if ch == 1 {
		aX = C
		aY = 0
		goto d
	}
	goto x
Y:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = bC
	e = bH
	Q = bD
	D = bE
	aw = bF
	ax = bG
	goto Z
j:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aI
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = c
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	goto i
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	R = bO
	goto ab
ac:
	bQ = m.G0
	ay = bQ - 32
	m.G0 = ay
	dl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(e)+16))
	v = base.B2i32(uint64(dm+base.I64_extend_i32_s(j)) < uint64(dl))
	c = ay
	goto ad
ae:
	az = bR
	goto af
ag:
	bS = m.G1
	aA = 0
	if base.B2i32(bS == aA)|base.B2i32(R == aA) != 0 {
		goto ar
	}
	S = v
as:
	bV = m.G1
	if S != 0 {
		goto at
	}
	aB = 1
au:
	if aB == 0 {
		goto h
	}
	aC = S
	goto ah
ar:
	m.StepsLeft = b - 1
	bT = Fn2874(m, e, j)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		aG = j
		aH = v
		aI = 0
		goto j
	}
	S = bT
	goto as
at:
	aB = bV
	goto au
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	T = base.B2i32(j <= 0)
	goto aj
ak:
	if T != 0 {
		goto g
	}
	dn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aD)
	aE = bY + base.I32_wrap_i64(dn)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	U = aE
	V = c + 8
	goto al
am:
	m.StepsLeft = b - 1
	Fn2199(m, V, Q, D)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b0 = m.G1
	if b0 == aF {
		aG = U
		aH = V
		aI = aF
		goto j
	}
	goto an
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+U))) = uint8(b3)
	goto g
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	b6 = Fn12614(m, b5+base.I32_wrap_i64(a2))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a2 + base.I64_extend_i32_s(b6)
	goto h
aq:
	m.G0 = c + 32
	goto i
z:
	dr = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = dr
	W = g + 16
	goto A
B:
	X = 0
	cl = m.G1
	if cl == 2 {
		goto av
	}
	k = 100
	f = l
	Y = 25252630
	E = W
	aJ = X
	aK = X
aw:
	cw = m.G1
	if cw == 2 {
		goto ax
	}
	Z = X
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
	w = aJ
	d = aK
aA:
	cF = m.G1
	if w != 0 {
		goto aB
	}
	aM = 1
aC:
	if aM != 0 {
		goto aD
	}
	aP = w
aE:
	cK = m.G1
	if cK == 0 {
		goto aF
	}
	ab = aP
aG:
	cL = m.G1
	if cL == 0 {
		goto aH
	}
	ac = k
	ad = ab
aI:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Z == 1) != 0 {
		goto aJ
	}
aK:
	cP = m.G1
	if cP == 0 {
		goto aL
	}
k:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
l:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
m:
	aW = 1
	c5 = m.G1
	if c5 == aW {
		aX = W
		aY = aW
		goto d
	}
	goto C
av:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 24
	cp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	cr = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = cq
	f = cv
	Y = cr
	E = cs
	aJ = ct
	aK = cu
	goto aw
n:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aV
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = d
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	goto m
ax:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	Z = cC
	goto ay
az:
	cE = m.G0
	aL = cE - 32
	m.G0 = aL
	do = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(f)+16))
	w = base.B2i32(uint64(dp+base.I64_extend_i32_s(k)) < uint64(do))
	d = aL
	goto aA
aB:
	aM = cF
	goto aC
aD:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(Z == aN) != 0 {
		goto aO
	}
	aa = w
aP:
	cJ = m.G1
	if aa != 0 {
		goto aQ
	}
	aO = 1
aR:
	if aO == 0 {
		goto l
	}
	aP = aa
	goto aE
aO:
	m.StepsLeft = b - 1
	cH = Fn2874(m, f, k)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aT = k
		aU = w
		aV = 0
		goto n
	}
	aa = cH
	goto aP
aQ:
	aO = cJ
	goto aR
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	ab = base.B2i32(k <= 0)
	goto aG
aH:
	if ab != 0 {
		goto k
	}
	dq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aQ)
	aR = cM + base.I32_wrap_i64(dq)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	ac = aR
	ad = d + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2199(m, ad, Y, E)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cO = m.G1
	if cO == aS {
		aT = ac
		aU = ad
		aV = aS
		goto n
	}
	goto aK
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ+ac))) = uint8(cR)
	goto k
aM:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	cU = Fn12614(m, cT+base.I32_wrap_i64(a3))
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a3 + base.I64_extend_i32_s(cU)
	goto l
aN:
	m.G0 = d + 32
	goto m
E:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	c9 = c8 | 2
	*(*uint8)(unsafe.Add(a, uint32(l)+25)) = uint8(c9)
	goto b
F:
	m.G0 = g + 48
	m.StepsLeft = b
	return O + h
}
func Fn2922(m *base.Module, l0 int32) {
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
func Fn3035(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[23]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[23]))))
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[23]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[23]))))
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
func Fn3070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ae = Fn2272(m, j, h, f)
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
	ak = Fn2988(m, r, 192, k, s, 0, q, -7)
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
func Fn3184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, D, E, F, G, h, H, I, J, e, p, i, K, L, N int32
	var O, P, Q, R, q, S, T, r, U, V, s, d, t, u, j, W int32
	var f, X, g, k, l, v, Y, Z, w, x, y, n, aa, z, ab, ac int32
	var ad, ae, A, B, af, ag, ah, ai, aj, ak, al, o, am, an, ao int32
	c = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	e = l0
	p = c
	i = c
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	q = c
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	d = p
	t = c
	u = c
	j = c
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	n = i
h:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(q == z) != 0 {
		goto i
	}
j:
	ac = m.G1
	if ac != 0 {
		goto k
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	ae = ad | 256
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(ae)
	A = 1
l:
	B = A
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = H
	p = J
	i = I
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
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	m.StepsLeft = b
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
	T = m.G0
	r = T - 16
	m.G0 = r
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = r
	t = base.B2i32(s == 0)
	u = s
	j = U
	goto f
g:
	if t == 0 {
		goto p
	}
	y = i
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	n = y
	goto h
p:
	f = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	g = X
	k = j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == v {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[23]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))))
	if Y != Z {
		goto u
	}
v:
	w = 1
	g = g + w
	k = k + w
	goto s
w:
	y = g
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x != 0 {
		f = x
		goto r
	}
	goto w
t:
	if l != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	B = 0
	goto m
i:
	m.StepsLeft = b - 1
	Fn2254(m, e, 25204042, d)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto o
	}
	goto j
k:
	A = n
	goto l
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
}
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = Fn2485(m, q, k, p, o, C)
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
func Fn3286(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn3122(m, X)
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
	ac = Fn3332(m, d, h, w)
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
	z = Fn3122(m, af)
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
	aj = Fn3332(m, d, i, 0)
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
	ao = Fn3332(m, d, c, o)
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
func Fn3493(m *base.Module, l0 int32) {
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
	Fn2259(m, b)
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
	bi = Fn2255(m, b, d, 0)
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
	Fn2259(m, g)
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
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, Z, aa, ab, ac, ad, g, ae, af, ag, ah, k, c, l, B, ai int32
	var aj, ak, al, am, an, ao, s, ap, aq, t, C, ar, as, n, at, o int32
	var au, D, p, av, u, e, E, F, G, H, v, I, J, K, w, L int32
	var N, aw, h, O, P, ax, f, i, ay, Q, az, R, aA, aB, q, aC int32
	var S, x, aD, aE, aF, T, aG, d, aH, aI, y, aJ, U, V, aK, W int32
	var X, aL, aM, aN, aO, aP, aQ, j, aR, aS, aT int32
	var aU, z, A, Y int64
	r = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	k = l0
	c = l1
	l = l2
	B = r
	z = 0
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	s = r
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	t = B
	C = r
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	f = l
	i = t
l:
	ay = m.G1
	if i != 0 {
		goto m
	}
	Q = 1
n:
	if Q != 0 {
		goto o
	}
	x = i
p:
	aD = m.G1
	if aD != 0 {
		goto q
	}
	A = base.I64_extend_i32_s(f) + 1
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	d = x
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	y = d
c:
	aJ = m.G1
	if aJ == 0 {
		goto v
	}
	U = y
w:
	V = U
x:
	aK = m.G1
	if aK == 0 {
		goto y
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
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = ae
	c = ah
	l = af
	B = ag
	z = aU
	goto f
d:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = X
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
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
	s = ao
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	t = 0
	C = aq
	goto j
k:
	if C != 0 {
		V = t
		goto x
	}
	if l < 0 {
		goto z
	}
	P = l
A:
	ax = *(*int32)(unsafe.Add(a, _consts[24]))
	f = P
	i = ax
	goto l
z:
	if c&3 == 0 {
		e = c
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 0 {
		goto B
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at == 0 {
		h = n
		goto b
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		h = o
		goto b
	}
	D = 3
	p = c + D
	if p&D == 0 {
		e = p
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		h = p
		goto b
	}
	u = c + 4
	if u&3 != 0 {
		h = u
		goto b
	}
	e = u
a:
	E = e - 5
	F = e - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	v = F + G
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = v
		goto C
	}
	K = H
	w = v
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aw != 0 {
		K = N
		w = w + L
		goto D
	}
	h = N
b:
	O = h - c
E:
	P = O
	goto A
B:
	O = 0
	goto E
m:
	Q = ay
	goto n
o:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(s == R) != 0 {
		goto F
	}
	q = i
G:
	aC = m.G1
	if q != 0 {
		goto H
	}
	S = 1
I:
	if S == 0 {
		y = q
		goto c
	}
	x = q
	goto p
F:
	m.StepsLeft = b - 1
	aA = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		W = i
		Y = z
		X = 0
		goto d
	}
	q = aA
	goto G
H:
	S = aC
	goto I
q:
	A = z
	goto r
s:
	m.StepsLeft = b - 1
	aF = Fn2194(m, A)
	a = m.M
	b = m.StepsLeft
	T = 1
	aG = m.G1
	if aG == T {
		W = x
		Y = A
		X = T
		goto d
	}
	d = aF
	goto t
u:
	if d == 0 {
		y = d
		goto c
	}
	if f != 0 {
		goto J
	}
K:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(aI)
	m.StepsLeft = b
	return d
J:
	base.MemoryCopy(m, d, c, f)
	goto K
v:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	U = 0
	goto w
y:
	m.StepsLeft = b
	return V
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn3631(m, d, A)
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
	ak = Fn3632(m, l, t, f, g, h)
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
func Fn3904(m *base.Module, l0 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = X
	D = ac
	E = ab
	h = Y
	q = Z
	i = aa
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
	ap = Fn5738(m, l, g, 4, k)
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
	at = Fn7541(m, b)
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
func Fn3985(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = Fn3974(m, j, k)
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
func Fn4155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn4228(m, d, h, e, c, k, g)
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
	Fn4228(m, d, h, k, g, e, c)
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
	Fn4119(m, d, h, e, c, k, g, W, W)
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
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aG, aH, aI, aJ, aK, t, aL, aM, aN, aO, c, J, ad, u, aP int32
	var aQ, aR, aS, aT, aU, aV, e, aW, aX, v, w, x, aY, ae, K, aZ int32
	var a0, a1, a2, a3, af, a4, a5, y, ag, a6, a7, a8, a9, ba, bb, bc int32
	var ah, bd, ai, d, aj, be, bf, bg, ak, bh, bi, L, bj, al, bk, bl int32
	var bm, bn, bo, bp, bq, am, br, bs, bt, an, bu, ao, bv, bw, h, bx int32
	var ap, by, bz, bA, bB, bC, N, bD, bE, bF, z, O, aq, bG, bH, bI int32
	var bJ, bK, bL, bM, ar, bN, bO, P, bP, as, at, bQ, bR, au, bS, bT int32
	var bU, bV, bW, bX, bY, Q, bZ, b0, b1, av, aw, b2, i, b3, A, b4 int32
	var b5, b6, b7, b8, j, b9, ca, cb, cc, cd, R, S, ax, ay, T, ce int32
	var cf, cg, ch, ci, cj, ck, B, cl, cm, C, cn, co, k, f, D, l int32
	var cp, az, cq, aA, cr, cs, U, ct, E, cu, F, cv, cw, aB, cx, g int32
	var cy, V, cz, aC, cA, cB, W, cC, cD, cE, aD, G, cF, X, Y, Z int32
	var aa, ab, cG, cH, cI, cJ, cK, cL, n, cM, cN, cO, aE, cP, o, cQ int32
	var cR, cS, ac, cT, cU, cV, aF, cW, p, q, r, s, cX, cY, cZ, c0 int32
	var c1, c2, H, c3, c4, c5 int32
	I = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	c = l0
	J = l1
	ad = I
	u = I
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	e = I
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	w = J
	x = ad
m:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(e == ae) != 0 {
		goto n
	}
	ao = w
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	h = ao
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	i = u
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	o = h
u:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	ac = c
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	aF = o
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aL
	J = aO
	ad = aM
	u = aN
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = s
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	m.StepsLeft = b
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto k
l:
	aX = m.G0
	v = aX - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	w = v + 12
	x = v
	goto m
n:
	K = 0
	aZ = m.G1
	if aZ == 2 {
		goto A
	}
	y = w
	ag = K
B:
	a6 = m.G1
	if a6 == 2 {
		goto C
	}
	ah = K
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	d = ag
	aj = K
F:
	be = m.G1
	if be == 0 {
		goto G
	}
H:
	bg = m.G1
	ak = 0
	if base.B2i32(bg == ak)|base.B2i32(ah == ak) != 0 {
		goto I
	}
	L = d
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	al = L
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		p = c
		q = w
		r = u
		s = 0
		goto a
	}
	ao = an
	goto o
A:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	y = a4
	ag = a5
	goto B
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(am))) = y
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = d
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	an = 0
	goto d
C:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto D
E:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	d = ai
	aj = base.B2i32(ai == 0)
	goto F
G:
	if aj != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf&31 == 5 {
		al = d
		goto M
	}
e:
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn7561(m, d, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto O
	}
	L = bh
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	goto L
N:
	an = al
	goto d
p:
	bw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = bw
	goto q
r:
	ap = 0
	by = m.G1
	if by == 2 {
		goto P
	}
	z = 25240421
	O = 4
	aq = ap
Q:
	bG = m.G1
	if bG == 2 {
		goto R
	}
	ar = ap
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	P = aq
U:
	bP = m.G1
	as = 0
	if base.B2i32(bP == as)|base.B2i32(ar == as) != 0 {
		goto V
	}
	au = z
W:
	bS = m.G1
	if bS == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = 1
	b2 = m.G1
	if b2 == aw {
		p = c
		q = h
		r = u
		s = aw
		goto a
	}
	i = av
	goto s
P:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	z = bD
	O = bE
	aq = bF
	goto Q
Y:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = at
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	av = 0
	goto f
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ar = bM
	goto S
T:
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	P = bO
	goto U
V:
	at = 0
	m.StepsLeft = b - 1
	bQ = Fn9443(m, P, z, O, at)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto Y
	}
	au = bQ
	goto W
X:
	av = au
	goto f
t:
	A = 0
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	R = h
	S = i
	ax = A
	ay = A
	T = A
aa:
	ce = m.G1
	if ce == 2 {
		goto ab
	}
	B = A
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
	k = R
	f = S
	D = ax
	l = ay
ae:
	cp = m.G1
	if k != 0 {
		goto af
	}
	az = 1
ag:
	if az != 0 {
		goto ah
	}
	E = k
ai:
	cu = m.G1
	if cu != 0 {
		goto aj
	}
	F = D + 8
ak:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(B == 1) != 0 {
		goto al
	}
	g = E
am:
	cy = m.G1
	if cy != 0 {
		goto an
	}
	V = base.B2i32(g == 0)
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	W = f
aq:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(B == 2) != 0 {
		goto ar
	}
	aD = W
as:
	G = aD
b:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cP = m.G1
	if cP == 1 {
		p = c
		q = h
		r = i
		s = 2
		goto a
	}
	o = aE
	goto u
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = b9
	S = cd
	ax = ca
	ay = cb
	T = cc
	goto aa
c:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ab
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aa
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aE = 0
	goto g
ab:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	B = ck
	goto ac
ad:
	cm = m.G0
	C = cm - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = R
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
	co = *(*int32)(unsafe.Add(a, _consts[27]))
	k = co
	f = 0
	D = C
	l = cn
	goto ae
af:
	az = cp
	goto ag
ah:
	cq = m.G1
	aA = 0
	if base.B2i32(cq == aA)|base.B2i32(B == aA) != 0 {
		goto au
	}
	U = k
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
ax:
	E = U
	goto ai
au:
	m.StepsLeft = b - 1
	cr = Fn9884(m, 25268829, 7)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		X = k
		Y = f
		Z = l
		aa = T
		ab = 0
		goto c
	}
	U = cr
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[27])) = U
	goto ax
aj:
	F = T
	goto ak
al:
	m.StepsLeft = b - 1
	cw = Fn10952(m, l, E, 2, F)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cx = m.G1
	if cx == aB {
		X = E
		Y = f
		Z = l
		aa = F
		ab = aB
		goto c
	}
	g = cw
	goto am
an:
	V = l
	goto ao
ap:
	if V != 0 {
		G = f
		goto b
	}
	if g&3 != 0 {
		G = f
		goto b
	}
	aC = 0
	cA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cB = *(*int32)(unsafe.Add(a, _consts[26]))
	if cA != cB {
		G = aC
		goto b
	}
	W = aC
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn7042(m, g)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		X = g
		Y = W
		Z = V
		aa = F
		ab = 2
		goto c
	}
	aD = cD
	goto as
at:
	m.G0 = D + 16
	aE = G
	goto g
v:
	m.StepsLeft = b - 1
	cR = Fn4251(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		p = c
		q = o
		r = i
		s = 3
		goto a
	}
	ac = cR
	goto w
x:
	m.StepsLeft = b - 1
	cU = Fn11080(m, o, ac)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = ac
		q = o
		r = i
		s = 4
		goto a
	}
	aF = cU
	goto y
z:
	m.G0 = x + 16
	m.StepsLeft = b
	return aF
}
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4332(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[28]))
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
	U = Fn4314(m, i, x)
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
	aa = Fn4329(m, c)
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
	af = Fn4331(m, c)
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
	Fn5546(m, c, d)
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
func Fn4642(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = Fn7346(m, e)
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
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	z = be
	goto r
s:
	m.StepsLeft = b - 1
	Fn4979(m, z, 25254172, 0)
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
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = bo
	at = bs
	au = bp
	O = br
	A = bq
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
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	bD = Fn5695(m, 24)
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
	bG = Fn5542(m, n, 8199, 24)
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
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay
	F = ay
	goto Q
R:
	m.StepsLeft = b - 1
	bL = Fn5541(m, F, E, 7, 24)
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
	bP = Fn5639(m, 0, 4)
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
	cl = Fn5542(m, aG, 20506, 16)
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
	K = 2257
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
	cV = Fn7989(m, K, ae, aL, -1)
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
	aM = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aM
	ak = s + 8
	al = aM
	goto ay
az:
	m.StepsLeft = b - 1
	cZ = Fn10979(m, 4974, ak, aj, al)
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
func Fn4714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, aL, aM, aN, aO, q, aP, aQ, aR, aS, D, r, h, i, aT, aU int32
	var aV, aW, aX, aY, aZ, f, a0, Z, d, a1, a2, a3, a4, a5, j, a6 int32
	var a7, a8, a9, ba, E, F, aa, ab, ac, bb, bc, bd, be, bf, bg, bh int32
	var G, bi, bj, ad, H, I, bk, ae, af, ag, ah, g, J, K, L, ai int32
	var bl, aj, bm, N, ak, s, O, P, k, Q, bn, al, am, bo, bp, t int32
	var bq, l, br, an, bs, ao, bt, ap, aq, bu, bv, bw, bx, by, bz, n int32
	var bA, bB, bC, ar, bD, R, bE, u, bF, v, bG, bH, w, bI, bJ, as int32
	var bK, at, bL, S, bM, T, bN, bO, bP, bQ, bR, x, bS, bT, bU, bV int32
	var e, y, au, U, bW, bX, bY, bZ, b0, b1, b2, V, b3, b4, z, b5 int32
	var av, b6, b7, c, b8, W, b9, ca, aw, cb, cc, ax, cd, ay, az, aA int32
	var ce, cf, cg, ch, ci, cj, A, ck, cl, cm, X, cn, aB, B, co, cp int32
	var cq, cr, aC, cs, aD, ct, cu, cv, cw, cx, cy, cz, aE, cA, cB, cC int32
	var cD, cE, cF, cG, aF, cH, cI, aG, aH, Y, cJ, aI, cK, cL, cM, cN int32
	var cO, cP, cQ, aJ, cR, cS, cT, cU, cV, cW, cX, o, p, cY, cZ, c0 int32
	var c1, c2, c3, C, c4, c5, c6 int32
	_ = cp
	aK = m.G1
	if aK == 2 {
		goto h
	}
	D = l0
	r = l1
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
	q = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = aP
	r = aQ
	h = aR
	i = aS
	goto i
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = p
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = r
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
	t = Q
S:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(G == 1) != 0 {
		goto T
	}
	ao = t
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
		o = D
		p = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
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
	I = *(*int32)(unsafe.Add(a, _consts[30]))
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
	s = g
	O = K
X:
	if O == 858980353 {
		k = s
		goto b
	}
	if O == 1145307137 {
		k = s
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(s-4)))
	if P != 0 {
		t = P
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
	s = N
	O = ak & 2147418113
	goto X
P:
	am = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, am)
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
	l = 0
	m.StepsLeft = b - 1
	br = Fn10970(m, J, t, E, F, l, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	an = 1
	bs = m.G1
	if bs == an {
		ap = t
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
	bJ = Fn3927(m, r, w)
	a = m.M
	b = m.StepsLeft
	as = 1
	bK = m.G1
	if bK == as {
		o = w
		p = as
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
		o = S
		p = 2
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
	b4 = *(*int32)(unsafe.Add(a, _consts[29]))
	z = b4
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn3907(m, z, e)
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
	Fn3911(m, c, 0, e, y, c)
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
	cp = Fn3927(m, r, B)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = B
		p = 3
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
		o = aC
		p = 4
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
	aH = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	Y = aH
	goto au
av:
	m.StepsLeft = b - 1
	Fn11073(m, Y, 2)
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
func Fn4861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, al, am, an, ao, ap, i, aq, ar, as, at, d, g, u, K, au int32
	var av, aw, ax, ay, az, aA, j, aB, aC, L, N, h, aD, aE, O, P int32
	var aF, aG, aH, aI, aJ, v, aK, aL, aM, k, w, x, aN, aO, aP, aQ int32
	var aR, aS, aT, y, aU, Q, aV, aW, z, aX, R, aY, aZ, S, T, a0 int32
	var a1, a2, a3, a4, a5, A, a6, a7, a8, a9, ba, bb, l, U, V, W int32
	var X, Y, bc, Z, f, aa, bd, n, be, B, bf, bg, bh, bi, bj, o int32
	var bk, bl, bm, bn, e, p, ab, C, bo, bp, bq, br, bs, bt, bu, D int32
	var bv, bw, q, bx, ac, by, bz, c, bA, E, bB, bC, ad, bD, bE, ae int32
	var bF, af, ag, ah, bG, bH, bI, bJ, bK, bL, r, bM, bN, bO, F, ai int32
	var bP, G, bQ, aj, bR, bS, ak, bT, H, I, J, bU, bV, bW, bX, bY int32
	var bZ, s, b0, b1, b2 int32
	t = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	d = l0
	g = l1
	u = l2
	K = t
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	j = t
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	N = t
	h = K
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
m:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(j == O) != 0 {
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
	V = d
	W = g
s:
	X = V
	Y = W
t:
	bc = m.G1
	if bc != 0 {
		goto u
	}
	Z = 1
v:
	f = Z
	aa = Y
w:
	bd = m.G1
	if bd == 0 {
		goto x
	}
	n = aa
y:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	G = n
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	ak = f
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = aq
	g = ar
	u = as
	K = at
	goto g
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = J
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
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
	j = aA
	goto i
j:
	aC = m.G0
	L = aC - 16
	m.G0 = L
	N = base.B2i32(d < 0)
	h = L
	goto k
l:
	if N != 0 {
		goto E
	}
	switch d {
	case 0:
		X = d
		Y = g
		goto t
	case 1:
		goto q
	default:
	}
E:
	goto m
n:
	P = 0
	aF = m.G1
	if aF == 2 {
		goto F
	}
	k = d
	w = P
	x = 1
G:
	aN = m.G1
	if aN == 2 {
		goto H
	}
	y = P
I:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(y == Q) != 0 {
		goto J
	}
	z = k
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(y == 1) != 0 {
		goto L
	}
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = g
		J = 0
		goto a
	}
	goto o
F:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = aK
	w = aL
	x = aM
	goto G
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	goto O
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	y = aT
	goto I
J:
	m.StepsLeft = b - 1
	aV = Fn10738(m, k, w, x)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		S = k
		T = 0
		goto d
	}
	z = aV
	goto K
L:
	m.StepsLeft = b - 1
	Fn5150(m, z)
	a = m.M
	b = m.StepsLeft
	R = 1
	aY = m.G1
	if aY == R {
		S = z
		T = R
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	U = base.B2i32(l != 2)
	if l != 2 {
		f = l
		aa = U
		goto w
	}
	V = l
	W = U
	goto s
u:
	Z = X
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	n = h + 12
	goto y
z:
	B = 0
	bf = m.G1
	if bf == 2 {
		goto P
	}
	e = 1
	p = n
	ab = B
	C = B
Q:
	bo = m.G1
	if bo == 2 {
		goto R
	}
	D = B
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	q = ab
U:
	bx = m.G1
	ac = 0
	if base.B2i32(bx == ac)|base.B2i32(D == ac) != 0 {
		goto V
	}
	c = q
W:
	bA = m.G1
	if bA != 0 {
		goto X
	}
	E = base.B2i32(e <= 0)
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
b:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bP = m.G1
	if bP == ai {
		H = f
		I = n
		J = ai
		goto a
	}
	G = F
	goto A
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = bk
	p = bn
	ab = bl
	C = bm
	goto Q
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ah
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	F = 0
	goto c
R:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	D = bu
	goto S
T:
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	q = bw
	goto U
V:
	m.StepsLeft = b - 1
	by = Fn3907(m, q, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		af = q
		ag = C
		ah = 0
		goto e
	}
	c = by
	goto W
X:
	E = C
	goto Y
Z:
	if E != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3911(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bD = m.G1
	if bD == ad {
		af = c
		ag = E
		ah = ad
		goto e
	}
	goto ac
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae&-4161537 | e<<15
	F = c
	goto c
ae:
	F = c
	goto c
B:
	aj = 0
	m.StepsLeft = b - 1
	bR = Fn4912(m, u, aj, aj, f, G, 27746940)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		H = f
		I = G
		J = 2
		goto a
	}
	ak = bR
	goto C
D:
	m.G0 = h + 16
	m.StepsLeft = b
	return ak
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ap = Fn5522(m, r)
	a = m.M
	b = m.StepsLeft
	E = ap
v:
	m.StepsLeft = b - 1
	Fn5647(m, E, d)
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
	m.StepsLeft = b - 1
	q = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	if ao == 0 {
		goto z
	}
	goto u
x:
	G = d + 12
	goto y
j:
	m.StepsLeft = b - 1
	Fn3924(m, i, j, g)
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
	Fn4976(m, s, u)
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
	L = *(*int32)(unsafe.Add(a, _consts[31]))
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
	aE = Fn5522(m, y)
	a = m.M
	b = m.StepsLeft
	O = aE
F:
	m.StepsLeft = b - 1
	Fn5647(m, O, e)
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
	m.StepsLeft = b - 1
	x = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	aD = *(*int32)(unsafe.Add(a, _consts[32]))
	if aD == 0 {
		goto I
	}
	goto E
H:
	aH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return aH
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, L, s int32
	var N, A, ad, ae, O, aZ, a0, a1, a2, a3, a4, a5, B, a6, a7, af int32
	var ag, a8, ah, ai, aj, ak, a9, P, ba, Q, i, bb, C, bc, al, j int32
	var bd, be, bf, bg, bh, t, bi, bj, bk, bl, bm, k, am, an, ao, ap int32
	var bn, bo, bp, bq, br, bs, bt, aq, bu, bv, R, D, bw, bx, ar, as int32
	var S, T, u, U, at, by, E, bz, bA, au, av, F, G, bB, aw, bC int32
	var ax, bD, bE, ay, bF, bG, bH, V, az, bI, bJ, aA, v, bK, bL, bM int32
	var bN, bO, bP, bQ, w, bR, bS, bT, aB, bU, H, bV, bW, I, bX, bY int32
	var aC, bZ, W, b0, aD, X, b1, b2, b3, b4, b5, l, b6, b7, b8, b9 int32
	var ca, cb, c, e, J, Y, aE, aF, cc, cd, ce, cf, cg, ch, ci, f int32
	var cj, ck, aG, cl, x, g, cm, aH, cn, co, cp, aI, cq, aJ, cr, n int32
	var cs, K, ct, cu, cv, aK, aL, cw, y, cx, cy, cz, cA, cB, aM, cC int32
	var cD, cE, cF, cG, o, p, q, cH, cI, cJ, cK, cL, cM, r, cN, cO int32
	var cP, cQ, cR, Z, aa, ab, ac, cS, cT, cU, cV, cW, cX, h, cY, cZ int32
	var c0 int32
	_, _ = cz, cC
	z = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	L = l0
	s = l1
	N = l2
	A = l3
	ad = z
	ae = z
	O = z
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	B = z
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	Q = ad
	i = ae
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	C = Q
p:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(B == al) != 0 {
		goto q
	}
	H = C
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	I = O
t:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(B == 1) != 0 {
		goto u
	}
	W = s
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(B == 2) != 0 {
		goto w
	}
d:
	cR = m.G1
	if cR == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = aS
	s = aY
	N = aT
	A = aU
	ad = aV
	ae = aW
	O = aX
	goto j
c:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 28
	m.StepsLeft = b
	return
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a5
	goto l
m:
	a7 = m.G0
	af = 16
	ag = a7 - af
	m.G0 = ag
	a8 = m.G0
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	if ah != 0 {
		P = ah
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(a8-af)+12)) = ai
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if ak == aj {
		P = aj
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	P = a9
e:
	ba = *(*int32)(unsafe.Add(a, uint32(P+312)))
	Q = base.B2i32(ba == 2)
	i = ag
	goto n
o:
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	C = i + 12
	goto p
q:
	j = 0
	bd = m.G1
	if bd == 2 {
		goto z
	}
	k = C
	am = j
	an = j
	ao = j
	ap = j
A:
	bn = m.G1
	if bn == 2 {
		goto B
	}
	aq = j
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	S = am
	T = an
	u = ao
	U = ap
	at = j
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	F = S
	G = T
G:
	bB = m.G1
	if G != 0 {
		goto H
	}
	aw = 1
I:
	if aw != 0 {
		goto J
	}
K:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	aA = u
M:
	v = aA
b:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		Z = s
		aa = C
		ab = O
		ac = 0
		goto c
	}
	H = aB
	goto r
z:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = bi
	am = bm
	an = bl
	ao = bj
	ap = bk
	goto A
O:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	aB = 0
	goto f
B:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aq = bt
	goto C
D:
	bv = m.G0
	R = bv - 16
	m.G0 = R
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	bx = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ar = bw + bx<<2
	as = *(*int32)(unsafe.Add(a, uint32(D+8)))
	S = as
	T = ar
	u = 0
	U = R
	at = base.B2i32(uint32(ar) <= uint32(as))
	goto E
F:
	if at == 0 {
		goto P
	}
Q:
	if k == 0 {
		v = u
		goto b
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	v = av
	goto b
R:
	F = E
	G = base.B2i32(k == 0)
	goto G
P:
	E = S
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E+16)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if bA&128 == 0 {
		goto R
	}
	au = E + 28
	if uint32(au) < uint32(T) {
		E = au
		goto S
	}
	goto Q
H:
	aw = bB
	goto I
J:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(aq == ax) != 0 {
		goto T
	}
	ay = G
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
W:
	goto K
T:
	m.StepsLeft = b - 1
	bD = Fn11314(m, F)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto O
	}
	ay = bD
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	goto W
L:
	bH = *(*int32)(unsafe.Add(a, uint32(F+8)))
	m.StepsLeft = b - 1
	V = Fn7048(m, bH)
	a = m.M
	b = m.StepsLeft
	if V == 2 {
		v = u
		goto b
	}
	az = V + 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if bI&32 == 0 {
		v = az
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bJ
	goto M
N:
	m.G0 = U + 16
	aB = v
	goto f
s:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = bW
	goto t
u:
	m.StepsLeft = b - 1
	bY = Fn4987(m, 0, H, I, s, A)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bZ = m.G1
	if bZ == aC {
		Z = s
		aa = H
		ab = I
		ac = aC
		goto c
	}
	W = bY
	goto v
w:
	aD = 2
	X = 0
	b1 = m.G1
	if b1 == aD {
		goto X
	}
	c = W
	e = L
	J = N
	Y = aD
	aE = X
	aF = X
Y:
	cc = m.G1
	if cc == 2 {
		goto Z
	}
	f = X
aa:
	cj = m.G1
	if cj == 0 {
		goto ab
	}
	x = aE
	g = aF
ac:
	cm = m.G1
	aH = 0
	if base.B2i32(cm == aH)|base.B2i32(f == aH) != 0 {
		goto ad
	}
ae:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto af
	}
	aJ = x
ag:
	cr = m.G1
	if cr != 0 {
		goto ah
	}
	n = base.B2i32(e == 0)
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	K = e
ak:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto al
	}
	aK = K
am:
	aL = aK
an:
	cw = m.G1
	if cw != 0 {
		goto ao
	}
	y = base.B2i32(J == 0)
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
ar:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 3) != 0 {
		goto as
	}
g:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 4) != 0 {
		goto at
	}
au:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto av
	}
aw:
	cG = m.G1
	if cG == 0 {
		goto ax
	}
h:
	cQ = m.G1
	if cQ == 1 {
		Z = W
		aa = H
		ab = I
		ac = 2
		goto c
	}
	goto d
X:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = b6
	e = cb
	J = b7
	Y = b8
	aE = b9
	aF = ca
	goto Y
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = q
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	goto h
Z:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	f = ci
	goto aa
ab:
	ck = m.G0
	aG = ck - 32
	m.G0 = aG
	cl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x = cl - 1
	g = aG
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn9453(m, c, x)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		o = e
		p = x
		q = 0
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	cp = Fn9457(m, c, 25288179, 14)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cq = m.G1
	if cq == aI {
		o = e
		p = x
		q = aI
		goto a
	}
	aJ = cp
	goto ag
ah:
	n = aJ
	goto ai
aj:
	if n != 0 {
		aL = e
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	K = g + 16
	goto ak
al:
	m.StepsLeft = b - 1
	cu = Fn9292(m, c, 25201236, K)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		o = K
		p = n
		q = 2
		goto a
	}
	aK = cu
	goto am
ao:
	y = aL
	goto ap
aq:
	if y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	goto ar
as:
	m.StepsLeft = b - 1
	cz = Fn9292(m, c, 25292966, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		o = y
		p = n
		q = 3
		goto a
	}
	goto g
at:
	aM = 1
	m.StepsLeft = b - 1
	cC = Fn9457(m, c, 25403576, aM)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aM {
		o = y
		p = n
		q = 4
		goto a
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn4992(m, c, Y)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		o = y
		p = n
		q = 5
		goto a
	}
	goto aw
ax:
	m.G0 = g + 32
	goto h
x:
	m.G0 = i + 16
	goto y
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bf = *(*int32)(unsafe.Add(a, _consts[33]))
	E = bf
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn7530(m, E)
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
	bk = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bF = Fn5552(m, F, 12, 27747696)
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
	Fn5546(m, c, e)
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
	Fn5546(m, c, j)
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
	Fn5546(m, c, k)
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
	Fn10596(m, O)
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
	cp = Fn10600(m, O, ai, P)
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
	Fn10596(m, Q)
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
	cV = Fn10600(m, Q, an, R)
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
	m.StepsLeft = b - 1
	at = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	ds = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	dt = Fn10865(m, at, ds+28)
	a = m.M
	b = m.StepsLeft
	v = dt
	au = as
	goto aB
aC:
	m.StepsLeft = b - 1
	dv = Fn10599(m, o, 3761, S)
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
	dz = *(*int32)(unsafe.Add(a, _consts[35]))
	U = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	dB = Fn10599(m, o, U, f)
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
	dI = *(*int32)(unsafe.Add(a, _consts[36]))
	V = dI
	W = dH
	goto aO
aP:
	m.StepsLeft = b - 1
	dK = Fn7059(m, W)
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
	dN = Fn10599(m, o, V, aw)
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
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, am, an, ao, ap, aq, i, ar, as, at, au, e, u, v, R, av int32
	var aw, ax, ay, az, aA, aB, d, aC, aD, j, aE, S, aF, aG, c, aH int32
	var aI, aJ, aK, aL, aM, w, aN, aO, aP, k, x, l, aQ, aR, aS, aT int32
	var aU, aV, aW, y, aX, T, aY, aZ, a0, U, a1, a2, V, a3, a4, a5 int32
	var a6, a7, a8, z, a9, ba, bb, W, X, bc, A, bd, Y, be, bf, bg int32
	var bh, bi, B, bj, bk, bl, n, C, o, bm, bn, bo, bp, bq, br, bs int32
	var D, bt, Z, bu, bv, bw, aa, bx, by, ab, bz, bA, bB, bC, bD, bE int32
	var E, bF, bG, bH, ac, bI, ad, bJ, bK, p, bL, bM, bN, bO, bP, bQ int32
	var F, bR, bS, bT, q, G, r, bU, bV, bW, bX, bY, bZ, b0, H, b1 int32
	var ae, b2, b3, b4, af, b5, b6, ag, b7, b8, b9, ca, cb, cc, I, cd int32
	var ce, cf, ah, cg, ai, ch, ci, J, cj, ck, cl, cm, cn, co, K, cp int32
	var cq, cr, s, L, N, cs, ct, cu, cv, cw, cx, cy, O, cz, aj, cA int32
	var cB, cC, ak, cD, cE, al, cF, cG, cH, cI, cJ, cK, P, cL, cM, cN int32
	var cO, cP, f, g, h, cQ, cR, cS, cT, cU, cV, t, cW, cX, cY int32
	_, _, _, _ = a0, bw, b4, cC
	Q = 0
	am = m.G1
	if am == 2 {
		goto j
	}
	e = l0
	u = l1
	v = l2
	R = Q
k:
	av = m.G1
	if av == 2 {
		goto l
	}
	d = Q
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	j = R
o:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(d == S) != 0 {
		goto p
	}
	c = j
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	A = e
s:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	ad = A
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	p = ad
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	ai = p
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	J = ai
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
C:
	cP = m.G1
	if cP == 0 {
		goto D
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
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ar
	u = au
	v = as
	R = at
	goto k
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = h
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	m.StepsLeft = b
	return 0
l:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	d = aB
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, _consts[37]))
	j = aD
	goto o
p:
	m.StepsLeft = b - 1
	aF = Fn7530(m, j)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		f = e
		g = j
		h = 0
		goto a
	}
	c = aF
	goto q
r:
	aI = m.G1
	if aI == 2 {
		goto E
	}
	k = c
	x = 3601
	l = e
F:
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	y = 0
H:
	aX = m.G1
	T = 0
	if base.B2i32(aX == T)|base.B2i32(y == T) != 0 {
		goto I
	}
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(y == 1) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bc = m.G1
	if bc == X {
		f = e
		g = c
		h = X
		goto a
	}
	A = W
	goto s
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	k = aN
	x = aO
	l = aP
	goto F
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = V
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	W = 0
	goto b
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aW
	goto H
I:
	m.StepsLeft = b - 1
	Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		V = 0
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn10600(m, k, x, l)
	a = m.M
	b = m.StepsLeft
	U = 1
	a1 = m.G1
	if a1 == U {
		V = U
		goto c
	}
	goto L
M:
	W = l
	goto b
t:
	Y = 2
	be = m.G1
	if be == Y {
		goto N
	}
	n = c
	C = 3537
	o = Y
O:
	bm = m.G1
	if bm == 2 {
		goto P
	}
	D = 0
Q:
	bt = m.G1
	Z = 0
	if base.B2i32(bt == Z)|base.B2i32(D == Z) != 0 {
		goto R
	}
S:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(D == 1) != 0 {
		goto T
	}
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		f = A
		g = c
		h = 2
		goto a
	}
	ad = ac
	goto u
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = bj
	C = bk
	o = bl
	goto O
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ab
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	ac = 0
	goto d
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	D = bs
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		ab = 0
		goto e
	}
	goto S
T:
	m.StepsLeft = b - 1
	bw = Fn10600(m, n, C, o)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bx = m.G1
	if bx == aa {
		ab = aa
		goto e
	}
	goto U
V:
	ac = o
	goto d
v:
	bK = *(*int32)(unsafe.Add(a, _consts[38]))
	p = bK
	goto w
x:
	bM = m.G1
	if bM == 2 {
		goto W
	}
	q = c
	G = p
	r = v
X:
	bU = m.G1
	if bU == 2 {
		goto Y
	}
	H = 0
Z:
	b1 = m.G1
	ae = 0
	if base.B2i32(b1 == ae)|base.B2i32(H == ae) != 0 {
		goto aa
	}
ab:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(H == 1) != 0 {
		goto ac
	}
ad:
	b6 = m.G1
	if b6 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cg = m.G1
	if cg == 1 {
		f = p
		g = c
		h = 3
		goto a
	}
	ai = ah
	goto y
W:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	q = bR
	G = bS
	r = bT
	goto X
g:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ag
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	ah = 0
	goto f
Y:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	H = b0
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ag = 0
		goto g
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	b4 = Fn10600(m, q, G, r)
	a = m.M
	b = m.StepsLeft
	af = 1
	b5 = m.G1
	if b5 == af {
		ag = af
		goto g
	}
	goto ad
ae:
	ah = r
	goto f
z:
	ci = *(*int32)(unsafe.Add(a, _consts[39]))
	J = ci
	goto A
B:
	ck = m.G1
	if ck == 2 {
		goto af
	}
	s = c
	L = J
	N = u
ag:
	cs = m.G1
	if cs == 2 {
		goto ah
	}
	O = 0
ai:
	cz = m.G1
	aj = 0
	if base.B2i32(cz == aj)|base.B2i32(O == aj) != 0 {
		goto aj
	}
ak:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(O == 1) != 0 {
		goto al
	}
am:
	cE = m.G1
	if cE == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = m.G1
	if cO == 1 {
		f = J
		g = c
		h = 4
		goto a
	}
	goto C
af:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+8))
	s = cp
	L = cq
	N = cr
	goto ag
i:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = al
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	goto h
ah:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	O = cy
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		al = 0
		goto i
	}
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn10600(m, s, L, N)
	a = m.M
	b = m.StepsLeft
	ak = 1
	cD = m.G1
	if cD == ak {
		al = ak
		goto i
	}
	goto am
D:
	m.StepsLeft = b
	return c
}
func Fn5057(m *base.Module, l0 int32) int32 {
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
	a1 = Fn10580(m, g, x, 2)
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
		d = 28505444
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
	Y = 28506972
K:
	d = Y
	goto a
I:
	d = 28505440
	goto a
H:
	d = 28505436
	goto a
J:
	Y = 28505372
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
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = bn
	Z = bp
	aa = bq
	ab = bo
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
	bA = Fn7517(m, z)
	a = m.M
	b = m.StepsLeft
	n = bA
	o = 2
	C = B
	p = B + 15
	goto Q
R:
	m.StepsLeft = b - 1
	bC = Fn10497(m, n, p, 4875)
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
	bH = Fn9452(m, q)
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
	cc = Fn9523(m, s)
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
	ch = Fn7561(m, s, 5, 25250284, 3473)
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
func Fn5336(m *base.Module, l0 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[40]))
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
	ax = Fn9884(m, 25246150, 7)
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
	*(*int32)(unsafe.Add(a, _consts[40])) = r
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
	aT = Fn10787(m, k, t, u, v, w, K)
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
	bq = Fn7561(m, d, 5, 25250284, 3377)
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
func Fn5342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aW, aX, aY, aZ, a0, t, a1, a2, a3, a4, e, f, ai, aj, a5 int32
	var a6, a7, a8, a9, ba, bb, P, bc, bd, ak, al, u, c, be, bf, am int32
	var v, bg, bh, bi, bj, bk, g, bl, bm, bn, bo, bp, h, Q, an, ao int32
	var w, bq, br, bs, bt, bu, bv, bw, x, bx, by, ap, y, i, bz, j int32
	var bA, aq, ar, bB, bC, R, bD, z, as, bE, bF, A, B, bG, bH, at int32
	var bI, au, C, av, aw, bJ, ax, S, T, bK, bL, D, bM, bN, bO, ay int32
	var az, bP, U, V, W, X, bQ, bR, bS, bT, bU, bV, k, bW, bX, bY int32
	var aA, bZ, Y, b0, d, b1, E, b2, b3, b4, b5, b6, l, b7, b8, b9 int32
	var ca, cb, n, Z, aB, aC, F, cc, cd, ce, cf, cg, ch, ci, G, cj int32
	var ck, aD, H, o, cl, p, cm, aE, aF, cn, co, aa, cp, I, aG, cq int32
	var cr, J, K, cs, ct, aH, cu, aI, L, aJ, aK, cv, aL, ab, ac, cw int32
	var cx, N, cy, cz, cA, aM, aN, cB, ad, ae, af, ag, cC, cD, cE, cF int32
	var cG, cH, q, cI, cJ, cK, aO, aP, cL, aQ, cM, cN, aR, cO, ah, cP int32
	var aS, aT, r, cQ, aU, aV, cR, cS, cT, cU, cV, cW, O, cX, cY, cZ int32
	s = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	e = l0
	f = l1
	ai = s
	aj = s
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	P = s
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	al = s
	u = ai
	c = aj
l:
	be = m.G1
	if be == 0 {
		goto m
	}
n:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(P == am) != 0 {
		goto o
	}
	Y = f
p:
	b0 = m.G1
	if b0 == 0 {
		r = Y
		goto a
	}
	d = Y
q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(P == 1) != 0 {
		goto r
	}
	aQ = e
s:
	cM = m.G1
	if cM == 0 {
		goto t
	}
	aT = d
u:
	r = aT
a:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e = a1
	f = a2
	ai = a4
	aj = a3
	goto h
d:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aV
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = u
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	m.StepsLeft = b
	return 0
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	P = bb
	goto j
k:
	bd = m.G0
	ak = bd - 144
	m.G0 = ak
	al = 0
	u = 0
	c = ak
	goto l
m:
	if al != 0 {
		d = f
		goto q
	}
	goto n
o:
	v = 0
	bg = m.G1
	if bg == 2 {
		goto w
	}
	h = e
	Q = f
	an = v
	ao = v
	w = v
x:
	bq = m.G1
	if bq == 2 {
		goto y
	}
	x = v
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	y = an
	i = ao
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	j = y
D:
	bA = m.G1
	aq = 0
	if base.B2i32(bA == aq)|base.B2i32(x == aq) != 0 {
		goto E
	}
	R = h
F:
	bD = m.G1
	if bD == 0 {
		C = R
		av = j
		aw = w
		goto G
	}
	z = R
	as = j
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	A = as
	B = w
J:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(x == 1) != 0 {
		goto K
	}
	au = z
L:
	C = au
	av = A
	aw = B
G:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	S = av
	T = aw
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	D = S
P:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(x == 2) != 0 {
		goto Q
	}
	ay = D
R:
	az = ay
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G1
	if bZ == 1 {
		aU = f
		aV = 0
		goto d
	}
	Y = aA
	goto p
w:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bl
	Q = bp
	an = bm
	ao = bn
	w = bo
	goto x
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = X
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	aA = 0
	goto e
y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	x = bw
	goto z
A:
	by = m.G0
	ap = by - 16
	m.G0 = ap
	y = 0
	i = ap
	goto B
C:
	if y != 0 {
		z = h
		as = y
		goto H
	}
	j = i + 12
	goto D
E:
	ar = 1
	m.StepsLeft = b - 1
	bB = Fn12442(m, h, j, 28744596, 28744600, ar)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ar {
		U = h
		V = j
		W = w
		X = 0
		goto b
	}
	R = bB
	goto F
I:
	bF = *(*int32)(unsafe.Add(a, _consts[41]))
	A = i + 12
	B = bF
	goto J
K:
	m.StepsLeft = b - 1
	bH = Fn12469(m, z, A, 28744596, B)
	a = m.M
	b = m.StepsLeft
	at = 1
	bI = m.G1
	if bI == at {
		U = z
		V = A
		W = B
		X = at
		goto b
	}
	au = bH
	goto L
M:
	ax = -1
	S = ax
	T = base.B2i32(C != ax)
	goto N
O:
	if T != 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[42]))
		D = bL
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 44
	az = S
	goto S
Q:
	m.StepsLeft = b - 1
	bN = Fn12428(m, C, D, Q, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		U = C
		V = D
		W = T
		X = 2
		goto b
	}
	ay = bN
	goto R
T:
	m.G0 = i + 16
	aA = az
	goto e
r:
	E = 0
	b2 = m.G1
	if b2 == 2 {
		goto U
	}
	n = e
	Z = c
	aB = E
	aC = E
	F = E
V:
	cc = m.G1
	if cc == 2 {
		goto W
	}
	G = E
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	H = aB
	o = aC
Z:
	cl = m.G1
	if cl == 0 {
		goto aa
	}
	p = H
ab:
	cm = m.G1
	aE = 0
	if base.B2i32(cm == aE)|base.B2i32(G == aE) != 0 {
		goto ac
	}
	aa = n
ad:
	cp = m.G1
	if cp == 0 {
		L = aa
		aJ = p
		aK = F
		goto ae
	}
	I = aa
	aG = p
af:
	cq = m.G1
	if cq == 0 {
		goto ag
	}
	J = aG
	K = F
ah:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(G == 1) != 0 {
		goto ai
	}
	aI = I
aj:
	L = aI
	aJ = J
	aK = K
ae:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	ab = aJ
	ac = aK
al:
	cw = m.G1
	if cw == 0 {
		goto am
	}
	N = ab
an:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(G == 2) != 0 {
		goto ao
	}
	aM = N
ap:
	aN = aM
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = 1
	cL = m.G1
	if cL == aP {
		aU = d
		aV = aP
		goto d
	}
	aQ = aO
	goto s
U:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = b7
	Z = cb
	aB = b8
	aC = b9
	F = ca
	goto V
c:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ag
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = af
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	aO = 0
	goto f
W:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	G = ci
	goto X
Y:
	ck = m.G0
	aD = ck - 16
	m.G0 = aD
	H = 0
	o = aD
	goto Z
aa:
	if H != 0 {
		I = n
		aG = H
		goto af
	}
	p = o + 12
	goto ab
ac:
	aF = 1
	m.StepsLeft = b - 1
	cn = Fn12442(m, n, p, 28744596, 28744600, aF)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == aF {
		ad = n
		ae = p
		af = F
		ag = 0
		goto c
	}
	aa = cn
	goto ad
ag:
	cr = *(*int32)(unsafe.Add(a, _consts[41]))
	J = o + 12
	K = cr
	goto ah
ai:
	m.StepsLeft = b - 1
	ct = Fn12469(m, I, J, 28744596, K)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cu = m.G1
	if cu == aH {
		ad = I
		ae = J
		af = K
		ag = aH
		goto c
	}
	aI = ct
	goto aj
ak:
	aL = -1
	ab = aL
	ac = base.B2i32(L != aL)
	goto al
am:
	if ac != 0 {
		cx = *(*int32)(unsafe.Add(a, _consts[42]))
		N = cx
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 44
	aN = ab
	goto aq
ao:
	m.StepsLeft = b - 1
	cz = Fn12429(m, L, N, Z, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ad = L
		ae = N
		af = ac
		ag = 2
		goto c
	}
	aM = cz
	goto ap
ar:
	m.G0 = o + 16
	aO = aN
	goto f
t:
	if aQ < 0 {
		goto as
	}
	if u == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == cO {
		goto au
	}
	ah = d
av:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ah&cP != ah {
		goto aw
	}
	aS = 0
ax:
	aT = aS
	goto u
as:
	r = -1
	goto a
at:
	if d&1 == 0 {
		goto ay
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cN&73 != 0 {
		goto az
	}
	aR = -1
aA:
	r = aR
	goto a
ay:
	r = 0
	goto a
az:
	aR = 0
	goto aA
au:
	ah = d << 6
	goto av
aw:
	aS = -1
	goto ax
v:
	m.G0 = c + 144
	m.StepsLeft = b
	return r
}
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn4547(m, d, c, g)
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
func Fn5357(m *base.Module, l0 int32) int32 {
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
	e = 25319851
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
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto K
	}
	goto I
J:
	m.StepsLeft = b - 1
	L = Fn12606(m, e, 61)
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
	A = *(*int32)(unsafe.Add(a, _consts[44]))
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
	aO = Fn12616(m, e, B, z)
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
	a9 = Fn9415(m, d, f)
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
	be = *(*int32)(unsafe.Add(a, _consts[45]))
	q = be
	goto t
U:
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bd
	goto V
u:
	m.StepsLeft = b - 1
	bg = Fn4536(m, d, q)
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
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	H = bk
	goto z
A:
	m.StepsLeft = b - 1
	Fn4979(m, H, 25366616, 0)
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
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Y, Z, aa, ab, ac, g, ad, ae, af, ag, c, d, E, F, ah int32
	var ai, aj, ak, al, am, an, h, ao, ap, G, i, e, aq, H, f, I int32
	var ar, as, J, at, au, av, aw, ax, ay, az, j, aA, aB, aC, aD, aE int32
	var aF, aG, aH, K, L, aI, aJ, N, aK, aL, aM, aN, aO, aP, O, aQ int32
	var aR, aS, aT, aU, P, aV, Q, r, aW, k, l, n, aX, aY, R, aZ int32
	var s, a0, t, S, T, a1, a2, a3, a4, a5, a6, u, a7, a8, a9, o int32
	var v, w, ba, bb, bc, bd, be, bf, bg, x, bh, U, bi, bj, y, bk int32
	var V, bl, bm, W, X, bn, bo, bp, bq, br, bs, z, bt, bu, bv, bw int32
	var bx, A, B, C, D, by, bz, bA, bB, bC, bD, p, bE, bF, bG int32
	q = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	d = l1
	E = l2
	F = q
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	h = q
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	i = E
	e = F
i:
	aq = m.G1
	if aq != 0 {
		goto j
	}
	if i != 0 {
		t = c
		S = d
		T = i
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	f = H
	I = base.B2i32(H&1 == 0)
l:
	ar = m.G1
	if I|ar == 0 {
		goto m
	}
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(h == J) != 0 {
		goto n
	}
	Q = f
o:
	r = Q
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	k = c
	l = d
	n = r
r:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	s = k
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
	t = s
	S = l
	T = n
k:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 2) != 0 {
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
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ad
	d = ae
	E = af
	F = ag
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = D
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	ap = m.G0
	G = ap - 16
	m.G0 = G
	i = base.B2i32(c <= 0)
	e = G
	goto i
j:
	f = i
	I = q
	goto l
m:
	r = f >> 1
	goto p
n:
	at = m.G1
	if at == 2 {
		goto y
	}
	j = f
z:
	aA = m.G1
	aB = m.G1
	if aB == 2 {
		goto A
	}
	K = 0
B:
	if base.B2i32(aA == 0)|base.B2i32(K == 0) != 0 {
		goto C
	}
	N = j
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		A = c
		B = d
		C = f
		D = 0
		goto a
	}
	Q = P
	goto o
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto z
F:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + O
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = j
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + O
	P = 0
	goto b
A:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	K = aH
	goto B
C:
	L = 0
	m.StepsLeft = b - 1
	aI = Fn7372(m, j, L)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto F
	}
	N = aI
	goto D
E:
	P = N
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	k = c - 1
	l = d + 4
	n = e + 12
	goto r
s:
	m.StepsLeft = b - 1
	aY = Fn5497(m, 2731, k, l, n, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	aZ = m.G1
	if aZ == R {
		A = k
		B = l
		C = n
		D = R
		goto a
	}
	s = aY
	goto t
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return s
v:
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	o = t
	v = 1
	w = -1
H:
	ba = m.G1
	if ba == 2 {
		goto I
	}
	x = 0
J:
	bh = m.G1
	U = 0
	if base.B2i32(bh == U)|base.B2i32(x == U) != 0 {
		goto K
	}
	y = o
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(x == 1) != 0 {
		goto M
	}
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
P:
	bw = m.G1
	if bw == 1 {
		A = t
		B = S
		C = T
		D = 2
		goto a
	}
	goto w
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = a7
	v = a8
	w = a9
	goto H
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = X
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	goto P
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	x = bg
	goto J
K:
	m.StepsLeft = b - 1
	bi = Fn10738(m, o, v, w)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		W = o
		X = 0
		goto c
	}
	y = bi
	goto L
M:
	m.StepsLeft = b - 1
	Fn5150(m, y)
	a = m.M
	b = m.StepsLeft
	V = 1
	bl = m.G1
	if bl == V {
		W = y
		X = V
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5558(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, ai, C, aj, ak, D, E, al, am, an, ao, ap int32
	var aq, ar, g, as, at, c, au, o, av, h, aw, d, p, F, e, q int32
	var i, ax, G, H, ay, az, aA, aB, aC, I, aD, aE, r, J, aF, aG int32
	var aH, aI, aJ, aK, aL, K, aM, aN, j, aO, s, t, aP, L, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, N, aY, aZ, a0, a1, a2, k, u, a3, O int32
	var a4, a5, a6, a7, a8, P, a9, ba, v, Q, bb, bc, bd, be, bf, bg int32
	var bh, R, bi, bj, l, bk, w, x, bl, S, bm, bn, bo, bp, bq, br int32
	var bs, bt, T, bu, bv, bw, U, bx, by, V, W, bz, X, bA, bB, bC int32
	var bD, bE, Y, bF, bG, y, n, bH, bI, bJ, bK, bL, bM, bN, Z, bO int32
	var bP, aa, bQ, ab, bR, bS, bT, bU, bV, bW, bX, bY, ac, bZ, b0, b1 int32
	var b2, b3, z, A, B, b4, b5, b6, b7, b8, b9, ad, ca, cb, cc int32
	f = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	D = f
	E = f
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	g = f
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	c = f
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	q = D
	i = E
j:
	ax = m.G1
	G = 0
	if base.B2i32(ax == G)|base.B2i32(g == G) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	k = q
	u = i
n:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	V = k
	W = u
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = aj
	E = ak
	goto d
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = A
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	m.StepsLeft = b
	return
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = ar
	goto f
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = at
	goto h
i:
	if c == 0 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(av) < uint32(o) {
		goto w
	}
	if o == 0 {
		d = 1
		goto b
	}
	h = o << 1
	aw = base.B2i32(1073741824 <= uint32(h))
	if 1073741824 <= uint32(h) {
		goto x
	}
	d = h
b:
	p = d << 2
	F = p + 8
	if uint32(F) < uint32(p) {
		k = p
		u = d
		goto n
	}
	m.StepsLeft = b - 1
	e = Fn12633(m, c, F)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		V = e
		W = d
		goto r
	}
	if c == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e+4))) = d
w:
	m.StepsLeft = b
	return
x:
	q = aw
	i = h
	goto j
v:
	d = 1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto z
k:
	H = 0
	ay = m.G1
	if ay == 2 {
		goto A
	}
	r = i
	J = H
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	K = H
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	s = r
	t = J
F:
	aP = m.G1
	L = 0
	if base.B2i32(aP == L)|base.B2i32(K == L) != 0 {
		goto G
	}
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
J:
	a1 = m.G1
	if a1 == 1 {
		z = q
		A = i
		B = 0
		goto a
	}
	goto l
A:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = aD
	J = aE
	goto B
K:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	goto J
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	K = aL
	goto D
E:
	aN = m.G0
	j = aN - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	s = aO
	t = j
	goto F
G:
	m.StepsLeft = b - 1
	Fn4979(m, s, 25349411, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = 0
	a4 = m.G1
	if a4 == 2 {
		goto L
	}
	v = k
	Q = O
M:
	bb = m.G1
	if bb == 2 {
		goto N
	}
	R = O
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	w = v
	x = Q
Q:
	bl = m.G1
	S = 0
	if base.B2i32(bl == S)|base.B2i32(R == S) != 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
U:
	U = 1
	bx = m.G1
	if bx == U {
		z = k
		A = u
		B = U
		goto a
	}
	goto p
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = a9
	Q = ba
	goto M
V:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	goto U
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	R = bh
	goto O
P:
	bj = m.G0
	l = bj - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	w = bk
	x = l
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, w, 25349367, x)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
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
	X = 0
	bA = m.G1
	if bA == 2 {
		goto W
	}
	y = 25290944
	n = X
X:
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	Z = X
Z:
	bO = m.G1
	if bO == 0 {
		goto aa
	}
ab:
	bQ = m.G1
	ab = 0
	if base.B2i32(bQ == ab)|base.B2i32(Z == ab) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 1 {
		z = V
		A = W
		B = 2
		goto a
	}
	goto t
W:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(Y)))
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	y = bF
	n = bG
	goto X
ag:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	goto af
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	Z = bN
	goto Z
aa:
	bP = m.G0
	aa = bP - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = n
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5007(m, y, n)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ag
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5629(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, T, U, V, W, d, X, Y, Z, aa, ab, k, e, x, y int32
	var z, ac, ad, ae, af, ag, ah, ai, q, aj, f, g, ak, r, s, l int32
	var n, t, A, al, B, o, h, C, am, an, i, ao, D, ap, aq, E int32
	var u, F, G, H, I, J, ar, K, L, p, as, at, v, au, N, av int32
	var aw, w, ax, O, P, Q, R, ay, az, aA, aB, aC, aD, j, aE, aF int32
	var aG int32
	c = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	k = l0
	e = l1
	x = c
	y = c
	z = c
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	q = c
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	l = x
	n = y
	t = z
	A = c
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	B = l
j:
	o = B
	h = n
	C = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto l
	}
	i = C
m:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(q == D) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	F = o
	G = h
q:
	H = F
	I = G
	J = i
r:
	ar = m.G1
	if ar != 0 {
		goto s
	}
	K = 112
t:
	L = H
	p = K
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = m.G1
	if as == 0 {
		goto v
	}
	v = L
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = X
	e = Y
	x = Z
	y = aa
	z = ab
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = R
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 20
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
	q = ai
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(e+104)))
	g = *(*int32)(unsafe.Add(a, uint32(e+100)))
	ak = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto A
	}
	r = f
B:
	if uint32(f) < uint32(g) {
		goto C
	}
	s = g
D:
	l = base.B2i32(uint32(r) <= uint32(s))
	n = s
	t = ak
	A = r
	goto h
A:
	r = g
	goto B
C:
	s = f
	goto D
i:
	if l != 0 {
		H = l
		I = n
		J = t
		goto r
	}
	B = (A - n) >> 2
	goto j
l:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	i = an
	goto m
n:
	m.StepsLeft = b - 1
	Fn5613(m, k, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		O = o
		P = h
		Q = i
		R = 0
		goto b
	}
	goto o
p:
	E = h + 4
	u = o - 1
	if u != 0 {
		o = u
		h = E
		C = i
		goto k
	}
	F = u
	G = E
	goto q
s:
	K = I
	goto t
v:
	at = *(*int32)(unsafe.Add(a, uint32(e+p)))
	v = at
	goto w
x:
	m.StepsLeft = b - 1
	Fn5613(m, k, v)
	a = m.M
	b = m.StepsLeft
	N = 1
	av = m.G1
	if av == N {
		O = v
		P = p
		Q = J
		R = N
		goto b
	}
	goto y
z:
	w = p + 4
	ax = base.B2i32(w != 98440)
	if w != 98440 {
		L = ax
		p = w
		goto u
	}
	goto a
	goto a
}
func Fn5654(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aL, aM, aN, aO, aP, k, aQ, aR, aS, aT, b, g, J, K, aU int32
	var aV, aW, aX, aY, aZ, a0, L, a1, a2, w, x, N, y, O, a3, l int32
	var a4, n, a5, a6, P, a7, a8, a9, ba, Q, bb, R, bc, z, A, bd int32
	var S, be, o, d, T, p, f, q, bf, bg, bh, U, V, W, X, bi int32
	var B, Y, Z, aa, bj, ab, bk, ac, bl, h, ad, r, bm, ae, C, af int32
	var ag, ah, ai, aj, ak, bn, al, bo, am, bp, i, an, s, bq, ao, ap int32
	var e, aq, ar, as, at, br, bs, au, bt, av, D, aw, ax, ay, az, bu int32
	var aA, bv, aB, bw, E, bx, aC, aD, by, aE, bz, aF, bA, j, bB, aG int32
	var aH, bC, F, G, bD, aI, bE, bF, bG, bH, bI, bJ, bK, bL, t, bM int32
	var bN, bO int32
	var bP, H, aJ, bQ, I, aK, u int64
	v = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	b = l0
	g = l1
	J = v
	K = v
f:
	aU = m.G1
	if aU == 2 {
		goto g
	}
	L = v
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	F = J
	G = K
j:
	bD = m.G1
	aI = 0
	if base.B2i32(bD == aI)|base.B2i32(L == aI) != 0 {
		goto k
	}
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = aQ
	g = aT
	J = aR
	K = aS
	goto f
o:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	m.StepsLeft = c
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	L = a0
	goto h
i:
	a2 = m.G0
	w = a2 - 16
	m.G0 = w
	x = 0
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N == x {
		goto p
	}
	l = N
q:
	if l != 0 {
		goto r
	}
s:
	n = l
b:
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if a5 == 1 {
		goto t
	}
u:
	if n == 0 {
		goto v
	}
	Q = n + 328
w:
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bb
x:
	z = R
y:
	A = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	bP = *(*int64)(unsafe.Add(a, uint32(A+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(A+4)))
	S = base.I32_wrap_i64(int64(uint64(bP*base.I64_extend_i32_u(g-bd)) >> 48))
	be = *(*int32)(unsafe.Add(a, uint32(A+int32(uint32(S)>>3)&8188+60)))
	if int32(uint32(be)>>(uint(S)%32))&1 != 0 {
		goto z
	}
A:
	F = z
	G = w
	goto j
B:
	bc = *(*int32)(unsafe.Add(a, uint32(l+328)))
	z = bc
	goto y
p:
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	if y == 0 {
		n = x
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if O == 0 {
		n = x
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	l = a3
	goto q
r:
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	if a4 == 0 {
		goto B
	}
	goto s
t:
	a6 = *(*int32)(unsafe.Add(a, _consts[47]))
	P = a6 + 616
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a7 != 0 {
		Q = P
		goto w
	}
	goto u
v:
	a8 = *(*int32)(unsafe.Add(a, _consts[47]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+32)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+328)))
	R = ba
	goto x
z:
	o = b & -65536
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int64)(unsafe.Add(a, uint32(d+8)))
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = base.I32_wrap_i64(int64(uint64(H*base.I64_extend_i32_u(b-T)) >> 48))
	f = int32(1) << (uint(p) % 32)
	q = int32(uint32(p) >> 5)
	bf = *(*int32)(unsafe.Add(a, uint32(d+q<<2+60)))
	if f&bf == 0 {
		goto C
	}
D:
	goto A
C:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg&32 != 0 {
		goto E
	}
	ah = d + 2108
	ai = int32(uint32(p) >> 2)
	aj = ah + ai&16376
	ak = int32(int64(f) ^ int64(int32(-1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak & bn
	al = ah + (ai|4)&16380
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bo & ak
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&256 == 0 {
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	i = bp
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = i & -33
	if i != an {
		goto H
	}
I:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	bQ = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	j = ap
	u = bQ
a:
	bB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aG = base.I32_wrap_i64(int64(uint64(u*base.I64_extend_i32_u(b-bB)) >> 48))
	aH = j + int32(uint32(aG)>>3)&8188 + 60
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = int32(int64(bC) | int64(int32(1)<<(uint(aG)%32)))
	goto D
c:
	at = e + 316
	br = *(*int32)(unsafe.Add(a, uint32(at+ar<<2)))
	if br&aq != 0 {
		goto J
	}
K:
	av = base.I32_wrap_i64(int64(uint64(I*base.I64_extend_i32_u(b-as)) >> 48))
	D = int32(1) << (uint(av) % 32)
	aw = int32(uint32(av) >> 5)
	ax = at + aw<<2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if D&ay == 0 {
		goto L
	}
M:
	az = e + 572
	bu = *(*int32)(unsafe.Add(a, uint32(az+aw<<2)))
	if D&bu != 0 {
		goto N
	}
	aA = e + 28
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = 4
	bw = bv | aB
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bw)
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int64)(unsafe.Add(a, uint32(E+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(E+aB)))
	aC = base.I32_wrap_i64(int64(uint64(aK*base.I64_extend_i32_u(b-bx)) >> 48))
	aD = az + int32(uint32(aC)>>3)&8188
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = int32(int64(by) | int64(aE<<(uint(aC)%32)))
	bz = *(*int32)(unsafe.Add(a, uint32(e+36)))
	aF = bz + 792
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + aE
	j = E
	u = aK
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = am & -289
	j = d
	u = H
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac & -289
	e = d
	aq = f
	ar = q
	as = T
	I = H
	goto c
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z+1400))))
	if bh != 0 {
		goto d
	}
	U = d + q<<2 + 1084
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V&f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V & int32(int64(f)^int64(int32(-1)))
d:
	W = 2
	X = d + q<<(uint(W)%32) + 572
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	B = int32(int64(f) ^ int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bi & B
	Y = d + 2108
	Z = int32(uint32(p) >> (uint(W) % 32))
	aa = Y + Z&16376
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj & B
	ab = Y + (Z|4)&16380
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bk & B
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac&256 == 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	h = bl
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = h & -33
	if h != ad {
		goto Q
	}
R:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int64)(unsafe.Add(a, uint32(C+8)))
	af = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ag = base.I32_wrap_i64(int64(uint64(aJ*base.I64_extend_i32_u(b-af)) >> 48))
	e = C
	aq = int32(1) << (uint(ag) % 32)
	ar = int32(uint32(ag) >> 5)
	as = af
	I = aJ
	goto c
Q:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = base.B2i32(r == h)
	if r == h {
		goto S
	}
	ae = r
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if bm == 0 {
		h = r
		goto P
	}
	goto R
S:
	ae = ad
	goto T
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = base.B2i32(s == i)
	if s == i {
		goto U
	}
	ao = s
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if bq == 0 {
		i = s
		goto G
	}
	goto I
U:
	ao = an
	goto V
J:
	bs = *(*int32)(unsafe.Add(a, uint32(e+36)))
	au = bs + 804
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bt - 1
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(ax))) = int32(int64(D) | int64(ay))
	goto M
N:
	j = e
	u = I
	goto a
k:
	m.StepsLeft = c - 1
	Fn5565(m, F, b, g)
	a = m.M
	c = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto o
	}
	goto l
m:
	m.G0 = G + 16
	goto n
}
func Fn5733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, i, G, H, I, J, e, j, u, v, K int32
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
	j = l1
	u = h
	v = h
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
	j = H
	u = J
	v = I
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
	U = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	if base.B2i32(Y != 0) == 0 {
		g = c
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[48]))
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
	ac = Fn10103(m, 2785, l)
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
	Fn5588(m, f)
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
	Fn5667(m, f, j)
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
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[47]))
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
	U = *(*int32)(unsafe.Add(a, _consts[31]))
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
	aI = Fn5522(m, B)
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
	m.StepsLeft = b - 1
	A = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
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
	n = 25172793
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
	a4 = Fn10212(m)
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
	a7 = Fn10103(m, 2747, q)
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
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	h = bb
	goto R
S:
	F = 1
	m.StepsLeft = b - 1
	bd = Fn12575(m, 25377914, 8, F, h)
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
	bi = Fn12335(m, h, n, G)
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
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	bx = Fn5715(m, s)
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
	Fn5527(m)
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
func Fn5835(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	t = aB
	goto w
x:
	m.StepsLeft = b - 1
	aD = Fn3907(m, t, k)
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
	aV = Fn5917(m, v, n, q)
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
	aY = Fn3927(m, g, o)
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
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = Fn9306(m, j, 27863056, r)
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
	E = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aK = Fn5538(m, k, n, t, s, u, 36)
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
func Fn6260(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ad, ae, af, ag, ah, k, ai, aj, ak, al, f, x, K, y, am int32
	var an, ao, ap, aq, ar, as, l, at, au, z, d, av, L, A, aw, ax int32
	var ay, az, aA, B, aB, aC, aD, c, N, O, aE, aF, aG, aH, aI, aJ int32
	var aK, g, aL, aM, P, n, e, aN, aO, aP, h, aQ, Q, aR, R, aS int32
	var aT, C, aU, i, aV, S, aW, T, aX, D, aY, o, aZ, a0, a1, U int32
	var a2, a3, V, p, W, a4, a5, a6, X, a7, q, r, s, a8, a9, ba int32
	var bb, bc, bd, E, be, bf, bg, Y, bh, F, bi, Z, bj, aa, t, u int32
	var bk, bl, ab, bm, j, bn, bo, G, bp, bq, br, ac, bs, H, I, J int32
	var bt, bu, bv, bw, bx, by, v, bz, bA, bB int32
	w = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = l0
	x = l1
	K = w
	y = w
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	l = w
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	d = K
j:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(l == L) != 0 {
		goto k
	}
	F = f
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	t = F
	u = y
n:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	j = t
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	G = u
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
	ac = j
t:
	bs = m.G1
	if bs == 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = ai
	x = al
	K = aj
	y = ak
	goto f
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = J
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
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
	l = as
	goto h
i:
	au = m.G0
	z = au - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	d = z
	goto j
k:
	A = 0
	aw = m.G1
	if aw == 2 {
		goto v
	}
	c = f
	N = A
	O = A
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	g = A
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	n = N
	e = O
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	h = n
C:
	aQ = m.G1
	if h != 0 {
		goto D
	}
	Q = 1
E:
	if Q != 0 {
		goto F
	}
	i = h
G:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	D = c
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	o = D
K:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	U = o
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
	V = U
O:
	p = V
	W = i
P:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	X = p
R:
	a7 = m.G1
	if a7 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = m.G1
	if bh == 1 {
		H = f
		I = y
		J = 0
		goto b
	}
	F = Y
	goto l
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = aB
	N = aD
	O = aC
	goto w
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	Y = 0
	goto c
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g = aK
	goto y
z:
	aM = m.G0
	P = aM - 16
	m.G0 = P
	n = base.B2i32(c == 0)
	e = P
	goto A
B:
	if n != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if aO&31 == 5 {
		p = c
		W = n
		goto P
	}
d:
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	h = aP
	goto C
D:
	Q = aQ
	goto E
F:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(g == R) != 0 {
		goto T
	}
	C = h
U:
	aU = m.G1
	if aU == 0 {
		goto V
	}
W:
	i = C
	goto G
T:
	m.StepsLeft = b - 1
	aS = Fn9884(m, 25246150, 7)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		q = c
		r = h
		s = 0
		goto a
	}
	C = aS
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[40])) = C
	goto W
H:
	S = 0
	m.StepsLeft = b - 1
	aW = Fn10953(m, c, i, S, S, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aX = m.G1
	if aX == T {
		q = c
		r = i
		s = T
		goto a
	}
	D = aW
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	o = e + 12
	goto K
L:
	m.StepsLeft = b - 1
	a0 = Fn9506(m, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		q = o
		r = i
		s = 2
		goto a
	}
	U = a0
	goto M
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = a3
	goto O
Q:
	m.StepsLeft = b - 1
	a5 = Fn5337(m, p)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = p
		r = W
		s = 3
		goto a
	}
	X = a5
	goto R
S:
	m.G0 = e + 16
	Y = X
	goto c
m:
	Z = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = F
	bj = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	t = bj
	u = aa
	goto n
o:
	m.StepsLeft = b - 1
	bl = Fn5538(m, u, t, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bm = m.G1
	if bm == ab {
		H = t
		I = u
		J = ab
		goto b
	}
	j = bl
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bo
	goto r
s:
	m.StepsLeft = b - 1
	bq = Fn6261(m, j, G, x)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		H = j
		I = G
		J = 2
		goto b
	}
	ac = bq
	goto t
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return ac
}
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, _consts[50]))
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
	bn = Fn6293(m, g)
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
	bu = Fn5195(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	A = bu
	B = base.B2i32(bv != 0)
	goto N
O:
	m.StepsLeft = b - 1
	bx = Fn10963(m, c, A, f, w, B)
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
	bB = Fn6294(m, o, w, C)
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
	Fn6193(m)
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
	bT = *(*int32)(unsafe.Add(a, _consts[51]))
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
	bW = Fn9884(m, 25266018, 8)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = Y
	goto ab
u:
	b0 = m.G0
	aA = 16
	aa = b0 - aA
	m.G0 = aa
	m.StepsLeft = b - 1
	aB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
	b1 = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	b2 = Fn10718(m, b1)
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
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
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
	ct = Fn10959(m, al, ac, ad, ae, af, K, aj)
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
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[50]))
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
	ay = Fn6409(m, f, l, g)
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
	aC = *(*int32)(unsafe.Add(a, _consts[52]))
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
	aF = Fn9884(m, 25197861, 9)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = t
	goto B
q:
	aJ = m.G0
	T = 16
	v = aJ - T
	m.G0 = v
	m.StepsLeft = b - 1
	U = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	aK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aL = Fn10718(m, aK)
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
	D = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bc = Fn10959(m, G, x, y, z, A, p, E)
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
func Fn6331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, f, au, av, aw, ax, ay, g, k, w, N int32
	var O, az, aA, aB, aC, aD, aE, aF, l, aG, aH, n, h, i, aI, P int32
	var x, aJ, aK, aL, aM, aN, y, aO, aP, aQ, c, o, Q, aR, aS, aT int32
	var aU, aV, aW, aX, z, aY, aZ, R, e, S, a0, a1, a2, p, a3, T int32
	var U, a4, V, a5, q, a6, a7, a8, A, a9, W, ba, bb, X, Y, bc int32
	var bd, be, bf, bg, bh, B, bi, bj, bk, bl, bm, Z, aa, C, r, s int32
	var bn, bo, t, bp, bq, ab, br, D, bs, bt, bu, u, bv, E, bw, bx int32
	var by, bz, bA, ac, bB, bC, d, ad, bD, bE, bF, bG, bH, bI, bJ, ae int32
	var bK, af, bL, ag, F, bM, G, bN, bO, ah, bP, ai, aj, bQ, bR, ak int32
	var al, bS, bT, bU, bV, bW, bX, bY, am, bZ, b0, b1, an, b2, ao, H int32
	var b3, I, J, K, L, b4, b5, b6, b7, b8, b9, j, ca, cb, cc int32
	v = 0
	ap = m.G1
	if ap == 2 {
		goto i
	}
	g = l0
	k = l1
	w = l2
	N = v
	O = v
j:
	az = m.G1
	if az == 2 {
		goto k
	}
	l = v
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	h = N
	i = O
n:
	aI = m.G1
	P = 0
	if base.B2i32(aI == P)|base.B2i32(l == P) != 0 {
		goto o
	}
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	C = g
	r = k
	s = i
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	t = C
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	D = t
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	u = D
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	ao = u
z:
	H = ao
d:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = au
	k = ay
	w = av
	N = aw
	O = ax
	goto j
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = L
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	m.StepsLeft = b
	return
k:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto l
m:
	aH = m.G0
	n = aH - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	h = n
	i = n + 12
	goto n
o:
	x = 0
	aJ = m.G1
	if aJ == 2 {
		goto C
	}
	c = g
	o = k
	Q = x
D:
	aR = m.G1
	if aR == 2 {
		goto E
	}
	z = x
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	e = Q
	S = x
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	p = c
J:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(z == T) != 0 {
		goto K
	}
L:
	V = p
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	q = V
b:
	a6 = m.G1
	if a6 == 0 {
		goto O
	}
	A = q
P:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
e:
	bl = m.G1
	if bl == 1 {
		I = g
		J = k
		K = i
		L = 0
		goto a
	}
	goto p
C:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = aO
	o = aP
	Q = aQ
	goto D
f:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	goto e
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	goto F
G:
	aZ = m.G0
	R = aZ - 32
	m.G0 = R
	e = R
	S = base.B2i32(c != 2)
	goto H
I:
	if S == 0 {
		goto T
	}
	if c == 0 {
		q = c
		goto b
	}
	if c&3 != 0 {
		q = c
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 5 {
		q = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b - 1
	a2 = Fn9871(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a2
	p = e + 16
	goto J
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	V = c
	goto M
K:
	U = 0
	m.StepsLeft = b - 1
	Fn5000(m, 25370304, U, p)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		X = p
		Y = U
		goto f
	}
	goto L
N:
	m.G0 = e + 32
	goto e
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a8 = Fn9871(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	A = a7
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4979(m, A, 25250262, e)
	a = m.M
	b = m.StepsLeft
	W = 1
	ba = m.G1
	if ba == W {
		X = A
		Y = W
		goto f
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = 2
	C = aa
	r = Z
	s = base.B2i32(Z == aa)
	goto r
s:
	if s != 0 {
		H = C
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, _consts[53]))
	t = bo
	goto t
u:
	m.StepsLeft = b - 1
	bq = Fn9556(m, r, t)
	a = m.M
	b = m.StepsLeft
	ab = 1
	br = m.G1
	if br == ab {
		I = t
		J = r
		K = s
		L = ab
		goto a
	}
	D = bq
	goto v
w:
	if D == 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
		u = bu
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, _consts[53]))
	H = bt
	goto d
y:
	E = 0
	bw = m.G1
	if bw == 2 {
		goto U
	}
	d = u
	ad = E
V:
	bD = m.G1
	if bD == 2 {
		goto W
	}
	ae = E
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	ag = E
	F = ad
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
ab:
	bP = m.G1
	ai = 0
	if base.B2i32(bP == ai)|base.B2i32(ae == ai) != 0 {
		goto ac
	}
	ak = d
ad:
	al = ak
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = m.G1
	if b2 == 1 {
		I = u
		J = r
		K = s
		L = 2
		goto a
	}
	ao = an
	goto z
U:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	bC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = bB
	ad = bC
	goto V
ag:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = F
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	an = 0
	goto g
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ae = bJ
	goto X
Y:
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	bL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = base.B2i32(af != bL)
	F = af
	goto Z
aa:
	if ag != 0 {
		goto h
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G&31 != 26 {
		goto c
	}
	if G&127002 != 53274 {
		ah = G
		goto ah
	}
c:
	bN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bN&67633150 != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = bO
ah:
	if ah&2048 != 0 {
		al = d
		goto ae
	}
h:
	goto ab
ac:
	aj = 1
	m.StepsLeft = b - 1
	bQ = Fn9419(m, F, d, aj)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == aj {
		goto ag
	}
	ak = bQ
	goto ad
af:
	an = al
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	m.G0 = h + 16
	goto B
}
func Fn6414(m *base.Module, l0 int32) int32 {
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
	aC = Fn6293(m, f)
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
	m.StepsLeft = b - 1
	S = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	aJ = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn10743(m, aJ)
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
	m.StepsLeft = b - 1
	W = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = W
	aN = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	aO = Fn10718(m, aN)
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
	G = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bf = Fn10959(m, J, A, B, C, D, n, H)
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
	bu = Fn6412(m, o)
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
	bN = *(*int32)(unsafe.Add(a, _consts[54]))
	N = bN
	goto Q
R:
	ak = 0
	m.StepsLeft = b - 1
	Fn4979(m, N, 25292253, ak)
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
func Fn6526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, G, H, I, J, e, K, L, N, O, P, Q, c, w, x int32
	var y, z, A, R, S, T, U, V, W, X, h, Y, B, Z, aa, ab int32
	var i, j, k, p, q, ac, C, ad, ae, g, af, ag, l, n, ah, ai int32
	var D, aj, r, ak, al, o, am, an, ao, E, ap, s, t, u, v, aq int32
	var ar, as, at, au, av, f, aw, ax, ay int32
	d = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	c = l0
	w = d
	x = d
	y = d
	z = d
	A = d
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	h = d
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	i = w
	j = x
	k = y
	p = z
	q = A
g:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(h == C) != 0 {
		goto h
	}
	g = j
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	l = c
	n = i
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	r = n
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = l
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
	E = o
q:
	ap = m.G1
	if ap == 0 {
		goto r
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
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = K
	w = Q
	x = L
	y = N
	z = O
	A = P
	goto c
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 24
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
	B = c + 4
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	i = B
	j = ab
	k = c + 8
	p = Z
	q = aa
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn6521(m, j, p, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		s = c
		t = i
		u = j
		v = 0
		goto a
	}
	g = ad
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	l = c + 16
	n = ag
	goto k
l:
	m.StepsLeft = b - 1
	ai = Fn6522(m, g, n)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		s = l
		t = n
		u = g
		v = D
		goto a
	}
	r = ai
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(r)
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	o = al
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn10971(m, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		s = o
		t = r
		u = g
		v = 2
		goto a
	}
	E = an
	goto q
r:
	m.StepsLeft = b
	return E
}
func Fn6556(m *base.Module, l0 int32) int32 {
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
	bj = Fn12401(m, C, F, ac, o)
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
	*(*int32)(unsafe.Add(a, _consts[43])) = ad
	ae = -1
	goto J
K:
	ad = 8
	goto L
m:
	t = 28744564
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
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	w = bQ
	x = an ^ h - an
	goto R
S:
	K = 1
	m.StepsLeft = b - 1
	bS = Fn4117(m, w, K, K)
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
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	z = co
	goto af
ag:
	P = 1
	m.StepsLeft = b - 1
	cq = Fn4117(m, z, P, P)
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
func Fn6562(m *base.Module, l0 int32) int32 {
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
	bj = Fn12407(m, C, F, ac, o)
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
	*(*int32)(unsafe.Add(a, _consts[43])) = ad
	ae = -1
	goto J
K:
	ad = 8
	goto L
m:
	t = 28744564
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
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	w = bQ
	x = an ^ h - an
	goto R
S:
	K = 1
	m.StepsLeft = b - 1
	bS = Fn4117(m, w, K, K)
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
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	z = co
	goto af
ag:
	P = 1
	m.StepsLeft = b - 1
	cq = Fn4117(m, z, P, P)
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
func Fn6583(m *base.Module, l0 int32) int32 {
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
	if A == 27749872 {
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
	Fn5019(m, g, 27749872)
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
	Fn5020(m, i, 25218719)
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
	if u == 27749872 {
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
	Fn5019(m, J, 27749872)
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
	Fn5020(m, k, 25218719)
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
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, i, ab, ac, ad, ae, f, j, x, y, af int32
	var ag, ah, ai, aj, ak, al, q, am, an, z, r, A, g, c, s, B int32
	var ao, C, k, h, ap, D, E, aq, F, G, ar, as, at, au, av, H int32
	var aw, ax, l, I, ay, az, aA, aB, aC, aD, aE, J, aF, aG, n, aH int32
	var K, t, aI, aJ, d, aK, L, aL, N, aM, aN, aO, aP, aQ, aR, O int32
	var aS, aT, aU, P, aV, Q, R, u, aW, v, o, aX, aY, w, aZ, S int32
	var a0, a1, T, U, V, a2, a3, a4, a5, a6, a7, p, a8, a9, ba int32
	e = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	f = l0
	j = l1
	x = e
	y = e
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	q = e
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	g = x
	c = y
	s = e
	B = e
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	k = f
	h = g
k:
	ap = m.G1
	if ap|k == 0 {
		goto l
	}
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(q == F) != 0 {
		goto m
	}
	Q = h
n:
	R = k
	u = Q
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	v = R
	o = u
a:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	w = v
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	a1 = m.G1
	if a1 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = ab
	j = ac
	x = ad
	y = ae
	goto e
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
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
	q = al
	goto g
h:
	an = m.G0
	z = an - 16
	m.G0 = z
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = r + 4
	g = r
	c = z
	s = A
	B = base.B2i32(uint32(A) < uint32(r))
	goto i
j:
	if B != 0 {
		v = f
		o = g
		goto a
	}
	if uint32(j) < uint32(s) {
		v = f
		o = g
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+g)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = base.B2i32(1073741823 < uint32(C))
	h = C
	goto k
l:
	D = 1
	E = h << (uint(D) % 32)
	R = E
	u = E | D
	goto o
m:
	G = 0
	ar = m.G1
	if ar == 2 {
		goto v
	}
	l = h
	I = G
w:
	ay = m.G1
	if ay == 2 {
		goto x
	}
	J = G
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	n = I
A:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(J == K) != 0 {
		goto B
	}
	d = n
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		T = k
		U = h
		V = 0
		goto b
	}
	Q = P
	goto n
v:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = aw
	I = ax
	goto w
E:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = n
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	P = 0
	goto c
x:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = aE
	goto y
z:
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	n = aG
	goto A
B:
	t = 1
	m.StepsLeft = b - 1
	aI = Fn4117(m, n, t, t)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == t {
		goto E
	}
	d = aI
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L&16384 != 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = l
	N = 1
G:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = N
	P = d
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = L&-16744449 | 32768
	N = l
	goto G
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	w = aY
	goto r
s:
	m.StepsLeft = b - 1
	Fn4979(m, w, 25357799, c)
	a = m.M
	b = m.StepsLeft
	S = 1
	a0 = m.G1
	if a0 == S {
		T = w
		U = o
		V = S
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ab, ac, ad, ae, af, j, ag, ah, ai, aj, f, k, C, D, ak int32
	var al, am, an, ao, ap, aq, r, ar, as, E, s, F, g, d, t, G int32
	var at, H, l, h, au, I, J, av, K, u, aw, ax, ay, az, aA, v int32
	var aB, aC, aD, i, L, N, aE, aF, aG, aH, aI, aJ, aK, O, aL, P int32
	var aM, n, o, aN, Q, w, aO, aP, c, aQ, x, R, aR, S, T, aS int32
	var aT, aU, aV, aW, aX, y, aY, aZ, a0, U, a1, V, W, z, a2, A int32
	var p, a3, a4, B, a5, X, a6, a7, Y, Z, aa, a8, a9, ba, bb, bc int32
	var bd, q, be, bf, bg int32
	e = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	f = l0
	k = l1
	C = e
	D = e
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	r = e
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	g = C
	d = D
	t = e
	G = e
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	l = f
	h = g
k:
	au = m.G1
	if au|l == 0 {
		goto l
	}
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(r == K) != 0 {
		goto m
	}
	V = h
n:
	W = l
	z = V
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	A = W
	p = z
a:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	B = A
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = ag
	k = ah
	C = ai
	D = aj
	goto e
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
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
	r = aq
	goto g
h:
	as = m.G0
	E = as - 16
	m.G0 = E
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = s + 4
	g = s
	d = E
	t = F
	G = base.B2i32(uint32(F) < uint32(s))
	goto i
j:
	if G != 0 {
		A = f
		p = g
		goto a
	}
	if uint32(k) < uint32(t) {
		A = f
		p = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f+g)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	l = base.B2i32(H+1073741824 < 0)
	h = H
	goto k
l:
	I = 1
	J = h << (uint(I) % 32)
	W = J
	z = J | I
	goto o
m:
	u = 0
	aw = m.G1
	if aw == 2 {
		goto v
	}
	i = h
	L = u
	N = u
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	O = u
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	n = L
	o = N
A:
	aN = m.G1
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(O == Q) != 0 {
		goto B
	}
	c = n
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		Y = l
		Z = h
		aa = 0
		goto b
	}
	V = U
	goto n
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = aB
	L = aC
	N = aD
	goto w
E:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	U = 0
	goto c
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto y
z:
	P = i >> 31
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	n = aM
	o = P ^ i - P
	goto A
B:
	w = 1
	m.StepsLeft = b - 1
	aO = Fn4117(m, n, w, w)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == w {
		goto E
	}
	c = aO
	goto C
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&16384 != 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	S = x
	T = 1
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	if i < 0 {
		goto H
	}
I:
	U = c
	goto c
F:
	R = x&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	T = o
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -8193
	goto I
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	B = a4
	goto r
s:
	m.StepsLeft = b - 1
	Fn4979(m, B, 25357799, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Y = B
		Z = p
		aa = X
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, r, i, C, D int32
	var E, aj, ak, al, am, an, ao, ap, s, aq, ar, F, t, G, h, e int32
	var j, H, as, at, k, au, I, av, aw, u, ax, ay, l, az, aA, aB int32
	var aC, aD, n, aE, aF, aG, J, K, L, aH, aI, aJ, aK, aL, aM, aN int32
	var v, aO, aP, w, N, aQ, o, p, x, aR, O, aS, aT, c, aU, y int32
	var aV, aW, aX, P, aY, aZ, Q, R, S, a0, a1, a2, a3, a4, a5, q int32
	var a6, a7, a8, T, U, a9, V, ba, W, X, bb, bc, bd, be, bf, bg int32
	var f, bh, bi, bj int32
	var bk, z, A, bl, B, Y float64
	var bm float32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	r = l0
	i = l2
	C = g
	D = g
	E = g
	z = float64(0)
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	s = g
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	h = C
	e = D
	j = E
	H = g
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	k = r
l:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(s == I) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	u = k
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	A = z
r:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	V = h
t:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*float64)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = ae
	i = ai
	C = af
	D = ag
	E = ah
	z = bk
	goto f
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = X
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(f)+20)) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 28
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
	s = ap
	goto h
i:
	ar = m.G0
	F = ar - 16
	m.G0 = F
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	G = t + 4
	h = t
	e = F
	j = G
	H = base.B2i32(uint32(G) < uint32(t))
	goto j
k:
	if base.B2i32(H == 0)&base.B2i32(uint32(j) <= uint32(l1)) != 0 {
		u = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	k = at
	goto l
m:
	m.StepsLeft = b - 1
	Fn4979(m, k, 25357799, e)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		W = k
		Y = z
		X = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bm = *(*float32)(unsafe.Add(a, uint32(u+h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	A = base.F64_promote_f32(bm)
	goto r
s:
	l = 0
	az = m.G1
	if az == 2 {
		goto v
	}
	B = A
	J = l
	K = l
	L = l
w:
	aH = m.G1
	if aH == 2 {
		goto x
	}
	v = l
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	o = J
	p = K
	x = L
A:
	aR = m.G1
	O = 0
	if base.B2i32(aR == O)|base.B2i32(v == O) != 0 {
		goto B
	}
	c = o
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	y = p
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
G:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(v == 1) != 0 {
		goto H
	}
a:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	a9 = m.G1
	if a9 == U {
		W = u
		Y = A
		X = U
		goto b
	}
	V = T
	goto t
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	bl = *(*float64)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = bl
	J = aG
	K = aE
	L = aF
	goto w
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = S
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	v = aN
	goto y
z:
	aP = m.G0
	w = aP - 16
	m.G0 = w
	m.StepsLeft = b - 1
	N = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	aQ = *(*int32)(unsafe.Add(a, _consts[55]))
	o = N
	p = aQ
	x = w
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn5541(m, o, p, 4, 20)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Q = o
		R = p
		S = 0
		goto d
	}
	c = aS
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = B
	y = base.B2i32(c == 0)
	goto E
F:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aW&8 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn10498(m, c)
	a = m.M
	b = m.StepsLeft
	P = 1
	aY = m.G1
	if aY == P {
		Q = c
		R = y
		S = P
		goto d
	}
	goto a
I:
	m.G0 = x + 16
	T = c
	goto c
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return V
}
func Fn6738(m *base.Module, l0 int32, l1 int32) int32 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	be = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bc
	A = be
	B = bd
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
	bn = Fn5715(m, 16)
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
	bs = Fn5554(m, F, o)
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
	Fn9928(m, N, P, O)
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
func Fn6833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, ak, n, al, am, an, ao, h, L, N, O, ap int32
	var aq, ar, as, at, au, av, P, aw, ax, Q, u, ay, az, aA, v, R int32
	var aB, w, i, S, x, aC, aD, y, j, aE, T, o, aF, aG, z, A int32
	var aH, U, f, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, k, p, B, l, V, W, X, Y, Z, aW, aX, aY, aZ, a0 int32
	var a1, a2, q, a3, a4, C, aa, a5, D, a6, ab, E, F, r, G, H int32
	var a7, ac, ad, a8, a9, e, ba, bb, s, bc, bd, ae, be, bf, bg, bh int32
	var bi, bj, bk, I, J, K, bl, bm, bn, bo, bp, bq, d, br, bs, bt int32
	var bu, af, bv, bw, bx, by, bz, bA, bB, t, bC, bD, bE int32
	g = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	h = l0
	L = g
	N = g
	O = g
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	P = g
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	w = L
	i = N
	S = O
	x = g
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	z = w
	A = S
m:
	aH = m.G1
	U = 0
	if base.B2i32(aH == U)|base.B2i32(P == U) != 0 {
		goto n
	}
o:
	af = A
p:
	bv = m.G1
	if bv == 0 {
		goto q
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
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	h = al
	L = am
	N = ao
	O = an
	goto g
r:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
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
	P = av
	goto i
j:
	ax = m.G0
	Q = ax - 16
	m.G0 = Q
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+86))))
	if ay&32 != 0 {
		goto s
	}
	v = u
t:
	R = v + 8
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	w = v
	i = Q
	S = R
	x = aB
	goto k
s:
	az = *(*int32)(unsafe.Add(a, uint32(u+108)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+4)))
	v = aA
	goto t
l:
	if x == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w+24)))
	y = aD
	j = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == l1 {
		goto w
	}
	T = j + 1
	if x != T {
		y = y + 4
		j = T
		goto v
	}
	o = -1
d:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF - -64)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	z = aG
	A = o
	goto m
u:
	o = -1
	goto d
w:
	if 0 <= j {
		af = j
		goto p
	}
	o = j
	goto d
n:
	f = 0
	aI = m.G1
	if aI == 2 {
		goto x
	}
	k = h
	p = z
	B = 25296050
	l = i
	V = f
	W = f
	X = f
	Y = f
	Z = f
y:
	aW = m.G1
	if aW == 2 {
		goto z
	}
	q = f
A:
	a3 = m.G1
	if a3 == 0 {
		goto B
	}
	E = V
	F = W
	r = X
	G = Y
	H = Z
C:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(q == ac) != 0 {
		goto D
	}
	e = l
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	s = p
G:
	bc = m.G1
	if bc == 0 {
		goto H
	}
I:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(q == 1) != 0 {
		goto J
	}
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
L:
	bh = m.G1
	if bh == 0 {
		goto b
	}
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
b:
	bk = m.G1
	if bk == 0 {
		goto O
	}
e:
	bu = m.G1
	if bu == 1 {
		goto r
	}
	goto o
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aN
	p = aV
	B = aO
	l = aP
	V = aQ
	W = aR
	X = aS
	Y = aT
	Z = aU
	goto y
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = K
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 36
	goto e
z:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto A
B:
	a4 = m.G0
	C = a4 - 16
	m.G0 = C
	aa = k + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	a6 = Fn7048(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	if D != 6 {
		goto P
	}
	ab = 0
Q:
	E = D
	F = C
	r = aa
	G = ab
	H = a6
	goto C
P:
	ab = D
	goto Q
D:
	ad = 0
	m.StepsLeft = b - 1
	a8 = Fn4978(m, G, H, p, -1, ad, B, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = p
		J = l
		K = ad
		goto c
	}
	e = a8
	goto E
F:
	switch E {
	case 0:
		goto M
	default:
		goto b
	case 2:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = e
	s = base.B2i32(e == 0)
	goto G
H:
	if s != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5546(m, k, e)
	a = m.M
	b = m.StepsLeft
	ae = 1
	be = m.G1
	if be == ae {
		I = s
		J = e
		K = ae
		goto c
	}
	goto a
K:
	m.StepsLeft = b - 1
	Fn5208(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		I = s
		J = e
		K = 2
		goto c
	}
	goto L
N:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 6
	goto b
O:
	m.G0 = F + 16
	goto e
q:
	m.G0 = i + 16
	m.StepsLeft = b
	return af
}
func Fn7002(m *base.Module, l0 int32, l1 int32) {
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
	ac = Fn5715(m, 24)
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
	Fn5740(m, c, 24)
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
	Fn5546(m, e, d)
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
func Fn7041(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Q, R, S, T, U, r, V, W, X, d, B, s, Y, Z, aa int32
	var ab, ac, ad, ae, e, af, ag, i, ah, C, t, ai, aj, ak, al, am int32
	var f, an, ao, ap, aq, ar, u, v, j, D, E, as, at, au, av, aw int32
	var ax, ay, F, az, aA, w, G, aB, aC, aD, x, y, aE, H, aF, aG int32
	var I, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ, J, aR, c, aS int32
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
	c = i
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
	k = base.B2i32(c == 0)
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
	e = ae
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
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
	j = 27756084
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
	c = J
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
	m.StepsLeft = b - 1
	G = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(G+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	x = aD
	y = w
	goto F
G:
	m.StepsLeft = b - 1
	aF = Fn5553(m, x, u, v, j)
	a = m.M
	b = m.StepsLeft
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
	K = c + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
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
	m.StepsLeft = b - 1
	Fn5546(m, c, d)
	a = m.M
	b = m.StepsLeft
	N = 1
	aX = m.G1
	if aX == N {
		l = d
		n = c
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
	if c&3 != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a0&8 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn10498(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		l = k
		n = c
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
	z = c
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
		n = c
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
	m.StepsLeft = b - 1
	Fn8255(m, z)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto S
	}
	goto R
z:
	m.StepsLeft = b
	return c
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		ah = *(*int32)(unsafe.Add(a, _consts[56]))
		f = 0
		p = j + 12
		q = ah
		goto i
	}
	g = 0
	goto a
j:
	m.StepsLeft = b - 1
	aj = Fn9322(m, q, i, p)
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
func Fn7259(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = Fn7586(m, P)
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
	aI = Fn7586(m, j)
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
	m.StepsLeft = b - 1
	ak = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	bs = *(*int32)(unsafe.Add(a, _consts[55]))
	v = ak
	w = bs
	T = S
	goto L
M:
	m.StepsLeft = b - 1
	bu = Fn5541(m, v, w, 4, 20)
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
	Fn10498(m, f)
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
	aM = Fn12506(m, base.F64_abs(base.F64_div(d, c)))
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
	aK = Fn12506(m, d)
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
	aN = *(*float64)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[57])))
	L = aN
	goto h
Y:
	if l != 2146435072 {
		goto ah
	}
	aL = *(*float64)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[58])))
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
	m.StepsLeft = b - 1
	aw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aw
	b6 = *(*int32)(unsafe.Add(a, _consts[55]))
	D = aw
	E = b6
	Z = Y
	goto an
ao:
	m.StepsLeft = b - 1
	b8 = Fn5541(m, D, E, 4, 20)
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
	Fn10498(m, g)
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
func Fn7470(m *base.Module, l0 int32) int32 {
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
	Z = float64(0)
	ag = I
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
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(s)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aY
	J = a0
	Z = cU
	ag = aZ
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
	cV = *(*float64)(unsafe.Add(a, uint32(K)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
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
	Fn5041(m, c, 25187664)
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
	cX = Fn4176(m, c)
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
	cY = Fn7584(m, c)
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
	Fn5041(m, c, 25187664)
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
	bI = Fn7561(m, c, aq, 25187664, 3505)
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
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	bW = *(*int32)(unsafe.Add(a, _consts[55]))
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
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	cm = Fn5539(m, B, y, z, ax, A, T)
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
	Fn5540(m, d)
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
	Fn10498(m, e)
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
func Fn7471(m *base.Module, l0 int32) int32 {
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
	Z = float64(0)
	ag = I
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
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(s)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aY
	J = a0
	Z = cU
	ag = aZ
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
	cV = *(*float64)(unsafe.Add(a, uint32(K)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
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
	Fn5041(m, c, 25187664)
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
	cX = Fn4176(m, c)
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
	cY = Fn7584(m, c)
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
	Fn5041(m, c, 25187664)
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
	bI = Fn7561(m, c, aq, 25187664, 3505)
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
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	bW = *(*int32)(unsafe.Add(a, _consts[55]))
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
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	cm = Fn5539(m, B, y, z, ax, A, T)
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
	Fn5540(m, d)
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
	Fn10498(m, e)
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
func Fn7550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.StepsLeft = b - 1
	Q = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aG = Fn10718(m, aF)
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
	m.StepsLeft = b - 1
	B = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	V = B + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	a2 = Fn10719(m, a1)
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
	a6 = Fn10960(m, w, 3281, x, y, z)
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
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	o = bl
	goto t
u:
	m.StepsLeft = b - 1
	Fn4979(m, o, 25192511, 0)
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
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	I = bG
	J = H
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, I, 25385297, J)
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
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = Fn10787(m, o, x, y, z, 10, N)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(a5) <= uint32(j) {
		f = q
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[62]))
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
	if ba&1 == 0 {
		goto H
	}
	V = U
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
	a3 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[60])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bb
	goto I
q:
	m.StepsLeft = c - 1
	Fn5045(m, k, t, I, b)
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
func Fn7583(m *base.Module, l0 int32) int32 {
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
	ab = Fn7581(m, g, A)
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
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	j = ag
	goto m
n:
	m.StepsLeft = b - 1
	ai = Fn7537(m, c, j)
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
	am = Fn7561(m, c, 4, 25187664, 3505)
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
	w = 25187664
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
	Fn5042(m, v, w, 25176474)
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
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	R = Fn7305(m, h, 20, 40, 4)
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
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, v, w, x, y, z, d, A, B, C, D, E, F, g, h, k int32
	var i, f, n, G, H, I, J, K, L, N, o, O, P, j, Q, p int32
	var R, S, b, T, q, r, s, t, U, V, W, X, Y, Z, aa, ab int32
	var e, ac, ad, ae int32
	var u, af, ag int64
	l = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	g = l0
	h = l1
	k = l2
	i = l3
	f = l4
	n = l
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	o = l
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	j = n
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
	g = A
	h = B
	k = C
	i = D
	f = E
	n = F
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
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 24
	m.StepsLeft = c
	return 0
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	o = N
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = P
	goto f
g:
	m.StepsLeft = c - 1
	R = Fn7305(m, j, 107, 40, 4)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	b = R
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 27392
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	if i != 0 {
		goto k
	}
	q = -1
l:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = k
	if h != 0 {
		goto m
	}
	r = -1
n:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	s = g + 208
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = c
	return b
k:
	q = i
	goto l
m:
	r = h
	goto n
}
func Fn7843(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aC = Fn5715(m, 48)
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
	aF = Fn5715(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 27863056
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
	aU = Fn9322(m, k, j, 0)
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
	aZ = Fn9325(m, o, j, 0)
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
	Fn7713(m, A, t, 25267344)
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
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8081(m *base.Module, l0 int32) int32 {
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
	if n == 27854944 {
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
	Fn5019(m, h, 27854944)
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
	ad = Fn9892(m, o)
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
	Fn5020(m, c, 25281876)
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
func Fn8121(m *base.Module, l0 int32) {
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
	Fn5616(m, c)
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
	Fn5616(m, i)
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
	Fn5616(m, j)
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
	Fn5616(m, k)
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
	Fn5616(m, q)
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
func Fn8131(m *base.Module, l0 int32) int32 {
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
	aA = Fn8128(m, v, K)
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
	e = 27855148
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
	Fn5019(m, q, e)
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
	Fn5020(m, c, A)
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
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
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
	*(*int32)(unsafe.Add(a, _consts[43])) = bj
	goto S
t:
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	bn = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+144)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bo
}
func Fn8164(m *base.Module, l0 int32) {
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
	if aC == 0 {
		goto j
	}
	c = F
	H = r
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
	aD = m.G0
	s = aD - 16
	m.G0 = s
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	aE = *(*int32)(unsafe.Add(a, uint32(G+12)))
	c = s
	H = base.B2i32(aE == 0)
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
	aX = Fn4138(m, e)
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
	g = 25182917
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
	bs = Fn12614(m, g)
	a = m.M
	b = m.StepsLeft
	u = bs
	goto R
S:
	m.StepsLeft = b - 1
	bu = Fn9442(m, g, u)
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
	bI = *(*int32)(unsafe.Add(a, _consts[63]))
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
	b0 = Fn7551(m, o, x, y, ac)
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
	Fn5174(m, A, 6, 10)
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
	cX = Fn5164(m, q)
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
	Fn12481(m, D)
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
func Fn8472(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = Fn7346(m, e)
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
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	aC = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	v = aB
	w = aC
	goto G
H:
	m.StepsLeft = b - 1
	aE = Fn9412(m, v, k, u, w)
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
	aW = Fn8442(m, n, c, c)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[64]))
	o = aZ
	goto u
v:
	m.StepsLeft = b - 1
	Fn4979(m, o, 25237503, 0)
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
func Fn8570(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[30]))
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
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	aZ = Fn5539(m, p, l, n, S, o, C)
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
	Fn5540(m, e)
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
	Fn5546(m, c, d)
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
	Fn10498(m, c)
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
func Fn8657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	I = Fn12633(m, al, H)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	J = c + 12
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	K = Fn12633(m, am, H)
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
	v = Fn12633(m, ac, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	w = l0 + 48
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	x = Fn12633(m, ad, u)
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
	Fn12630(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m.StepsLeft = b - 1
	Fn12630(m, af)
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
	r = Fn12627(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = r
	m.StepsLeft = b - 1
	s = Fn12627(m, q)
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
	Fn12630(m, an)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn12630(m, ao)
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
	E = Fn12627(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = E
	m.StepsLeft = b - 1
	F = Fn12627(m, D)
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
	Fn5527(m)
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
func Fn8687(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, q, ac, ad, ae, b, B, C, af, ag, ah int32
	var ai, aj, ak, al, r, am, D, d, e, an, ao, E, ap, F, s, aq int32
	var t, ar, u, G, as, at, i, j, k, au, H, av, aw, ax, ay, az int32
	var v, aA, aB, aC, l, w, n, aD, aE, aF, aG, aH, aI, aJ, x, aK int32
	var I, aL, aM, o, aN, J, aO, aP, K, L, aQ, aR, aS, aT, aU, aV int32
	var y, aW, aX, aY, N, aZ, O, g, f, h, a0, P, Q, R, a1, a2 int32
	var z, a3, S, a4, a5, T, U, V, W, a6, a7, a8, a9, ba, bb, A int32
	var bc, bd, be int32
	p = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	b = l0
	B = p
	C = p
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	r = p
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	d = B
	e = C
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	i = b
	j = d
	k = e
l:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(r == H) != 0 {
		goto m
	}
	O = j
n:
	g = i
	f = O
	h = k
a:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	P = g
	Q = f
	R = h
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	z = P
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(r == 1) != 0 {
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
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = ac
	B = ae
	C = ad
	goto f
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = W
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = al
	goto h
i:
	D = 2
	d = D
	e = base.B2i32(b == D)
	goto j
k:
	if e != 0 {
		g = b
		f = d
		h = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ao == 0 {
		P = b
		Q = d
		R = e
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E <= 0 {
		g = b
		f = d
		h = e
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ap&32 == 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+44)))
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == -1 {
		g = b
		f = d
		h = t
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+48)))
	u = t
	G = ar
w:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	at = *(*int32)(unsafe.Add(a, uint32(b+12)))
	i = at
	j = as - u
	k = u
	goto l
v:
	F = b + 36
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if s == -1 {
		g = b
		f = d
		h = s
		goto a
	}
	u = s
	G = F + E<<2
	goto w
m:
	av = m.G1
	if av == 2 {
		goto x
	}
	l = i
	w = k
	n = j
y:
	aD = m.G1
	if aD == 2 {
		goto z
	}
	x = 0
A:
	aK = m.G1
	I = 0
	if base.B2i32(aK == I)|base.B2i32(x == I) != 0 {
		goto B
	}
	o = n
C:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(x == 1) != 0 {
		goto D
	}
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = m.G1
	if aZ == 1 {
		T = i
		U = j
		V = k
		W = 0
		goto b
	}
	O = N
	goto n
x:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = aA
	w = aB
	n = aC
	goto y
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = L
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	N = 0
	goto c
z:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	x = aJ
	goto A
B:
	m.StepsLeft = c - 1
	aL = Fn9529(m, l, w, n)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		K = n
		L = 0
		goto d
	}
	o = aL
	goto C
D:
	m.StepsLeft = c - 1
	Fn9509(m, o, l)
	a = m.M
	c = m.StepsLeft
	J = 1
	aO = m.G1
	if aO == J {
		K = o
		L = J
		goto d
	}
	goto E
F:
	N = o
	goto c
o:
	m.StepsLeft = c
	return f
q:
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	z = a2
	goto r
s:
	m.StepsLeft = c - 1
	Fn4979(m, z, 25299745, 0)
	a = m.M
	c = m.StepsLeft
	S = 1
	a4 = m.G1
	if a4 == S {
		T = z
		U = Q
		V = R
		W = S
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8689(m *base.Module, l0 int32) int32 {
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
	aM = Fn9529(m, j, u, k)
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
	Fn9509(m, l, j)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	x = a3
	goto r
s:
	m.StepsLeft = c - 1
	Fn4979(m, x, 25299745, 0)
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
func Fn8724(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bh = Fn9529(m, q, C, r)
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
	Fn9509(m, s, q)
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
	Fn4979(m, F, 25299745, 0)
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
func Fn8726(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bi = Fn9529(m, o, A, p)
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
	Fn9509(m, q, o)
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
	Fn4979(m, D, 25299745, 0)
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
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, y, z, A, B, C, d, D, E, F, G, H, j, k, l, e int32
	var r, I, J, K, L, N, O, P, s, Q, R, n, S, f, b, T int32
	var o, p, U, t, V, W, u, X, i, v, w, Y, x, g, Z, aa int32
	var ab, ac, ad, ae, af, h, ag, ah, ai int32
	q = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	j = l0
	k = l1
	l = l2
	e = l3
	r = q
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	s = q
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	f = j
	b = r
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	o = k
	p = l
i:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(s == t) != 0 {
		goto j
	}
	u = f
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	x = u
m:
	g = x
a:
	Z = m.G1
	if Z == 0 {
		goto n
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
	j = D
	k = E
	l = F
	e = G
	r = H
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
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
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
	s = P
	goto e
f:
	R = m.G0
	n = R - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(j+68)))
	f = S
	b = n
	goto g
h:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
		o = b + 8
		p = b + 4
		goto i
	}
	g = -217
	goto a
j:
	m.StepsLeft = c - 1
	V = Fn9322(m, f, o, p)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto o
	}
	u = V
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+8)))
	switch v {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+20)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	x = v
	goto m
p:
	g = -217
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 16
	g = 1
	goto a
q:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	g = w
	goto a
n:
	m.G0 = b + 16
	m.StepsLeft = c
	return g
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if q == 27861244 {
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
	Fn5019(m, j, 27861244)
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
	Fn5020(m, c, 25217089)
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
func Fn9032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aI, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR, F, v, W, X int32
	var Y, aS, aT, aU, aV, aW, aX, aY, G, aZ, w, Z, a0, a1, aa, ab int32
	var a2, ac, a3, h, x, H, n, ad, ae, a4, f, c, af, a5, ag, o int32
	var ah, ai, p, a6, aj, q, ak, al, r, a7, I, s, am, an, t, a8 int32
	var ao, ap, d, e, g, a9, y, J, ba, aq, ar, as, at, K, L, z int32
	var j, k, A, au, bb, av, aw, N, O, B, P, Q, bc, ax, bd, be int32
	var bf, bg, bh, R, bi, bj, bk, C, S, D, bl, bm, bn, bo, bp, bq int32
	var br, T, bs, ay, bt, bu, E, bv, az, bw, bx, aA, aB, by, bz, bA int32
	var bB, bC, bD, U, bE, bF, bG, aC, bH, V, bI, bJ, aD, bK, aE, aF int32
	var bL, aG, aH, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU int32
	i = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	F = l0
	v = l1
	W = i
	X = i
	Y = i
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	G = i
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	h = v
	x = i
	H = W
	n = X
	ad = Y
	ae = i
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	B = h
	P = n
	Q = ad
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
	aE = Q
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
	W = aR
	X = aP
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
	x = aa
	H = w
	n = a2
	ad = ab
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
		j = p
		k = o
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
		j = r
		k = q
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
		j = t
		k = s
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
		j = y
		k = J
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
	j = L
	k = z
b:
	A = j
	au = k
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
	P = O
	Q = c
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
	j = c
	k = f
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
	D = P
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
	bt = Fn9529(m, C, S, D)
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
	Fn9509(m, E, C)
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
	bJ = Fn7690(m, F, V)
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
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bt = Fn9529(m, C, S, D)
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
	Fn9509(m, E, C)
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
	bJ = Fn7690(m, F, V)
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
func Fn9041(m *base.Module, l0 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if r == 27861244 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if G != 0 {
		r = G
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, g, 27861244)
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
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	t = Fn3937(m, aP, s)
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
	Fn5009(m, 25183922, h)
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
	Fn5020(m, i, 25217089)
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
func Fn9236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, E, F, G, H, I, e, J, K, L, N, O, c, n, o, p int32
	var q, P, Q, R, S, T, U, V, r, W, X, s, t, u, Y, v int32
	var Z, w, f, j, h, aa, ab, k, l, ac, x, y, ad, ae, i, af int32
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
	f = o
	j = p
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
	ai = *(*int32)(unsafe.Add(a, _consts[66]))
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
	o = L
	p = K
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	v = Y + c&524287*20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v+s))))
	w = u
	f = v
	j = base.B2i32(uint32(u) <= uint32(Z))
	h = t
	goto f
g:
	if j != 0 {
		A = f
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
	k = h + 15
	l = ab
	goto h
i:
	y = 1
	m.StepsLeft = b - 1
	ad = Fn9237(m, f, l, 2, k, y)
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
func Fn9406(m *base.Module, l0 int32) {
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
	aJ = Fn4504(m, d)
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
	aM = *(*int32)(unsafe.Add(a, _consts[68]))
	if aM <= W {
		y = 0
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[69])))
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
	bb = Fn4504(m, c)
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
	be = Fn4511(m, D)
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
	bj = Fn5537(m, c)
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
	Fn9402(m, d, g, I, p)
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
func Fn9800(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, S, T, U, V, W, X, Y, c, Z, aa, ab, ac, ad, ae, af int32
	var k, ag, v, ah, w, ai, d, aj, ak, x, l, al, y, e, am, an int32
	var z, A, B, h, ao, C, ap, aq, i, n, ar, D, E, F, as, at int32
	var au, av, aw, o, ax, ay, az, f, p, G, aA, aB, aC, aD, aE, aF int32
	var aG, q, aH, aI, j, H, aJ, I, J, aK, aL, aM, aN, r, aO, K int32
	var aP, aQ, L, N, aR, aS, aT, aU, aV, aW, s, aX, aY, aZ, a0, a1 int32
	var g, a2, a3, t, a4, O, a5, a6, P, Q, a7, a8, a9, ba, bb, R int32
	var bc, bd, be, bf, bg int32
	u = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	c = l0
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	k = u
h:
	ag = m.G1
	if ag != 0 {
		goto i
	}
	v = base.B2i32(c == 0)
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(k == D) != 0 {
		goto m
	}
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	g = c
a:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	t = g
q:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	c = Y
	goto f
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + R
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + R
	m.StepsLeft = b
	return 0
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	k = af
	goto h
i:
	v = u
	goto j
k:
	if v != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&31 != 2 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if ai&32 == 0 {
		goto u
	}
	z = c
	A = w
v:
	if A&65536 != 0 {
		goto w
	}
	B = 96
x:
	h = *(*int32)(unsafe.Add(a, uint32(B+z)))
	ao = base.B2i32(h == 2)
	if h == 2 {
		g = ao
		goto a
	}
	C = h + 20
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if ap&1 == 0 {
		goto y
	}
	i = C
z:
	if i == 0 {
		g = i
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 2 {
		g = n
		goto a
	}
	m.StepsLeft = b
	return n
b:
	goto l
u:
	d = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&8223 != 8194 {
		g = d
		goto a
	}
	if d == 0 {
		goto B
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ak&8220 != 0 {
		goto C
	}
	y = d
D:
	e = y
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if am&32 == 0 {
		d = e
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	z = e
	A = an
	goto v
B:
	e = 0
	goto E
C:
	x = d
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(x+20)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if al&8220 != 0 {
		x = l
		goto F
	}
	y = l
	goto D
w:
	B = 104
	goto x
y:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	i = aq
	goto z
m:
	E = 2
	F = 0
	as = m.G1
	if as == E {
		goto G
	}
	f = c
	p = E
	G = F
H:
	aA = m.G1
	if aA == 2 {
		goto I
	}
	q = F
J:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto K
	}
	j = base.B2i32(f != 10)
L:
	if j != 0 {
		goto M
	}
	H = 1
N:
	if H != 0 {
		goto O
	}
P:
	aM = m.G1
	if aM == 0 {
		goto Q
	}
	r = j
R:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(q == 1) != 0 {
		goto S
	}
T:
	aQ = m.G1
	if aQ == 0 {
		goto U
	}
V:
	a0 = m.G1
	if a0 == 1 {
		P = c
		Q = 0
		goto c
	}
	goto n
G:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = ax
	p = ay
	G = az
	goto H
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	goto V
I:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	q = aG
	goto J
K:
	j = G
	goto L
M:
	H = aH
	goto N
O:
	aJ = m.G1
	I = 0
	if base.B2i32(aJ == I)|base.B2i32(q == I) != 0 {
		goto W
	}
X:
	aL = m.G1
	if aL == 0 {
		goto Y
	}
	goto P
W:
	J = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, J)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		L = j
		N = J
		goto d
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	aN = Fn5023(m, f)
	a = m.M
	b = m.StepsLeft
	r = aN
	goto R
S:
	m.StepsLeft = b - 1
	Fn5022(m, f, r, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	aP = m.G1
	if aP == K {
		L = r
		N = K
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	t = a3
	goto q
r:
	m.StepsLeft = b - 1
	Fn4979(m, t, 25185840, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a5 = m.G1
	if a5 == O {
		P = t
		Q = O
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ap, aq, ar, as, at, r, au, av, aw, d, c, H, ax, ay, az int32
	var aA, aB, aC, aD, s, aE, t, I, aF, f, aG, J, g, k, aH, K int32
	var u, aI, L, N, O, h, l, aJ, P, v, aK, Q, R, S, aL, w int32
	var T, aM, x, U, y, aN, V, W, aO, aP, aQ, aR, aS, i, aT, aU int32
	var aV, aW, aX, n, z, o, A, B, aY, aZ, a0, a1, a2, a3, a4, C int32
	var a5, X, a6, a7, D, a8, a9, E, ba, bb, Y, bc, Z, bd, aa, ab int32
	var ac, be, bf, bg, bh, bi, bj, j, bk, bl, bm, ad, bn, ae, e, bo int32
	var af, bp, ag, bq, br, bs, bt, bu, ah, bv, bw, F, p, bx, by, bz int32
	var bA, bB, bC, bD, ai, bE, bF, aj, bG, ak, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, al, bP, bQ, bR, am, bS, bT, an, ao, bU, bV, bW, bX, bY int32
	var bZ, G, b0, b1, b2 int32
	q = 0
	ap = m.G1
	if ap == 2 {
		goto i
	}
	d = l0
	c = l1
	H = q
j:
	ax = m.G1
	if ax == 2 {
		goto k
	}
	s = q
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	t = H
	I = q
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	y = t
p:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(s == V) != 0 {
		goto q
	}
	ae = y
r:
	e = ae
a:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	af = e
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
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
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = au
	c = aw
	H = av
	goto j
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ao
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	m.StepsLeft = b
	return 0
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	s = aD
	goto l
m:
	t = 6
	I = base.B2i32(d == c)
	goto n
o:
	if I != 0 {
		e = t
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
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 9 {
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
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aH&8220 != 0 {
		goto y
	}
	L = k
z:
	N = L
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aJ&8220 != 0 {
		goto C
	}
	Q = l
D:
	R = Q
E:
	if N != R {
		e = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&1040384 != 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	w = aL
G:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&1040384 != 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = aM
I:
	U = base.B2i32(x != w)
	if x != w {
		af = U
		goto t
	}
	y = U
	goto p
e:
	switch d {
	case 0:
		g = 28505444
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
	J = 28506972
M:
	g = J
	goto b
K:
	g = 28505440
	goto b
J:
	g = 28505436
	goto b
L:
	J = 28505372
	goto M
x:
	N = 0
	goto A
y:
	K = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(K+20)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aI&8220 != 0 {
		K = u
		goto N
	}
	L = u
	goto z
f:
	switch c {
	case 0:
		h = 28505444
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
	O = 28506972
R:
	h = O
	goto c
P:
	h = 28505440
	goto c
O:
	h = 28505436
	goto c
Q:
	O = 28505372
	goto R
B:
	R = 0
	goto E
C:
	P = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(P+20)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aK&8220 != 0 {
		P = v
		goto S
	}
	Q = v
	goto D
F:
	w = int32(uint32(S)>>13) & 127
	goto G
H:
	x = int32(uint32(T)>>13) & 127
	goto I
q:
	W = 0
	aO = m.G1
	if aO == 2 {
		goto T
	}
	n = 4600
	z = d
	o = c
	A = c
	B = W
U:
	aY = m.G1
	if aY == 2 {
		goto V
	}
	C = W
W:
	a5 = m.G1
	X = 0
	if base.B2i32(a5 == X)|base.B2i32(C == X) != 0 {
		goto X
	}
	D = o
Y:
	a8 = m.G1
	if a8 == 0 {
		goto Z
	}
	E = B
aa:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(C == 1) != 0 {
		goto ab
	}
	Z = n
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G1
	if bn == 1 {
		an = y
		ao = 0
		goto d
	}
	ae = ad
	goto r
T:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aT
	z = aX
	o = aU
	A = aV
	B = aW
	goto U
h:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ab
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ad = 0
	goto g
V:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = a4
	goto W
X:
	m.StepsLeft = b - 1
	a6 = Fn5591(m, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = o
		ab = B
		ac = 0
		goto h
	}
	D = a6
	goto Y
Z:
	m.StepsLeft = b - 1
	a9 = Fn5197(m)
	a = m.M
	b = m.StepsLeft
	E = a9
	goto aa
ab:
	m.StepsLeft = b - 1
	bb = Fn10144(m, n, z, D, A, 0, E)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bc = m.G1
	if bc == Y {
		aa = D
		ab = E
		ac = Y
		goto h
	}
	Z = bb
	goto ac
ad:
	ad = Z
	goto g
s:
	m.StepsLeft = b
	return e
u:
	ag = 0
	bq = m.G1
	if bq == 2 {
		goto ae
	}
	F = 25185793
	p = ag
af:
	bx = m.G1
	if bx == 2 {
		goto ag
	}
	ai = ag
ah:
	bE = m.G1
	if bE == 0 {
		goto ai
	}
aj:
	bG = m.G1
	ak = 0
	if base.B2i32(bG == ak)|base.B2i32(ai == ak) != 0 {
		goto ak
	}
al:
	bI = m.G1
	if bI == 0 {
		goto am
	}
an:
	am = 1
	bS = m.G1
	if bS == am {
		an = af
		ao = am
		goto d
	}
	goto v
ae:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	F = bv
	p = bw
	goto af
ao:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = p
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	goto an
ag:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = bD
	goto ah
ai:
	bF = m.G0
	aj = bF - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5007(m, F, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ap, aq, ar, as, at, r, au, av, aw, d, c, H, ax, ay, az int32
	var aA, aB, aC, aD, s, aE, t, I, aF, f, aG, J, g, k, aH, K int32
	var u, aI, L, N, O, h, l, aJ, P, v, aK, Q, R, S, aL, w int32
	var T, aM, x, U, y, aN, V, W, aO, aP, aQ, aR, aS, i, aT, aU int32
	var aV, aW, aX, n, z, o, A, B, aY, aZ, a0, a1, a2, a3, a4, C int32
	var a5, X, a6, a7, D, a8, a9, E, ba, bb, Y, bc, Z, bd, aa, ab int32
	var ac, be, bf, bg, bh, bi, bj, j, bk, bl, bm, ad, bn, ae, e, bo int32
	var af, bp, ag, bq, br, bs, bt, bu, ah, bv, bw, F, p, bx, by, bz int32
	var bA, bB, bC, bD, ai, bE, bF, aj, bG, ak, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, al, bP, bQ, bR, am, bS, bT, an, ao, bU, bV, bW, bX, bY int32
	var bZ, G, b0, b1, b2 int32
	q = 0
	ap = m.G1
	if ap == 2 {
		goto i
	}
	d = l0
	c = l1
	H = q
j:
	ax = m.G1
	if ax == 2 {
		goto k
	}
	s = q
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	t = H
	I = q
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	y = t
p:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(s == V) != 0 {
		goto q
	}
	ae = y
r:
	e = ae
a:
	bo = m.G1
	if bo == 0 {
		goto s
	}
	af = e
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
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
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = au
	c = aw
	H = av
	goto j
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ao
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	m.StepsLeft = b
	return 0
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	s = aD
	goto l
m:
	t = 6
	I = base.B2i32(d == c)
	goto n
o:
	if I != 0 {
		e = t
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
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 9 {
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
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aH&8220 != 0 {
		goto y
	}
	L = k
z:
	N = L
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
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aJ&8220 != 0 {
		goto C
	}
	Q = l
D:
	R = Q
E:
	if N != R {
		e = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&1040384 != 0 {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	w = aL
G:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&1040384 != 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = aM
I:
	U = base.B2i32(x != w)
	if x != w {
		af = U
		goto t
	}
	y = U
	goto p
e:
	switch d {
	case 0:
		g = 28505444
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
	J = 28506972
M:
	g = J
	goto b
K:
	g = 28505440
	goto b
J:
	g = 28505436
	goto b
L:
	J = 28505372
	goto M
x:
	N = 0
	goto A
y:
	K = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(K+20)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aI&8220 != 0 {
		K = u
		goto N
	}
	L = u
	goto z
f:
	switch c {
	case 0:
		h = 28505444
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
	O = 28506972
R:
	h = O
	goto c
P:
	h = 28505440
	goto c
O:
	h = 28505436
	goto c
Q:
	O = 28505372
	goto R
B:
	R = 0
	goto E
C:
	P = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(P+20)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aK&8220 != 0 {
		P = v
		goto S
	}
	Q = v
	goto D
F:
	w = int32(uint32(S)>>13) & 127
	goto G
H:
	x = int32(uint32(T)>>13) & 127
	goto I
q:
	W = 0
	aO = m.G1
	if aO == 2 {
		goto T
	}
	n = 4601
	z = d
	o = c
	A = c
	B = W
U:
	aY = m.G1
	if aY == 2 {
		goto V
	}
	C = W
W:
	a5 = m.G1
	X = 0
	if base.B2i32(a5 == X)|base.B2i32(C == X) != 0 {
		goto X
	}
	D = o
Y:
	a8 = m.G1
	if a8 == 0 {
		goto Z
	}
	E = B
aa:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(C == 1) != 0 {
		goto ab
	}
	Z = n
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bn = m.G1
	if bn == 1 {
		an = y
		ao = 0
		goto d
	}
	ae = ad
	goto r
T:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aT
	z = aX
	o = aU
	A = aV
	B = aW
	goto U
h:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ab
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ad = 0
	goto g
V:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = a4
	goto W
X:
	m.StepsLeft = b - 1
	a6 = Fn5591(m, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		aa = o
		ab = B
		ac = 0
		goto h
	}
	D = a6
	goto Y
Z:
	m.StepsLeft = b - 1
	a9 = Fn5197(m)
	a = m.M
	b = m.StepsLeft
	E = a9
	goto aa
ab:
	m.StepsLeft = b - 1
	bb = Fn10144(m, n, z, D, A, 0, E)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bc = m.G1
	if bc == Y {
		aa = D
		ab = E
		ac = Y
		goto h
	}
	Z = bb
	goto ac
ad:
	ad = Z
	goto g
s:
	m.StepsLeft = b
	return e
u:
	ag = 0
	bq = m.G1
	if bq == 2 {
		goto ae
	}
	F = 25185793
	p = ag
af:
	bx = m.G1
	if bx == 2 {
		goto ag
	}
	ai = ag
ah:
	bE = m.G1
	if bE == 0 {
		goto ai
	}
aj:
	bG = m.G1
	ak = 0
	if base.B2i32(bG == ak)|base.B2i32(ai == ak) != 0 {
		goto ak
	}
al:
	bI = m.G1
	if bI == 0 {
		goto am
	}
an:
	am = 1
	bS = m.G1
	if bS == am {
		an = af
		ao = am
		goto d
	}
	goto v
ae:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	F = bv
	p = bw
	goto af
ao:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = p
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	goto an
ag:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = bD
	goto ah
ai:
	bF = m.G0
	aj = bF - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5007(m, F, p)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10068(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, O, P, Q, i, R, S, T, q, r, s, U, V, W int32
	var X, Y, Z, aa, j, ab, ac, ad, t, u, v, k, d, f, w, x int32
	var c, ae, l, g, y, af, ag, z, ah, ai, n, A, B, aj, C, ak int32
	var al, am, an, ao, ap, aq, D, ar, as, o, h, at, au, av, aw, ax int32
	var ay, az, E, aA, aB, F, aC, G, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var H, aL, aM, aN, I, aO, aP, J, K, aQ, aR, aS, aT, aU, aV, p int32
	var aW, aX, aY int32
	var aZ int64
	e = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	q = e
	r = e
	s = e
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	j = e
e:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto f
	}
	ad = m.G0
	t = ad - 16
	m.G0 = t
	u = l0 + 208
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	k = v
	d = t
	f = u
	w = base.B2i32(v == 0)
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	B = k
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	C = B
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	m.StepsLeft = b
	return
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = R
	r = T
	s = S
	goto c
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = aa
	goto e
f:
	k = q
	d = r
	f = s
	w = l0
	goto g
h:
	x = ab
	goto i
j:
	c = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = m.G1
	if ae == 0 {
		goto t
	}
u:
	ag = m.G1
	z = 0
	if base.B2i32(ag == z)|base.B2i32(j == z) != 0 {
		goto v
	}
w:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	A = c
y:
	B = A
	goto k
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(c)))
	if aZ == 0 {
		C = c
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	l = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto A
	}
	if g != c {
		l = g + 12
		goto z
	}
A:
	if g != 0 {
		goto B
	}
C:
	goto u
B:
	y = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn10012(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		J = c
		K = 0
		goto a
	}
	goto w
x:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 0 {
		c = n
		goto s
	}
	A = n
	goto y
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25291098
	goto o
p:
	am = m.G1
	if am == 2 {
		goto D
	}
	o = 25204510
	h = d
E:
	at = m.G1
	if at == 2 {
		goto F
	}
	E = 0
G:
	aA = m.G1
	if aA == 0 {
		goto H
	}
I:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(E == G) != 0 {
		goto J
	}
K:
	aE = m.G1
	if aE == 0 {
		goto L
	}
M:
	I = 1
	aO = m.G1
	if aO == I {
		J = C
		K = I
		goto a
	}
	goto q
D:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = ar
	h = as
	goto E
N:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	goto M
F:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = az
	goto G
H:
	aB = m.G0
	F = aB - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	goto I
J:
	m.StepsLeft = b - 1
	Fn5007(m, o, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto N
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn10221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, h, E, F, q int32
	var i, ab, ac, ad, ae, af, ag, ah, j, ai, aj, r, G, ak, s, al int32
	var t, u, am, an, v, ao, H, k, l, ap, w, aq, I, e, J, n int32
	var x, ar, K, L, as, at, c, au, y, av, o, aw, ax, N, ay, p int32
	var az, O, P, Q, z, aA, aB, aC, aD, A, B, C, D, aE, aF, aG int32
	var aH, aI, aJ, f, aK, aL, aM int32
	_ = aB
	g = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	h = l0
	E = l1
	F = g
	q = g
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
	n = E
	x = F
i:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(j == K) != 0 {
		goto j
	}
	c = q
k:
	au = m.G1
	if au != 0 {
		goto l
	}
	y = base.B2i32(c == 0)
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	o = y
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	p = i
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	z = o
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
b:
	aD = m.G1
	if aD == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = W
	E = aa
	F = X
	q = Y
	i = Z
	goto e
c:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = D
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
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
	j = ah
	goto g
h:
	aj = m.G0
	r = aj - 16
	m.G0 = r
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(G+8)))
	s = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al&2 == 0 {
		goto w
	}
	H = s
x:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if l == k {
		e = k
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ap)>>12)&31 - 2 {
	case 0:
		goto y
	default:
		e = k
	case 4:
		goto z
	}
a:
	J = e
A:
	n = J
	x = r
	goto i
w:
	t = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if u != 0 {
		goto C
	}
D:
	an = *(*int32)(unsafe.Add(a, uint32(t-4)))
	v = an & -4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ao&2 == 0 {
		t = v
		goto B
	}
	H = v
	goto x
C:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am&126976 == 24576 {
		e = u
		goto a
	}
	goto D
y:
	w = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if w == 0 {
		e = k
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq&126976 == 24576 {
		goto E
	}
	I = 0
F:
	e = I
	goto a
z:
	J = l
	goto A
E:
	I = w
	goto F
j:
	L = 0
	m.StepsLeft = b - 1
	as = Fn10213(m, n, L)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		A = n
		B = q
		C = i
		D = L
		goto c
	}
	c = as
	goto k
l:
	y = n
	goto m
n:
	if y != 0 {
		goto b
	}
	o = 1
	goto o
p:
	m.StepsLeft = b - 1
	ax = Fn5914(m, h, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		A = o
		B = c
		C = i
		D = N
		goto c
	}
	p = ax
	goto q
r:
	if p&1 != 0 {
		goto G
	}
	P = o
H:
	Q = 1
	z = P<<(uint(Q)%32) | Q
	goto s
G:
	O = p >> 1
	if 1073741822 < O {
		goto b
	}
	P = O + 1
	goto H
t:
	m.StepsLeft = b - 1
	aB = Fn5930(m, h, c, z)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = z
		B = c
		C = p
		D = 2
		goto c
	}
	goto b
u:
	m.G0 = x + 16
	goto v
}
func Fn10229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, E, F, G, H, I, e, J, K, L, N, O, i, g, h, j int32
	var s, P, Q, R, S, T, U, V, k, W, t, X, l, d, Y, u int32
	var Z, aa, b, ab, n, v, ac, w, ad, x, o, p, y, ae, af, q int32
	var ag, z, ah, A, B, C, D, ai, aj, ak, al, am, an, f, ao, ap int32
	var aq int32
	r = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	i = l0
	g = l1
	h = l2
	j = l3
	s = r
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	k = r
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	l = i
	d = s
h:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(k == u) != 0 {
		goto i
	}
	b = l
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	o = b
	p = g
	y = h
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	q = p
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
a:
	m.StepsLeft = c
	return
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = J
	g = O
	h = K
	j = L
	s = N
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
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
	k = V
	goto f
g:
	t = i + 232
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	l = t
	d = X
	goto h
i:
	m.StepsLeft = c - 1
	Z = Fn5715(m, 20)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = l
		B = g
		C = h
		D = 0
		goto b
	}
	b = Z
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 212
	n = d + 216
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j | 2
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	ac = *(*int32)(unsafe.Add(a, uint32(d+24)))
	w = ac + 16
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad | 8
	x = *(*int32)(unsafe.Add(a, uint32(d+192)))
	o = x
	p = base.B2i32(x == 0)
	y = n
	goto l
m:
	if p != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+196)))
	q = af
	goto n
o:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, q)
	a = m.M
	c = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		A = o
		B = q
		C = y
		D = z
		goto b
	}
	goto a
	goto a
}
func Fn10306(m *base.Module, l0 int32) int32 {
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
	var al, U, s, t, bt, u, bu, bv, bw, am, bx, an, by, A, bz, bA int32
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
	T = I
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	U = H
	s = T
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
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = av
	H = ay
	I = ax
	J = aw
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
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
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
	if y == 27866096 {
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
	Fn5019(m, n, 27866096)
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
	Fn5020(m, c, 25266916)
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
	be = Fn7518(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	O = bd
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, O, 25385879, k)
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
	U = al
	s = ak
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
	bw = Fn10260(m, d)
	a = m.M
	b = m.StepsLeft
	am = 1
	bx = m.G1
	if bx == am {
		B = d
		C = u
		D = s
		E = t
		F = am
		goto b
	}
	an = bw
	goto s
u:
	m.StepsLeft = b - 1
	bA = Fn10278(m, A)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		B = A
		C = u
		D = s
		E = t
		F = 2
		goto b
	}
	ao = bA
	goto v
x:
	m.StepsLeft = b - 1
	bE = Fn10279(m, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = V
		C = u
		D = s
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
func Fn10307(m *base.Module, l0 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = as
	H = av
	I = au
	J = at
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
	if y == 27866096 {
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
	Fn5019(m, o, 27866096)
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
	Fn5020(m, c, 25266916)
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
	bb = Fn7518(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, O, 25385879, l)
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
	bt = Fn10260(m, d)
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
	bx = Fn10278(m, A)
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
	bB = Fn10279(m, U)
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
func Fn10308(m *base.Module, l0 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = as
	H = av
	I = au
	J = at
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
	if y == 27866096 {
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
	Fn5019(m, o, 27866096)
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
	Fn5020(m, c, 25266916)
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
	bb = Fn7518(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, O, 25385879, l)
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
	bt = Fn10260(m, d)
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
	bx = Fn10278(m, A)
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
	bB = Fn10279(m, U)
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
func Fn10309(m *base.Module, l0 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = as
	H = av
	I = au
	J = at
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
	if y == 27866096 {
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
	Fn5019(m, o, 27866096)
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
	Fn5020(m, c, 25266916)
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
	bb = Fn7518(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, O, 25385879, l)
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
	bt = Fn10260(m, d)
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
	bx = Fn10278(m, A)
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
	bB = Fn10279(m, U)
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
func Fn10310(m *base.Module, l0 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = as
	H = av
	I = au
	J = at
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
	if y == 27866096 {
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
	Fn5019(m, o, 27866096)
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
	Fn5020(m, c, 25266916)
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
	bb = Fn7518(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, O, 25385879, l)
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
	bt = Fn10260(m, d)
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
	bx = Fn10278(m, A)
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
	bB = Fn10279(m, U)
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
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = Fn9322(m, k, f, g)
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
	ad = Fn5715(m, 8)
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
	Fn9331(m, r, f, s)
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
func Fn10563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, aJ, aK, f, B, C int32
	var D, Y, q, aL, aM, aN, aO, aP, aQ, aR, r, aS, aT, s, aU, aV int32
	var Z, E, aW, aX, aY, aZ, a0, aa, a1, a2, ab, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, ad, ba, bb, ae, bc, t, u, bd, be, af, v, bf, ag int32
	var bg, bh, ah, F, bi, bj, bk, bl, bm, bn, bo, ai, bp, bq, br, aj int32
	var bs, d, bt, bu, ak, G, H, I, bv, bw, al, bx, am, w, n, by int32
	var bz, bA, an, ao, bB, x, bC, bD, bE, bF, bG, i, bH, bI, bJ, bK int32
	var bL, bM, J, e, K, y, L, ap, bN, bO, bP, bQ, bR, bS, bT, N int32
	var bU, aq, z, O, bV, ar, bW, P, as, bX, Q, R, bY, at, bZ, b0 int32
	var o, c, b1, j, b2, b3, b4, au, g, S, T, b5, av, b6, p, b7 int32
	var U, b8, aw, ax, ay, az, b9, ca, cb, cc, cd, ce, k, cf, cg, ch int32
	var ci, V, W, X, cj, ck, cl, cm, cn, co, l, cp, cq, cr int32
	A = 0
	aA = m.G1
	if aA == 2 {
		goto k
	}
	f = l0
	B = l1
	C = l2
	D = l3
	Y = A
	q = A
l:
	aL = m.G1
	if aL == 2 {
		goto m
	}
	r = A
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	s = Y
p:
	aU = m.G1
	if aU|s == 0 {
		w = q
		n = f + 16
		goto f
	}
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(r == Z) != 0 {
		goto q
	}
	d = s
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	I = q
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	am = d
v:
	w = I
	n = am
f:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	an = base.B2i32(bA == 0)
x:
	if an != 0 {
		goto y
	}
	ao = 1
z:
	if ao != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aF
	B = aK
	C = aG
	D = aH
	Y = aI
	q = aJ
	goto l
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = X
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = W
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return
m:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	r = aR
	goto n
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	s = base.B2i32(aT&64 == 0)
	goto p
q:
	E = 0
	aW = m.G1
	if aW == 2 {
		goto C
	}
	ab = E
	ac = E
D:
	a3 = m.G1
	if a3 == 2 {
		goto E
	}
	ad = E
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	t = ab
	u = ac
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	v = t
J:
	bf = m.G1
	ag = 0
	if base.B2i32(bf == ag)|base.B2i32(ad == ag) != 0 {
		goto K
	}
	ah = v
L:
	F = ah
g:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G1
	if bs == 1 {
		V = s
		W = q
		X = 0
		goto c
	}
	d = aj
	goto r
C:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a1
	ac = a2
	goto D
N:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = u
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	aj = 0
	goto h
E:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9
	goto F
G:
	bb = m.G0
	ae = bb - 16
	m.G0 = ae
	bc = *(*int32)(unsafe.Add(a, _consts[70]))
	t = bc
	u = ae
	goto H
I:
	if t == 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, _consts[71]))
	if be == 0 {
		F = t
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	v = af
	goto J
O:
	F = 28489568
	goto g
K:
	m.StepsLeft = b - 1
	bg = Fn11085(m, v)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto N
	}
	ah = bg
	goto L
M:
	m.G0 = u + 16
	aj = F
	goto h
s:
	bu = base.B2i32(d == 0)
	if d == 0 {
		H = bu
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if ak != 0 {
		H = ak
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if G != 0 {
		H = G
		goto d
	}
	w = G
	n = f + 16
	goto f
d:
	I = H
	goto t
u:
	m.StepsLeft = b - 1
	bw = Fn10564(m, f, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	bx = m.G1
	if bx == al {
		V = d
		W = I
		X = al
		goto c
	}
	am = bw
	goto v
w:
	an = w
	goto x
y:
	ao = by
	goto z
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
Q:
	goto B
P:
	x = 0
	bC = m.G1
	if bC == 2 {
		goto R
	}
	J = f
	e = n
	K = x
	y = B
	L = C
	ap = x
S:
	bN = m.G1
	if bN == 2 {
		goto T
	}
	N = x
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	z = ap
	O = x
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	ar = O
Y:
	bW = m.G1
	if bW == 0 {
		goto Z
	}
	Q = K
	R = L
aa:
	bY = m.G1
	at = 0
	if base.B2i32(bY == at)|base.B2i32(N == at) != 0 {
		goto ab
	}
ac:
	b0 = m.G1
	if b0 == 0 {
		goto a
	}
	o = Q
	c = R
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	S = e
	T = c
af:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(N == 1) != 0 {
		goto ag
	}
ah:
	p = S
b:
	b7 = m.G1
	if b7 == 0 {
		goto a
	}
	U = p
i:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
a:
	ci = m.G1
	if ci == 1 {
		V = n
		W = w
		X = 2
		goto c
	}
	goto Q
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	J = bH
	e = bI
	K = bJ
	y = bK
	L = bL
	ap = bM
	goto S
j:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = az
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	goto a
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	N = bT
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	z = aq
	O = base.B2i32(aq == 0)
	goto W
X:
	if O != 0 {
		p = e
		goto b
	}
	ar = base.B2i32(y == 255)
	goto Y
Z:
	if D|ar == 0 {
		o = K
		c = L
		goto ad
	}
	P = e + 12
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	bX = base.B2i32(as == 0)
	if as == 0 {
		p = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = bX
	R = P
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn10558(m, J, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aw = e
		ax = Q
		ay = R
		az = 0
		goto j
	}
	goto ac
ae:
	j = z + y<<2 + 12
	if c == 0 {
		g = c
		goto e
	}
	if c&3 != 0 {
		g = c
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b2&1 != 0 {
		g = c
		goto e
	}
	if o == 0 {
		U = j
		goto i
	}
	m.StepsLeft = b - 1
	b3 = Fn9902(m, o)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		U = j
		goto i
	}
	m.StepsLeft = b - 1
	b4 = Fn9901(m, o)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto aj
	}
	au = c
ak:
	g = au
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	if g == 0 {
		p = j
		goto b
	}
	if g&3 != 0 {
		p = j
		goto b
	}
	S = j
	T = g
	goto af
aj:
	au = 18
	goto ak
ag:
	m.StepsLeft = b - 1
	Fn5546(m, z, T)
	a = m.M
	b = m.StepsLeft
	av = 1
	b6 = m.G1
	if b6 == av {
		aw = S
		ax = o
		ay = T
		az = av
		goto j
	}
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(U))) = 18
	goto a
}
func Fn10571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Q, R, S, T, U, h, V, W, X, Y, c, r, s, t, Z int32
	var aa, ab, ac, ad, ae, af, n, ag, ah, u, ai, v, o, d, i, aj int32
	var w, ak, al, e, f, am, x, an, ao, j, ap, aq, ar, y, z, p int32
	var A, as, B, C, D, at, E, au, av, aw, ax, ay, F, az, aA, q int32
	var k, aB, aC, aD, aE, aF, aG, aH, G, aI, aJ, H, aK, I, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, J, aT, aU, aV, K, aW, aX, L, N, O int32
	var P, aY, aZ, a0, a1, a2, a3, l, a4, a5, a6 int32
	g = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	c = l0
	r = g
	s = g
	t = g
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	n = g
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	o = r
	d = s
	i = t
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	e = o
	f = i
i:
	am = m.G1
	x = 0
	if base.B2i32(am == x)|base.B2i32(n == x) != 0 {
		goto j
	}
	j = c
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	y = e
m:
	z = j
	p = y
	A = f
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	B = z
	C = p
	D = A
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = V
	r = X
	s = Y
	t = W
	goto c
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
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
	n = af
	goto e
f:
	ah = m.G0
	u = ah - 16
	m.G0 = u
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = 0
	o = v
	d = u
	i = base.B2i32(ai&2 == v)
	goto g
h:
	if i != 0 {
		z = c
		p = o
		A = i
		goto n
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	ak = *(*int32)(unsafe.Add(a, _consts[31]))
	if ak != w {
	}
	al = *(*int32)(unsafe.Add(a, _consts[72]))
	e = al
	f = d + 12
	goto i
j:
	m.StepsLeft = b - 1
	an = Fn9322(m, e, c, f)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		L = c
		N = e
		O = f
		P = 0
		goto a
	}
	j = an
	goto k
l:
	aq = *(*int32)(unsafe.Add(a, _consts[31]))
	if aq != 0 {
	}
	if j == 0 {
		B = j
		C = e
		D = f
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = ar
	goto m
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
q:
	E = 0
	au = m.G1
	if au == 2 {
		goto t
	}
	q = 25240227
	k = E
u:
	aB = m.G1
	if aB == 2 {
		goto v
	}
	G = E
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
y:
	aK = m.G1
	I = 0
	if base.B2i32(aK == I)|base.B2i32(G == I) != 0 {
		goto z
	}
A:
	aM = m.G1
	if aM == 0 {
		goto B
	}
C:
	K = 1
	aW = m.G1
	if aW == K {
		L = B
		N = C
		O = D
		P = K
		goto a
	}
	goto r
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = az
	k = aA
	goto u
D:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	goto C
v:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	G = aH
	goto w
x:
	aJ = m.G0
	H = aJ - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	goto y
z:
	m.StepsLeft = b - 1
	Fn5007(m, q, k)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto D
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn10832(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, al, am, an, ao, n, ap, aq, ar, B, C, D, as, at, au int32
	var av, aw, ax, ay, E, az, aA, F, aB, aC, o, p, d, aD, q, aE int32
	var G, e, aF, aG, aH, aI, aJ, g, aK, aL, aM, aN, h, H, I, J int32
	var aO, aP, aQ, aR, aS, aT, aU, K, aV, aW, r, L, N, O, P, Q int32
	var aX, i, aY, R, j, S, k, aZ, T, a0, U, V, W, X, Y, a1 int32
	var s, t, a2, Z, u, a3, a4, a5, a6, a7, a8, a9, ba, l, bb, bc int32
	var bd, be, bf, aa, ab, bg, bh, v, w, ac, bi, x, ad, ae, bj, af int32
	var bk, bl, y, ag, ah, bm, c, bn, ai, bo, bp, z, bq, aj, br, bs int32
	var bt, bu, bv, bw, bx, A, by, bz, bA int32
	f = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	B = f
	C = f
	D = f
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	E = f
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	o = B
	p = C
	d = D
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	q = p
n:
	aE = m.G1
	G = 0
	if base.B2i32(aE == G)|base.B2i32(E == G) != 0 {
		goto o
	}
a:
	bf = m.G1
	if bf == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = ap
	C = aq
	D = ar
	goto h
r:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = ay
	goto j
k:
	aA = m.G0
	F = aA - 16
	m.G0 = F
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	aC = *(*int32)(unsafe.Add(a, _consts[47]))
	o = aC
	p = aB
	d = F
	goto l
m:
	if p != 0 {
		goto a
	}
	q = d + 12
	goto n
o:
	e = 0
	aF = m.G1
	if aF == 2 {
		goto s
	}
	h = q
	H = e
	I = e
	J = e
t:
	aO = m.G1
	if aO == 2 {
		goto u
	}
	K = e
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	R = e
	j = H
	S = I
	k = J
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	t = S
z:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(K == Z) != 0 {
		goto A
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
c:
	be = m.G1
	if be == 1 {
		goto r
	}
	goto a
s:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aK
	H = aN
	I = aL
	J = aM
	goto t
C:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = u
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	goto c
u:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	K = aU
	goto v
w:
	aW = m.G0
	r = aW - 16
	m.G0 = r
	L = *(*int32)(unsafe.Add(a, _consts[47]))
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N != 0 {
		i = N
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if Q == P {
		i = P
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	i = aX
d:
	aY = *(*int32)(unsafe.Add(a, uint32(L+44)))
	R = base.B2i32(i != aY)
	j = r
	S = i
	k = L
	goto x
y:
	if R == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if V != 0 {
		s = V
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if Y == X {
		s = X
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	s = a1
e:
	t = s
	goto z
D:
	T = k + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	goto b
A:
	u = 0
	m.StepsLeft = b - 1
	Fn11375(m, t, k, u, u, h)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto C
	}
	goto b
B:
	m.G0 = j + 16
	goto c
p:
	aa = *(*int32)(unsafe.Add(a, uint32(o+716)))
	ab = aa + 20
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if bg&1 == 0 {
		goto E
	}
	v = ab
F:
	w = v + 4
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac != 0 {
		goto G
	}
H:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	bm = *(*int32)(unsafe.Add(a, _consts[31]))
	if bm == ah {
		goto I
	}
J:
	m.G0 = d + 16
	goto q
E:
	bh = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = bh
	goto F
G:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	x = bi
	ad = 0
	ae = ac
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	af = bj + 4
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if bk != 10 {
		goto L
	}
	y = ae
M:
	ag = ad + 1
	if uint32(ag) < uint32(y) {
		x = x + 4
		ad = ag
		ae = y
		goto K
	}
	goto H
L:
	*(*int32)(unsafe.Add(a, uint32(af))) = 10
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	y = bl
	goto M
I:
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	bn = *(*int32)(unsafe.Add(a, uint32(c+184)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if bn != ai {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bp = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if bo != bp {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9990(m, c, ai)
	a = m.M
	b = m.StepsLeft
f:
	z = c + 48
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = bq - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aj
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	if br == 0 {
		goto N
	}
O:
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, c+40)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn10925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aw = Fn9907(m, n)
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
	Fn10902(m, h, d)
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
	aW = Fn9428(m, 25208996)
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
	Fn11305(m, x, t, u)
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
func Fn10926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aJ = Fn9907(m, r)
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
	Fn10910(m, l, e)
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
	bc = Fn9426(m, 25367706, 41)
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
	bg = Fn9426(m, 25367518, 40)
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
	Fn8018(m, E, D, A)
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
func Fn10978(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[30]))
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
	al = Fn10959(m, j, g, q, p, o, k, n)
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
func Fn11021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ai, aj, ak, al, am, g, an, ao, ap, aq, d, c, e, P, ar int32
	var as, at, au, av, aw, ax, f, ay, Q, az, h, R, aA, S, T, aB int32
	var aC, aD, aE, aF, w, aG, aH, aI, i, x, y, aJ, aK, aL, aM, aN int32
	var aO, aP, z, aQ, U, aR, aS, A, aT, V, aU, aV, W, X, aW, aX int32
	var aY, aZ, a0, a1, B, a2, a3, a4, a5, a6, a7, j, k, a8, a9, Y int32
	var ba, Z, bb, bc, bd, l, n, be, bf, bg, bh, bi, bj, C, bk, bl int32
	var bm, o, D, p, bn, bo, bp, bq, br, bs, bt, E, bu, aa, bv, bw int32
	var bx, ab, by, bz, ac, bA, bB, bC, bD, bE, bF, F, bG, bH, bI, ad int32
	var bJ, ae, bK, bL, bM, G, H, bN, bO, bP, bQ, bR, bS, I, bT, bU int32
	var bV, q, J, K, bW, bX, bY, bZ, b0, b1, b2, L, b3, af, b4, b5 int32
	var b6, ag, b7, b8, ah, b9, ca, cb, cc, cd, ce, N, cf, cg, ch, ci int32
	var cj, r, s, t, u, ck, cl, cm, cn, co, cp, v, cq, cr, cs int32
	_, _ = bx, b6
	O = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	d = l0
	c = l1
	e = l2
	P = O
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	f = O
j:
	ay = m.G1
	Q = 1
	az = m.G1
	if az != 0 {
		goto k
	}
	h = base.B2i32(Q < d)
l:
	if h != 0 {
		goto m
	}
	R = Q
n:
	if R != 0 {
		goto o
	}
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	j = d
	k = h
r:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	Z = j
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	l = Z
	n = k
v:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	ae = l
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	G = ae
	H = c
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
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
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = an
	c = aq
	e = ao
	P = ap
	goto h
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = u
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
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
	f = ax
	goto j
k:
	h = P
	goto l
m:
	R = ay
	goto n
o:
	aA = m.G1
	S = 0
	if base.B2i32(aA == S)|base.B2i32(f == S) != 0 {
		goto D
	}
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	goto p
D:
	T = 2
	aB = m.G1
	if aB == T {
		goto G
	}
	i = d
	x = T
	y = -1
H:
	aJ = m.G1
	if aJ == 2 {
		goto I
	}
	z = 0
J:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	A = i
L:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(z == 1) != 0 {
		goto M
	}
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
P:
	a5 = m.G1
	if a5 == 1 {
		r = d
		s = c
		t = h
		u = 0
		goto a
	}
	goto E
G:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aG
	x = aH
	y = aI
	goto H
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	goto P
I:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	z = aP
	goto J
K:
	m.StepsLeft = b - 1
	aR = Fn10738(m, i, x, y)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		W = i
		X = 0
		goto b
	}
	A = aR
	goto L
M:
	m.StepsLeft = b - 1
	Fn5150(m, A)
	a = m.M
	b = m.StepsLeft
	V = 1
	aU = m.G1
	if aU == V {
		W = A
		X = V
		goto b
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
q:
	j = d - 2
	k = c + 8
	goto r
s:
	m.StepsLeft = b - 1
	a9 = Fn10874(m, j, k, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	ba = m.G1
	if ba == Y {
		r = j
		s = c
		t = k
		u = Y
		goto a
	}
	Z = a9
	goto t
u:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, _consts[73]))
	l = bd
	n = bc
	goto v
w:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	o = e
	D = l
	p = n
R:
	bn = m.G1
	if bn == 2 {
		goto S
	}
	E = 0
T:
	bu = m.G1
	aa = 0
	if base.B2i32(bu == aa)|base.B2i32(E == aa) != 0 {
		goto U
	}
V:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(E == 1) != 0 {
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
c:
	bJ = m.G1
	if bJ == 1 {
		r = l
		s = c
		t = n
		u = 2
		goto a
	}
	ae = ad
	goto x
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	o = bk
	D = bl
	p = bm
	goto R
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ac
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	ad = 0
	goto c
S:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	E = bt
	goto T
U:
	m.StepsLeft = b - 1
	Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		ac = 0
		goto d
	}
	goto V
W:
	m.StepsLeft = b - 1
	bx = Fn10600(m, o, D, p)
	a = m.M
	b = m.StepsLeft
	ab = 1
	by = m.G1
	if by == ab {
		ac = ab
		goto d
	}
	goto X
Y:
	ad = p
	goto c
y:
	bL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bM = *(*int32)(unsafe.Add(a, _consts[74]))
	G = bM
	H = bL
	goto z
A:
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	q = e
	J = G
	K = H
aa:
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	L = 0
ac:
	b3 = m.G1
	af = 0
	if base.B2i32(b3 == af)|base.B2i32(L == af) != 0 {
		goto ad
	}
ae:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G1
	if ci == 1 {
		r = G
		s = H
		t = n
		u = 3
		goto a
	}
	goto B
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = bT
	J = bU
	K = bV
	goto aa
f:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ah
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	goto e
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	L = b2
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ah = 0
		goto f
	}
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn10600(m, q, J, K)
	a = m.M
	b = m.StepsLeft
	ag = 1
	b7 = m.G1
	if b7 == ag {
		ah = ag
		goto f
	}
	goto ag
C:
	m.StepsLeft = b
	return e
}
func Fn11065(m *base.Module, l0 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bh = Fn7063(m, j, v)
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
	bl = Fn7061(m, j, 0)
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
func Fn11093(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ab, ac, ad, ae, af, p, ag, ah, ai, c, C, D, aj, ak, al int32
	var am, an, ao, ap, q, aq, ar, E, as, e, d, at, F, h, au, r int32
	var av, G, s, t, H, aw, f, ax, ay, i, az, I, aA, aB, aC, u int32
	var aD, J, v, w, K, aE, g, aF, aG, j, aH, k, aI, L, aJ, aK int32
	var aL, aM, aN, N, aO, aP, x, l, aQ, aR, aS, aT, aU, aV, aW, O int32
	var aX, aY, P, aZ, Q, a0, a1, a2, a3, a4, a5, a6, a7, R, a8, a9 int32
	var ba, bb, bc, y, z, bd, be, bf, bg, bh, bi, bj, S, bk, bl, A int32
	var n, bm, bn, bo, bp, bq, br, bs, T, bt, bu, U, bv, V, bw, bx int32
	var by, bz, bA, bB, bC, bD, W, bE, bF, bG, X, bH, bI, Y, Z, aa int32
	var bJ, bK, bL, bM, bN, bO, B, bP, bQ, bR int32
	o = 0
	ab = m.G1
	if ab == 2 {
		goto g
	}
	c = l0
	C = o
	D = o
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	q = o
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	e = C
	d = D
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	k = c
n:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(q == L) != 0 {
		goto o
	}
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	y = k
	z = e
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	m.StepsLeft = b
	return
g:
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
	C = ai
	D = ah
	goto h
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aa
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = ap
	goto j
k:
	ar = m.G0
	E = ar - 32
	m.G0 = E
	as = *(*int32)(unsafe.Add(a, uint32(c+204)))
	e = as
	d = E
	goto l
m:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		k = d + 16
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+208)))
	if F != 0 {
		y = c
		z = F
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+256)))
	au = m.G0
	r = au - 16
	m.G0 = r
	if h == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[47]))
	if av != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn12630(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = r + 16
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I != 0 {
		goto y
	}
z:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	if aB&4 != 0 {
		goto f
	}
	aC = m.G0
	u = aC - 16
	m.G0 = u
	if c == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[47]))
	if aD != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn12630(m, c)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = u + 16
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return
x:
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G == 0 {
		goto B
	}
	f = G
C:
	if f == 0 {
		i = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[32]))
	if ax != 0 {
		i = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+328)))
	m.StepsLeft = b - 1
	Fn5640(m, ay, h)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	az = Fn5522(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, az, h)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	m.StepsLeft = b - 1
	s = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	t = 0
	if s == t {
		i = t
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if H == 0 {
		i = t
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+12)))
	f = aw
	goto C
y:
	aA = *(*int32)(unsafe.Add(a, uint32(I+36)))
	if aA == c {
		goto f
	}
	goto z
A:
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	if J == 0 {
		goto D
	}
	g = J
E:
	if g == 0 {
		j = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	if aF != 0 {
		j = g
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn5640(m, aG, c)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	aH = Fn5522(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, aH, c)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	m.StepsLeft = b - 1
	v = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	w = 0
	if v == w {
		j = w
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if K == 0 {
		j = w
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K+12)))
	g = aE
	goto E
o:
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	x = 25353901
	l = k
G:
	aQ = m.G1
	if aQ == 2 {
		goto H
	}
	O = 0
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
K:
	aZ = m.G1
	Q = 0
	if base.B2i32(aZ == Q)|base.B2i32(O == Q) != 0 {
		goto L
	}
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
O:
	bb = m.G1
	if bb == 1 {
		Y = k
		Z = e
		aa = 0
		goto e
	}
	goto p
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = aO
	l = aP
	goto G
P:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = x
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	goto O
H:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	O = aW
	goto I
J:
	aY = m.G0
	P = aY - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = l
	goto K
L:
	m.StepsLeft = b - 1
	Fn5007(m, x, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	goto t
u:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	A = 25353949
	n = d
R:
	bm = m.G1
	if bm == 2 {
		goto S
	}
	T = 0
T:
	bt = m.G1
	if bt == 0 {
		goto U
	}
V:
	bv = m.G1
	V = 0
	if base.B2i32(bv == V)|base.B2i32(T == V) != 0 {
		goto W
	}
X:
	bx = m.G1
	if bx == 0 {
		goto Y
	}
Z:
	X = 1
	bH = m.G1
	if bH == X {
		Y = y
		Z = z
		aa = X
		goto e
	}
	goto v
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	bl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	A = bk
	n = bl
	goto R
aa:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	goto Z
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
	bu = m.G0
	U = bu - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	goto V
W:
	m.StepsLeft = b - 1
	Fn5007(m, A, n)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto aa
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[31]))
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
	m.StepsLeft = b - 1
	A = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	ap = *(*int32)(unsafe.Add(a, _consts[75]))
	j = ap
	s = E
	goto j
k:
	G = 0
	m.StepsLeft = b - 1
	Fn4979(m, j, 25209573, G)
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
func Fn11297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11355(m *base.Module, l0 int32) int32 {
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
	if p == 27871288 {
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
	Fn5019(m, g, 27871288)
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
	ag = Fn11328(m, k)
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
	Fn5020(m, h, 25226465)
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
func Fn11374(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, af, ag, ah, ai, aj, i, ak, al, am, an, j, z, A, B, ao int32
	var ap, aq, ar, as, at, au, C, av, aw, q, D, E, F, G, H, ax int32
	var k, ay, I, l, J, n, az, K, aA, L, N, O, P, Q, aB, r int32
	var s, aC, R, g, aD, aE, aF, aG, aH, c, aI, aJ, aK, aL, aM, aN int32
	var aO, h, d, t, u, v, S, T, aP, aQ, aR, aS, aT, aU, aV, U int32
	var aW, aX, V, o, aY, W, X, aZ, a0, Y, a1, Z, aa, a2, ab, w int32
	var x, y, a3, ac, a4, a5, a6, a7, a8, a9, ba, bb, ad, bc, ae, bd int32
	var be, bf, bg, bh, bi, e, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, p, bu, bv, bw int32
	_ = a4
	f = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	j = l0
	z = f
	A = f
	B = f
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	C = f
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	I = f
	l = z
	J = A
	n = B
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	s = J
n:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(C == R) != 0 {
		goto o
	}
b:
	bn = m.G1
	if bn == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = ak
	z = an
	A = al
	B = am
	goto h
r:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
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
	C = au
	goto j
k:
	aw = m.G0
	q = aw - 16
	m.G0 = q
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if E != 0 {
		k = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if H == G {
		k = G
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H+12)))
	k = ax
c:
	ay = *(*int32)(unsafe.Add(a, uint32(D+44)))
	I = base.B2i32(k != ay)
	l = q
	J = k
	n = D
	goto l
m:
	if I == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if N != 0 {
		r = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if Q == P {
		r = P
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	r = aB
d:
	s = r
	goto n
s:
	K = n + 48
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aA + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	goto b
o:
	g = 0
	aD = m.G1
	if aD == 2 {
		goto t
	}
	h = s
	d = n
	t = g
	u = g
	v = j
	S = g
	T = g
u:
	aP = m.G1
	if aP == 2 {
		goto v
	}
	U = g
w:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	o = S
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	X = t
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	w = X
	x = u
	y = T
C:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(U == ac) != 0 {
		goto D
	}
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
a:
	ba = m.G1
	if ba == 0 {
		goto G
	}
e:
	bb = m.G1
	if bb == 0 {
		goto H
	}
f:
	bm = m.G1
	if bm == 1 {
		goto r
	}
	goto b
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 28
	aH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = aI
	d = aJ
	t = aK
	u = aL
	v = aM
	S = aO
	T = aN
	goto u
I:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	goto f
v:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	U = aV
	goto w
x:
	aX = m.G0
	V = aX - 16
	m.G0 = V
	o = V
	goto y
z:
	if t != 0 {
		goto e
	}
	W = d + 40
	m.StepsLeft = b - 1
	Fn9971(m, W)
	a = m.M
	b = m.StepsLeft
	X = W
	goto A
B:
	if u != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+184)))
	if a0 == 0 {
		goto a
	}
	Y = d + 168
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	aa = Z + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(a2+24)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76]))) = 0
	w = Y
	x = aa
	y = ab + 112
	goto C
D:
	m.StepsLeft = b - 1
	a4 = Fn12305(m, y)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto I
	}
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	m.StepsLeft = b - 1
	Fn10088(m, a8+104)
	a = m.M
	b = m.StepsLeft
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn9989(m, d, h)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a9 != 0 {
		goto J
	}
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = h
	goto e
H:
	ad = d + 48
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bc + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	m.G0 = o + 16
	goto f
p:
	m.G0 = l + 16
	goto q
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 24, 4)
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
func Fn11626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 13
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 30
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 42
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 51
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, g, j, k, l int32
	var p, H, I, J, K, L, N, O, q, P, r, b, s, Q, R, n int32
	var t, u, h, S, v, T, U, w, c, V, W, X, Y, Z, aa, ab int32
	var ac, f, ad, ae, af int32
	var ag, o float64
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
	o = l4
	p = i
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
	c = w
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
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 28
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*float64)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = G
	k = D
	l = E
	o = ag
	p = F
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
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
	h = (-12 - u) & 7
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + n + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	T = Fn11503(m, g, 24, 8)
	a = m.M
	d = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto n
	}
	w = T
	goto k
m:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	W = 55
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(W)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 63
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 70
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 80
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 24, 4)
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
func Fn11720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
	X = 112
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 20, 4)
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
func Fn11746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 24, 4)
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
	X = 138
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn11749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn11503(m, g, 24, 4)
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
func Fn11806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, R, S, T, U, e, V, W, X, Y, Z, i, j, c, w int32
	var x, aa, ab, ac, ad, ae, af, ag, q, ah, y, ai, k, r, aj, z int32
	var A, l, d, B, ak, al, C, s, am, D, E, an, ao, F, f, ap int32
	var G, aq, ar, as, at, au, av, n, aw, ax, ay, az, o, t, u, v int32
	var aA, aB, aC, aD, aE, aF, aG, aH, H, aI, aJ, I, aK, aL, aM, aN int32
	var aO, aP, aQ, p, aR, aS, aT, J, K, aU, L, N, aV, O, P, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	h = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	i = l0
	j = l1
	c = l2
	w = h
	x = h
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	q = h
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	k = w
	r = x
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	l = i
	d = k
	B = h
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
l:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(q == D) != 0 {
		goto m
	}
	F = d
n:
	f = F
o:
	ap = m.G1
	if c != 0 {
		goto p
	}
	G = 1
q:
	if G == 0 {
		goto r
	}
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	L = f
u:
	N = L
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = V
	j = Z
	c = W
	w = X
	x = Y
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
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
	q = ag
	goto f
g:
	y = i + 364
	m.StepsLeft = b - 1
	ai = Fn11555(m, y, j, c)
	a = m.M
	b = m.StepsLeft
	k = ai
	r = y
	goto h
i:
	if k != 0 {
		N = k
		goto v
	}
	z = i + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = z
	d = A
	B = base.B2i32(A == 0)
	goto j
k:
	if B != 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	C = d + 8
	s = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(uint32(al-s) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(C))) = c + s
		f = d + s + 12
		goto o
	}
x:
	goto l
m:
	E = 1
	m.StepsLeft = b - 1
	an = Fn11503(m, l, c, E)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == E {
		O = d
		P = 0
		goto a
	}
	F = an
	goto n
p:
	G = ap
	goto q
r:
	base.MemoryCopy(m, f, j, c)
	goto s
t:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	o = l
	t = r
	u = f
	v = c
z:
	aA = m.G1
	aB = m.G1
	if aB == 2 {
		goto A
	}
	H = 0
B:
	if base.B2i32(aA == 0)|base.B2i32(H == 0) != 0 {
		goto C
	}
	I = o
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = 1
	aU = m.G1
	if aU == K {
		O = f
		P = K
		goto a
	}
	L = J
	goto u
y:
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
	o = aw
	t = ax
	u = ay
	v = az
	goto z
F:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	J = 0
	goto b
A:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = aH
	goto B
C:
	m.StepsLeft = b - 1
	aI = Fn11557(m, o, t, u, v, 2)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto F
	}
	I = aI
	goto D
E:
	J = I
	goto b
w:
	m.StepsLeft = b
	return N
}
func Fn11885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn11578(m, r, q, t, s, 320, u, k)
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
func Fn11918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae, af, e int32
	var i, o, j, x, y, z, A, ag, ah, ai, aj, ak, al, am, p, an int32
	var ao, q, ap, B, aq, ar, h, r, f, k, s, as, C, D, at, au int32
	var av, aw, ax, E, ay, az, l, n, aA, aB, aC, aD, aE, aF, aG, F int32
	var aH, aI, G, H, aJ, I, aK, aL, aM, J, aN, K, aO, aP, aQ, aR int32
	var aS, aT, L, aU, aV, aW, aX, aY, t, u, v, w, aZ, N, a0, a1 int32
	var O, P, Q, R, S, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	var bb int64
	g = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	e = l0
	i = l1
	o = l2
	j = l3
	x = g
	y = g
	z = g
	A = g
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	p = g
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	h = i
	r = x
	f = y
	k = z
	s = A
h:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(p == C) != 0 {
		goto i
	}
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	t = e
	u = h
	v = j
	w = k
l:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 1) != 0 {
		goto m
	}
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 32
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = Y
	i = Z
	o = aa
	j = ab
	x = af
	y = ac
	z = ad
	A = ae
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 32
	m.StepsLeft = b
	return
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
	ao = m.G0
	q = ao - 16
	m.G0 = q
	ap = *(*int32)(unsafe.Add(a, uint32(e+172)))
	B = 8
	aq = *(*int32)(unsafe.Add(a, uint32(i+B)))
	ar = *(*int32)(unsafe.Add(a, uint32(i+4)))
	h = ar
	r = q + B
	f = q
	k = ap
	s = aq
	goto h
i:
	D = 0
	at = m.G1
	if at == 2 {
		goto q
	}
	l = r
	n = j
r:
	aA = m.G1
	if aA == 2 {
		goto s
	}
	F = D
t:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto u
	}
	G = base.B2i32(4294967125 < uint32(n-171))
v:
	if G != 0 {
		goto w
	}
	H = 1
x:
	if H != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
b:
	aX = m.G1
	if aX == 1 {
		O = e
		P = h
		Q = j
		R = k
		S = 0
		goto a
	}
	goto j
q:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+4))
	l = ay
	n = az
	goto r
B:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto b
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto t
u:
	G = D
	goto v
w:
	H = aH
	goto x
y:
	aJ = m.G1
	I = 0
	if base.B2i32(aJ == I)|base.B2i32(F == I) != 0 {
		goto C
	}
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto B
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = n << 1
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[77]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J)+uint32(_consts[78]))))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aN - K
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 27887792
	goto b
k:
	bb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	t = e + 276
	u = s - h
	v = e + 4
	w = h - k
	goto l
m:
	m.StepsLeft = b - 1
	Fn11575(m, v, t, w, u, o, f)
	a = m.M
	b = m.StepsLeft
	N = 1
	a0 = m.G1
	if a0 == N {
		O = t
		P = u
		Q = v
		R = w
		S = N
		goto a
	}
	goto n
o:
	m.G0 = f + 16
	goto p
}
func Fn12011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11874(m, b)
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
	Fn11569(m, r, s, q, p, j)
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
func Fn12147(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
func Fn12364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, d, I, J, K, L, N, O, g, h, i int32
	var j, e, r, P, Q, R, S, T, U, V, l, W, X, s, c, t int32
	var Y, u, n, Z, v, w, aa, ab, o, ac, p, ad, x, ae, y, af int32
	var z, q, ag, A, B, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	var C, aq int64
	k = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	g = l0
	h = l1
	i = l2
	j = l3
	e = l4
	r = k
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	l = k
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	c = r
	t = k
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	n = e
j:
	Z = m.G1
	v = 0
	if base.B2i32(Z == v)|base.B2i32(l == v) != 0 {
		goto k
	}
	o = n
l:
	ac = m.G1
	if ac == 0 {
		q = o
		goto a
	}
	p = o
m:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	z = p
o:
	q = z
a:
	ag = m.G1
	if ag == 0 {
		goto p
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
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = I
	h = J
	i = K
	j = L
	e = N
	r = O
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
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 24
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
	X = m.G0
	s = X - 16
	m.G0 = s
	c = s
	t = base.B2i32(e == 0)
	goto h
i:
	if t != 0 {
		p = e
		goto m
	}
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(1000000 <= uint64(C)) {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		aq = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c))) = aq
		u = base.I32_wrap_i64(C) * 1000
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
		n = u
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 28
	q = -1
	goto a
k:
	w = 0
	m.StepsLeft = b - 1
	aa = Fn12363(m, g, h, i, j, c, w)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		A = n
		B = w
		goto b
	}
	o = aa
	goto l
n:
	x = 0
	m.StepsLeft = b - 1
	ae = Fn12363(m, g, h, i, j, x, x)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		A = p
		B = y
		goto b
	}
	z = ae
	goto o
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn12471(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aO, aP, aQ, aR, aS, k, aT, aU, aV, l, ae, I, aW, d, aX int32
	var aY, aZ, a0, a1, a2, a3, e, a4, af, n, a5, a6, a7, a8, a9, f int32
	var ba, bb, bc, bd, be, g, J, ag, ah, o, bf, bg, bh, bi, bj, bk int32
	var bl, p, bm, bn, ai, q, h, bo, i, bp, aj, ak, bq, br, K, bs int32
	var r, al, bt, bu, s, t, bv, bw, am, bx, an, u, ao, ap, by, aq int32
	var L, N, bz, bA, v, bB, bC, bD, ar, as, bE, O, P, Q, R, bF int32
	var bG, bH, bI, bJ, bK, j, bL, bM, bN, at, bO, c, bP, bQ, au, av int32
	var bR, aw, bS, bT, bU, bV, bW, ax, bX, w, bY, bZ, b0, b1, b2, b3 int32
	var b4, ay, b5, b6, az, b7, aA, b8, b9, x, ca, S, cb, cc, cd, ce int32
	var cf, cg, ch, aB, ci, cj, ck, T, aC, cl, U, cm, y, cn, co, z int32
	var cp, cq, cr, cs, ct, cu, cv, cw, A, cx, cy, cz, cA, cB, cC, cD int32
	var V, cE, aD, cF, cG, cH, aE, cI, W, cJ, aF, cK, cL, cM, cN, cO int32
	var aG, cP, cQ, cR, cS, cT, X, cU, aH, cV, Y, Z, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, B, c4, c5, c6, c7, c8, c9, da, aa, db, aI, dc int32
	var dd, de, aJ, df, ab, dg, aK, dh, di, dj, dk, dl, aL, dm, dn, do int32
	var dp, dq, ac, dr, aM, aN, ds, C, D, E, dt, du, dv, dw, dx, dy int32
	var F, dz, dA, dB int32
	var dC, ad, dD, G int64
	H = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	l = l0
	ad = l1
	ae = H
	I = H
k:
	aW = m.G1
	if aW != 0 {
		goto l
	}
	d = -1
m:
	aX = m.G1
	if aX == 2 {
		goto n
	}
	e = H
o:
	a4 = m.G1
	af = 0
	if base.B2i32(a4 == af)|base.B2i32(e == af) != 0 {
		goto p
	}
	c = l
q:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto r
	}
	au = base.B2i32(c < 0)
s:
	if au != 0 {
		goto t
	}
	av = 1
u:
	if av != 0 {
		goto v
	}
	aN = d
w:
	ds = m.G1
	if ds == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dC = *(*int64)(unsafe.Add(a, uint32(k)+4))
	l = aT
	ad = dC
	ae = aU
	I = aV
	goto k
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = E
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = I
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	m.StepsLeft = b
	return 0
l:
	d = ae
	goto m
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = a3
	goto o
p:
	n = 0
	a5 = m.G1
	if a5 == 2 {
		goto y
	}
	g = l
	J = 268435456
	ag = n
	ah = n
	o = n
z:
	bf = m.G1
	if bf == 2 {
		goto A
	}
	p = n
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	q = ag
	h = ah
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	i = q
F:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(p == aj) != 0 {
		goto G
	}
	K = g
H:
	bs = m.G1
	if bs == 0 {
		u = K
		ao = i
		ap = o
		goto I
	}
	r = K
	al = i
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	s = al
	t = o
L:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(p == 1) != 0 {
		goto M
	}
	an = r
N:
	u = an
	ao = s
	ap = t
I:
	by = m.G1
	if by == 0 {
		goto O
	}
	L = ao
	N = ap
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	v = L
R:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(p == 2) != 0 {
		goto S
	}
	ar = v
T:
	as = ar
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bO = m.G1
	if bO == 1 {
		C = l
		D = d
		E = 0
		goto a
	}
	c = at
	goto q
y:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ba
	J = be
	ag = bb
	ah = bc
	o = bd
	goto z
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = R
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	at = 0
	goto f
A:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	p = bl
	goto B
C:
	bn = m.G0
	ai = bn - 16
	m.G0 = ai
	q = 0
	h = ai
	goto D
E:
	if q != 0 {
		r = g
		al = q
		goto J
	}
	i = h + 12
	goto F
G:
	ak = 1
	m.StepsLeft = b - 1
	bq = Fn12442(m, g, i, 28744596, 28744600, ak)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == ak {
		O = g
		P = i
		Q = o
		R = 0
		goto b
	}
	K = bq
	goto H
K:
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	s = h + 12
	t = bu
	goto L
M:
	m.StepsLeft = b - 1
	bw = Fn12469(m, r, s, 28744596, t)
	a = m.M
	b = m.StepsLeft
	am = 1
	bx = m.G1
	if bx == am {
		O = r
		P = s
		Q = t
		R = am
		goto b
	}
	an = bw
	goto N
O:
	aq = -1
	L = aq
	N = base.B2i32(u != aq)
	goto P
Q:
	if N != 0 {
		bA = *(*int32)(unsafe.Add(a, _consts[42]))
		v = bA
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 44
	as = L
	goto U
S:
	m.StepsLeft = b - 1
	bC = Fn12423(m, u, v, J)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = u
		P = v
		Q = N
		R = 2
		goto b
	}
	ar = bC
	goto T
V:
	m.G0 = h + 16
	at = as
	goto f
r:
	au = I
	goto s
t:
	av = bP
	goto u
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	U = d
X:
	cm = m.G1
	if cm != 0 {
		goto Y
	}
	y = base.B2i32(U == 0)
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	z = y
ab:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	aH = c
ad:
	cV = m.G1
	if cV == 0 {
		goto ae
	}
	Y = aH
	Z = z
af:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
	aM = Z
ah:
	aN = aM
	goto w
W:
	aw = 0
	bS = m.G1
	if bS == 2 {
		goto ai
	}
	w = c
	G = ad
aj:
	bY = m.G1
	if bY == 2 {
		goto ak
	}
	ay = aw
al:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto am
	}
	az = base.B2i32(0 <= G)
an:
	if b5|az == 0 {
		goto ao
	}
	b7 = m.G1
	aA = 0
	if base.B2i32(b7 == aA)|base.B2i32(ay == aA) != 0 {
		goto ap
	}
	x = w
aq:
	ca = m.G1
	if ca == 0 {
		goto ar
	}
	S = x
g:
	cb = m.G1
	if cb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = 1
	cl = m.G1
	if cl == aC {
		C = c
		D = d
		E = aC
		goto a
	}
	U = T
	goto X
ai:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ax)))
	dD = *(*int64)(unsafe.Add(a, uint32(ax)+4))
	w = bX
	G = dD
	goto aj
at:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = w
	*(*int64)(unsafe.Add(a, uint32(aB)+4)) = G
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	T = 0
	goto c
ak:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ay = b4
	goto al
am:
	az = aw
	goto an
ao:
	S = 28
	goto g
ap:
	m.StepsLeft = b - 1
	b8 = Fn12396(m, w, G)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto at
	}
	x = b8
	goto aq
ar:
	if x != 0 {
		S = x
		goto g
	}
	T = 0
	goto c
as:
	*(*int32)(unsafe.Add(a, _consts[43])) = S
	T = -1
	goto c
Y:
	y = U
	goto Z
aa:
	if y != 0 {
		Y = c
		Z = y
		goto af
	}
	co = *(*int32)(unsafe.Add(a, _consts[43]))
	z = co
	goto ab
ac:
	cq = m.G1
	if cq == 2 {
		goto au
	}
	A = c
av:
	cx = m.G1
	if cx == 2 {
		goto aw
	}
	V = 0
ax:
	cE = m.G1
	aD = 0
	if base.B2i32(cE == aD)|base.B2i32(V == aD) != 0 {
		goto ay
	}
az:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(V == 1) != 0 {
		goto aA
	}
	W = A
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		C = c
		D = z
		E = 2
		goto a
	}
	aH = X
	goto ad
au:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	A = cw
	goto av
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aF
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aG
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = A
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aG
	X = 0
	goto d
aw:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	V = cD
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn12467(m)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aF = 0
		goto h
	}
	goto az
aA:
	m.StepsLeft = b - 1
	cH = Fn12391(m, A)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cI = m.G1
	if cI == aE {
		aF = aE
		goto h
	}
	W = cH
	goto aB
aC:
	if W != 0 {
		*(*int32)(unsafe.Add(a, _consts[43])) = W
		X = -1
		goto d
	}
	X = 0
	goto d
ae:
	*(*int32)(unsafe.Add(a, _consts[43])) = z
	m.StepsLeft = b
	return -1
ag:
	cX = m.G1
	if cX == 2 {
		goto aD
	}
	B = Y
aE:
	c4 = m.G1
	if c4 == 2 {
		goto aF
	}
	aa = 0
aG:
	db = m.G1
	aI = 0
	if base.B2i32(db == aI)|base.B2i32(aa == aI) != 0 {
		goto aH
	}
aI:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aa == 1) != 0 {
		goto aJ
	}
	ab = B
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dr = m.G1
	if dr == 1 {
		C = Y
		D = Z
		E = 3
		goto a
	}
	aM = ac
	goto ah
aD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	B = c3
	goto aE
i:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aK
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aL
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = B
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + aL
	ac = 0
	goto e
aF:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aa = da
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn12467(m)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aK = 0
		goto i
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn12391(m, B)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	df = m.G1
	if df == aJ {
		aK = aJ
		goto i
	}
	ab = de
	goto aK
aL:
	if ab != 0 {
		*(*int32)(unsafe.Add(a, _consts[43])) = ab
		ac = -1
		goto e
	}
	ac = 0
	goto e
x:
	m.StepsLeft = b
	return aN
}
