package p135

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p125"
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
		c = 18890592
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
	Q = Fn9710(m, j, 0, 18890472)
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
	Fn9731(m)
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
func Fn76(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, S, T, U, V, W, g, X, Y, Z, aa, ab, c, A, u, d int32
	var E, ac, ad, ae, af, ag, ah, ai, e, aj, f, ak, v, w, h, al int32
	var F, am, G, an, ao, ap, H, x, aq, I, J, B, i, j, ar, y int32
	var C, D, as, K, at, au, L, av, N, aw, O, z, ax, ay, az, k int32
	var l, n, aA, aB, aC, P, Q, R, aD, aE, aF, o, p, q, r, aG int32
	var aH, aI, aJ, aK, aL, s, aM, aN, aO int32
	t = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	A = l1
	u = t
	d = t
	E = t
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	e = t
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = u
	h = f
j:
	al = m.G1
	if h != 0 {
		goto k
	}
	F = 1
l:
	if F != 0 {
		goto m
	}
	x = w
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	B = x
	i = d
	j = h
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	D = B
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	L = D
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	z = L
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	k = z
	l = i
	n = j
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	P = k
	Q = l
	R = n
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = X
	A = Y
	u = Z
	d = ab
	E = aa
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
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
	e = ai
	goto f
g:
	f = E
	goto h
i:
	if f != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	if c&3 != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&2048 != 0 {
		k = v
		l = d
		n = f
		goto b
	}
	w = v
	h = base.B2i32(v&16415 != 16389)
	goto j
k:
	F = al
	goto l
m:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(e == G) != 0 {
		goto I
	}
J:
	ao = m.G1
	if ao != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ap
L:
	x = H
	goto n
I:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = w
		p = d
		q = h
		r = 0
		goto a
	}
	goto J
K:
	H = w
	goto L
o:
	if x&31 != 12 {
		P = x
		Q = d
		R = h
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	B = J
	i = I
	j = J
	goto p
q:
	y = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17187356 {
		L = y
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if C != 0 {
		y = C
		goto M
	}
	D = C
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, j, 17187356)
	a = m.M
	b = m.StepsLeft
	K = 1
	at = m.G1
	if at == K {
		o = D
		p = i
		q = j
		r = K
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = c + 20
	if i&1 != 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw
O:
	z = O
	goto x
N:
	O = N
	goto O
y:
	m.StepsLeft = b - 1
	Fn92(m, z, A, c, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		o = z
		p = i
		q = j
		r = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		o = k
		p = l
		q = n
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16862408)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = P
		p = Q
		q = R
		r = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, S, T, U, V, W, g, X, Y, Z, aa, ab, c, A, u, d int32
	var E, ac, ad, ae, af, ag, ah, ai, e, aj, f, ak, v, w, h, al int32
	var F, am, G, an, ao, ap, H, x, aq, I, J, B, i, j, ar, y int32
	var C, D, as, K, at, au, L, av, N, aw, O, z, ax, ay, az, k int32
	var l, n, aA, aB, aC, P, Q, R, aD, aE, aF, o, p, q, r, aG int32
	var aH, aI, aJ, aK, aL, s, aM, aN, aO int32
	t = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	A = l1
	u = t
	d = t
	E = t
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	e = t
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	w = u
	h = f
j:
	al = m.G1
	if h != 0 {
		goto k
	}
	F = 1
l:
	if F != 0 {
		goto m
	}
	x = w
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	B = x
	i = d
	j = h
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	D = B
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	L = D
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	z = L
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	k = z
	l = i
	n = j
b:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	P = k
	Q = l
	R = n
E:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = X
	A = Y
	u = Z
	d = ab
	E = aa
	goto d
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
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
	e = ai
	goto f
g:
	f = E
	goto h
i:
	if f != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	if c&3 != 0 {
		k = u
		l = d
		n = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&2048 != 0 {
		k = v
		l = d
		n = f
		goto b
	}
	w = v
	h = base.B2i32(v&16415 != 16389)
	goto j
k:
	F = al
	goto l
m:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(e == G) != 0 {
		goto I
	}
J:
	ao = m.G1
	if ao != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ap
L:
	x = H
	goto n
I:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = w
		p = d
		q = h
		r = 0
		goto a
	}
	goto J
K:
	H = w
	goto L
o:
	if x&31 != 12 {
		P = x
		Q = d
		R = h
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	B = J
	i = I
	j = J
	goto p
q:
	y = B
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17198544 {
		L = y
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if C != 0 {
		y = C
		goto M
	}
	D = C
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, j, 17198544)
	a = m.M
	b = m.StepsLeft
	K = 1
	at = m.G1
	if at == K {
		o = D
		p = i
		q = j
		r = K
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	N = c + 20
	if i&1 != 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw
O:
	z = O
	goto x
N:
	O = N
	goto O
y:
	m.StepsLeft = b - 1
	Fn178(m, z, c, A)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		o = z
		p = i
		q = j
		r = 2
		goto a
	}
	goto z
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		o = k
		p = l
		q = n
		r = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16868816)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = P
		p = Q
		q = R
		r = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, aZ, a0, a1, a2, a3, r, a4, a5, a6, a7, f, j, av, aw, a8 int32
	var a9, ba, bb, bc, bd, be, s, bf, t, D, bg, bh, S, ax, bi, bj int32
	var u, E, g, k, bk, ay, bl, bm, l, bn, bo, az, aA, bp, aB, bq int32
	var br, bs, bt, bu, T, bv, bw, c, aC, bx, by, bz, bA, bB, bC, bD int32
	var n, bE, U, bF, bG, aD, aE, V, bH, aF, bI, bJ, aG, bK, bL, o int32
	var bM, bN, aH, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aI, bX, bY, aJ int32
	var bZ, v, w, b0, b1, b2, b3, b4, b5, W, b6, b7, b8, aK, b9, ca int32
	var F, cb, aL, aM, aN, X, Y, cc, x, cd, ce, cf, cg, ch, y, ci int32
	var cj, ck, cl, cm, z, p, aO, aP, Z, cn, co, cp, cq, cr, cs, ct int32
	var G, cu, cv, aQ, cw, cx, aa, e, cy, H, cz, aR, cA, cB, I, cC int32
	var cD, J, cE, cF, aS, cG, ab, cH, cI, cJ, ac, ad, ae, cK, aT, cL int32
	var cM, cN, af, ag, ah, ai, aj, cO, cP, cQ, cR, cS, cT, A, cU, cV int32
	var cW, cX, ak, cY, aU, aV, al, cZ, K, am, an, ao, c0, aW, c1, c2 int32
	var L, N, O, P, Q, c3, c4, c5, c6, c7, c8, B, c9, da, db int32
	var dc, h, dd, i, de, df, ap, aq, dg, ar, as, aX, dh, C, q, d float64
	var aY, at, R float64
	_ = cL
	au = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	f = l0
	j = l1
	av = l2
	aw = au
	h = float64(0)
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	s = au
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	t = av
	D = aw
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	u = f
	E = j
	g = t
	k = D
q:
	bk = m.G1
	ay = 0
	if base.B2i32(bk == ay)|base.B2i32(s == ay) != 0 {
		goto r
	}
	l = E
s:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto t
	}
	az = base.B2i32(l&-3 == 0)
u:
	if az != 0 {
		goto v
	}
	aA = 1
w:
	if aA != 0 {
		goto x
	}
	al = u
	aY = h
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	K = al
	am = l
	an = g
	ao = k
	at = aY
e:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(s == 3) != 0 {
		goto A
	}
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dc = *(*float64)(unsafe.Add(a, uint32(r)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = a4
	j = a7
	av = a5
	aw = a6
	h = dc
	goto k
c:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = Q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = P
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	m.StepsLeft = b
	return 0
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	s = be
	goto m
n:
	t = 1
	D = base.B2i32(f <= 0)
	goto o
p:
	if D != 0 {
		K = f
		am = j
		an = t
		ao = D
		at = h
		goto e
	}
	if f != 1 {
		goto D
	}
	S = 4598323
	ax = t
E:
	if ax == 0 {
		K = f
		am = j
		an = t
		ao = S
		at = h
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, _consts[11]))
	u = 0
	E = bj
	g = bi
	k = S
	goto q
D:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = bh
	ax = base.B2i32(f == 2)
	goto E
r:
	m.StepsLeft = b - 1
	bl = Fn6075(m, g, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		L = u
		N = E
		O = g
		P = k
		R = h
		Q = 0
		goto c
	}
	l = bl
	goto s
t:
	az = l
	goto u
v:
	aA = bn
	goto w
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	d = h
G:
	ca = m.G1
	if ca != 0 {
		goto H
	}
	F = base.F64_ne(d, d)
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	Y = F
K:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(s == 2) != 0 {
		goto L
	}
M:
	ak = Y
f:
	cY = m.G1
	if cY != 0 {
		goto N
	}
	if g != 2 {
		goto O
	}
	aU = 0
P:
	aV = aU
Q:
	al = aV
	aY = d
	goto y
F:
	aB = 0
	bq = m.G1
	if bq == 2 {
		goto R
	}
	c = k
	aC = aB
	i = float64(0)
S:
	bx = m.G1
	if bx == 2 {
		goto T
	}
	n = aB
U:
	bE = m.G1
	if bE != 0 {
		goto V
	}
	U = base.B2i32(c == 0)
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	V = U
Y:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(n == aF) != 0 {
		goto Z
	}
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	aG = V
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	o = aG
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
ag:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 1) != 0 {
		goto ah
	}
	ap = i
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	aq = ap
ak:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 2) != 0 {
		goto al
	}
	ar = aq
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	as = ar
ao:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 3) != 0 {
		goto ap
	}
aq:
	bV = m.G1
	if bV == 0 {
		goto ar
	}
	aX = as
as:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 4) != 0 {
		goto at
	}
	aJ = c
au:
	bZ = m.G1
	if bZ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = 1
	b9 = m.G1
	if b9 == aK {
		L = u
		N = l
		O = g
		P = k
		R = h
		Q = aK
		goto c
	}
	d = q
	goto G
R:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dd = *(*float64)(unsafe.Add(a, uint32(T)+8))
	c = bv
	aC = bw
	i = dd
	goto S
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = C
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	q = float64(0)
	goto a
T:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	n = bD
	goto U
V:
	U = aC
	goto W
X:
	if U == 0 {
		goto aw
	}
ax:
	aD = 0
	aE = base.B2i32(c&1 == aD)
	if aE == aD {
		goto ay
	}
	V = aE
	goto Y
aw:
	bG = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aG = bG
		goto ac
	}
	goto ax
ay:
	q = base.F64_convert_i32_s(c >> 1)
	goto a
Z:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		v = V
		C = i
		w = 0
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bL&31 - 4
	goto ae
af:
	switch o {
	case 0:
		goto az
	case 1:
		as = i
		goto ao
	default:
		aX = i
		goto as
	case 6:
	case 11:
		aq = i
		goto ak
	}
	goto ag
az:
	de = *(*float64)(unsafe.Add(a, uint32(c+12)))
	q = de
	goto a
ah:
	m.StepsLeft = b - 1
	df = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bO = m.G1
	if bO == aH {
		v = o
		C = i
		w = aH
		goto b
	}
	ap = df
	goto ai
aj:
	q = ap
	goto a
al:
	m.StepsLeft = b - 1
	dg = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		v = o
		C = aq
		w = 2
		goto b
	}
	ar = dg
	goto am
an:
	q = ar
	goto a
ap:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		v = o
		C = as
		w = 3
		goto b
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aI = 4
	m.StepsLeft = b - 1
	bX = Fn6094(m, c, aI, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		v = o
		C = aX
		w = aI
		goto b
	}
	aJ = bX
	goto au
av:
	dh = *(*float64)(unsafe.Add(a, uint32(aJ+12)))
	q = dh
	goto a
H:
	F = u
	goto I
J:
	if F != 0 {
		X = F
		goto g
	}
	aL = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if aL != 0 {
		ak = aL
		goto f
	}
	aM = base.F64_lt(d, float64(2.298874e+06))
	if aM != 0 {
		X = aM
		goto g
	}
	aN = base.B2i32(base.F64_gt(d, float64(2.426355e+06)) == 0)
	if base.F64_gt(d, float64(2.426355e+06)) == 0 {
		ak = aN
		goto f
	}
	X = aN
g:
	Y = X
	goto K
L:
	x = 0
	cd = m.G1
	if cd == 2 {
		goto aA
	}
	z = 16899092
	p = x
	aO = x
	aP = x
	Z = x
aB:
	cn = m.G1
	if cn == 2 {
		goto aC
	}
	G = x
aD:
	cu = m.G1
	if cu == 0 {
		goto aE
	}
	aa = aO
	e = aP
aF:
	cy = m.G1
	if cy == 0 {
		goto aG
	}
	H = aa
aH:
	cz = m.G1
	aR = 0
	if base.B2i32(cz == aR)|base.B2i32(G == aR) != 0 {
		goto aI
	}
	I = H
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	J = Z
aL:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(G == 1) != 0 {
		goto aM
	}
	ab = p
aN:
	cH = m.G1
	if cH == 0 {
		goto aO
	}
	ac = z
	ad = ab
	ae = I
aP:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(G == 2) != 0 {
		goto aQ
	}
h:
	cN = m.G1
	if cN == 0 {
		goto aR
	}
i:
	cX = m.G1
	if cX == 1 {
		L = Y
		N = l
		O = g
		P = k
		R = d
		Q = 2
		goto c
	}
	goto M
aA:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = ci
	p = cm
	aO = cj
	aP = ck
	Z = cl
	goto aB
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aj
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ai
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto i
aC:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto aD
aE:
	cv = m.G0
	aQ = cv - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	cw = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aa = base.B2i32(cx&-3 == 0)
	e = aQ
	goto aF
aG:
	if aa != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	H = e + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	cA = Fn8830(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		af = z
		ag = p
		ah = H
		ai = Z
		aj = 0
		goto d
	}
	I = cA
	goto aJ
aK:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = cD
	goto aL
aM:
	m.StepsLeft = b - 1
	cF = Fn4000(m, 0, I, J, z, p)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cG = m.G1
	if cG == aS {
		af = z
		ag = p
		ah = I
		ai = J
		aj = aS
		goto d
	}
	ab = cF
	goto aN
aO:
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = cI
	ad = cJ
	ae = e + 12
	goto aP
aQ:
	aT = 1
	m.StepsLeft = b - 1
	cL = Fn8712(m, ac, ad, aT, ae)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aT {
		af = ac
		ag = ad
		ah = ae
		ai = J
		aj = 2
		goto d
	}
	goto h
aR:
	m.G0 = e + 16
	goto i
N:
	aV = ak
	goto Q
O:
	aU = 6
	goto P
z:
	m.StepsLeft = b
	return al
A:
	aW = 1
	m.StepsLeft = b - 1
	Fn8601(m, K, aW, 2)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == aW {
		L = K
		N = am
		O = an
		P = ao
		R = at
		Q = 3
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn369(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, d, s, T, U, V, W, D, X, Y, Z, aa, ab, ac, ad, E int32
	var aZ, a0, ae, af, ag, a1, ah, c, e, h, t, u, v, l, ai, F int32
	var n, a2, f, a3, a4, a5, aj, ak, a6, o, al, a7, a8, G, am, an int32
	var ao, H, a9, ap, ba, bb, bc, bd, I, be, bf, bg, bh, i, bi, aq int32
	var ar, as, at, bj, bk, J, w, au, bl, bm, av, aw, j, x, y, z int32
	var p, ax, K, q, bn, g, bo, bp, bq, ay, az, br, r, aA, bs, bt int32
	var L, aB, aC, aD, N, bu, aE, bv, bw, bx, by, O, bz, bA, bB, bC int32
	var k, bD, A, bE, bF, P, aF, aG, aH, B, aI, bG, bH, aJ, aK, aL int32
	var Q, aM, bI, bJ, aN, bK, bL, R, aO int32
	var C, aP, aQ, aR, aS, aT, aU, S, aV, aW float64
	var aX int64
	aY = m.G0
	d = aY - 32
	m.G0 = d
	s = l0 - 3
	T = d + 12
	U = d + 8
	V = d + 4
	C = base.F64_convert_i32_s(s)
	if uint32(s-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(l1, C) == 0)&base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	W = s << 2
	D = W - 6884477
	if D < 0 {
		goto d
	}
	aa = 146097
	ab = base.I32_div_u_s(D, aa)
	ac = D - ab*aa
	ad = ab
e:
	aX = base.I64_extend_i32_u(ac|3) * 2939745
	E = base.I32_wrap_i64(aX)
	aZ = base.B2i32(3598247879 < uint32(E))
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_wrap_i64(int64(uint64(aX)>>32)) + ad*100 + aZ
	a0 = base.I32_div_u_s(E, int32(11758980))
	ae = a0*2141 + 197913
	af = int32(uint32(ae) >> 16)
	if 3598247879 < uint32(E) {
		goto f
	}
	ag = af
g:
	*(*int32)(unsafe.Add(a, uint32(U))) = ag
	a1 = base.I32_div_u_s(ae&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(V))) = a1 + 1
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = c + 1
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	aq = c * 1461
	ar = 2
	if c < 0 {
		goto j
	}
	as = int32(uint32(aq) >> (uint(ar) % 32))
k:
	if c < 0 {
		goto l
	}
	bk = base.I32_div_u_s(c, int32(100))
	J = bk
m:
	w = as - J + J>>2 + 1721426
n:
	au = w + 3
	if w <= -4 {
		goto o
	}
	bm = base.I32_rem_u_s(au, int32(7))
	av = bm
p:
	aw = au - av
	if l0 < aw {
		goto q
	}
	aK = aw
	aL = e
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	Q = l0 - aK
	if Q < 0 {
		goto s
	}
	bJ = base.I32_div_u_s(Q, int32(7))
	aN = bJ
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN + 1
	if l0 <= -2 {
		goto u
	}
	bL = base.I32_rem_u_s(l0+1, int32(7))
	R = bL
v:
	if R != 0 {
		goto w
	}
	aO = 7
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	if base.F64_gt(l1, C) != 0 {
		goto y
	}
	aP = base.F64_floor(base.F64_div(base.F64_add(C, float64(-1.86721625e+06)), float64(36524.25)))
	aQ = base.F64_sub(base.F64_add(aP, base.F64_convert_i32_s(s+1)), base.F64_floor(base.F64_mul(aP, float64(0.25))))
z:
	aR = base.F64_add(aQ, float64(1524))
	aS = float64(365.25)
	aT = base.F64_floor(base.F64_div(base.F64_add(aR, float64(-122.1)), aS))
	aU = base.F64_sub(aR, base.F64_floor(base.F64_mul(aT, aS)))
	S = base.F64_floor(base.F64_div(aU, float64(30.6001)))
	ah = base.F64_le(S, float64(13))
	if ah != 0 {
		goto A
	}
	aV = float64(-4715)
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_trunc_sat_f64_s(base.F64_add(aT, aV))
	if ah != 0 {
		goto C
	}
	aW = float64(-13)
D:
	*(*int32)(unsafe.Add(a, uint32(U))) = base.I32_trunc_sat_f64_s(base.F64_add(S, aW))
	*(*int32)(unsafe.Add(a, uint32(V))) = base.I32_trunc_sat_f64_s(base.F64_sub(aU, base.F64_floor(base.F64_mul(S, float64(30.6001)))))
	goto h
d:
	X = 6884476 - W
	Y = 146097
	Z = base.I32_div_u_s(X, Y)
	ac = Z*Y - X + 146096
	ad = Z ^ -1
	goto e
f:
	ag = af - 12
	goto g
y:
	aQ = C
	goto z
A:
	aV = float64(-4716)
	goto B
C:
	aW = float64(-1)
	goto D
i:
	h = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	u = d + 28
	v = d + 24
	l = d + 20
	ai = 16
	F = d + ai
	n = 0
	a2 = m.G0
	f = a2 - ai
	m.G0 = f
	if h < 0 {
		goto F
	}
	I = h
G:
	m.StepsLeft = b - 1
	Fn373(m, e, t, I, l1, l, F)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn367(m, be, l1, f+4, u, v)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bf != e {
		i = n
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg != t {
		i = n
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	i = base.B2i32(bh == I)
a:
	m.G0 = f + 16
	if i == 0 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = bi
	goto n
J:
	i = n
	goto a
F:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto K
	}
	a3 = base.I32_rem_s(e, int32(100))
	if e&3 == 0 {
		goto L
	}
M:
	if e < 0 {
		goto N
	}
	a5 = base.I32_rem_u_s(e, int32(400))
	aj = a5
O:
	ak = base.B2i32(aj == 0)
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak*52)+uint32(_consts[14])))
	o = e - 1
	if o < 0 {
		goto Q
	}
	a8 = base.I32_div_u_s(o, int32(100))
	G = a8
R:
	am = o * 1461
	an = 2
	if o < 0 {
		goto S
	}
	ao = int32(uint32(am) >> (uint(an) % 32))
T:
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + (306 + ao) - G + G>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
U:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn367(m, h+ba+1, l1, f+4, u, v)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bb != e {
		i = n
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if bc != t {
		i = n
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	I = bd
	goto G
K:
	H = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a9 = Fn388(m, e, t, H^31, l1, f+12, f+8, l, F)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto U
	}
	ap = H + 1
	if ap != 30 {
		H = ap
		goto V
	}
	goto J
L:
	if a3 != 0 {
		ak = 1
		goto P
	}
	goto M
N:
	a4 = base.I32_rem_u_s(e^-1, int32(400))
	aj = 399 - a4
	goto O
Q:
	al = -1
	a7 = base.I32_div_u_s(o^al, int32(100))
	G = a7 ^ al
	goto R
S:
	ao = am >> (uint(an) % 32)
	goto T
H:
	if h != 30 {
		h = h + 1
		goto E
	}
	goto I
j:
	as = aq >> (uint(ar) % 32)
	goto k
l:
	at = -1
	bj = base.I32_div_u_s(c^at, int32(100))
	J = bj ^ at
	goto m
o:
	bl = base.I32_rem_u_s(-4-w, int32(7))
	av = 6 - bl
	goto p
q:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto W
	}
	A = c - 1
	if A < 0 {
		goto X
	}
	bF = base.I32_div_u_s(A, int32(100))
	P = bF
Y:
	aF = A * 1461
	aG = 2
	if A < 0 {
		goto Z
	}
	aH = int32(uint32(aF) >> (uint(aG) % 32))
aa:
	B = aH - P + P>>2 + 1721426
ab:
	aI = B + 3
	if B <= -4 {
		goto ac
	}
	bH = base.I32_rem_u_s(aI, int32(7))
	aJ = bH
ad:
	aK = aI - aJ
	aL = c
	goto r
W:
	j = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = d + 28
	z = d + 24
	p = d + 20
	ax = 16
	K = d + ax
	q = 0
	bn = m.G0
	g = bn - ax
	m.G0 = g
	if j < 0 {
		goto af
	}
	O = j
ag:
	m.StepsLeft = b - 1
	Fn373(m, c, x, O, l1, p, K)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn367(m, bz, l1, g+4, y, z)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bA != c {
		k = q
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if bB != x {
		k = q
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	k = base.B2i32(bC == O)
b:
	m.G0 = g + 16
	if k == 0 {
		goto ah
	}
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = bD
	goto ab
aj:
	k = q
	goto b
af:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ak
	}
	bo = base.I32_rem_s(c, int32(100))
	if c&3 == 0 {
		goto al
	}
am:
	if c < 0 {
		goto an
	}
	bq = base.I32_rem_u_s(c, int32(400))
	ay = bq
ao:
	az = base.B2i32(ay == 0)
ap:
	br = *(*int32)(unsafe.Add(a, uint32(az*52)+uint32(_consts[14])))
	r = c - 1
	if r < 0 {
		goto aq
	}
	bt = base.I32_div_u_s(r, int32(100))
	L = bt
ar:
	aB = r * 1461
	aC = 2
	if r < 0 {
		goto as
	}
	aD = int32(uint32(aB) >> (uint(aC) % 32))
at:
	*(*int32)(unsafe.Add(a, uint32(p))) = br + (306 + aD) - L + L>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
au:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn367(m, j+bv+1, l1, g+4, y, z)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw != c {
		k = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if bx != x {
		k = q
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	O = by
	goto ag
ak:
	N = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bu = Fn388(m, c, x, N^31, l1, g+12, g+8, p, K)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto au
	}
	aE = N + 1
	if aE != 30 {
		N = aE
		goto av
	}
	goto aj
al:
	if bo != 0 {
		az = 1
		goto ap
	}
	goto am
an:
	bp = base.I32_rem_u_s(c^-1, int32(400))
	ay = 399 - bp
	goto ao
aq:
	aA = -1
	bs = base.I32_div_u_s(r^aA, int32(100))
	L = bs ^ aA
	goto ar
as:
	aD = aB >> (uint(aC) % 32)
	goto at
ah:
	if j != 30 {
		j = j + 1
		goto ae
	}
	goto ai
X:
	bE = base.I32_div_u_s(0-c, int32(100))
	P = bE ^ -1
	goto Y
Z:
	aH = aF >> (uint(aG) % 32)
	goto aa
ac:
	bG = base.I32_rem_u_s(-4-B, int32(7))
	aJ = 6 - bG
	goto ad
s:
	aM = -1
	bI = base.I32_div_u_s(Q^aM, int32(7))
	aN = bI ^ aM
	goto t
u:
	bK = base.I32_rem_u_s(-2-l0, int32(7))
	R = 6 - bK
	goto v
w:
	aO = R
	goto x
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, p, f, q, k, r, s, g, t, l, u, n, v, w, x, o int32
	var y, d, h, i, j, b int32
	var e int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto f
	}
	if uint32((c-97)&255) <= 25 {
		goto g
	}
	n = c & 240
	switch n - 208 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto c
	case 16:
		goto i
	default:
	}
	if n != 192 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = v + 32
b:
	h = d
	i = 1
	j = 8
d:
	*(*int32)(unsafe.Add(a, uint32(j+l3))) = h
	b = i
a:
	return b
e:
	h = 223
	i = 2
	j = 28
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = p + 32
	f = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 83 {
		b = f
		goto a
	}
	k = l1 + 1
	if uint32(l2) <= uint32(k) {
		b = f
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r|32 != 115 {
		b = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967298
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s - 32
	g = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 115 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 4294967298
	goto e
c:
	o = 0
	if uint32(c) < 240 {
		b = o
		goto a
	}
	switch c - 247 {
	case 0, 8:
		b = o
		goto a
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = y - 32
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = x - 32
	goto b
h:
	switch c - 215 {
	case 0:
		b = 0
		goto a
	default:
	case 8:
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = w + 32
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+68)) = 83
	e = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 493921239155
	*(*int64)(unsafe.Add(a, uint32(l3))) = e
	h = 115
	i = 4
	j = 72
	goto d
}
func Fn775(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, u, ag, ah, ai, c, A, B, aj, ak, al int32
	var am, an, ao, ap, i, aq, v, ar, C, k, e, D, E, as, at, au int32
	var av, aw, F, G, ax, ay, az, H, d, aA, I, l, J, K, L, n int32
	var N, O, P, o, Q, R, S, p, f, aB, aC, w, j, aD, T, aE int32
	var aF, aG, U, aH, x, V, y, g, aI, aJ, aK, W, q, X, Y, aL int32
	var aM, aN, Z, aa, aO, aP, aQ, r, s, t, aR, aS, aT, aU, aV, aW int32
	var z, aX, aY, aZ int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	c = l0
	A = h
	B = h
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	i = h
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	k = A
	e = B
	D = h
	E = h
i:
	as = m.G1
	if as == 0 {
		goto j
	}
k:
	aw = m.G1
	F = 0
	if base.B2i32(aw == F)|base.B2i32(i == F) != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	H = e
o:
	d = H
b:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	p = k
	f = d
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	j = p
s:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	U = j
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	V = U
y:
	y = V
	g = f
c:
	aI = m.G1
	aJ = m.G1
	if aJ != 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	W = int32(uint32(aK) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = W
	q = W
	X = base.B2i32(g&256 == 0)
A:
	if X != 0 {
		goto B
	}
	Y = 1
C:
	if Y != 0 {
		goto D
	}
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	Z = q
	aa = g
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
	m.StepsLeft = b
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = ag
	A = ai
	B = ah
	goto e
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = ap
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	C = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = ar
	e = v
	D = base.B2i32(C == 0)
	E = C
	goto i
j:
	if D != 0 {
		d = e
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if at == av {
		d = e
		goto b
	}
	goto k
l:
	G = 0
	m.StepsLeft = b - 1
	Fn6343(m, c, 16805652, G)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = k
		s = e
		t = G
		goto a
	}
	goto m
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)+128))
	H = az
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 <= uint32(I) {
		goto K
	}
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(L) {
		goto M
	}
N:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 2 <= uint32(P) {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = k
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	p = S & 16384
	f = S
	goto q
K:
	l = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn4615(m, l)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(J) {
		l = J
		goto Q
	}
	goto L
R:
	m.StepsLeft = b - 1
	Fn4615(m, K)
	a = m.M
	b = m.StepsLeft
	goto S
M:
	n = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if O != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn4615(m, n)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(N) {
		n = N
		goto T
	}
	goto N
U:
	m.StepsLeft = b - 1
	Fn4615(m, O)
	a = m.M
	b = m.StepsLeft
	goto V
O:
	o = P
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn4615(m, o)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(Q) {
		o = Q
		goto W
	}
	goto P
X:
	m.StepsLeft = b - 1
	Fn4615(m, R)
	a = m.M
	b = m.StepsLeft
	goto Y
r:
	if p != 0 {
		U = p
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	w = int32(uint32(aC) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	if f&256 == 0 {
		y = w
		g = f
		goto c
	}
	j = w
	goto s
t:
	m.StepsLeft = b - 1
	Fn6205(m, c, j, 16964123, 697)
	a = m.M
	b = m.StepsLeft
	T = 1
	aE = m.G1
	if aE == T {
		r = j
		s = f
		t = T
		goto a
	}
	goto u
v:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	y = j
	g = aG
	goto c
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if x != 0 {
		Z = x
		aa = f
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 2
	V = x
	goto y
z:
	q = y
	X = g
	goto A
B:
	Y = aI
	goto C
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto Z
	}
aa:
	goto E
Z:
	m.StepsLeft = b - 1
	Fn6205(m, c, q, 16964141, 15478)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		r = q
		s = g
		t = 2
		goto a
	}
	goto aa
F:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn4013(m, 16846701, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		r = Z
		s = aa
		t = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	Z = Fn5868(m, l, 32, 92)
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
func Fn803(m *base.Module, l0 int32, l1 int32) {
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
	aw = Fn891(m, b, j)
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
	q = 16843290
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
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	D = aZ
	goto F
G:
	m.StepsLeft = c - 1
	a1 = Fn7527(m, D, q, B, C)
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
	bg = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bg
	G = bf
	goto t
u:
	ab = 1
	m.StepsLeft = c - 1
	bi = Fn8625(m, G, F, ab, h)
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
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, E, F, G, H, I, d, J, K, L, N, O, P, Q, R, c int32
	var h, l, i, t, u, v, w, S, T, U, V, W, X, Y, x, Z int32
	var p, aa, ab, y, ac, ad, ae, af, ag, ah, n, q, j, o, r, ai int32
	var z, aj, ak, b, al, A, am, s, an, B, C, ao, ap, aq, ar, as int32
	var at, au, e, av, aw, ax int32
	var D, ay, az, k int64
	g = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	c = l0
	h = l1
	l = l2
	i = l3
	t = g
	u = g
	v = g
	w = g
b:
	S = m.G1
	if S == 2 {
		goto c
	}
	x = g
d:
	Z = m.G1
	if Z != 0 {
		goto e
	}
	p = base.B2i32(0 < l)
f:
	aa = m.G1
	if p|aa == 0 {
		goto g
	}
	y = p
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	n = h
	q = t
	j = y
	o = v
	r = w
j:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(x == z) != 0 {
		goto k
	}
	b = n
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	s = b
o:
	an = m.G1
	if an == 0 {
		goto p
	}
q:
	C = s
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 32
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = J
	h = K
	l = L
	i = N
	t = R
	u = O
	v = P
	w = Q
	goto b
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 32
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
	x = Y
	goto d
e:
	p = u
	goto f
g:
	ab = base.B2i32(i == 0)
	if i == 0 {
		C = h
		goto r
	}
	y = ab
	goto h
i:
	if h != 0 {
		s = h
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+204))
	n = ah
	q = ae
	j = ag
	o = af
	r = ad
	goto j
k:
	m.StepsLeft = f - 1
	aj = Fn5868(m, n, 71, 68)
	a = m.M
	f = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto t
	}
	b = aj
	goto l
m:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = D
	*(*int64)(unsafe.Add(a, uint32(b+12))) = D
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18176
	ay = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = az
	A = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = A + 1
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am&32767 | j<<15
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q - o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r - o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	goto n
p:
	if i != 0 {
		goto u
	}
	B = l
v:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = B
	goto q
u:
	B = 1
	goto v
s:
	m.StepsLeft = f
	return C
}
func Fn902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, g, Q, R, S, T, U, c, h, x, y int32
	var z, V, W, X, Y, Z, aa, ab, A, ac, ad, B, C, r, e, n int32
	var ae, s, t, D, u, i, E, F, af, G, v, o, j, p, ag, k int32
	var d, H, w, ah, ai, I, aj, ak, al, J, am, an, q, ao, ap, aq int32
	var ar, as, at, au, l, av, aw, ax int32
	f = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
	h = l1
	x = f
	y = f
	z = f
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	A = f
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	r = x
	e = y
	n = z
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	k = h
	d = r
	H = f
	w = n
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
n:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(A == I) != 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
r:
	al = m.G1
	if al == 0 {
		goto s
	}
t:
	q = w
a:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = Q
	h = R
	x = S
	y = U
	z = T
	goto f
v:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 20
	m.StepsLeft = b
	return 0
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	A = ab
	goto h
i:
	ad = m.G0
	B = ad - 16
	m.G0 = B
	C = 0
	r = base.B2i32(h <= C)
	e = B
	n = C
	goto j
k:
	if r != 0 {
		q = n
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= 0 {
		q = n
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 0
	u = D
	i = D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+t))))
	if E != 9 {
		goto x
	}
	F = 8
	af = base.I32_div_s(u, F)
	G = af<<3 + F
	if h < G {
		goto c
	}
	v = G
y:
	o = i + 1
	if s <= o {
		j = o
		goto d
	}
	if v < h {
		u = v
		i = o
		goto w
	}
	j = o
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	p = s - j
	if p != 0 {
		goto z
	}
A:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ag
	d = p
	H = base.B2i32(p < 0)
	w = j
	goto l
c:
	if i != 0 {
		j = i
		goto d
	}
	q = 0
	goto a
x:
	if E != 32 {
		goto c
	}
	v = u + 1
	goto y
z:
	base.MemoryCopy(m, t, j+t, p)
	goto A
m:
	if base.B2i32(H == 0)&base.B2i32(d <= k) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto n
o:
	m.StepsLeft = b - 1
	Fn4013(m, 16894294, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto v
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 0 {
		goto b
	}
	if k <= d {
		goto b
	}
	if J == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d+am))) = uint8(an)
	goto t
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn977(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var P, b, r, s, Q, R, y, S, T, z, A, U, k, B, V, C int32
	var D, l, E, n, W, X, c, F, Y, f, i, o, t, p, j, Z int32
	var u, G, v, aa, ab, g, ac, ad, ae, af, ag, ah, ai, aj, h, q int32
	var w, x, H, ak, al, am, I, J, K, an, L, ao, d, ap, N int32
	var aq, ar, as, O, at, au, av, aw, ax, ay int64
	P = m.G0
	b = P - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	s = r - 24
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r-20)))
	if R == 0 {
		goto b
	}
	y = r - 12
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780539
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16979411
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	T = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
d:
	N = 0
e:
	m.G0 = b + 80
	m.StepsLeft = e
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if z != 0 {
		goto f
	}
g:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U + k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = B + k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = V - k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = l0 + 112
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if A <= base.I32_extend8_s(l) {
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
		goto h
	}
	E = 0
i:
	n = E
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n + D
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	at = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	X = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	au = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = au
	c = l0 + 148
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if F == Y {
		goto j
	}
	d = F
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ay
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ap
	N = 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = z - 1
	goto g
h:
	E = 4
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
j:
	f = l0 + 136
	i = l0 + 144
	o = l0 + 140
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != Z {
		h = t
		q = j
		w = p
		goto c
	}
	if t != p {
		h = t
		q = j
		w = p
		goto c
	}
	u = 1
	G = (p - j) << (uint(u) % 32)
	if uint32(G) <= uint32(u) {
		goto m
	}
	v = G
n:
	if j != 0 {
		goto o
	}
	m.StepsLeft = e - 1
	ab = Fn9848(m, v)
	a = m.M
	e = m.StepsLeft
	g = ab
p:
	if g == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g + (ac - ad)
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + (ae - af)
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g + (ag-ah)<<1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	h = ai
	q = g
	w = aj
c:
	if h == w {
		goto r
	}
s:
	L = 1
t:
	if L == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	d = ao
	goto k
m:
	v = u
	goto n
o:
	m.StepsLeft = e - 1
	aa = Fn9851(m, j, v)
	a = m.M
	e = m.StepsLeft
	g = aa
	goto p
q:
	L = 0
	goto t
r:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == x {
		goto u
	}
	H = h - x
	if H != 0 {
		goto v
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	I = al
	J = ak
	K = am
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = K - I + J
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	goto s
u:
	I = h
	J = q
	K = h
	goto x
v:
	base.MemoryCopy(m, q, x, H)
	goto w
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, as, at, au, av, aw, n, ax, ay, az, aA, aB, u, v, f, U int32
	var V, aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, J, g, w, aL, W int32
	var aM, aN, c, aO, aP, o, aQ, X, aR, h, aS, aT, aU, aV, aW, p int32
	var aX, aY, aZ, a0, a1, Y, Z, aa, K, x, a2, a3, a4, a5, a6, a7 int32
	var a8, y, a9, ba, ab, bb, bc, q, z, A, bd, ac, be, ad, bf, bg int32
	var L, bh, B, bi, ae, C, bj, bk, af, bl, r, bm, ag, ah, N, O int32
	var bn, bo, bp, ai, bq, aj, br, P, Q, R, S, bs, bt, bu, bv, bw int32
	var bx, s, by, bz, bA, ak, al, bB, e, bC, D, bD, bE, bF, E, bG int32
	var bH, am, an, F, bI, bJ, bK, ao, bL, G, bM, bN, bO, H, bP, ap int32
	var bQ, aq, ar, bR, bS, T, bT, bU, bV, i, j, k, l, bW, bX, bY int32
	var bZ, b0, b1, t, b2, b3, b4 int32
	I = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	u = l0
	v = l1
	f = l2
	U = I
	V = I
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	d = I
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = U
	w = V
i:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(d == W) != 0 {
		goto j
	}
	c = u
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	o = v
m:
	aQ = m.G1
	if o != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	aq = o
	ar = f
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	T = c
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 5) != 0 {
		goto t
	}
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = ax
	v = aB
	f = ay
	U = az
	V = aA
	goto e
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = l
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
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
	d = aI
	goto g
h:
	aK = m.G0
	J = aK - 16
	m.G0 = J
	g = J
	w = J + 4
	goto i
j:
	m.StepsLeft = b - 1
	aM = Fn1074(m, f, w, u, v)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		i = u
		j = v
		k = f
		l = 0
		goto a
	}
	c = aM
	goto k
l:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = base.B2i32(aP == 0)
	goto m
n:
	X = aQ
	goto o
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	e = f
x:
	bC = m.G1
	if bC != 0 {
		goto y
	}
	D = g + 4
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	E = D
B:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto C
	}
	am = base.B2i32(E == 2)
D:
	if am != 0 {
		goto E
	}
	an = 1
F:
	if an != 0 {
		goto G
	}
	ap = E
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	aq = ap
	ar = e
	goto q
w:
	h = 0
	aS = m.G1
	if aS == 2 {
		goto J
	}
	Y = h
	Z = h
	aa = h
	K = h
	x = h
K:
	a2 = m.G1
	if a2 == 2 {
		goto L
	}
	y = h
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	q = Y
	z = Z
	A = aa
O:
	bd = m.G1
	if z != 0 {
		goto P
	}
	ac = 1
Q:
	if ac != 0 {
		goto R
	}
	B = q
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	C = z
U:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(y == 1) != 0 {
		goto V
	}
	r = B
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	N = C
	O = x
Y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(y == 2) != 0 {
		goto Z
	}
	ai = K
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
ac:
	aj = r
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = 1
	bB = m.G1
	if bB == al {
		i = c
		j = o
		k = f
		l = al
		goto a
	}
	e = ak
	goto x
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Y = aX
	Z = aY
	aa = aZ
	K = a1
	x = a0
	goto K
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = S
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = K
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ak = 0
	goto c
L:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	y = a8
	goto M
N:
	ba = m.G0
	ab = ba - 16
	m.G0 = ab
	bb = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bc = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	q = bb
	z = base.B2i32(bc == 0)
	A = ab
	goto O
P:
	ac = bd
	goto Q
R:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(y == ad) != 0 {
		goto af
	}
	L = q
ag:
	bh = m.G1
	if bh == 0 {
		aj = L
		goto ad
	}
	B = L
	goto S
af:
	m.StepsLeft = b - 1
	bf = Fn4463(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = q
		Q = z
		R = x
		S = 0
		goto b
	}
	L = bf
	goto ag
T:
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	C = ae
	goto U
V:
	m.StepsLeft = b - 1
	bk = Fn4462(m, C, B, 7, 24)
	a = m.M
	b = m.StepsLeft
	af = 1
	bl = m.G1
	if bl == af {
		P = B
		Q = C
		R = x
		S = af
		goto b
	}
	r = bk
	goto W
X:
	ag = r + 20
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = r + 12
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
	N = ag
	O = ah
	goto Y
Z:
	m.StepsLeft = b - 1
	bo = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = r
		Q = N
		R = O
		S = 2
		goto b
	}
	ai = bo
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	goto ac
ae:
	m.G0 = A + 16
	ak = aj
	goto c
y:
	D = o
	goto z
A:
	m.StepsLeft = b - 1
	bE = Fn1075(m, D, c)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = c
		j = D
		k = e
		l = 2
		goto a
	}
	E = bE
	goto B
C:
	am = w
	goto D
E:
	an = bG
	goto F
G:
	F = E
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
	ao = F
aj:
	bL = m.G1
	if bL != 0 {
		goto ak
	}
	G = g + 4
al:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	H = G
an:
	bP = m.G1
	if base.B2i32(bP == 0)&base.B2i32(H != 2) != 0 {
		F = H
		goto ah
	}
	ap = H
	goto H
ai:
	m.StepsLeft = b - 1
	bJ = Fn3077(m, e, F)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		i = c
		j = F
		k = e
		l = 3
		goto a
	}
	ao = bJ
	goto aj
ak:
	G = ao
	goto al
am:
	m.StepsLeft = b - 1
	bN = Fn1075(m, G, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = G
		k = e
		l = 4
		goto a
	}
	H = bN
	goto an
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
r:
	bS = *(*int32)(unsafe.Add(a, _consts[21]))
	T = bS
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16809055, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = T
		j = aq
		k = ar
		l = 5
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var E, ai, aj, ak, al, am, n, an, ao, ap, aq, ar, g, b, k, c int32
	var v, as, at, au, av, aw, ax, ay, w, az, F, aA, aB, aC, aD, aE int32
	var x, aF, aG, aH, r, y, s, aI, aJ, aK, aL, aM, aN, aO, z, aP int32
	var G, aQ, aR, t, aS, H, aT, aU, I, J, aV, aW, aX, aY, aZ, a0 int32
	var A, a1, a2, a3, K, a4, l, a5, L, N, a6, a7, O, u, f, a8 int32
	var a9, P, ba, bb, bc, bd, be, bf, e, bg, Q, bh, bi, bj, bk, bl int32
	var h, i, j, R, S, bm, bn, bo, bp, bq, br, T, bs, bt, o, p int32
	var bu, bv, bw, bx, by, bz, bA, B, bB, U, bC, V, W, bD, bE, X int32
	var bF, C, bG, bH, D, bI, bJ, Y, bK, bL, Z, aa, ab, bM, bN, bO int32
	var bP, bQ, bR, ac, bS, bT, bU, ad, bV, bW, ae, af, ag, ah, bX, bY int32
	var bZ, b0, b1, b2, q, b3, b4, b5 int32
	_ = bJ
	E = 0
	ai = m.G1
	if ai == 2 {
		goto i
	}
	g = l0
	b = l1
	k = l2
	c = l3
	v = E
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	w = E
l:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(w == F) != 0 {
		goto m
	}
	l = v
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	R = g
	S = b
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(w == 1) != 0 {
		goto q
	}
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+16))
	g = an
	b = ao
	k = ap
	c = aq
	v = ar
	goto j
e:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ah
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ag
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = d
	return 0
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = ay
	goto l
m:
	aA = m.G1
	if aA == 2 {
		goto t
	}
	r = g
	y = b
	s = k
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	z = 0
w:
	aP = m.G1
	G = 0
	if base.B2i32(aP == G)|base.B2i32(z == G) != 0 {
		goto x
	}
	t = s
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(z == 1) != 0 {
		goto z
	}
A:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G1
	if a4 == 1 {
		ae = g
		af = b
		ag = v
		ah = 0
		goto e
	}
	l = K
	goto n
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	r = aF
	y = aG
	s = aH
	goto u
g:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	K = 0
	goto f
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	z = aO
	goto w
x:
	m.StepsLeft = d - 1
	aQ = Fn7622(m, r, y, s)
	a = m.M
	d = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		I = s
		J = 0
		goto g
	}
	t = aQ
	goto y
z:
	m.StepsLeft = d - 1
	Fn7608(m, t, r)
	a = m.M
	d = m.StepsLeft
	H = 1
	aT = m.G1
	if aT == H {
		I = t
		J = H
		goto g
	}
	goto A
B:
	K = t
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L&3145728 != 2097152 {
		i = g
		j = b
		goto a
	}
	N = g + 16
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a6&32 != 0 {
		goto C
	}
	O = N
D:
	u = O + b
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		goto c
	}
	if f == b {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == 1 {
		goto c
	}
	if c == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	P = a9 & 16777215
F:
	if P != 1 {
		goto G
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if be < -64 {
		h = b
		goto b
	}
c:
	if 0-k == b {
		i = f
		j = b
		goto a
	}
	if b+k == f {
		i = f
		j = b
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf == 1 {
		i = f
		j = b
		goto a
	}
	e = k + u
	if c == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+68)))
	Q = bg & 16777215
I:
	if Q != 1 {
		goto J
	}
	bl = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -65 < bl {
		i = f
		j = e
		goto a
	}
	h = e
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = L & -3145729
	i = f
	j = h
a:
	R = i
	S = j
	goto p
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = a7
	goto D
E:
	P = 0
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ba != 1 {
		h = b
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bb&1 != 0 {
		h = b
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(bc) < 48 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u-1))))
	if uint32(bd) < 48 {
		goto c
	}
	h = b
	goto b
H:
	Q = 0
	goto I
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh != 1 {
		h = e
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	if bi&1 != 0 {
		h = e
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(bj) < 48 {
		i = f
		j = e
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if 48 <= uint32(bk) {
		h = e
		goto b
	}
	i = f
	j = e
	goto a
q:
	bn = m.G1
	if bn == 2 {
		goto K
	}
	o = l
	p = c
L:
	bu = m.G1
	if bu == 2 {
		goto M
	}
	B = 0
N:
	bB = m.G1
	if p != 0 {
		goto O
	}
	U = 1
P:
	if U != 0 {
		goto Q
	}
	C = o
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	D = p
T:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(B == 1) != 0 {
		goto U
	}
V:
	bL = m.G1
	if bL == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = 1
	bV = m.G1
	if bV == ad {
		ae = R
		af = S
		ag = l
		ah = ad
		goto e
	}
	goto r
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	bt = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = bs
	p = bt
	goto L
h:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ab
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto d
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	goto N
O:
	U = bB
	goto P
Q:
	bC = m.G1
	V = 0
	if base.B2i32(bC == V)|base.B2i32(B == V) != 0 {
		goto W
	}
	X = o
X:
	bF = m.G1
	if bF == 0 {
		goto d
	}
	C = X
	goto R
W:
	W = 0
	m.StepsLeft = d - 1
	bD = Fn3597(m, o, W)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Z = o
		aa = p
		ab = W
		goto h
	}
	X = bD
	goto X
S:
	bH = *(*int32)(unsafe.Add(a, uint32(p+68)))
	D = bH & 16777215
	goto T
U:
	m.StepsLeft = d - 1
	bJ = Fn3597(m, C, D)
	a = m.M
	d = m.StepsLeft
	Y = 1
	bK = m.G1
	if bK == Y {
		Z = C
		aa = D
		ab = Y
		goto h
	}
	goto V
s:
	m.StepsLeft = d
	return l
}
func Fn1119(m *base.Module, l0 int32) int32 {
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
	g = 17317340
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
	Fn4019(m, s, g)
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
	Fn4020(m, d, T)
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
	ch = *(*int32)(unsafe.Add(a, _consts[22]))
	ci = *(*int32)(unsafe.Add(a, _consts[15]))
	X = ci
	Y = ch
	goto ar
as:
	m.StepsLeft = b - 1
	ck = Fn7527(m, X, C, W, Y)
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
	cP = Fn3568(m, G)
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
	cS = Fn3597(m, Z, ab)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[21]))
	ae = c6
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16797766, 0)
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
func Fn1275(m *base.Module, l0 int32) int32 {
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
	if v == 17924504 {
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
	Fn4019(m, e, 17924504)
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
	Fn1349(m, s)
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
	Fn4020(m, h, 16848381)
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
	at = *(*int32)(unsafe.Add(a, _consts[23]))
	t = at
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16780922, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[24]))
	y = ay
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16802708, 0)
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
func Fn1338(m *base.Module, l0 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aE
	bK = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bL = Fn8588(m, bK)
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
	if ai == 17924592 {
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
	Fn4019(m, i, 17924592)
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
	Fn4020(m, c, 16879315)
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
	cg = *(*int32)(unsafe.Add(a, _consts[25]))
	K = cg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16848438, 0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[24]))
	al = cl
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16802708, 0)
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
	cA = Fn1379(m, Q, an, 2)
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
	cJ = Fn8777(m, T)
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
	if ap == 17924592 {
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
	Fn4019(m, l, 17924592)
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
	Fn4020(m, d, 16879315)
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
	df = *(*int32)(unsafe.Add(a, _consts[25]))
	W = df
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16848438, 0)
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
	dk = *(*int32)(unsafe.Add(a, _consts[24]))
	as = dk
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16802708, 0)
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
	dz = Fn1379(m, ab, bf, 2)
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
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dF = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	bk = Fn8605(m, dF)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto a6
	}
	bl = 0
a7:
	m.G0 = av + 16
	m.StepsLeft = b - 1
	dI = Fn7945(m, bl)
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
	d3 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	aB = d3
	goto bd
be:
	m.StepsLeft = b - 1
	d5 = Fn3843(m, ad, ax, ay, az, aA, aB)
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
func Fn1371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = 17924592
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
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aa
	bc = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+328)))
	B = be
	C = A
	goto z
A:
	m.StepsLeft = c - 1
	bg = Fn4474(m, B, y, z, n)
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
	bM = *(*int32)(unsafe.Add(a, _consts[26]))
	G = bM
	goto L
M:
	m.StepsLeft = c - 1
	bO = Fn4473(m, G, 24, 18084512)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 919
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 920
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
	cl = *(*int32)(unsafe.Add(a, _consts[27]))
	q = cl
	goto X
Y:
	if q != 0 {
		s = q
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(0 <= L) {
		O = L
		r = 0
		goto Z
	}
	au = L & 16777215
	cn = *(*int32)(unsafe.Add(a, _consts[29]))
	if au < cn {
		goto ag
	}
	N = 0
ah:
	*(*int32)(unsafe.Add(a, _consts[27])) = N
	Q = N
	goto c
ag:
	co = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[30])))
	N = co
	goto ah
aa:
	m.StepsLeft = c - 1
	cq = Fn3614(m)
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
	ct = *(*int32)(unsafe.Add(a, _consts[29]))
	if ct <= aw {
		s = 0
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aw<<4)+uint32(_consts[30])))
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
func Fn1378(m *base.Module, l0 int32, l1 int32) {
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
	a7 = Fn1406(m, c, 8, w)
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
	bG = Fn7528(m, C, j)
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
	Fn7561(m, D, j)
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
	bP = Fn7621(m, F, k, ab)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[31]))
	H = b6
	goto v
w:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	I = c
	J = H
	K = 16892293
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
	co = Fn4023(m, J, K)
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
	cs = *(*int32)(unsafe.Add(a, _consts[32]))
	r = cs
	goto ay
az:
	m.StepsLeft = b - 1
	cu = Fn7589(m, q)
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
	cx = Fn8500(m, l, r, N)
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
	Fn4122(m, l)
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
	cO = *(*int32)(unsafe.Add(a, _consts[33]))
	S = cO
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16824444, 0)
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
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	am = cT
	goto H
I:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16824331, 0)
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
func Fn1385(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ar, as, at, au, av, s, aw, ax, ay, c, J, K, az, aA, aB int32
	var aC, aD, aE, aF, f, aG, aH, e, L, N, O, aI, P, t, Q, aJ int32
	var aK, aL, R, S, i, d, aM, T, aN, U, u, aO, aP, aQ, aR, aS int32
	var g, aT, aU, aV, aW, aX, aY, v, w, x, q, V, W, aZ, a0, a1 int32
	var a2, a3, a4, a5, X, a6, a7, y, Y, z, A, a8, Z, a9, ba, aa int32
	var bb, bc, bd, be, bf, bg, bh, h, bi, bj, bk, ab, bl, ac, bm, ad int32
	var bn, ae, B, bo, af, bp, bq, br, ag, C, bs, bt, bu, D, bv, bw int32
	var r, bx, by, bz, ah, E, bA, F, bB, bC, bD, bE, bF, ai, bG, bH int32
	var j, aj, bI, bJ, bK, bL, bM, bN, bO, G, bP, bQ, ak, k, al, bR int32
	var bS, am, bT, bU, bV, bW, H, bX, an, bY, bZ, ao, ap, b0, b1, b2 int32
	var b3, b4, b5, aq, b6, b7, b8, b9, ca, l, n, o, cb, cc, cd, ce int32
	var cf, cg, I, ch, ci, cj int32
	p = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	c = l0
	J = p
	K = p
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	f = p
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	i = J
	d = K
i:
	aM = m.G1
	if i != 0 {
		goto j
	}
	T = 1
k:
	if T != 0 {
		goto l
	}
	D = i
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	r = c
o:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 3) != 0 {
		goto p
	}
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	ah = r
	E = D
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 4) != 0 {
		goto t
	}
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = aw
	J = ay
	K = ax
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = o
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	f = aF
	goto g
h:
	aH = m.G0
	e = aH - 32
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L | 8
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17013876
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	if L&16 == O {
		goto w
	}
	R = N
	S = p
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	i = R & 64
	d = e
	goto i
w:
	aI = m.G0
	P = 16
	t = aI - P
	m.G0 = t
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aK = Fn8588(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + P
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aL
	S = base.B2i32(base.B2i32(aK != 0) != 0)
	goto x
j:
	T = aM
	goto k
l:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(f == U) != 0 {
		goto y
	}
	ac = i
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	B = ac
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	bq = m.G1
	if bq == 0 {
		goto E
	}
	C = B
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	D = C
	goto m
y:
	u = 0
	aO = m.G1
	if aO == 2 {
		goto J
	}
	v = 917
	w = d
	x = 918
	q = d
	V = u
	W = u
K:
	aZ = m.G1
	if aZ == 2 {
		goto L
	}
	X = u
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	z = V
	A = W
O:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(X == Z) != 0 {
		goto P
	}
	aa = q
Q:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		l = c
		n = i
		o = 0
		goto a
	}
	ac = ab
	goto z
J:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = aT
	w = aU
	x = aV
	q = aW
	V = aY
	W = aX
	goto K
S:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	ab = 0
	goto b
L:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	X = a5
	goto M
N:
	a7 = m.G0
	y = a7 - 16
	m.G0 = y
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Y
	z = Y
	A = y
	goto O
P:
	m.StepsLeft = b - 1
	a9 = Fn4149(m, z, v, w, x, q)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto S
	}
	aa = a9
	goto Q
R:
	m.G0 = A + 16
	ab = aa
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ad != 0 {
		ah = c
		E = ad
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	B = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn1363(m, c, d, 8)
	a = m.M
	b = m.StepsLeft
	af = 1
	bp = m.G1
	if bp == af {
		l = c
		n = B
		o = af
		goto a
	}
	goto D
E:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = br | 512
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	C = ag
	goto F
G:
	m.StepsLeft = b - 1
	Fn1349(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		l = c
		n = C
		o = 2
		goto a
	}
	goto H
I:
	m.G0 = d + 32
	m.StepsLeft = b
	return
n:
	bw = *(*int32)(unsafe.Add(a, _consts[24]))
	r = bw
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		l = r
		n = D
		o = 3
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = 0
	bB = m.G1
	if bB == 2 {
		goto T
	}
	j = E
	aj = F
U:
	bI = m.G1
	if bI == 2 {
		goto V
	}
	G = F
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	k = aj
	al = F
Y:
	bR = m.G1
	if bR == 0 {
		goto Z
	}
aa:
	bS = m.G1
	am = 0
	if base.B2i32(bS == am)|base.B2i32(G == am) != 0 {
		goto ab
	}
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
	H = k
ag:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 1) != 0 {
		goto ah
	}
ai:
	bZ = m.G1
	if bZ == 0 {
		goto aj
	}
ak:
	b9 = m.G1
	if b9 == 1 {
		l = ah
		n = E
		o = 4
		goto a
	}
	goto u
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j = bG
	aj = bH
	goto U
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	goto ak
V:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	G = bO
	goto W
X:
	bQ = m.G0
	ak = bQ - 16
	m.G0 = ak
	k = ak
	al = base.B2i32(4294967287 < uint32(j-9))
	goto Y
Z:
	if al != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4013(m, 16905361, k)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ao = k
		ap = 0
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	bW = Fn4127(m)
	a = m.M
	b = m.StepsLeft
	H = bW
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4142(m, H, j)
	a = m.M
	b = m.StepsLeft
	an = 1
	bY = m.G1
	if bY == an {
		ao = H
		ap = an
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, ag, ah, ai, aj, h, ak, al, am, an, ao, c, L, e, B int32
	var f, ap, aq, ar, as, at, au, av, i, aw, ax, p, ay, N, az, aA int32
	var aB, aC, aD, O, aE, aF, q, C, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var P, aO, aP, Q, aQ, aR, aS, aT, aU, aV, aW, R, aX, aY, aZ, S int32
	var a0, D, a1, T, r, d, a2, U, V, a3, W, X, j, E, k, a4 int32
	var s, F, G, a5, Y, a6, a7, H, a8, Z, I, J, a9, ba, bb, aa int32
	var t, l, n, bc, bd, u, be, bf, bg, ab, ac, ad, ae, bh, bi, K int32
	var bj, bk, bl, v, w, x, y, z, A, bm, bn, bo, bp, bq, br, o int32
	var bs, bt, bu int32
	g = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	c = l0
	L = g
	e = g
	B = g
	f = g
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	i = g
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	p = L
i:
	ay = m.G1
	N = 0
	if base.B2i32(ay == N)|base.B2i32(i == N) != 0 {
		goto j
	}
	D = p
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	r = D
	d = B
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	j = r
	E = e
	k = f
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	G = E
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	H = G
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	t = j
	l = H
	n = k
b:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	u = t
x:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bg = m.G1
	if bg == 0 {
		goto A
	}
	ab = c
	ac = u
	ad = l
	ae = n
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	K = ab
D:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ak
	L = ao
	e = al
	B = am
	f = an
	goto e
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = A
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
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
	i = av
	goto g
h:
	ax = *(*int32)(unsafe.Add(a, _consts[35]))
	p = ax
	goto i
j:
	az = m.G1
	if az == 2 {
		goto H
	}
	q = c
	C = p
I:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto J
	}
	P = 0
K:
	if base.B2i32(aG == 0)|base.B2i32(P == 0) != 0 {
		goto L
	}
	Q = q
M:
	aQ = m.G1
	if aQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		v = c
		w = p
		x = e
		y = B
		z = f
		A = 0
		goto a
	}
	D = S
	goto k
H:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = aE
	C = aF
	goto I
O:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = C
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
	S = 0
	goto c
J:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto K
L:
	m.StepsLeft = b - 1
	aO = Fn8485(m, q, C, 2)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto O
	}
	Q = aO
	goto M
N:
	S = Q
	goto c
l:
	if D&-3 != 0 {
		goto P
	}
	T = 17924788
Q:
	r = base.B2i32(c == 0)
	d = T
	goto m
P:
	T = 17924724
	goto Q
n:
	if r != 0 {
		t = r
		l = e
		n = f
		goto b
	}
	U = c & 3
	if U != 0 {
		t = U
		l = e
		n = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = base.B2i32(V&31 != 12)
	if V&31 != 12 {
		t = a3
		l = e
		n = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	j = X
	E = X
	k = W
	goto o
p:
	s = E
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == d {
		H = s
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if F != 0 {
		s = F
		goto R
	}
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, j, d)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		v = c
		w = j
		x = G
		y = d
		z = k
		A = Y
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Z = c + 20
	if k&1 == 0 {
		goto S
	}
	J = Z
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if a9 == bb {
		goto U
	}
	aa = 0
V:
	m.StepsLeft = b
	return aa
S:
	I = *(*int32)(unsafe.Add(a, uint32(Z)))
	if I == 0 {
		ab = I
		ac = j
		ad = H
		ae = k
		goto B
	}
	J = I
	goto T
U:
	aa = 6
	goto V
w:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bd
	goto x
y:
	m.StepsLeft = b - 1
	Fn4020(m, c, u)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		v = c
		w = u
		x = l
		y = d
		z = n
		A = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bi = *(*int32)(unsafe.Add(a, _consts[21]))
	K = bi
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16797859, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		v = K
		w = ac
		x = ad
		y = d
		z = ae
		A = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1591(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aw, ax, ay, az, aA, x, aB, aC, aD, c, n, S, aE, aF, aG int32
	var aH, aI, aJ, aK, h, aL, i, aM, aN, T, U, V, j, k, aO, D int32
	var W, aP, X, aQ, aR, aS, Y, aT, Z, E, aa, ab, F, aU, ac, aV int32
	var aW, aX, aY, aZ, G, a0, ad, a1, a2, a3, a4, a5, a6, a7, ae, a8 int32
	var af, a9, y, ba, ag, ah, bb, bc, d, bd, ai, aj, ak, be, al, bf int32
	var bg, bh, bi, bj, bk, bl, H, bm, bn, bo, I, am, bp, J, bq, l int32
	var o, p, br, bs, bt, K, L, N, bu, bv, bw, bx, by, bz, bA, bB int32
	var z, bC, bD, bE, bF, bG, bH, bI, O, bJ, an, bK, bL, A, bM, bN int32
	var ao, bO, ap, bP, aq, ar, bQ, bR, bS, bT, bU, as, bV, bW, bX, bY int32
	var bZ, at, b0, P, b1, b2, b3, q, r, s, t, b4, b5, b6, b7, b8 int32
	var b9, B, ca, cb, cc int32
	var cd, f, Q, C, ce, cf, g, au, av, e, u, R, v int64
	w = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	c = l0
	n = w
	S = w
	f = 0
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	h = w
i:
	aL = m.G1
	if aL != 0 {
		goto j
	}
	i = base.B2i32(c == 0)
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	V = w
	j = n
	k = i
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
o:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(h == X) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	F = c
	C = f
u:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	J = F
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	l = J
	o = j
	p = k
	u = C
b:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	K = l
	L = o
	N = p
	R = u
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	P = K
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int64)(unsafe.Add(a, uint32(x)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c = aB
	n = aD
	S = aC
	f = cd
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = t
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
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
	h = aK
	goto i
j:
	i = S
	goto k
l:
	if i != 0 {
		l = c
		o = n
		p = i
		u = f
		goto b
	}
	if c&3 != 0 {
		l = c
		o = n
		p = i
		u = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		l = c
		o = n
		p = i
		u = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	V = U
	j = T
	k = U
	goto m
n:
	D = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17925172 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if W != 0 {
		D = W
		goto H
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, k, 17925172)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = c
		r = j
		s = k
		v = f
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Y = c + 20
	if j&1 != 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aT
J:
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if E == 0 {
		K = E
		L = j
		N = k
		R = f
		goto B
	}
	Q = *(*int64)(unsafe.Add(a, uint32(E)+40))
	aa = base.B2i32(2147483647 < uint64(Q+1073741824))
	if aa == 0 {
		goto K
	}
	F = aa
	C = Q
	goto u
I:
	Z = Y
	goto J
K:
	ab = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(Q)<<(uint(ab)%32) | ab
v:
	ac = 0
	aV = m.G1
	if aV == 2 {
		goto L
	}
	g = C
	ad = ac
	au = 0
M:
	a1 = m.G1
	if a1 == 2 {
		goto N
	}
	ae = ac
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	y = ad
	e = au
Q:
	ba = m.G1
	ag = 0
	if base.B2i32(ba == ag)|base.B2i32(ae == ag) != 0 {
		goto R
	}
	d = y
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bp = m.G1
	if bp == am {
		q = F
		r = j
		s = k
		v = C
		t = am
		goto a
	}
	J = I
	goto w
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ce = *(*int64)(unsafe.Add(a, uint32(G)))
	cf = *(*int64)(unsafe.Add(a, uint32(G)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	g = ce
	ad = a0
	au = cf
	goto M
U:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = e
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	I = 0
	goto c
N:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = a7
	goto O
P:
	if !(uint64(g+1073741824) <= 2147483647) {
		av = g >> 63
		a9 = *(*int32)(unsafe.Add(a, _consts[36]))
		y = a9
		e = av ^ g - av
		goto Q
	}
	af = 1
	I = base.I32_wrap_i64(g)<<(uint(af)%32) | af
	goto c
R:
	ah = 1
	m.StepsLeft = b - 1
	bb = Fn3252(m, y, 2, ah)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == ah {
		goto U
	}
	d = bb
	goto S
T:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&16384 != 0 {
		goto V
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(be))) = e
	if 4294967296 <= uint64(e) {
		goto W
	}
	al = base.B2i32(base.I32_wrap_i64(e) != 0)
X:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = al
Y:
	if g < 0 {
		goto Z
	}
aa:
	I = d
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto ab
	}
	aj = 0
ac:
	if 4294967296 <= uint64(e) {
		goto ad
	}
	ak = aj
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai&-16744449 | ak
	goto Y
ab:
	aj = 32768
	goto ac
ad:
	ak = 65536
	goto ae
W:
	al = 2
	goto X
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf & -8193
	goto aa
x:
	m.StepsLeft = b
	return J
y:
	m.StepsLeft = b - 1
	Fn4020(m, l, 16873807)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		q = l
		r = o
		s = p
		v = u
		t = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bv = m.G1
	if bv == 2 {
		goto af
	}
	z = 16839278
ag:
	bC = m.G1
	if bC == 2 {
		goto ah
	}
	O = 0
ai:
	bJ = m.G1
	an = 0
	if base.B2i32(bJ == an)|base.B2i32(O == an) != 0 {
		goto aj
	}
	A = z
ak:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(O == 1) != 0 {
		goto al
	}
	ap = A
am:
	bP = m.G1
	if bP == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b0 = m.G1
	if b0 == 1 {
		q = K
		r = L
		s = N
		v = R
		t = 3
		goto a
	}
	P = at
	goto D
af:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	z = bB
	goto ag
e:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + as
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aq
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + as
	at = 0
	goto d
ah:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	O = bI
	goto ai
aj:
	m.StepsLeft = b - 1
	bK = Fn7547(m, z)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aq = z
		ar = 0
		goto e
	}
	A = bK
	goto ak
al:
	m.StepsLeft = b - 1
	bN = Fn8435(m, A)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bO = m.G1
	if bO == ao {
		aq = A
		ar = ao
		goto e
	}
	ap = bN
	goto am
an:
	at = ap
	goto d
E:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16873695, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = P
		r = L
		s = N
		v = R
		t = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1734(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, as, at, au, av, aw, g, ax, ay, az, aA, aB, d, f, W, X int32
	var x, aC, aD, aE, aF, aG, aH, aI, k, aJ, l, n, aK, h, aL, Y int32
	var Z, aa, ab, ac, o, y, z, aM, ad, aN, A, e, B, p, aO, ae int32
	var af, C, q, aP, aQ, aR, ag, D, E, F, aS, G, aT, aU, ah, H int32
	var r, aV, I, aW, aX, aY, s, t, aZ, J, a0, K, a1, L, a2, a3 int32
	var a4, a5, a6, ai, a7, a8, b, u, a9, ba, bb, bc, bd, be, bf, aj int32
	var bg, bh, v, ak, bi, bj, al, w, bk, am, bl, N, O, P, bm, an int32
	var bn, bo, ao, bp, bq, br, bs, bt, bu, bv, bw, ap, bx, by, bz, Q int32
	var bA, aq, ar, bB, bC, R, S, T, U, V, bD, bE, bF, bG, bH, bI int32
	var i, bJ, bK, bL int32
	j = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	d = l0
	f = l1
	W = j
	X = j
	x = j
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	k = j
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	l = W
	n = X
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	o = f
	y = n
	z = x
o:
	aM = m.G1
	ad = 0
	if base.B2i32(aM == ad)|base.B2i32(k == ad) != 0 {
		goto p
	}
q:
	A = o
	e = l
	B = y
	p = z
c:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	C = A
	q = B
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	E = C
	F = q
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	ah = E
w:
	H = F
	r = ah
d:
	aV = m.G1
	if aV != 0 {
		goto x
	}
	I = base.B2i32(d == 0)
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	s = I
	t = p
A:
	aZ = m.G1
	if aZ|t == 0 {
		goto B
	}
	K = H
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aq = K
E:
	ar = aq
F:
	bB = m.G1
	if bB == 0 {
		goto G
	}
e:
	bC = m.G1
	if bC == 0 {
		goto H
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
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ax
	f = aB
	W = ay
	X = az
	x = aA
	goto i
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = V
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = c
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = aI
	goto k
l:
	l = 17930200
	n = base.B2i32(d == 0)
	goto m
n:
	if n != 0 {
		A = f
		e = l
		B = n
		p = x
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+120))
	aL = base.B2i32(h == 0)
	if h == 0 {
		ab = aL
		goto f
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	Z = base.B2i32(uint32(Y) <= uint32(f))
	if uint32(Y) <= uint32(f) {
		ab = Z
		goto f
	}
	aa = f * 40
	A = aa
	e = h + aa
	B = h
	p = Z
	goto c
f:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = 25
	o = ac
	y = h
	z = ab
	goto o
p:
	m.StepsLeft = c - 1
	Fn1732(m, o, 25)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		R = o
		S = l
		T = y
		U = z
		V = 0
		goto a
	}
	goto q
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	af = 514
	C = base.B2i32(ae&af != af)
	q = ae
	goto s
t:
	if C != 0 {
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aQ == 1 {
		aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
		H = q
		r = aR
		goto d
	}
I:
	ag = 0
	D = q & 1
	if D != 0 {
		H = D
		r = ag
		goto d
	}
	E = ag
	F = D
	goto u
v:
	G = 1
	m.StepsLeft = c - 1
	aT = Fn1677(m, e, G)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == G {
		R = E
		S = e
		T = F
		U = p
		V = G
		goto a
	}
	ah = aT
	goto w
x:
	I = e
	goto y
z:
	if I != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aY
	t = aX
	goto A
B:
	J = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+83)))
	if a0 == J {
		ar = J
		goto F
	}
	K = J
	goto C
D:
	L = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	b = s
	u = t
K:
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	aj = L
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	v = L
	ak = L
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	P = u
Q:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(aj == an) != 0 {
		goto R
	}
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	ao = P
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		R = r
		S = s
		T = K
		U = t
		V = 2
		goto a
	}
	aq = Q
	goto E
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b = a7
	u = a8
	goto K
W:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = P
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	Q = 0
	goto b
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aj = bf
	goto M
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	v = bh
	ak = base.B2i32(u == 3082)
	goto O
P:
	if ak|v&255 == 0 {
		ao = u
		goto U
	}
	bj = base.B2i32(v&255 == 0)
	if v&255 == 0 {
		O = bj
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if al != 0 {
		O = al
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(w)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	am = bk - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = am
	if am == w {
		goto X
	}
	N = w
Y:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(N)
	O = N
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	P = O
	goto Q
X:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	N = bl
	goto Y
R:
	m.StepsLeft = c - 1
	Fn1732(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto W
	}
	goto S
T:
	Q = 7
	goto b
V:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = ao & bq
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ar
	goto e
H:
	m.StepsLeft = c
	return r
}
func Fn2005(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, S, T, U, V, W, e, X, Y, Z, aa, ab, j, C, D, E int32
	var y, ac, ad, ae, af, ag, ah, ai, f, aj, ak, F, G, r, s, c int32
	var al, H, z, am, I, an, ao, J, ap, aq, t, k, d, ar, as, K int32
	var at, u, au, av, L, aw, ax, v, w, ay, az, aA, N, g, A, aB int32
	var aC, O, x, P, Q, aD, aE, aF, B, aG, aH, aI, aJ, aK, l, n int32
	var o, p, aL, aM, aN, aO, aP, aQ, h, aR, aS, aT int32
	var aU, q, R int64
	i = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	j = l0
	q = l1
	C = i
	D = i
	E = i
	y = i
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	f = i
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	r = C
	s = D
	c = E
i:
	al = m.G1
	if s != 0 {
		goto j
	}
	H = 1
k:
	z = 0
	am = m.G1
	if base.B2i32(am == z)|base.B2i32(f == z) != 0 {
		goto l
	}
	I = z
m:
	if I != 0 {
		goto n
	}
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	t = r
	k = s
	d = y
q:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	u = t
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	v = u
	w = k
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	N = v
w:
	g = N
	A = w
b:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	x = O
	P = base.B2i32(O == 0)
y:
	if P != 0 {
		goto z
	}
	Q = 1
A:
	if Q != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF != 0 {
		goto D
	}
	B = base.B2i32(g == 0)
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
G:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
c:
	aK = m.G1
	if aK == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 28
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aU = *(*int64)(unsafe.Add(a, uint32(e)+4))
	j = X
	q = aU
	C = Z
	D = Y
	E = aa
	y = ab
	goto e
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = p
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 28
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	f = ai
	goto g
h:
	ak = m.G0
	F = ak - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[37]))
	r = G
	s = base.B2i32(G == 0)
	c = F
	goto i
j:
	H = al
	goto k
l:
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		l = r
		n = s
		o = y
		p = 0
		goto a
	}
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	t = J
	k = c + 8
	d = aq
	goto q
r:
	m.StepsLeft = b - 1
	as = m.T0[d].(func(*base.Module, int32, int32) int32)(m, t, k)
	a = m.M
	b = m.StepsLeft
	K = 1
	at = m.G1
	if at == K {
		l = t
		n = k
		o = d
		p = K
		goto a
	}
	u = as
	goto s
t:
	if u != 0 {
		g = u
		A = k
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+8))
	av = base.B2i32(R <= q)
	if R <= q {
		g = 0
		A = av
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	v = L
	w = ax
	goto u
v:
	m.StepsLeft = b - 1
	az = m.T0[w].(func(*base.Module, int32, int64) int32)(m, v, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		l = v
		n = w
		o = d
		p = 2
		goto a
	}
	N = az
	goto w
x:
	x = A
	P = d
	goto y
z:
	Q = aB
	goto A
B:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	goto C
K:
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		l = g
		n = x
		o = d
		p = 3
		goto a
	}
	goto L
D:
	B = x
	goto E
F:
	if B != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	goto G
H:
	m.StepsLeft = b - 1
	Fn1658(m, g, 16817071, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = g
		n = B
		o = d
		p = 4
		goto a
	}
	goto c
I:
	m.G0 = c + 16
	goto J
}
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, R, S, T, U, V, f, W, X, Y, Z, aa, ab, ac, e, l int32
	var d, h, D, E, F, ad, ae, af, ag, ah, ai, aj, n, ak, al, G int32
	var am, b, r, an, ao, o, p, ap, H, aq, ar, I, as, J, i, q int32
	var j, at, K, s, au, L, av, aw, t, ax, ay, az, N, O, P, aA int32
	var u, v, w, Q, aB, aC, aD, x, y, z, A, B, C, aE, aF, aG int32
	var aH, aI, aJ, g, aK, aL, aM int32
	k = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	e = l0
	l = l1
	d = l2
	h = l3
	D = k
	E = k
	F = k
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	n = k
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	b = E
	r = F
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	o = D
	p = r
k:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(n == H) != 0 {
		goto l
	}
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	i = l
	q = o
	j = p
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	s = i
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	t = s
c:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	u = e
	v = t
	w = d
	Q = j
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
a:
	aD = m.G1
	if aD == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+24))
	e = W
	l = X
	d = Y
	h = Z
	D = ac
	E = aa
	F = ab
	goto e
b:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = C
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 28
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
	n = aj
	goto g
h:
	al = m.G0
	G = al - 48
	m.G0 = G
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	b = G
	r = am
	goto i
j:
	if r != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+80))
	o = ao
	p = b + 24
	goto k
l:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, e, d, p)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		x = e
		y = l
		z = d
		A = o
		B = p
		C = 0
		goto b
	}
	goto m
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(as) <= uint32(I) {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+60))
	i = J
	q = base.B2i32(uint32(J) <= uint32(d))
	j = I
	goto o
p:
	if q != 0 {
		t = i
		goto c
	}
	K = base.B2i32(uint32(d+j) <= uint32(i))
	if uint32(d+j) <= uint32(i) {
		t = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75748
	*(*int32)(unsafe.Add(a, uint32(b))) = 16838181
	s = K
	goto q
r:
	m.StepsLeft = c - 1
	Fn1658(m, 11, 16913046, b)
	a = m.M
	c = m.StepsLeft
	L = 1
	av = m.G1
	if av == L {
		x = e
		y = s
		z = d
		A = q
		B = j
		C = L
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = 11
	goto a
u:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+52))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	N = *(*int32)(unsafe.Add(a, uint32(az+d-4)))
	O = 16711935
	P = base.I32_rotr(N&O, int32(8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = aA
	v = ay
	w = P | base.I32_rotr(N, int32(24))&O
	Q = P
	goto v
w:
	m.StepsLeft = c - 1
	Fn2016(m, v, w, 3, u, h)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		x = u
		y = v
		z = w
		A = q
		B = Q
		C = 2
		goto b
	}
	goto a
x:
	m.G0 = b + 48
	goto y
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, L, N, O, P, Q, e, R, S, T, U, V, W, X, Y, d int32
	var g, j, l, D, E, F, G, Z, aa, ab, ac, ad, ae, af, n, ag int32
	var ah, o, ai, b, p, k, s, aj, H, ak, al, h, am, an, t, q int32
	var u, ao, I, ap, aq, r, ar, v, w, x, J, K, as, at, au, y int32
	var z, A, B, C, av, aw, ax, ay, az, aA, f, aB, aC, aD int32
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	d = l0
	g = l1
	j = l2
	l = l3
	D = i
	E = i
	F = i
	G = i
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	n = i
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	b = D
	p = E
	k = F
	s = G
i:
	aj = m.G1
	H = 0
	if base.B2i32(aj == H)|base.B2i32(n == H) != 0 {
		goto j
	}
	h = p
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	u = j
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto a
	}
	r = u
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	x = g
	J = h
	K = k
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
a:
	au = m.G1
	if au == 0 {
		goto t
	}
u:
	m.StepsLeft = c
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 32
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	X = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = R
	g = Y
	j = S
	l = T
	D = U
	E = V
	F = W
	G = X
	goto e
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = C
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 32
	m.StepsLeft = c
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = af
	goto g
h:
	ah = m.G0
	o = ah - 48
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	b = o
	p = ai
	k = o + 47
	s = o + 40
	goto i
j:
	m.StepsLeft = c - 1
	ak = Fn2006(m, p, g, k, s)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		y = g
		z = j
		A = p
		B = k
		C = 0
		goto b
	}
	h = ak
	goto k
l:
	switch h {
	case 0:
		r = j
		goto p
	case 1, 2, 3, 4, 5, 6:
		q = j
		goto c
	case 7:
		goto v
	default:
	}
	an = base.B2i32(h != 3082)
	if h != 3082 {
		q = an
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t != 0 {
		q = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	q = t
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	u = q
	goto m
n:
	m.StepsLeft = c - 1
	Fn2057(m, d, 16784466, b)
	a = m.M
	c = m.StepsLeft
	I = 1
	ap = m.G1
	if ap == I {
		y = g
		z = u
		A = h
		B = k
		C = I
		goto b
	}
	goto o
q:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(r == v)&base.B2i32(w == l) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	x = b + 16
	J = w
	K = v
	goto r
s:
	m.StepsLeft = c - 1
	Fn2057(m, d, 16960009, x)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == 1 {
		y = x
		z = r
		A = J
		B = K
		C = 2
		goto b
	}
	goto a
t:
	m.G0 = b + 48
	goto u
}
func Fn2222(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, D, E, F, G, H, n, I, J, K, b, u, v, L, N, O int32
	var P, Q, R, S, e, T, o, w, p, q, U, x, V, W, y, d int32
	var f, X, Y, Z, aa, ab, ac, ad, ae, z, af, ag, ah, ai, g, aj int32
	var ak, h, al, am, an, r, ao, ap, aq, ar, as, A, B, C, at, au int32
	var s, av, aw, i, j, k, ax, ay, az, aA, aB, aC, t, aD, aE, aF int32
	_, _ = ap, ar
	l = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	b = l0
	u = l
	v = l
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	e = l
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	p = u
	q = v
i:
	U = m.G1
	x = 0
	if base.B2i32(U == x)|base.B2i32(e == x) != 0 {
		goto j
	}
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	d = p
	f = q
m:
	X = m.G1
	if X == 0 {
		goto n
	}
o:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
c:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	g = d
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	h = g
v:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	r = h
x:
	ao = m.G1
	if ao == 0 {
		goto y
	}
	B = r
z:
	C = B
A:
	at = m.G1
	if at == 0 {
		goto B
	}
	s = C
C:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
b:
	m.StepsLeft = c
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = I
	u = K
	v = J
	goto e
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = k
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
	m.StepsLeft = c
	return
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	e = S
	goto g
h:
	if b == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = base.B2i32(uint32(o) < 2)
	if w != 0 {
		p = o
		q = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o - 1
	m.StepsLeft = c
	return
j:
	m.StepsLeft = c - 1
	Fn2185(m, b)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		i = p
		j = q
		k = 0
		goto a
	}
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = y
	f = base.B2i32(y == 0)
	goto m
n:
	if f != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(Y) <= uint32(b) {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(Z) <= uint32(b) {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(ab)) {
		ac = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = ac
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
E:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if ad == 0 {
		goto c
	}
	goto o
F:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
p:
	m.StepsLeft = c - 1
	Fn1663(m, d, b)
	a = m.M
	c = m.StepsLeft
	z = 1
	af = m.G1
	if af == z {
		i = d
		j = f
		k = z
		goto a
	}
	goto q
r:
	m.StepsLeft = c
	return
s:
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	g = base.B2i32(ai == 0)
	goto t
u:
	if g != 0 {
		C = g
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, _consts[41]))
	h = ak
	goto v
w:
	m.StepsLeft = c - 1
	am = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		i = h
		j = f
		k = 2
		goto a
	}
	r = am
	goto x
y:
	ap = 18699368
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = aq - r
	ar = 18699404
	as = *(*int32)(unsafe.Add(a, _consts[43]))
	A = as - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = A
	B = A
	goto z
B:
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	s = au
	goto C
D:
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		i = s
		j = f
		k = 3
		goto a
	}
	goto b
	goto b
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn2333(m, e, 1211, f)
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
	ai = Fn2333(m, e, 1211, d)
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
	al = Fn1684(m, g, 52)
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
	ar = Fn2231(m, o, 44, p, k)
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
func Fn2379(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1663(m, b, c)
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
	ae = *(*int32)(unsafe.Add(a, _consts[39]))
	i = base.B2i32(ae == 0)
	goto o
p:
	if i != 0 {
		z = i
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, _consts[41]))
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
	al = 18699368
	am = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = am - n
	an = 18699404
	ao = *(*int32)(unsafe.Add(a, _consts[43]))
	x = ao - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = x
	y = x
	goto u
w:
	aq = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn2428(m *base.Module, l0 int32, l1 int32) {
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
	ak = Fn1858(m, b, 118, r, G, r)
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
	Fn1848(m, b, n, d, 0)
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
	aB = Fn1858(m, b, 85, u, u, 0)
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
func Fn2626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, V, W, X, Y, Z, e, aa, ab, ac, ad, ae, af, j, h, k int32
	var C, D, E, ag, ah, ai, aj, ak, al, am, l, an, ao, F, b, s int32
	var ap, t, G, H, aq, ar, f, n, I, J, as, at, au, av, K, L int32
	var aw, ax, N, i, ay, O, az, aA, o, aB, P, aC, aD, aE, aF, aG int32
	var p, aH, aI, aJ, aK, u, v, q, Q, aL, aM, aN, aO, aP, aQ, aR int32
	var R, aS, aT, w, x, aU, S, aV, aW, aX, aY, aZ, a0, a1, a2, r int32
	var a3, a4, a5, T, a6, a7, y, a8, U, a9, ba, z, A, B, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj int32
	d = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	j = l0
	h = l1
	k = l2
	C = d
	D = d
	E = d
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	l = d
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	b = C
	s = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	f = s
	n = E
	I = d
	J = d
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(l == K) != 0 {
		goto n
	}
	N = f
o:
	i = N
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	o = h
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 != 0 {
		goto u
	}
	y = b + 12
v:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
a:
	ba = m.G1
	if ba == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 24
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aa
	h = af
	k = ab
	C = ac
	D = ad
	E = ae
	goto e
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = B
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 24
	m.StepsLeft = c
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	l = am
	goto g
h:
	ao = m.G0
	F = ao - 48
	m.G0 = F
	b = F
	s = base.B2i32(h <= 0)
	goto i
j:
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	H = 514
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	f = t
	n = ar
	I = G
	J = base.B2i32(G&H != H)
	goto k
l:
	if J != 0 {
		goto z
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if at == 1 {
		au = *(*int32)(unsafe.Add(a, uint32(f)+8))
		i = au
		goto p
	}
z:
	if I&1 != 0 {
		goto a
	}
	goto m
n:
	L = 1
	m.StepsLeft = c - 1
	aw = Fn1677(m, f, L)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == L {
		z = h
		A = f
		B = 0
		goto b
	}
	N = aw
	goto o
q:
	if i == 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	az = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	aA = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	o = b + 12
	goto r
s:
	P = 0
	aC = m.G1
	if aC == 2 {
		goto A
	}
	u = o
	v = i
	q = b
	Q = P
B:
	aL = m.G1
	if aL == 2 {
		goto C
	}
	R = P
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	x = Q
F:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(R == S) != 0 {
		goto G
	}
H:
	aW = m.G1
	if aW == 0 {
		goto I
	}
c:
	T = 1
	a6 = m.G1
	if a6 == T {
		z = o
		A = i
		B = T
		goto b
	}
	goto t
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	u = aH
	v = aI
	q = aJ
	Q = aK
	goto B
J:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	goto c
C:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	R = aR
	goto D
E:
	aT = m.G0
	w = aT - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	x = w
	goto F
G:
	m.StepsLeft = c - 1
	Fn1673(m, u, v, q)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto J
	}
	goto H
I:
	m.G0 = x + 16
	goto c
u:
	y = o
	goto v
w:
	U = 1
	m.StepsLeft = c - 1
	Fn1810(m, j, y, U)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == U {
		z = y
		A = i
		B = 2
		goto b
	}
	goto a
x:
	m.G0 = b + 48
	goto y
}
func Fn2637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, af, ag, ah, ai, aj, e, ak, al, am, an, ao, ap, aq, t, k int32
	var f, L, N, O, u, ar, as, at, au, av, aw, ax, n, ay, P, Q int32
	var b, v, g, az, aA, aB, R, aC, S, T, w, x, y, aD, U, aE int32
	var aF, aG, aH, aI, V, aJ, aK, o, p, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, W, aT, aU, X, aV, aW, aX, aY, aZ, a0, a1, a2, Y, a3, a4 int32
	var a5, z, a6, Z, a7, A, a8, aa, ab, d, h, l, a9, ac, ad, q int32
	var r, ba, bb, bc, bd, B, be, bf, ae, s, bg, C, D, bh, bi, E int32
	var F, G, H, I, J, K, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	j = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	t = l0
	k = l1
	f = l2
	L = j
	N = j
	O = j
	u = j
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	n = j
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	b = L
	v = N
	g = O
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	x = v
	y = g
l:
	aD = m.G1
	U = 0
	if base.B2i32(aD == U)|base.B2i32(n == U) != 0 {
		goto m
	}
	Z = x
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	aa = b
	ab = y
p:
	d = aa
	h = Z
	l = ab
b:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	q = l
	r = u
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	ae = d
v:
	s = ae
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	C = k
	D = f
y:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
a:
	m.StepsLeft = c
	return
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = ak
	k = aq
	f = al
	L = am
	N = ao
	O = an
	u = ap
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = K
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
	m.StepsLeft = c
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	n = ax
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+16)))
	b = P
	v = base.B2i32(Q&2 == 0)
	g = Q
	goto j
k:
	if v != 0 {
		goto A
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aA == 1 {
		aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = b
		h = aB
		l = g
		goto b
	}
A:
	if g&16 != 0 {
		goto B
	}
	T = 0
	w = g & 1
	if w != 0 {
		d = b
		h = T
		l = w
		goto b
	}
	x = T
	y = w
	goto l
B:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = base.B2i32(g&1024 == 0)
	if g&1024 == 0 {
		d = b
		h = R
		l = aC
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	d = b
	h = R + S
	l = S
	goto b
m:
	aE = m.G1
	if aE == 2 {
		goto C
	}
	o = b
	p = 1
D:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto E
	}
	W = 0
F:
	if base.B2i32(aL == 0)|base.B2i32(W == 0) != 0 {
		goto G
	}
	X = p
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		E = k
		F = f
		G = b
		H = x
		I = y
		J = u
		K = 0
		goto c
	}
	Z = z
	goto n
C:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	aK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = aJ
	p = aK
	goto D
J:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = p
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	z = 0
	goto d
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	W = aS
	goto F
G:
	m.StepsLeft = c - 1
	aT = Fn1677(m, o, p)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto J
	}
	X = aT
	goto H
I:
	if X != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
		z = aW
		goto d
	}
	z = 0
	goto d
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = base.B2i32(A == 0)
	if A == 0 {
		goto a
	}
	aa = A
	ab = a8
	goto p
q:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	ad = 514
	q = ac
	r = base.B2i32(ac&ad != ad)
	goto r
s:
	if r != 0 {
		goto K
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bb == 1 {
		bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
		s = bc
		goto w
	}
K:
	if q&1 != 0 {
		goto a
	}
	goto t
u:
	B = 1
	m.StepsLeft = c - 1
	be = Fn1677(m, d, B)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == B {
		E = k
		F = f
		G = d
		H = h
		I = q
		J = r
		K = B
		goto c
	}
	ae = be
	goto v
x:
	if s == 0 {
		goto a
	}
	C = k - 1
	D = f + 4
	goto y
z:
	m.StepsLeft = c - 1
	Fn2636(m, t, C, D, h, s)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		E = C
		F = D
		G = s
		H = h
		I = q
		J = r
		K = 2
		goto c
	}
	goto a
	goto a
}
func Fn2696(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, az, aA, aB, aC, aD, g, aE, aF, aG, d, U, V, aH, aI, aJ int32
	var aK, aL, aM, aN, n, aO, W, aP, o, p, aQ, X, aR, Y, E, aS int32
	var aT, aU, aV, aW, q, aX, aY, aZ, a0, r, e, Z, aa, a1, a2, a3 int32
	var a4, a5, a6, a7, F, a8, a9, s, b, ba, bb, t, bc, ab, bd, ac int32
	var be, bf, bg, bh, bi, ad, G, bj, bk, k, bl, ae, bm, bn, af, bo int32
	var ag, bp, bq, ah, br, ai, aj, H, bs, bt, bu, bv, ak, al, am, bw int32
	var bx, by, bz, bA, bB, u, bC, bD, bE, v, bF, I, bG, J, bH, bI int32
	var an, h, bJ, w, bK, x, bL, ao, bM, y, f, bN, ap, bO, aq, bP int32
	var bQ, bR, bS, bT, bU, z, ar, bV, bW, as, bX, l, at, au, bY, bZ int32
	var b0, b1, K, L, N, O, b2, b3, b4, b5, b6, b7, i, b8, b9, ca int32
	var av, cb, cc, P, Q, aw, ax, A, B, R, S int64
	var cd, C, j, ay, T float64
	D = 0
	av = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	d = l0
	U = D
	V = D
	C = float64(0)
	P = av
	Q = av
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	n = D
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	o = U
	p = V
l:
	aQ = m.G1
	if p != 0 {
		goto m
	}
	X = 1
n:
	if X != 0 {
		goto o
	}
	J = o
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	an = J
r:
	h = an
s:
	bJ = m.G1
	if bJ != 0 {
		goto t
	}
	w = base.B2i32(h == 0)
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	x = h
	A = P
	B = Q
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	y = d
	f = x
	j = C
y:
	bN = m.G1
	if y != 0 {
		goto z
	}
	ap = 1
A:
	if ap != 0 {
		goto B
	}
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
d:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	z = y
	ar = f
	ay = j
F:
	bV = m.G1
	bW = m.G1
	if bW != 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	l = as
	at = base.B2i32(bX&144 == 0)
H:
	if at != 0 {
		goto I
	}
	au = 1
J:
	if au != 0 {
		goto K
	}
L:
	b0 = m.G1
	if b0 == 0 {
		goto M
	}
b:
	m.StepsLeft = c
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 36
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cd = *(*float64)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int64)(unsafe.Add(a, uint32(g)+20))
	cc = *(*int64)(unsafe.Add(a, uint32(g)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aE
	U = aG
	V = aF
	C = cd
	P = cb
	Q = cc
	goto h
c:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = O
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(i)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = R
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 36
	m.StepsLeft = c
	return
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(W)+16)))
	o = W
	p = base.B2i32(aP < 0)
	goto l
m:
	X = aQ
	goto n
o:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)|base.B2i32(n == Y) != 0 {
		goto N
	}
	I = o
O:
	bG = m.G1
	if bG == 0 {
		h = I
		goto s
	}
	J = I
	goto p
N:
	E = 0
	aS = m.G1
	if aS == 2 {
		goto P
	}
	r = d
	e = 24
	Z = E
	aa = E
Q:
	a1 = m.G1
	if a1 == 2 {
		goto R
	}
	F = E
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	s = Z
	b = aa
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	t = r
W:
	bc = m.G1
	if t != 0 {
		goto X
	}
	ab = 1
Y:
	if ab != 0 {
		goto Z
	}
aa:
	bg = m.G1
	if bg == 0 {
		goto ab
	}
e:
	bi = m.G1
	if bi == 0 {
		goto ac
	}
	G = t
ad:
	bj = m.G1
	if bj == 0 {
		goto ae
	}
	k = s
af:
	bl = m.G1
	if k != 0 {
		goto ag
	}
	ae = 1
ah:
	if ae != 0 {
		goto ai
	}
	ah = k
aj:
	br = m.G1
	if br == 0 {
		goto ak
	}
	aj = ah
al:
	H = aj
am:
	bs = m.G1
	if bs == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bF = m.G1
	if bF == 1 {
		K = d
		L = o
		N = p
		T = C
		R = P
		S = Q
		O = 0
		goto c
	}
	I = v
	goto O
P:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aX
	e = aY
	Z = a0
	aa = aZ
	goto Q
f:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = am
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = al
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	v = 0
	goto a
R:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	F = a7
	goto S
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(0 < e)
	b = a9
	goto U
V:
	if s != 0 {
		G = r
		goto ad
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	t = base.B2i32(bb&144 == 0)
	goto W
X:
	ab = bc
	goto Y
Z:
	bd = m.G1
	ac = 0
	if base.B2i32(bd == ac)|base.B2i32(F == ac) != 0 {
		goto ao
	}
ap:
	bf = m.G1
	if bf == 0 {
		goto e
	}
	goto aa
ao:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		ak = t
		al = s
		am = 0
		goto f
	}
	goto ap
ab:
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bh)
	goto e
ac:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	v = ad
	goto a
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = base.B2i32(e <= bk)
	goto af
ag:
	ae = bl
	goto ah
ai:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(F == 1) != 0 {
		goto aq
	}
	ag = k
ar:
	bp = m.G1
	if bp == 0 {
		goto as
	}
	ah = ag
	goto aj
aq:
	m.StepsLeft = c - 1
	bn = Fn1726(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	af = 1
	bo = m.G1
	if bo == af {
		ak = G
		al = k
		am = af
		goto f
	}
	ag = bn
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = bq
	goto am
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = ai
	goto al
an:
	bt = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	if H == 0 {
		goto at
	}
	if e != 0 {
		goto au
	}
av:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = bv
	goto a
at:
	v = 0
	goto a
au:
	base.MemoryFill(m, H, int32(0), e)
	goto av
q:
	bI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	an = bI
	goto r
t:
	w = p
	goto u
v:
	if w != 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(h)+16))
	x = base.B2i32(ax < 2)
	A = aw
	B = ax
	goto w
x:
	if x != 0 {
		z = d
		ar = x
		ay = C
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	y = base.B2i32(bM&144 == 0)
	f = ao
	j = base.F64_div(base.F64_convert_i64_s(A), base.F64_convert_i64_u(B-1))
	goto y
z:
	ap = bN
	goto A
B:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 1) != 0 {
		goto aw
	}
ax:
	bQ = m.G1
	if bQ == 0 {
		goto d
	}
	goto C
aw:
	m.StepsLeft = c - 1
	Fn1730(m, f)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bP = m.G1
	if bP == aq {
		K = y
		L = f
		N = w
		T = j
		R = A
		S = B
		O = aq
		goto c
	}
	goto ax
D:
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bS)
	goto d
E:
	if base.F64_ne(j, j) != 0 {
		goto b
	}
	bU = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bU)
	*(*float64)(unsafe.Add(a, uint32(f))) = j
	m.StepsLeft = c
	return
G:
	l = ar
	at = z
	goto H
I:
	au = bV
	goto J
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 2) != 0 {
		goto ay
	}
az:
	goto L
ay:
	m.StepsLeft = c - 1
	Fn1730(m, l)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		K = z
		L = l
		N = w
		T = ay
		R = A
		S = B
		O = 2
		goto c
	}
	goto az
M:
	b1 = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto b
}
func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, ap, aq, ar, as, at, j, au, av, aw, ax, f, L, k, N, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, O, aG, l, n, aH, P, aI, Q int32
	var y, aJ, aK, aL, aM, aN, o, aO, aP, aQ, aR, p, g, R, S, aS int32
	var aT, aU, aV, aW, aX, aY, z, aZ, a0, q, b, a1, a2, r, a3, T int32
	var a4, U, a5, a6, a7, a8, a9, V, A, ba, bb, h, bc, W, bd, be int32
	var X, bf, Y, bg, bh, Z, bi, aa, ab, B, bj, bk, bl, bm, ac, ad int32
	var ae, bn, bo, bp, bq, br, bs, s, bt, bu, bv, t, bw, C, bx, D int32
	var by, bz, af, d, bA, E, bB, F, bC, e, u, bD, bE, ag, i, bF int32
	var bG, bH, bI, bJ, G, ah, ai, bK, H, bL, bM, bN, aj, ak, al, am int32
	var an, bO, bP, bQ, bR, bS, bT, v, bU, bV, bW int32
	var ao, bX, bY, bZ, I, w, b0 int64
	var J float64
	_, _ = bI, bL
	K = 0
	ao = 0
	ap = m.G1
	if ap == 2 {
		goto i
	}
	f = l0
	L = l1
	k = l2
	N = K
j:
	ay = m.G1
	if ay == 2 {
		goto k
	}
	x = K
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	l = L
	n = N
n:
	aH = m.G1
	if n != 0 {
		goto o
	}
	P = 1
p:
	if P != 0 {
		goto q
	}
	D = l
r:
	by = m.G1
	if by == 0 {
		goto s
	}
	af = D
t:
	d = af
u:
	bA = m.G1
	if bA != 0 {
		goto v
	}
	E = base.B2i32(d == 0)
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	F = E
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	G = f
	ah = k
	ai = F
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto B
	}
a:
	bN = m.G1
	if bN == 0 {
		goto C
	}
d:
	m.StepsLeft = c
	return
i:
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
	f = au
	L = ax
	k = av
	N = aw
	goto j
e:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	m.StepsLeft = c
	return
k:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto l
m:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(O)+16)))
	l = O
	n = base.B2i32(aG < 0)
	goto n
o:
	P = aH
	goto p
q:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(x == Q) != 0 {
		goto D
	}
	C = l
E:
	bx = m.G1
	if bx == 0 {
		d = C
		goto u
	}
	D = C
	goto r
D:
	y = 0
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	p = f
	g = 24
	R = y
	S = y
G:
	aS = m.G1
	if aS == 2 {
		goto H
	}
	z = y
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
	q = R
	b = S
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	r = p
M:
	a3 = m.G1
	if r != 0 {
		goto N
	}
	T = 1
O:
	if T != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
f:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	A = r
T:
	ba = m.G1
	if ba == 0 {
		goto U
	}
	h = q
V:
	bc = m.G1
	if h != 0 {
		goto W
	}
	W = 1
X:
	if W != 0 {
		goto Y
	}
	Z = h
Z:
	bi = m.G1
	if bi == 0 {
		goto aa
	}
	ab = Z
ab:
	B = ab
ac:
	bj = m.G1
	if bj == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		aj = f
		ak = l
		al = k
		am = n
		an = 0
		goto e
	}
	C = t
	goto E
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aO
	g = aP
	R = aR
	S = aQ
	goto G
g:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	t = 0
	goto b
H:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = aY
	goto I
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(0 < g)
	b = a0
	goto K
L:
	if q != 0 {
		A = p
		goto T
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = base.B2i32(a2&144 == 0)
	goto M
N:
	T = a3
	goto O
P:
	a4 = m.G1
	U = 0
	if base.B2i32(a4 == U)|base.B2i32(z == U) != 0 {
		goto ae
	}
af:
	a6 = m.G1
	if a6 == 0 {
		goto f
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ac = r
		ad = q
		ae = 0
		goto g
	}
	goto af
R:
	a8 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a8)
	goto f
S:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	t = V
	goto b
U:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(g <= bb)
	goto V
W:
	W = bc
	goto X
Y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(z == 1) != 0 {
		goto ag
	}
	Y = h
ah:
	bg = m.G1
	if bg == 0 {
		goto ai
	}
	Z = Y
	goto Z
ag:
	m.StepsLeft = c - 1
	be = Fn1726(m, b, g, 0)
	a = m.M
	c = m.StepsLeft
	X = 1
	bf = m.G1
	if bf == X {
		ac = A
		ad = h
		ae = X
		goto g
	}
	Y = be
	goto ah
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = bh
	goto ac
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = aa
	goto ab
ad:
	bk = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if B == 0 {
		goto aj
	}
	if g != 0 {
		goto ak
	}
al:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bm
	goto b
aj:
	t = 0
	goto b
ak:
	base.MemoryFill(m, B, int32(0), g)
	goto al
s:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	af = bz
	goto t
v:
	E = n
	goto w
x:
	if E != 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(d)))
	F = base.B2i32(bX != 0)
	goto y
z:
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if u&36 != 0 {
		goto am
	}
	if u&8 != 0 {
		goto an
	}
	if u&18 == 0 {
		I = ao
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD == 0 {
		I = ao
		goto c
	}
	bE = m.G0
	ag = 16
	i = bE - ag
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	bI = Fn1838(m, bF, i+8, bG, bH)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + ag
	w = bZ
h:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	if 0 < w {
		goto a
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bJ
	ah = e
	ai = u
	goto A
am:
	bY = *(*int64)(unsafe.Add(a, uint32(e)))
	w = bY
	goto h
ap:
	w = base.I64_trunc_sat_f64_s(J)
	goto h
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	goto ao
an:
	J = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(J, float64(-9.223372036854775e+18)) != 0 {
		I = int64(-9223372036854775807 - 1)
		goto c
	}
	if base.F64_gt(J, float64(9.223372036854775e+18)) == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 9223372036854775807
	goto a
B:
	H = 1
	m.StepsLeft = c - 1
	bL = Fn1729(m, G, 16829478, -1, H, -1)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == H {
		aj = G
		ak = d
		al = ah
		am = ai
		an = H
		goto e
	}
	goto a
C:
	b0 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b0 + 1
	goto d
}
func Fn2773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, ak, d, f int32
	var x, y, z, A, B, al, am, an, ao, ap, aq, ar, C, as, j, k int32
	var r, D, E, F, G, H, I, J, K, s, L, N, O, i, at, P int32
	var Q, R, t, l, u, au, n, av, aw, c, o, ax, ay, az, p, S int32
	var v, aA, T, q, aB, U, aC, aD, w, aE, V, aF, aG, W, X, Y int32
	var aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ int32
	h = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	d = l0
	f = l1
	x = h
	y = h
	z = h
	A = h
	B = h
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	C = h
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	I = x
	J = y
	K = A
	s = B
h:
	L = I
	N = J
	O = z
	i = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = m.G1
	if at == 0 {
		goto j
	}
	Q = L
	R = N
k:
	t = Q
	l = R
	u = O
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if au == 0 {
		goto l
	}
	c = t
	o = u
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	q = o
o:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(C == U) != 0 {
		goto p
	}
q:
	aD = m.G1
	if aD == 0 {
		t = c
		u = q
		goto a
	}
	w = q
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	V = w
t:
	aF = m.G1
	if base.B2i32(aF == 0)&base.B2i32(i != s) != 0 {
		goto u
	}
	aH = m.G1
	if aH == 0 {
		goto v
	}
b:
	m.StepsLeft = b
	return
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ae
	f = ak
	x = af
	y = ag
	z = ah
	A = ai
	B = aj
	goto d
w:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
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
	C = ar
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(j) < uint32(f) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if uint32(j-f) < uint32(k) {
		goto x
	}
	D = 1
	E = int32(uint32(k) >> (uint(D) % 32))
	F = k
	G = E
	H = E - D
y:
	I = j
	J = F
	K = G
	s = H
	goto h
x:
	r = k - 1
	F = r
	G = f & r
	H = r & j
	goto y
j:
	P = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Q = P
	R = P + i<<2
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	av = base.B2i32(n == 0)
	if n == 0 {
		V = av
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = n
	o = base.B2i32(uint32(aw) < uint32(f))
	goto m
n:
	if o != 0 {
		w = o
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = az - 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto z
	}
	T = p
A:
	q = T
	goto o
z:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+44))
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = aA - 1
	T = v
	goto A
p:
	m.StepsLeft = b - 1
	Fn2771(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto w
	}
	goto q
s:
	t = c
	l = c + 16
	u = w
	goto a
u:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+52))
	W = 1
	X = aG - W
	Y = i + W
	L = X
	N = Y
	O = V
	i = X & Y
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f - 1
	goto b
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, h int32
	var d, u, l, v, D, E, w, ap, aq, ar, as, at, au, av, x, aw int32
	var ax, n, ay, o, az, F, p, aA, y, g, G, H, I, J, z, K int32
	var L, N, A, O, P, aB, i, Q, aC, q, j, aD, R, aE, S, aF int32
	var aG, r, aH, B, aI, T, s, aJ, aK, U, aL, c, aM, V, W, X int32
	var aN, Y, Z, aa, aO, aP, aQ, aR, aS, aT, f, aU, aV, aW int32
	var aX, C, t, aY, ab int64
	k = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	h = l0
	d = l1
	u = l2
	l = l3
	v = l4
	D = k
	E = k
	w = k
	C = 0
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	x = k
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	q = D
	j = E
j:
	aD = m.G1
	if j != 0 {
		goto k
	}
	R = 1
l:
	if R == 0 {
		B = j
		goto c
	}
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(x == S) != 0 {
		goto m
	}
	r = j
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	B = r
c:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	s = w
	t = C
q:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
	c = q
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 40
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int64)(unsafe.Add(a, uint32(e)+28))
	an = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ah
	d = ao
	u = ai
	l = aj
	v = ak
	D = al
	E = am
	w = an
	C = aX
	goto f
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = Z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 40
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
	x = av
	goto h
i:
	if d&3 == 0 {
		g = d
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax == 0 {
		goto u
	}
	n = d + 1
	if n&3 == 0 {
		g = n
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ay == 0 {
		i = n
		goto b
	}
	o = d + 2
	if o&3 == 0 {
		g = o
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az == 0 {
		i = o
		goto b
	}
	F = 3
	p = d + F
	if p&F == 0 {
		g = p
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		i = p
		goto b
	}
	y = d + 4
	if y&3 != 0 {
		i = y
		goto b
	}
	g = y
a:
	G = g - 5
	H = g - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	z = H + I
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = z
		goto v
	}
	N = J
	A = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aB != 0 {
		N = P
		A = A + O
		goto w
	}
	i = P
b:
	Q = i - d
x:
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	q = Q
	j = aC
	goto j
u:
	Q = 0
	goto x
k:
	R = aD
	goto l
m:
	m.StepsLeft = b - 1
	aF = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Y = j
		Z = w
		ab = C
		aa = 0
		goto d
	}
	r = aF
	goto n
o:
	if r == 0 {
		B = r
		goto c
	}
	m.StepsLeft = b
	return 7
p:
	T = q + 1
	s = T
	t = base.I64_extend_i32_u(T) + 48
	goto q
r:
	m.StepsLeft = b - 1
	aK = Fn1669(m, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		Y = B
		Z = s
		ab = t
		aa = U
		goto d
	}
	c = aK
	goto s
t:
	if c == 0 {
		goto y
	}
	V = base.I32_wrap_i64(t)
	if V != 0 {
		goto z
	}
A:
	W = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if s != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	X = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	if X == 0 {
		goto D
	}
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	aY = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1272
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1270
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1271
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b
	return 7
z:
	base.MemoryFill(m, c, int32(0), V)
	goto A
B:
	base.MemoryCopy(m, W, d, s)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	goto E
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ar, as, at, au, av, g, aw, ax, ay, az, w, e, L, N, aA int32
	var aB, aC, aD, aE, aF, aG, x, aH, O, P, Q, o, y, R, S, aI int32
	var aJ, T, aK, aL, p, k, aM, U, aN, V, aO, aP, z, aQ, W, A int32
	var aR, aS, X, aT, q, aU, aV, Y, Z, aa, aW, d, ab, aX, aY, aZ int32
	var l, n, B, r, a0, C, D, a1, a2, ac, ad, h, E, s, ae, a3 int32
	var af, ag, a4, a5, a6, ah, t, ai, aj, F, G, ak, a7, H, al, I int32
	var f, a8, a9, ba, bb, bc, bd, be, bf, am, J, bg, bh, an, ao, bi int32
	var bj, bk, bl, bm, bn, i, bo, bp, bq int32
	var br, bs, c, ap, u, v, K, aq int64
	j = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	w = l0
	e = l1
	c = l2
	L = j
	N = j
	ap = 0
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	x = j
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	o = L
	y = N
	R = j
	S = j
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	p = o
	k = y
	v = ap
k:
	aM = m.G1
	if k != 0 {
		goto l
	}
	U = 1
m:
	if U != 0 {
		goto n
	}
	A = k
o:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(x == 1) != 0 {
		goto p
	}
	q = p
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	Y = A
s:
	Z = q
	aa = Y
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
a:
	bh = m.G1
	if bh == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 32
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	br = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bs = *(*int64)(unsafe.Add(a, uint32(g)+24))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = aw
	e = az
	c = br
	L = ax
	N = ay
	ap = bs
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = an
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
	m.StepsLeft = b
	return
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = aG
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = P + 9
	o = O
	y = P
	R = base.B2i32(uint32(O) < uint32(Q))
	S = Q
	goto i
j:
	if R == 0 {
		goto x
	}
	if o != 0 {
		goto y
	}
	T = 64
z:
	u = base.I64_extend_i32_s(T)
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(u) < uint64(base.I64_extend_i32_u(S)) {
		u = u << 1
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aL
	k = aK
	v = u
	goto k
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = aJ
	aa = y
	goto t
y:
	T = o
	goto z
l:
	U = aM
	goto m
n:
	aN = m.G1
	V = 0
	if base.B2i32(aN == V)|base.B2i32(x == V) != 0 {
		goto B
	}
	z = k
C:
	aQ = m.G1
	if z != 0 {
		goto D
	}
	W = 1
E:
	if W == 0 {
		goto a
	}
	A = z
	goto o
B:
	m.StepsLeft = b - 1
	aO = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		an = k
		ao = 0
		goto b
	}
	z = aO
	goto C
D:
	W = aQ
	goto E
p:
	m.StepsLeft = b - 1
	aS = Fn1672(m, p, v)
	a = m.M
	b = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		an = A
		ao = X
		goto b
	}
	q = aS
	goto q
r:
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(v)
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = aV
	goto s
u:
	d = Z + aa
	if uint64(c) <= 127 {
		goto F
	}
	if uint64(c) <= 16383 {
		goto G
	}
	if uint64(c) <= 72057594037927935 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(c)
	I = base.I32_wrap_i64(c)
	f = 128
	a8 = int32(uint32(I)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(a8)
	a9 = int32(uint32(I)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(a9)
	ba = int32(uint32(I)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(ba)
	bb = base.I32_wrap_i64(int64(uint64(c)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bb)
	bc = base.I32_wrap_i64(int64(uint64(c)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bc)
	bd = base.I32_wrap_i64(int64(uint64(c)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bd)
	be = base.I32_wrap_i64(int64(uint64(c)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(be)
	bf = base.I32_wrap_i64(int64(uint64(c)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bf)
	am = 9
I:
	J = am
c:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J + bg
	m.StepsLeft = b
	return
F:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	J = 1
	goto c
G:
	ab = base.I32_wrap_i64(c)
	aX = ab & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aX)
	aY = int32(uint32(ab)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aY)
	J = 2
	goto c
H:
	aZ = m.G0
	l = aZ - 16
	K = c
	n = 1
	B = l + 3
	r = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.I32_wrap_i64(K) | 128
	*(*uint8)(unsafe.Add(a, uint32(r+(l+6)))) = uint8(a0)
	C = 1
	D = r + C
	aq = int64(uint64(K) >> 7)
	if aq != 0 {
		K = aq
		n = n + C
		B = B + C
		r = D
		goto J
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	a2 = a1 & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(a2)
	ac = n & 3
	ad = 0
	if 4 <= uint32(n) {
		goto K
	}
	ai = r
	aj = ad
L:
	F = d + aj
	G = l + 6 + ai
	ak = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a7)
	H = 1
	al = ak - H
	if al != 0 {
		F = F + H
		G = G - H
		ak = al
		goto M
	}
N:
	am = D
	goto I
K:
	h = B
	E = ad
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = d + E
	ae = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+ae))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a3)
	af = 1
	ag = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+ag))))
	*(*uint8)(unsafe.Add(a, uint32(s+af))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+af))))
	*(*uint8)(unsafe.Add(a, uint32(s+ag))) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(s+ae))) = uint8(a6)
	ah = 4
	t = E + ah
	if n&-4 != t {
		h = h - ah
		E = t
		goto O
	}
	if ac == 0 {
		goto N
	}
	ai = t ^ -1 + D
	aj = t
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
	goto w
}
func Fn2828(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, V, W, X, Y, Z, i, aa, ab, ac, d, z, A, ad, ae, af int32
	var ag, ah, ai, aj, j, ak, al, B, C, D, e, E, am, F, an, ao int32
	var G, o, H, I, p, ap, aq, ar, g, q, f, as, J, at, K, au int32
	var av, k, aw, L, ax, N, r, ay, s, c, az, O, aA, aB, aC, h int32
	var aD, aE, aF, aG, aH, t, aI, P, Q, R, S, aJ, T, u, aK, aL int32
	var aM, v, w, x, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	var aW, U, aX, y int64
	n = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	d = l0
	z = n
	A = n
	U = 0
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	j = n
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	g = d
	q = z
	f = A
	y = U
i:
	as = m.G1
	if g != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	L = g
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	s = L
	c = q
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	h = s
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	t = h
w:
	aI = m.G1
	if aI != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if P != 0 {
		goto y
	}
	Q = t
z:
	R = Q
A:
	S = R
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
D:
	u = S
b:
	aK = m.G1
	if aK == 0 {
		goto E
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
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int64)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = aa
	z = ac
	A = ab
	U = aW
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = y
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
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
	j = aj
	goto g
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	B = *(*int32)(unsafe.Add(a, uint32(al)+52))
	C = 0
	D = base.B2i32(B == C)
	if D == C {
		goto F
	}
	I = D
G:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	aX = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = base.B2i32(ar == 0)
	q = I
	f = p
	y = aX
	goto i
F:
	e = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = base.B2i32(E != 1)
	if E != 1 {
		o = am
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	an = base.B2i32(F != d)
	if F != d {
		o = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+60))
	G = ao | 32
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = G
	o = G
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H != 0 {
		e = H
		goto H
	}
	I = o
	goto G
j:
	J = as
	goto k
l:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(j == K) != 0 {
		goto I
	}
	k = g
J:
	aw = m.G1
	if aw == 0 {
		goto K
	}
L:
	L = k
	goto m
I:
	m.StepsLeft = b - 1
	au = Fn2842(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		v = g
		w = q
		x = 0
		goto a
	}
	k = au
	goto J
K:
	if k != 0 {
		u = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto L
n:
	N = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if ay != 0 {
		u = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = 1
	s = N
	c = r
	goto o
p:
	m.StepsLeft = b - 1
	Fn2830(m, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aA = m.G1
	if aA == O {
		v = s
		w = c
		x = O
		goto a
	}
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = aC
	goto s
t:
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = aE
	goto B
v:
	m.StepsLeft = b - 1
	aG = Fn1865(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		v = h
		w = c
		x = 2
		goto a
	}
	t = aG
	goto w
x:
	R = t
	goto A
y:
	Q = P
	goto z
C:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	goto D
E:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = y
	m.StepsLeft = b
	return u
}
func Fn3169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, V, W, X, Y, d, j, q, r, Z int32
	var aa, ab, ac, ad, ae, af, k, ag, s, ah, t, ai, h, e, aj, u int32
	var ak, al, c, am, l, an, ao, ap, v, aq, ar, w, n, o, x, as int32
	var y, z, A, B, C, D, E, at, F, au, av, p, G, H, I, aw int32
	var J, ax, K, L, N, O, P, ay, az, aA, aB, aC, aD, i, aE, aF int32
	var aG int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	d = l0
	j = f
	q = f
	r = f
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	k = f
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	h = q
	e = r
h:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(k == u) != 0 {
		goto i
	}
	c = j
j:
	am = m.G1
	if am != 0 {
		goto k
	}
	l = base.B2i32(e <= 0)
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	D = l
	E = e
n:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
a:
	av = m.G1
	if av == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = V
	j = Y
	q = W
	r = X
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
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
	k = af
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = ah
r:
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	h = ai
	e = t
	goto h
q:
	t = int32(uint32(s)>>15) & 127
	goto r
i:
	m.StepsLeft = b - 1
	ak = Fn3063(m, h, e)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		L = j
		N = h
		O = e
		P = 0
		goto b
	}
	c = ak
	goto j
k:
	l = h
	goto l
m:
	if l != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ao&32 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = ap
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aq&32 != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = ar
v:
	n = v
	o = w + e<<2 - 4
	x = e + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	y = 4
	z = o - y
	A = n + y
	B = 1
	C = x - B
	if uint32(B) < uint32(C) {
		n = A
		o = z
		x = C
		goto w
	}
	D = A
	E = z
	goto n
s:
	v = d + 12
	goto t
u:
	w = c + 12
	goto v
o:
	m.StepsLeft = b - 1
	Fn4544(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	au = m.G1
	if au == F {
		L = c
		N = D
		O = E
		P = F
		goto b
	}
	goto a
p:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	G = 8192
	H = p & G
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&G != 0 {
		goto x
	}
	if H != 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+12)))
	K = ax
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	m.StepsLeft = b
	return c
x:
	if H != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = aw
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-4161537 | J<<15
	m.StepsLeft = b
	return c
A:
	J = int32(uint32(p)>>15) & 127
	goto B
y:
	K = int32(uint32(p)>>15) & 127
	goto z
}
func Fn3375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, av, aw, ax, ay, az, Q, aA, aB, R, j, aC, aD, aE, aF, aG int32
	var aH, aI, S, aJ, aK, T, z, U, aL, V, aM, A, aN, W, aO, aP int32
	var aQ, aR, aS, X, aT, aU, d, B, aV, aW, aX, aY, aZ, a0, a1, e int32
	var a2, a3, C, k, D, a4, a5, E, a6, a7, f, a8, Y, F, Z, aa int32
	var g, a9, ab, ac, ba, bb, l, bc, c, h, ad, bd, ae, be, af, G int32
	var bf, bg, bh, bi, bj, H, bk, bl, bm, i, n, ag, bn, bo, bp, bq int32
	var br, bs, bt, o, bu, bv, I, p, bw, ah, bx, by, q, bz, bA, r int32
	var bB, bC, ai, bD, J, bE, aj, bF, bG, K, L, N, O, bH, bI, bJ int32
	var bK, bL, bM, P, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, s, b0, b1, b2, b3, b4, b5, b6, b7, ak, al, b8, b9, am, ca int32
	var cb, cc, cd, ce, cf, an, cg, ch, ci, cj, ck, ao, ap, cl, t, cm int32
	var cn, co, u, cp, cq, cr, aq, cs, v, w, x, ct, cu, cv, cw, cx int32
	var cy, ar, cz, cA, cB, as, cC, at, cD, cE, cF, cG, cH, cI, cJ, au int32
	var cK, cL, cM int32
	var cN, cO int64
	y = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	R = l0
	j = l1
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	S = y
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	A = R
l:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(S == W) != 0 {
		goto m
	}
	at = j
n:
	cD = m.G1
	if cD == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aA
	j = aB
	goto h
p:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = j
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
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
	S = aI
	goto j
k:
	aK = m.G0
	T = 16
	z = aK - T
	m.G0 = z
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	aL = *(*int32)(unsafe.Add(a, uint32(U+8)))
	V = *(*int32)(unsafe.Add(a, uint32(aL+T)))
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM | 4096
	A = z
	goto l
m:
	aO = m.G1
	if aO == 2 {
		goto q
	}
	d = j
	B = y
r:
	aV = m.G1
	if aV == 2 {
		goto s
	}
	e = y
t:
	a2 = m.G1
	if a2 != 0 {
		goto u
	}
	a3 = m.G0
	C = a3 - 16
	m.G0 = C
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(D+44)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if a5&128 == 0 {
		goto v
	}
	E = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	f = D + 72
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a6+a7<<(uint(E)%32)) <= uint32(f-16) {
		c = E
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if Y&128 != 0 {
		goto x
	}
	F = f - 16
y:
	if F == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F+8)))
	m.StepsLeft = b - 1
	aa = Fn5668(m, Z)
	a = m.M
	b = m.StepsLeft
	if aa&-3 != 0 {
		c = aa
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn5667(m, Z)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if g == a9 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ab < 10 {
		goto d
	}
	ac = g + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ba&32 != 0 {
		goto B
	}
	l = ac
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l+ab-1))))
	if bc != 41 {
		goto d
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l)))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cN^8386019631004280104|(cO^32) == 0 {
		c = 2
		goto a
	}
d:
	c = g
a:
	m.G0 = C + 16
	h = c
	ad = base.B2i32(c != 2)
D:
	bd = m.G1
	ae = 0
	if ad&base.B2i32(bd == ae) == ae {
		goto E
	}
F:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	t = h
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	u = d
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	aq = u
L:
	cs = m.G1
	if cs == 0 {
		as = aq
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		goto p
	}
	at = as
	goto n
q:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = aT
	B = aU
	goto r
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = x
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	as = 0
	goto e
s:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto t
u:
	h = B
	ad = B
	goto D
v:
	F = D + 28
	goto y
x:
	if Y&2048 != 0 {
		f = f + 28
		goto w
	}
	c = E
	goto a
z:
	c = 2
	goto a
A:
	c = 2
	goto a
B:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = bb
	goto C
E:
	be = m.G1
	af = 0
	if base.B2i32(be == af)|base.B2i32(e == af) != 0 {
		goto M
	}
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	goto F
M:
	G = 0
	bf = m.G1
	if bf == 2 {
		goto P
	}
	i = 16856525
	n = G
	ag = G
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	o = G
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	p = ag
U:
	bw = m.G1
	ah = 0
	if base.B2i32(bw == ah)|base.B2i32(o == ah) != 0 {
		goto V
	}
	q = n
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	r = p
Y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(o == 1) != 0 {
		goto Z
	}
	J = i
aa:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 2) != 0 {
		goto ab
	}
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
ae:
	bQ = m.G1
	if bQ == 1 {
		v = d
		w = h
		x = 0
		goto b
	}
	goto N
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	bl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bk
	n = bm
	ag = bl
	goto Q
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = O
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	goto ae
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	o = bt
	goto S
T:
	bv = m.G0
	I = bv - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	p = I
	goto U
V:
	m.StepsLeft = b - 1
	bx = Fn3615(m)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		K = i
		L = n
		N = p
		O = 0
		goto c
	}
	q = bx
	goto W
X:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = bA
	goto Y
Z:
	m.StepsLeft = b - 1
	bC = Fn7439(m, q, i, r)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bD = m.G1
	if bD == ai {
		K = i
		L = q
		N = r
		O = ai
		goto c
	}
	J = bC
	goto aa
ab:
	aj = 2
	m.StepsLeft = b - 1
	Fn4089(m, aj, J)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		K = J
		L = q
		N = r
		O = aj
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	s = h
ag:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto ah
	}
	ak = 0
ai:
	if base.B2i32(b0 == 0)|base.B2i32(ak == 0) != 0 {
		goto aj
	}
	am = s
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	cl = m.G1
	if cl == ap {
		v = d
		w = h
		x = ap
		goto b
	}
	t = ao
	goto H
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto ag
am:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + an
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = s
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + an
	ao = 0
	goto f
ah:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ak = b7
	goto ai
aj:
	al = 1
	m.StepsLeft = b - 1
	b8 = Fn4314(m, s, al)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == al {
		goto am
	}
	am = b8
	goto ak
al:
	ao = am
	goto f
I:
	m.StepsLeft = b - 1
	cn = Fn4305(m, d, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		v = d
		w = t
		x = 2
		goto b
	}
	u = cn
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn5739(m, u, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		v = u
		w = t
		x = 3
		goto b
	}
	aq = cq
	goto L
o:
	m.G0 = A + 16
	m.StepsLeft = b
	return at
}
func Fn3479(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bx = Fn8712(m, y, 2865, L, L)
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
	bA = Fn7586(m, A)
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
	bD = Fn3621(m)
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
	bG = Fn3617(m)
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
	ak = Fn3565(m, l)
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
	bM = Fn7542(m, c)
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
	bQ = Fn3570(m, c)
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
	bV = Fn7542(m, c)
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
	bZ = Fn7659(m, c)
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
		t = 18725124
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
	ar = 18726620
aB:
	t = ar
	goto b
az:
	t = 18725120
	goto b
ay:
	t = 18725116
	goto b
aA:
	ar = 18725052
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
	cs = *(*int32)(unsafe.Add(a, _consts[21]))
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
		u = 18725124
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
	aw = 18726620
aK:
	u = aw
	goto c
aI:
	u = 18725120
	goto c
aH:
	u = 18725116
	goto c
aJ:
	aw = 18725052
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
	Fn3993(m, Y, 16818818, k)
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
func Fn3517(m *base.Module, l0 int32) int32 {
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
	ax = Fn5881(m, b)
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
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	aE = *(*int32)(unsafe.Add(a, _consts[47]))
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
	aV = Fn8538(m, l, x, y, P, y)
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
func Fn3611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, c, i int32
	var e, f, F, G, y, ac, ad, ae, af, ag, ah, ai, j, aj, ak, H int32
	var p, k, al, am, q, g, an, I, ao, ap, l, aq, n, ar, r, z int32
	var as, at, J, au, A, av, K, B, C, D, aw, ax, s, ay, az, aA int32
	var L, N, O, P, aB, aC, aD, E, aE, aF, aG, t, u, v, w, x int32
	var aH, aI, aJ, aK, aL, aM, h, aN, aO, aP int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	c = l0
	i = l1
	e = l2
	f = l3
	F = o
	G = o
	y = o
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	j = o
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	p = F
	k = G
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	q = p
	g = y
i:
	an = m.G1
	I = 0
	if base.B2i32(an == I)|base.B2i32(j == I) != 0 {
		goto j
	}
	l = q
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	r = e
	z = l
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	A = c
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	K = A
	B = r
	C = z
	D = g
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	s = K
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	L = s
	N = B
	O = C
	P = D
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	E = L
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 28
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = V
	i = ab
	e = W
	f = X
	F = Y
	G = Z
	y = aa
	goto c
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = x
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 28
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
	j = ai
	goto e
f:
	ak = m.G0
	H = ak - 16
	m.G0 = H
	p = base.B2i32(uint32(i) <= uint32(c))
	k = H
	goto g
h:
	if p != 0 {
		K = c
		B = e
		C = p
		D = y
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	q = am
	g = i - c
	goto i
j:
	m.StepsLeft = b - 1
	ao = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		t = c
		u = e
		v = q
		w = g
		x = 0
		goto a
	}
	l = ao
	goto k
l:
	if g < l {
		goto C
	}
	n = l
D:
	if n <= 0 {
		L = c
		N = e
		O = n
		P = g
		goto w
	}
	if e != 0 {
		goto E
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(f+20)))
	r = ar
	z = n
	goto m
C:
	n = l ^ -1 + g
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto F
n:
	m.StepsLeft = b - 1
	at = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, i, f)
	a = m.M
	b = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		t = c
		u = r
		v = z
		w = g
		x = J
		goto a
	}
	A = at
	goto o
p:
	m.G0 = k + 16
	m.StepsLeft = b
	return A
r:
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	s = ax
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, s, 16859584, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		t = s
		u = B
		v = C
		w = D
		x = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	E = aD
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16813831, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		t = E
		u = N
		v = O
		w = P
		x = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aU = Fn4136(m, D, E)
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
	if F == 17965940 {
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
	Fn4019(m, j, 17965940)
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
	bo = *(*int32)(unsafe.Add(a, _consts[20]))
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
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[49]))))
		n = N
		O = base.B2i32(bt&7 != 2)
		P = l
		goto T
	}
	br = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bw = Fn3802(m, n, -1, s, Q, Q, Q)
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
	bB = Fn3813(m, n, -1, R, 0)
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
	Fn4122(m, S)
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
	Fn4020(m, o, 16831287)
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
	bW = *(*int32)(unsafe.Add(a, _consts[50]))
	aj = bW
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16831196, 0)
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
func Fn3823(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aE, aF, aG, aH, aI, D, aJ, aK, aL, aM, c, f, Q, g, aN int32
	var aO, aP, aQ, aR, aS, aT, h, aU, ad, E, aV, aW, aX, aY, aZ, R int32
	var a0, a1, a2, d, p, ae, a3, a4, a5, a6, a7, a8, a9, q, ba, i int32
	var bb, bc, af, ag, j, k, ah, bd, S, ai, be, aj, bf, bg, bh, ak int32
	var bi, r, bj, al, bk, s, t, bl, am, bm, bn, an, T, U, bo, bp int32
	var F, bq, br, bs, ao, ap, aq, bt, bu, V, bv, bw, bx, G, H, I int32
	var J, by, bz, bA, bB, bC, bD, W, bE, bF, bG, bH, bI, l, bJ, bK int32
	var ar, as, X, e, n, bL, K, Y, Z, bM, at, bN, bO, aa, bP, bQ int32
	var au, bR, L, av, aw, N, O, ax, ay, bS, bT, bU, az, ab, bV, o int32
	var u, v, w, bW, bX, bY, aA, aB, aC, aD, bZ, b0, ac, b1, b2, b3 int32
	var x, y, z, A, B, b4, b5, b6, b7, b8, b9, P, ca, cb, cc int32
	C = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	f = C
	Q = C
	g = C
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	h = C
i:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(h == ad) != 0 {
		goto j
	}
k:
	bI = m.G1
	if bI != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	X = f
	e = l
	n = g
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	Z = X
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aa = Z
u:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto v
	}
	au = c + 20
	if n&1 == 0 {
		goto w
	}
	L = au
x:
	if L == 0 {
		aA = L
		aB = aa
		aC = e
		aD = n
		goto y
	}
	av = 2
	aw = *(*int32)(unsafe.Add(a, uint32(L+108)))
	N = aw
	O = av
	ax = base.B2i32(aw == av)
z:
	if ax != 0 {
		goto A
	}
	ay = 1
B:
	if ay != 0 {
		goto C
	}
	ab = O
D:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	o = N
	u = ab
	v = e
	w = n
c:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	aA = o
	aB = u
	aC = v
	aD = w
y:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ac = aA
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	b3 = m.G1
	if b3 == 0 {
		goto M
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
	D = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = aJ
	f = aM
	Q = aK
	g = aL
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = A
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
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
	h = aT
	goto i
j:
	E = 0
	aV = m.G1
	if aV == 2 {
		goto N
	}
	d = c
	p = E
	ae = E
O:
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	q = E
Q:
	ba = m.G1
	if ba != 0 {
		goto R
	}
	i = base.B2i32(d == 0)
S:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	j = p
	k = i
	ah = E
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
W:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(q == aj) != 0 {
		goto X
	}
Y:
	bg = m.G1
	if bg == 0 {
		goto Z
	}
aa:
	bh = m.G1
	if bh == 0 {
		goto ab
	}
	s = j
	t = k
d:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(q == 1) != 0 {
		goto ac
	}
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
	an = d
	T = s
	U = t
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	F = an
ah:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(q == 2) != 0 {
		goto ai
	}
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	ao = F
	ap = T
	aq = U
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	V = ao
an:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto ao
	}
ap:
	bx = m.G1
	if bx == 0 {
		goto aq
	}
e:
	bH = m.G1
	if bH == 1 {
		x = c
		y = f
		z = Q
		A = g
		B = 0
		goto a
	}
	goto k
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d = a0
	p = a2
	ae = a1
	goto O
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = H
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto e
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	q = a9
	goto Q
R:
	i = ae
	goto S
T:
	if i != 0 {
		s = p
		t = i
		goto d
	}
	if d&3 != 0 {
		s = p
		t = i
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 != 12 {
		s = p
		t = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = af & -2
	j = af
	k = ag
	ah = ag
	goto U
V:
	S = ah
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17965940 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ai != 0 {
		S = ai
		goto ar
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn4019(m, k, 17965940)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = d
		H = j
		I = k
		J = 0
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ak = d + 20
	if j&1 == 0 {
		goto as
	}
	r = ak
at:
	if r == 0 {
		an = r
		T = j
		U = k
		goto af
	}
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	al = *(*int32)(unsafe.Add(a, uint32(bj+24)))
	bk = base.B2i32(al != r)
	if al != r {
		ao = bk
		ap = j
		aq = k
		goto al
	}
	goto e
as:
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = bi
	goto at
ac:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16831287)
	a = m.M
	b = m.StepsLeft
	am = 1
	bm = m.G1
	if bm == am {
		G = d
		H = s
		I = t
		J = am
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bp = *(*int32)(unsafe.Add(a, _consts[50]))
	F = bp
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		G = F
		H = T
		I = U
		J = 2
		goto b
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bu = *(*int32)(unsafe.Add(a, _consts[21]))
	V = bu
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16835416, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		G = V
		H = ap
		I = aq
		J = 3
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = Q
	goto m
n:
	if l != 0 {
		o = c
		u = f
		v = l
		w = g
		goto c
	}
	if c&3 != 0 {
		o = c
		u = f
		v = l
		w = g
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		o = c
		u = f
		v = l
		w = g
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	X = as
	e = as
	n = ar
	goto o
p:
	K = X
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 17965940 {
		aa = K
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if Y != 0 {
		K = Y
		goto au
	}
	Z = Y
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17965940)
	a = m.M
	b = m.StepsLeft
	at = 1
	bN = m.G1
	if bN == at {
		x = c
		y = Z
		z = e
		A = n
		B = at
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = c
	O = aa
	ax = e
	goto z
w:
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	L = bR
	goto x
A:
	ay = bP
	goto B
C:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 2) != 0 {
		goto av
	}
	az = O
aw:
	ab = az
	goto D
av:
	m.StepsLeft = b - 1
	bT = Fn6067(m, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		x = N
		y = O
		z = e
		A = n
		B = 2
		goto a
	}
	az = bT
	goto aw
E:
	m.StepsLeft = b
	return ab
F:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16831287)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		x = o
		y = u
		z = v
		A = w
		B = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b0 = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = b0
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16831196, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		x = ac
		y = aB
		z = aC
		A = aD
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ad, ae, af, ag, ah, g, ai, aj, ak, al, am, c, C, h, R int32
	var S, an, ao, ap, aq, ar, as, at, i, au, T, D, e, j, q, av int32
	var aw, U, V, E, d, f, ax, r, F, G, ay, W, az, aA, X, aB int32
	var Y, aC, s, H, t, u, aD, Z, aE, aF, aG, aH, aI, v, aJ, aK int32
	var aL, aM, I, J, K, L, aN, aO, aP, aQ, aR, aS, aT, aU, aa, ab int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6, ac, a7, a8 int32
	var k, l, n, a9, ba, bb, N, O, P, bc, bd, Q, be, bf, bg, x int32
	var y, z, A, B, bh, bi, bj, bk, bl, bm, o, bn, bo, bp int32
	_ = aV
	p = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	C = l1
	h = p
	R = p
	S = p
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	i = p
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	e = C
	j = R
	q = S
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	E = e
	d = h
	f = j
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	G = E
n:
	ay = m.G1
	W = 0
	if base.B2i32(ay == W)|base.B2i32(i == W) != 0 {
		goto o
	}
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	X = G
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	t = X
	u = f
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	k = t
	l = d
	n = u
b:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	N = k
	O = l
	P = n
c:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	Q = c
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	bg = m.G1
	if bg == 0 {
		goto E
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
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = ai
	C = aj
	h = am
	R = ak
	S = al
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = B
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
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
	i = at
	goto h
i:
	T = m.G0
	D = T - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	e = base.B2i32(c == 0)
	j = T
	q = D
	goto j
k:
	if e != 0 {
		k = e
		l = h
		n = j
		goto b
	}
	if c&3 != 0 {
		k = e
		l = h
		n = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		k = e
		l = h
		n = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	E = V
	d = U
	f = V
	goto l
m:
	r = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17966644 {
		X = r
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if F != 0 {
		r = F
		goto F
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17966644)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = c
		y = G
		z = d
		A = f
		B = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Y = c + 20
	if d&1 == 0 {
		goto G
	}
	s = Y
H:
	if s == 0 {
		N = s
		O = d
		P = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == 10 {
		N = H
		O = d
		P = f
		goto c
	}
	t = H
	u = q + 12
	goto t
G:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = aC
	goto H
u:
	Z = 2
	aE = m.G1
	if aE == Z {
		goto I
	}
	I = t
	J = 1
	K = u
	L = Z
J:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto K
	}
	aa = 0
L:
	if base.B2i32(aN == 0)|base.B2i32(aa == 0) != 0 {
		goto M
	}
N:
	aX = m.G1
	if aX == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	a7 = m.G1
	if a7 == ac {
		x = c
		y = t
		z = d
		A = u
		B = ac
		goto a
	}
	goto v
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	I = aJ
	J = aK
	K = aL
	L = aM
	goto J
O:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ab
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	goto d
K:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = aU
	goto L
M:
	ab = 0
	m.StepsLeft = b - 1
	aV = Fn6421(m, I, J, K, L, ab)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto O
	}
	goto N
w:
	m.G0 = q + 16
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16830116)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		x = c
		y = k
		z = l
		A = n
		B = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = bd
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16830082, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		x = Q
		y = N
		z = O
		A = P
		B = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, p, f int32
	var q, D, E, ac, F, aW, aX, aY, aZ, a0, a1, a2, d, a3, a4, ad int32
	var k, a5, ae, r, a6, a7, a8, a9, ba, s, bb, bc, bd, be, t, G int32
	var H, af, bf, bg, bh, bi, bj, bk, bl, ag, bm, bn, bo, I, J, bp int32
	var ah, bq, br, ai, bs, bt, bu, bv, bw, bx, by, u, bz, bA, bB, aj int32
	var bC, c, bD, bE, ak, al, bF, am, bG, bH, bI, bJ, bK, K, bL, bM int32
	var bN, L, l, N, bO, bP, bQ, bR, bS, bT, bU, O, bV, bW, v, bX int32
	var an, ao, bY, bZ, w, b0, b1, P, b2, b3, ap, b4, aq, b5, ar, as int32
	var at, b6, b7, b8, b9, ca, cb, Q, cc, cd, ce, au, av, cf, aw, cg int32
	var n, ch, ci, ax, cj, ck, cl, cm, cn, x, co, cp, cq, cr, R, S int32
	var y, ay, cs, ct, cu, cv, cw, cx, cy, az, cz, cA, T, U, cB, aA int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, z, cL, cM, cN, cO, cP, cQ int32
	var cR, A, cS, aB, cT, cU, cV, cW, cX, V, cY, cZ, c0, W, o, X int32
	var c1, c2, c3, c4, c5, c6, c7, Y, c8, c9, B, da, aC, aD, db, dc int32
	var Z, dd, de, aa, df, dg, aE, dh, di, aF, aG, aH, dj, dk, dl, dm int32
	var dn, do, ab, dp, dq, dr, ds, dt, du, dv, dw, aI, dx, dy, aJ, dz int32
	var g, h, i, dA, dB, dC, dD, dE, dF, j, dG, dH, dI int32
	_, _, _, _ = cC, cQ, dg, du
	C = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	p = l0
	f = l1
	q = l2
	D = l3
	E = l4
	ac = C
	F = C
j:
	aW = m.G1
	if aW == 2 {
		goto k
	}
	d = C
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	k = ac
n:
	a5 = m.G1
	ae = 0
	if base.B2i32(a5 == ae)|base.B2i32(d == ae) != 0 {
		goto o
	}
	c = p
p:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto q
	}
	ak = base.B2i32(f == 0)
r:
	if ak != 0 {
		goto s
	}
	al = 1
t:
	if al != 0 {
		goto u
	}
	A = f
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 4) != 0 {
		goto w
	}
x:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 5) != 0 {
		goto y
	}
z:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 6) != 0 {
		goto A
	}
	aJ = c
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 28
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = aP
	f = aV
	q = aQ
	D = aR
	E = aS
	ac = aT
	F = aU
	goto j
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = i
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	m.StepsLeft = b
	return 0
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d = a2
	goto l
m:
	a4 = m.G0
	ad = a4 - 16
	m.G0 = ad
	k = ad
	goto n
o:
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	t = r
	G = r
	H = p
	af = r
E:
	bf = m.G1
	if bf == 2 {
		goto F
	}
	ag = r
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	I = H
	J = af
I:
	bp = m.G1
	ah = 0
	if base.B2i32(bp == ah)|base.B2i32(ag == ah) != 0 {
		goto J
	}
	ai = t
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		g = p
		h = f
		i = 0
		goto a
	}
	c = aj
	goto p
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bb
	G = bc
	H = bd
	af = be
	goto E
M:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	aj = 0
	goto b
F:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ag = bl
	goto G
H:
	bn = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	bo = Fn3564(m, H)
	a = m.M
	b = m.StepsLeft
	I = bo
	J = bn
	goto I
J:
	m.StepsLeft = b - 1
	bq = Fn7552(m, J, t, G, I)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto M
	}
	ai = bq
	goto K
L:
	aj = ai
	goto b
q:
	ak = F
	goto r
s:
	al = bD
	goto t
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto N
	}
	aw = f
O:
	cg = m.G1
	if cg != 0 {
		goto P
	}
	n = base.B2i32(q == 0)
Q:
	ch = m.G1
	if ch == 0 {
		goto R
	}
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
c:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
V:
	A = n
	goto v
N:
	am = 0
	bG = m.G1
	if bG == 2 {
		goto W
	}
	L = c
	l = f
	N = am
X:
	bO = m.G1
	if bO == 2 {
		goto Y
	}
	O = am
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	v = L
ab:
	bX = m.G1
	an = 0
	if base.B2i32(bX == an)|base.B2i32(O == an) != 0 {
		goto ac
	}
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	w = v
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	P = N
ah:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(O == 1) != 0 {
		goto ai
	}
	aq = w
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	cf = m.G1
	if cf == av {
		g = c
		h = f
		i = av
		goto a
	}
	aw = au
	goto O
W:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = bL
	l = bM
	N = bN
	goto X
e:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = at
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = as
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	au = 0
	goto d
Y:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto Z
aa:
	if l != 0 {
		w = L
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, _consts[21]))
	v = bW
	goto ab
ac:
	ao = 0
	m.StepsLeft = b - 1
	Fn3993(m, v, 16845420, ao)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ar = v
		as = N
		at = ao
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	b1 = Fn9840(m, l)
	a = m.M
	b = m.StepsLeft
	P = b1
	goto ah
ai:
	m.StepsLeft = b - 1
	b3 = Fn7565(m, w, l, P)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b4 = m.G1
	if b4 == ap {
		ar = w
		as = P
		at = ap
		goto e
	}
	aq = b3
	goto aj
ak:
	au = aq
	goto d
P:
	n = aw
	goto Q
R:
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	goto S
T:
	ax = 0
	cj = m.G1
	if cj == 2 {
		goto al
	}
	R = c
	S = 16904766
	y = k
	ay = ax
am:
	cs = m.G1
	if cs == 2 {
		goto an
	}
	az = ax
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	U = ay
aq:
	cB = m.G1
	aA = 0
	if base.B2i32(cB == aA)|base.B2i32(az == aA) != 0 {
		goto ar
	}
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		g = c
		h = n
		i = 2
		goto a
	}
	goto c
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = co
	S = cp
	y = cq
	ay = cr
	goto am
au:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto f
an:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	az = cy
	goto ao
ap:
	cA = m.G0
	T = cA - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = y
	U = T
	goto aq
ar:
	m.StepsLeft = b - 1
	cC = Fn7440(m, R, S, y)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto au
	}
	goto as
at:
	m.G0 = U + 16
	goto f
U:
	m.StepsLeft = b - 1
	cQ = Fn7565(m, c, 16993965, 2)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = c
		h = n
		i = 3
		goto a
	}
	goto V
w:
	aB = 0
	cT = m.G1
	if cT == 2 {
		goto av
	}
	W = c
	o = 16993766
	X = aB
aw:
	c1 = m.G1
	if c1 == 2 {
		goto ax
	}
	Y = aB
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	B = W
aA:
	da = m.G1
	aC = 0
	if base.B2i32(da == aC)|base.B2i32(Y == aC) != 0 {
		goto aB
	}
aC:
	dc = m.G1
	if dc == 0 {
		goto aD
	}
	Z = B
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	aa = X
aG:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(Y == 1) != 0 {
		goto aH
	}
aI:
	di = m.G1
	if di == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		g = c
		h = A
		i = 4
		goto a
	}
	goto x
av:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	cZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = cY
	o = cZ
	X = c0
	goto aw
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aH
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aG
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto g
ax:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	Y = c7
	goto ay
az:
	if o != 0 {
		Z = W
		goto aE
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[21]))
	B = c9
	goto aA
aB:
	aD = 0
	m.StepsLeft = b - 1
	Fn3993(m, B, 16845420, aD)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		aF = B
		aG = X
		aH = aD
		goto h
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	de = Fn9840(m, o)
	a = m.M
	b = m.StepsLeft
	aa = de
	goto aG
aH:
	m.StepsLeft = b - 1
	dg = Fn7565(m, Z, o, aa)
	a = m.M
	b = m.StepsLeft
	aE = 1
	dh = m.G1
	if dh == aE {
		aF = Z
		aG = aa
		aH = aE
		goto h
	}
	goto aI
y:
	m.StepsLeft = b - 1
	du = Fn7440(m, c, D, E)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = c
		h = A
		i = 5
		goto a
	}
	goto z
A:
	aI = 1
	m.StepsLeft = b - 1
	dx = Fn7565(m, c, 17013873, aI)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == aI {
		g = c
		h = A
		i = 6
		goto a
	}
	aJ = dx
	goto B
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return aJ
}
func Fn4091(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, v, aw, ax, ay, g, w, R, az, aA, aB int32
	var aC, aD, aE, aF, d, aG, aH, S, x, T, aI, y, U, z, aJ, aK int32
	var h, aL, V, W, aM, aN, X, aO, aP, i, e, aQ, aR, A, aS, aT int32
	var aU, aV, aW, j, aX, aY, aZ, a0, B, C, D, E, a1, a2, a3, a4 int32
	var a5, a6, a7, F, a8, Y, a9, ba, c, bb, Z, bc, bd, aa, G, be int32
	var ab, bf, bg, ac, ad, ae, bh, bi, bj, bk, bl, bm, k, bn, bo, bp int32
	var af, ag, bq, l, br, bs, n, bt, ah, bu, bv, bw, bx, by, H, bz int32
	var bA, bB, I, J, ai, bC, bD, bE, bF, bG, bH, bI, K, bJ, bK, f int32
	var bL, o, p, bM, aj, bN, bO, ak, bP, q, bQ, L, bR, bS, al, bT int32
	var am, an, bU, bV, bW, bX, bY, bZ, N, b0, b1, b2, ao, b3, O, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, P, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ap, ck, cl, cm, cn, co, cp, cq, aq, cr, cs, ct, cu, cv, cw, cx int32
	var r, s, t, cy, cz, cA, cB, cC, cD, Q, cE, cF, cG int32
	_ = aP
	u = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	g = l0
	w = l1
	R = u
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	d = u
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	U = u
	z = R
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	h = w
n:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(d == V) != 0 {
		goto o
	}
	X = g
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	i = X
	e = h
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	l = e
v:
	br = m.G1
	if br == 0 {
		goto w
	}
	n = i
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	O = n
z:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	g = aw
	w = ax
	R = ay
	goto h
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = t
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	m.StepsLeft = b
	return
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = aF
	goto j
k:
	aH = m.G0
	S = aH - 16
	m.G0 = S
	x = 0
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	if T == x {
		y = x
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(T+168)))
	if aI != 0 {
		y = x
		goto b
	}
	y = 1
b:
	U = y
	z = S
	goto l
m:
	if U != 0 {
		i = g
		e = w
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, _consts[53]))
	h = aK
	goto n
o:
	W = 1
	m.StepsLeft = b - 1
	aM = Fn9814(m, 17008370, 34, W, h)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == W {
		r = g
		s = h
		t = 0
		goto a
	}
	X = aM
	goto p
q:
	m.StepsLeft = b - 1
	aP = Fn9669(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	goto t
u:
	A = 0
	aS = m.G1
	if aS == 2 {
		goto D
	}
	B = i
	C = e
	D = A
	E = A
E:
	a1 = m.G1
	if a1 == 2 {
		goto F
	}
	F = A
G:
	a8 = m.G1
	Y = 0
	if base.B2i32(a8 == Y)|base.B2i32(F == Y) != 0 {
		goto H
	}
	c = E
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	G = D
K:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(F == 1) != 0 {
		goto L
	}
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bq = m.G1
	if bq == ag {
		r = i
		s = e
		t = ag
		goto a
	}
	l = af
	goto v
D:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = aX
	C = a0
	D = aY
	E = aZ
	goto E
d:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
	af = 0
	goto c
F:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	F = a7
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ac = D
		ad = E
		ae = 0
		goto d
	}
	c = a9
	goto I
J:
	Z = c + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bc&32 != 0 {
		goto O
	}
	aa = Z
P:
	G = aa
	goto K
O:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bd
	goto P
L:
	m.StepsLeft = b - 1
	Fn7445(m, c, G, B, C)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		ac = G
		ad = c
		ae = ab
		goto d
	}
	goto M
N:
	af = c
	goto c
w:
	bs = *(*int32)(unsafe.Add(a, _consts[52]))
	n = bs
	goto x
y:
	ah = 0
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	I = n
	J = l
	ai = ah
R:
	bC = m.G1
	if bC == 2 {
		goto S
	}
	K = ah
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	o = J
	p = ai
V:
	bM = m.G1
	aj = 0
	if base.B2i32(bM == aj)|base.B2i32(K == aj) != 0 {
		goto W
	}
	ak = o
X:
	bP = m.G1
	if bP != 0 {
		goto Y
	}
	q = p + 8
Z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(K == 1) != 0 {
		goto aa
	}
	al = q
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G1
	if b3 == 1 {
		r = n
		s = l
		t = 2
		goto a
	}
	O = ao
	goto z
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = bz
	J = bB
	ai = bA
	goto R
f:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = an
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	ao = 0
	goto e
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	K = bI
	goto T
U:
	bK = m.G0
	f = bK - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bL
	o = f + 8
	p = f
	goto V
W:
	m.StepsLeft = b - 1
	bN = Fn7606(m, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		am = o
		an = 0
		goto f
	}
	ak = bN
	goto X
Y:
	q = ak
	goto Z
aa:
	L = 1
	m.StepsLeft = b - 1
	bR = Fn6087(m, L, q, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == L {
		am = q
		an = L
		goto f
	}
	al = bR
	goto ab
ac:
	m.G0 = p + 16
	ao = al
	goto e
A:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	P = O
ae:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto af
	}
	ap = 0
ag:
	if base.B2i32(cc == 0)|base.B2i32(ap == 0) != 0 {
		goto ah
	}
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
ak:
	cw = m.G1
	if cw == 1 {
		r = O
		s = l
		t = 3
		goto a
	}
	goto B
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	P = cb
	goto ae
al:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aq
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = P
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aq
	goto ak
af:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ap = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4134(m, P, 8, 2)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, d, n int32
	var r, C, D, E, s, ao, ap, aq, ar, as, at, au, t, av, aw, u int32
	var ax, v, k, ay, az, F, aA, aB, aC, o, g, aD, G, w, aE, aF int32
	var aG, aH, aI, H, aJ, aK, h, I, aL, aM, aN, aO, aP, aQ, aR, x int32
	var aS, J, p, K, aT, q, aU, L, aV, aW, y, aX, l, N, aY, aZ int32
	var z, a0, a1, O, a2, P, a3, Q, R, S, a4, a5, a6, a7, a8, a9 int32
	var T, ba, bb, bc, A, bd, c, be, U, bf, V, B, bg, bh, W, bi int32
	var bj, X, bk, Y, i, bl, Z, aa, ab, bm, bn, bo, bp, bq, br, f int32
	var bs, bt, bu int32
	_ = bh
	j = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	d = l0
	n = l1
	r = l2
	C = j
	D = j
	E = j
	s = j
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	t = j
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	v = D
	k = E
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	o = C
	g = v
l:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(t == G) != 0 {
		goto m
	}
	c = o
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	B = s
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(t == 1) != 0 {
		goto q
	}
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
t:
	i = d
a:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 28
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ah
	n = an
	r = ai
	C = aj
	D = ak
	E = al
	s = am
	goto f
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 28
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
	aw = m.G0
	u = aw - 16
	m.G0 = u
	ax = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ax
	v = base.B2i32(d <= 0)
	k = u
	goto j
k:
	if v != 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d<<2+n-4)))
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(F+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if int32(uint32(aC)>>10)&1 == 0 {
		i = d
		goto a
	}
	o = az
	g = d - 1
	goto l
m:
	w = 0
	aE = m.G1
	if aE == 2 {
		goto v
	}
	h = o
	I = w
w:
	aL = m.G1
	if aL == 2 {
		goto x
	}
	x = w
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	p = I
	K = w
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	q = p
C:
	aU = m.G1
	L = 0
	if base.B2i32(aU == L)|base.B2i32(x == L) != 0 {
		goto D
	}
	y = h
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	l = y
	N = q
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	z = N
I:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(x == 1) != 0 {
		goto J
	}
	P = l
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bd = m.G1
	if bd == 1 {
		Z = o
		aa = s
		ab = 0
		goto c
	}
	c = A
	goto n
v:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	aK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = aJ
	I = aK
	goto w
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	A = 0
	goto b
x:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	x = aR
	goto y
z:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	p = J
	K = J & 32768
	goto A
B:
	if K != 0 {
		l = h
		N = p
		goto G
	}
	q = int32(uint32(p)>>16) & 15
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn4745(m, h, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		Q = h
		R = q
		S = 0
		goto d
	}
	y = aV
	goto E
F:
	A = y
	goto b
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	z = aZ
	goto I
J:
	m.StepsLeft = b - 1
	a1 = Fn4745(m, l, z)
	a = m.M
	b = m.StepsLeft
	O = 1
	a2 = m.G1
	if a2 == O {
		Q = l
		R = z
		S = O
		goto d
	}
	P = a1
	goto K
L:
	A = P
	goto b
o:
	if c == 2 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&32768 == 0 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = bf
O:
	if V == 0 {
		goto P
	}
	B = k + 8
	goto p
M:
	i = g
	goto a
N:
	V = int32(uint32(U)>>16) & 15
	goto O
P:
	i = g
	goto a
q:
	m.StepsLeft = b - 1
	bh = Fn3477(m, c, B, -2, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	bi = m.G1
	if bi == W {
		Z = c
		aa = B
		ab = W
		goto c
	}
	goto r
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&32768 == 0 {
		goto Q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = bk
R:
	if Y == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g<<2+n))) = c
	goto t
Q:
	Y = int32(uint32(X)>>16) & 15
	goto R
S:
	i = g
	goto a
u:
	m.G0 = k + 16
	m.StepsLeft = b
	return i
}
func Fn4353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, e, aq, ar, as, at, au, av, d, c, I int32
	var C, D, J, aw, ax, ay, az, aA, aB, aC, k, aD, aE, K, p, f int32
	var aF, L, N, E, O, l, g, aG, P, Q, F, aH, R, aI, aJ, aK int32
	var aL, aM, aN, aO, q, aP, aQ, aR, aS, aT, aU, aV, aW, S, T, aX int32
	var aY, U, aZ, a0, a1, a2, a3, a4, V, a5, a6, a7, a8, a9, W, ba int32
	var X, r, bb, Y, h, n, bc, bd, be, bf, bg, bh, bi, bj, bk, s int32
	var bl, bm, bn, bo, bp, bq, br, bs, Z, aa, bt, bu, ab, bv, bw, bx int32
	var by, bz, bA, ac, bB, bC, bD, bE, bF, ad, ae, bG, af, o, bH, ag int32
	var t, u, v, bI, bJ, bK, G, bL, H, ah, ai, aj, ak, bM, bN, bO int32
	var w, x, y, z, A, B, bP, bQ, bR, bS, bT, bU, i, bV, bW, bX int32
	j = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	d = l0
	c = l1
	I = l2
	C = j
	D = j
	J = j
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	k = j
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	p = I
	f = J
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	E = p
	O = j
	l = C
	g = D
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	F = E
o:
	aH = m.G1
	R = 0
	if base.B2i32(aH == R)|base.B2i32(k == R) != 0 {
		goto p
	}
	X = F
q:
	r = X
b:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	h = r
	n = g
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
u:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	af = l
w:
	o = af
c:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	t = d
	u = c
	v = h
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	G = u
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	H = t
	ah = G
	ai = v
	aj = o
	ak = n
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = aq
	c = ar
	I = as
	C = av
	D = at
	J = au
	goto g
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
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
	k = aC
	goto i
j:
	aE = m.G0
	K = aE - 16
	m.G0 = K
	p = base.B2i32(d <= 1)
	f = K
	goto k
l:
	if p != 0 {
		H = d
		ah = c
		ai = p
		aj = C
		ak = D
		goto C
	}
	L = -1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	E = L
	O = base.B2i32(N == 2)
	l = L
	g = N
	goto m
n:
	if O != 0 {
		r = E
		goto b
	}
	P = 0
	Q = base.B2i32(g&1 == P)
	if Q != P {
		F = Q
		goto o
	}
	r = g >> 1
	goto b
p:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	q = g
H:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	S = 0
J:
	if base.B2i32(aP == 0)|base.B2i32(S == 0) != 0 {
		goto K
	}
	U = q
L:
	aZ = m.G1
	if aZ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		w = d
		x = c
		y = F
		z = l
		A = g
		B = 0
		goto a
	}
	X = W
	goto q
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	q = aO
	goto H
N:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + V
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = q
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + V
	W = 0
	goto d
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	S = aW
	goto J
K:
	T = 0
	m.StepsLeft = b - 1
	aX = Fn5926(m, q, T)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto N
	}
	U = aX
	goto L
M:
	W = U
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = Y
	n = base.B2i32(Y == 2)
	goto s
t:
	if n != 0 {
		o = l
		goto c
	}
	if h&1 == 0 {
		goto u
	}
	o = h >> 1
	goto c
v:
	be = m.G1
	if be == 2 {
		goto O
	}
	s = h
P:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto Q
	}
	Z = 0
R:
	if base.B2i32(bl == 0)|base.B2i32(Z == 0) != 0 {
		goto S
	}
	ab = s
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = 1
	bG = m.G1
	if bG == ae {
		w = d
		x = c
		y = h
		z = l
		A = n
		B = ae
		goto a
	}
	af = ad
	goto w
O:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	s = bk
	goto P
V:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aa
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ac
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = s
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ac
	ad = 0
	goto e
Q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Z = bs
	goto R
S:
	aa = 0
	m.StepsLeft = b - 1
	bt = Fn5926(m, s, aa)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto V
	}
	ab = bt
	goto T
U:
	ad = ab
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	ag = 8
	t = d - 2
	u = c + ag
	v = f + ag
	goto y
z:
	m.StepsLeft = b - 1
	bJ = Fn4427(m, 2506, t, u, v, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		w = t
		x = u
		y = v
		z = o
		A = n
		B = 2
		goto a
	}
	G = bJ
	goto A
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return G
D:
	m.StepsLeft = b - 1
	Fn8601(m, H, 2, -1)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		w = H
		x = ah
		y = ai
		z = aj
		A = ak
		B = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4373(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aT, aU, aV, aW, aX, A, aY, aZ, a0, p, q, ag, a1, a2, a3 int32
	var a4, a5, a6, a7, f, a8, a9, ah, c, ba, ai, aj, bb, bc, bd, be int32
	var bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, B, bp, C, bq, br int32
	var ak, al, am, D, bs, an, bt, bu, bv, ao, bw, bx, ap, by, bz, bA int32
	var bB, bC, aq, bD, bE, bF, bG, bH, ar, bI, E, bJ, bK, e, bL, as int32
	var bM, bN, bO, bP, bQ, bR, bS, r, bT, bU, bV, bW, bX, bY, bZ, s int32
	var b0, at, b1, au, b2, b3, t, b4, av, aw, b5, b6, F, b7, ax, b8 int32
	var b9, ca, G, cb, cc, cd, H, I, ce, cf, cg, ch, ci, ay, cj, ck int32
	var cl, cm, cn, az, co, cp, aA, cq, u, cr, cs, ct, cu, cv, cw, J int32
	var cx, cy, cz, v, K, L, cA, cB, cC, cD, cE, cF, cG, cH, aB, aC int32
	var cI, cJ, aD, cK, cL, cM, cN, cO, cP, cQ, N, cR, cS, cT, aE, cU int32
	var O, cV, g, cW, cX, w, cY, P, cZ, c0, c1, c2, c3, h, c4, c5 int32
	var c6, c7, c8, Q, R, x, aF, aG, c9, da, db, dc, dd, de, df, aH int32
	var dg, dh, S, aI, di, dj, dk, T, U, dl, aJ, dm, dn, aK, do, dp int32
	var dq, dr, ds, dt, du, i, dv, dw, dx, aL, dy, j, dz, aM, dA, dB int32
	var V, aN, dC, W, aO, dD, dE, dF, X, Y, dG, dH, dI, dJ, dK, dL int32
	var Z, dM, dN, dO, y, aa, ab, dP, dQ, dR, dS, dT, dU, dV, ac, dW int32
	var aP, dX, dY, ad, dZ, aQ, d0, d1, aR, aS, d2, d3, d4, d5, d6, d7 int32
	var ae, d8, d9, ea, eb, ec, k, l, n, o, ed, ee, ef, eg, eh, ei int32
	var af, ej, ek, el int32
	z = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	p = l0
	q = z
	ag = z
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	f = z
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	c = ag
o:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(f == ai) != 0 {
		goto p
	}
	E = p
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	e = E
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	u = q
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	O = u
y:
	cV = m.G1
	if cV != 0 {
		goto z
	}
	g = base.B2i32(O == -1)
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	w = e
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	j = g
E:
	dz = m.G1
	if dz == 0 {
		goto F
	}
	W = w
	aO = j
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	X = W
	Y = c
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	ec = m.G1
	if ec == 0 {
		goto L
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
	A = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p = aY
	q = a0
	ag = aZ
	goto k
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = n
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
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
	f = a7
	goto m
n:
	a9 = m.G0
	ah = a9 - 160
	m.G0 = ah
	c = ah
	goto o
p:
	aj = 0
	bb = m.G1
	if bb == 2 {
		goto M
	}
	d = p
N:
	bi = m.G1
	if bi == 2 {
		goto O
	}
	B = aj
P:
	bp = m.G1
	if bp != 0 {
		goto Q
	}
	C = base.B2i32(d == 0)
R:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto S
	}
	if C != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&2048 != 0 {
		goto b
	}
	al = base.B2i32(ak&16415 != 16389)
T:
	if al != 0 {
		goto U
	}
	am = 1
V:
	D = 0
	bs = m.G1
	if base.B2i32(bs == D)|base.B2i32(B == D) != 0 {
		goto W
	}
	an = D
X:
	if an != 0 {
		goto Y
	}
Z:
	bu = m.G1
	if bu == 0 {
		goto aa
	}
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(B == 1) != 0 {
		goto ab
	}
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		k = p
		l = q
		n = c
		o = 0
		goto a
	}
	E = ar
	goto q
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	d = bh
	goto N
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ap
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + aq
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + aq
	ar = 0
	goto d
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	B = bo
	goto P
Q:
	C = aj
	goto R
S:
	al = C
	goto T
U:
	am = bq
	goto V
W:
	an = am
	goto X
Y:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ap = 0
		goto e
	}
	goto Z
aa:
	ar = d
	goto d
ab:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		ap = ao
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bK = *(*int32)(unsafe.Add(a, uint32(E+12)))
	e = bK
	goto s
t:
	as = 0
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	r = e
af:
	bT = m.G1
	if bT == 2 {
		goto ag
	}
	s = as
ah:
	b0 = m.G1
	if b0 != 0 {
		goto ai
	}
	at = base.B2i32(r == 0)
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	t = r
al:
	b4 = m.G1
	av = 0
	if base.B2i32(b4 == av)|base.B2i32(s == av) != 0 {
		goto am
	}
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	F = t
ap:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto aq
	}
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	G = F
at:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 2) != 0 {
		goto au
	}
av:
	cd = m.G1
	if cd == 0 {
		goto aw
	}
f:
	az = 1
	co = m.G1
	if co == az {
		k = e
		l = q
		n = c
		o = az
		goto a
	}
	goto u
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	r = bS
	goto af
c:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = I
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ay
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = H
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + ay
	goto f
ag:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	s = bZ
	goto ah
ai:
	at = as
	goto aj
ak:
	if at != 0 {
		b3 = *(*int32)(unsafe.Add(a, _consts[55]))
		t = b3
		goto al
	}
	au = *(*int32)(unsafe.Add(a, uint32(r+8)))
	b2 = base.B2i32(au < 0)
	if au < 0 {
		F = b2
		goto ap
	}
	goto f
am:
	aw = 0
	m.StepsLeft = b - 1
	Fn3993(m, t, 16848498, aw)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		H = t
		I = aw
		goto c
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b8 = m.G1
	if b8 == ax {
		H = F
		I = ax
		goto c
	}
	goto ar
as:
	ca = *(*int32)(unsafe.Add(a, _consts[55]))
	G = ca
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, G, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		H = G
		I = 2
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aA = 8
	cq = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + aA
	u = c + 152
	goto w
x:
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	v = e
	K = 2394
	L = u
ay:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto az
	}
	aB = 0
aA:
	if base.B2i32(cA == 0)|base.B2i32(aB == 0) != 0 {
		goto aB
	}
	aD = v
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		k = e
		l = u
		n = c
		o = 2
		goto a
	}
	O = aE
	goto y
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 12
	cw = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	v = cx
	K = cy
	L = cz
	goto ay
aE:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aC
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aE = 0
	goto g
az:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aB = cH
	goto aA
aB:
	aC = 0
	m.StepsLeft = b - 1
	cI = Fn8102(m, v, K, L, aC)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aE
	}
	aD = cI
	goto aC
aD:
	aE = aD
	goto g
z:
	g = O
	goto A
B:
	if g != 0 {
		W = e
		aO = g
		goto G
	}
	cX = *(*int32)(unsafe.Add(a, _consts[56]))
	w = cX
	goto C
D:
	P = 0
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	Q = w
	R = 152
	x = 17967944
	aF = P
	aG = P
aG:
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	aH = P
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	T = aF
	U = aG
aK:
	dl = m.G1
	aJ = 0
	if base.B2i32(dl == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aL
	}
	aK = x
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dy = m.G1
	if dy == 1 {
		k = w
		l = g
		n = c
		o = 3
		goto a
	}
	j = aL
	goto E
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = c4
	R = c5
	x = c6
	aF = c8
	aG = c7
	goto aG
aO:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	aL = 0
	goto h
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aH = df
	goto aI
aJ:
	dh = m.G0
	S = dh - 16
	m.G0 = S
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aI
	di = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+328)))
	T = dk
	U = S
	goto aK
aL:
	m.StepsLeft = b - 1
	dm = Fn4474(m, T, Q, R, x)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aO
	}
	aK = dm
	goto aM
aN:
	m.G0 = U + 16
	aL = aK
	goto h
F:
	aM = j + 20
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if dA&1 == 0 {
		goto aP
	}
	V = aM
aQ:
	aN = 144
	base.MemoryCopy(m, V, c+8, aN)
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(V+aN))) = uint8(dC)
	m.G0 = c + 160
	m.StepsLeft = b
	return j
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	V = dB
	goto aQ
H:
	dE = *(*int32)(unsafe.Add(a, _consts[57]))
	dF = *(*int32)(unsafe.Add(a, uint32(W+24)))
	X = dF
	Y = dE
	goto I
J:
	dH = m.G1
	if dH == 2 {
		goto aR
	}
	y = 16798701
	aa = Y
	ab = X
aS:
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	ac = 0
aU:
	dW = m.G1
	aP = 0
	if base.B2i32(dW == aP)|base.B2i32(ac == aP) != 0 {
		goto aV
	}
	ad = y
aW:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(ac == 1) != 0 {
		goto aX
	}
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
a0:
	eb = m.G1
	if eb == 1 {
		k = X
		l = aO
		n = Y
		o = 4
		goto a
	}
	goto K
aR:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	y = dM
	aa = dN
	ab = dO
	goto aS
i:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = aS
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	goto a0
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ac = dV
	goto aU
aV:
	m.StepsLeft = b - 1
	dX = Fn4099(m, y, aa, ab)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aR = y
		aS = 0
		goto i
	}
	ad = dX
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4122(m, ad)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	d0 = m.G1
	if d0 == aQ {
		aR = ad
		aS = aQ
		goto i
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ar, as, at, au, av, r, aw, ax, ay, az, c, j, V, k, aA int32
	var aB, aC, aD, aE, aF, aG, l, aH, e, aI, aJ, W, X, E, f, g int32
	var aK, s, F, G, aL, Y, aM, aN, H, aO, Z, aP, t, aQ, aR, I int32
	var aa, aS, ab, ac, J, u, aT, K, aU, aV, aW, aX, aY, L, aZ, a0 int32
	var a1, v, ad, ae, a2, a3, a4, a5, a6, a7, a8, N, a9, ba, d, O int32
	var bb, bc, w, h, P, bd, af, be, bf, Q, bg, x, R, bh, bi, ag int32
	var bj, ah, bk, ai, aj, ak, bl, bm, bn, bo, bp, bq, S, br, bs, bt int32
	var al, am, bu, T, bv, i, n, o, p, bw, bx, by, an, ao, ap, aq int32
	var bz, bA, U, bB, bC, bD, y, z, A, B, C, bE, bF, bG, bH, bI int32
	var bJ, D, bK, bL, bM int32
	q = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	j = q
	V = q
	k = q
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	l = q
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	E = j
	f = e
	g = k
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	G = E
n:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(l == Y) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	H = G
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	J = c
	u = H
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	T = J
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	i = T
	n = u
	o = f
	p = g
b:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	an = i
	ao = n
	ap = o
	aq = p
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	U = an
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = aw
	j = az
	V = ax
	k = ay
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = C
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto h
i:
	e = V
	goto j
k:
	if e != 0 {
		i = c
		n = j
		o = e
		p = k
		goto b
	}
	if c&3 != 0 {
		i = c
		n = j
		o = e
		p = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		i = c
		n = j
		o = e
		p = k
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	E = X
	f = X
	g = W
	goto l
m:
	s = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17967944 {
		H = s
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto G
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17967944)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = c
		z = G
		A = f
		B = g
		C = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Z = c + 20
	if g&1 == 0 {
		goto H
	}
	t = Z
I:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t+144))))
	if aQ == 0 {
		an = t
		ao = H
		ap = f
		aq = g
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t+24)))
	I = aR&61440 - 4096
	if uint32(I) <= 49151 {
		goto J
	}
	ab = I
	ac = 16837158
K:
	J = ab
	u = ac
	goto t
H:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = aP
	goto I
J:
	aa = int32(uint32(I) >> 10)
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	ab = aa
	ac = aS
	goto K
u:
	K = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	v = u
	ad = K
	ae = K
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	N = K
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	w = v
	h = ad
	P = ae
Q:
	bd = m.G1
	af = 0
	if base.B2i32(bd == af)|base.B2i32(N == af) != 0 {
		goto R
	}
	Q = w
S:
	bg = m.G1
	if bg == 0 {
		goto T
	}
	x = Q
	R = P
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(N == 1) != 0 {
		goto V
	}
	ah = x
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 1
	bu = m.G1
	if bu == am {
		y = J
		z = u
		A = f
		B = g
		C = am
		goto a
	}
	T = al
	goto v
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	v = aZ
	ad = a1
	ae = a0
	goto M
d:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	al = 0
	goto c
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	N = a8
	goto O
P:
	ba = m.G0
	d = ba - 32
	m.G0 = d
	m.StepsLeft = b - 1
	O = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(bc)
	w = d + 4
	h = d
	P = O
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn7529(m, w)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		ai = w
		aj = P
		ak = 0
		goto d
	}
	Q = be
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	x = h + 4
	R = h + 30
	goto U
V:
	m.StepsLeft = b - 1
	bi = Fn7513(m, 18726576, x, R)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bj = m.G1
	if bj == ag {
		ai = x
		aj = R
		ak = ag
		goto d
	}
	ah = bi
	goto W
X:
	m.G0 = h + 32
	al = ah
	goto c
w:
	m.StepsLeft = b
	return T
x:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16798736)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		y = i
		z = n
		A = o
		B = p
		C = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	U = bA
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = U
		z = ao
		A = ap
		B = aq
		C = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, al, am, an, ao, ap, s, aq, ar, as, c, l, K, at, au, av int32
	var aw, ax, ay, az, n, aA, h, aB, aC, L, N, O, i, j, aD, D int32
	var P, aE, Q, aF, aG, aH, R, aI, t, aJ, S, T, E, aK, U, aL int32
	var aM, aN, aO, aP, F, aQ, V, aR, aS, aT, aU, aV, aW, aX, W, aY int32
	var X, aZ, u, a0, Y, Z, a1, a2, d, a3, aa, ab, ac, a4, ad, a5 int32
	var a6, a7, a8, a9, ba, bb, G, bc, bd, be, H, ae, bf, I, bg, k int32
	var o, p, bh, bi, bj, af, ag, ah, bk, bl, J, bm, bn, bo, v, w int32
	var x, y, bp, bq, br, bs, bt, bu, z, bv, bw, bx int32
	var by, f, A, B, bz, bA, g, ai, aj, e, q, ak, C int64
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
	E = c
	B = f
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	I = E
u:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	k = I
	o = i
	p = j
	q = B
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
	J = af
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
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = C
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
	D = O
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17967944 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if P != 0 {
		D = P
		goto F
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, j, 17967944)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = c
		w = i
		x = j
		C = f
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
	A = *(*int64)(unsafe.Add(a, uint32(t+48)))
	if A == 0 {
		goto I
	}
	S = base.B2i32(2147483647 < uint64(A+1073741824))
	if S == 0 {
		goto J
	}
	E = S
	B = A
	goto s
G:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	t = aI
	goto H
I:
	m.StepsLeft = b
	return 2
J:
	T = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(A)<<(uint(T)%32) | T
t:
	U = 0
	aL = m.G1
	if aL == 2 {
		goto K
	}
	g = B
	V = U
	ai = 0
L:
	aR = m.G1
	if aR == 2 {
		goto M
	}
	W = U
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	u = V
	e = ai
P:
	a0 = m.G1
	Y = 0
	if base.B2i32(a0 == Y)|base.B2i32(W == Y) != 0 {
		goto Q
	}
	d = u
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = 1
	bf = m.G1
	if bf == ae {
		v = E
		w = i
		x = j
		C = B
		y = ae
		goto a
	}
	I = H
	goto u
K:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	bz = *(*int64)(unsafe.Add(a, uint32(F)))
	bA = *(*int64)(unsafe.Add(a, uint32(F)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g = bz
	V = aQ
	ai = bA
	goto L
T:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = e
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	H = 0
	goto c
M:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = aX
	goto N
O:
	if !(uint64(g+1073741824) <= 2147483647) {
		aj = g >> 63
		aZ = *(*int32)(unsafe.Add(a, _consts[36]))
		u = aZ
		e = aj ^ g - aj
		goto P
	}
	X = 1
	H = base.I32_wrap_i64(g)<<(uint(X)%32) | X
	goto c
Q:
	Z = 1
	m.StepsLeft = b - 1
	a1 = Fn3252(m, u, 2, Z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == Z {
		goto T
	}
	d = a1
	goto R
S:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa&16384 != 0 {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = e
	if 4294967296 <= uint64(e) {
		goto V
	}
	ad = base.B2i32(base.I32_wrap_i64(e) != 0)
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ad
X:
	if g < 0 {
		goto Y
	}
Z:
	H = d
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto aa
	}
	ab = 0
ab:
	if 4294967296 <= uint64(e) {
		goto ac
	}
	ac = ab
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa&-16744449 | ac
	goto X
aa:
	ab = 32768
	goto ab
ac:
	ac = 65536
	goto ad
V:
	ad = 2
	goto W
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 & -8193
	goto Z
v:
	m.StepsLeft = b
	return I
w:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16798736)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		v = k
		w = o
		x = p
		C = q
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bl = *(*int32)(unsafe.Add(a, _consts[59]))
	J = bl
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16798741, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		v = J
		w = ag
		x = ah
		C = ak
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4448(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if d == 1 {
		goto a
	}
b:
	if l0 == 0 {
		goto c
	}
	c = l0 + 328
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	return j
a:
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	b = e + 616
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		c = b
		goto d
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	h = *(*int32)(unsafe.Add(a, uint32(g+32)))
	i = *(*int32)(unsafe.Add(a, uint32(h+328)))
	return i
}
func Fn4561(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ah, ai, aj, ak, al, am, an, r, ao, z, A, B, C, f, d int32
	var ap, aq, i, D, ar, E, as, at, F, au, s, t, av, G, u, H int32
	var I, J, K, L, v, aw, ax, ay, N, O, e, g, c, w, j, P int32
	var x, Q, k, R, l, S, n, T, U, V, o, p, q, az, W, aA int32
	var aB, y, X, aC, Y, Z, aa, ab, ac, aD, aE, ad, ae, aF, aG, aH int32
	var af, aI, aJ, ag, aK, aL, aM, aN, aO int32
	_ = aw
	h = 0
	ah = m.G1
	if ah == 2 {
		goto h
	}
	r = h
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	C = h
	f = h
	d = h
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
m:
	aE = m.G1
	ad = 0
	if base.B2i32(aE == ad)|base.B2i32(r == ad) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	m.StepsLeft = b
	return
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ag
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	m.StepsLeft = b
	return
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = an
	goto i
j:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+1404))) = z
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	B = *(*int32)(unsafe.Add(a, uint32(A+584)))
	C = base.B2i32(B == z)
	f = B
	d = A
	goto k
l:
	if C != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+580)))
	i = aq
	D = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 != ar {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i+4))) = 0
	N = d
w:
	O = *(*int32)(unsafe.Add(a, uint32(N+612)))
	if O == -1 {
		goto x
	}
	W = O
y:
	aA = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	y = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	X = y + 244
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(int64(aC) | int64(int32(1)<<(uint(W)%32)))
	Y = *(*int32)(unsafe.Add(a, uint32(y+228)))
	if Y == 0 {
		goto z
	}
	ab = Y
A:
	ac = ab + 16
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD | 4
d:
	m.StepsLeft = b
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(d+588)))
	if as != f {
		goto B
	}
	F = d + 580
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if f != 0 {
		goto C
	}
	s = 16
D:
	m.StepsLeft = b - 1
	t = Fn9851(m, au, s*12)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+588))) = s
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	av = *(*int32)(unsafe.Add(a, uint32(d+584)))
	G = t
	u = av
E:
	H = u*12 + G
	*(*int32)(unsafe.Add(a, uint32(H))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+584))) = u + 1
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	if I != 0 {
		goto F
	}
	v = 5
G:
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = v
	aw = 18720592
	ax = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = v + ax
	ay = *(*int32)(unsafe.Add(a, _consts[61]))
	N = ay
	goto w
v:
	E = D - 1
	if E != 0 {
		i = i + 12
		D = E
		goto u
	}
	goto c
B:
	at = *(*int32)(unsafe.Add(a, uint32(d+580)))
	G = at
	u = f
	goto E
C:
	s = f << 1
	goto D
F:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 5
	if uint32(K) < uint32(J) {
		goto H
	}
	L = K
I:
	v = L
	goto G
H:
	L = J
	goto I
x:
	e = 2540
	g = 3
	c = -256
	w = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if j != 0 {
		goto K
	}
	P = e
L:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = P
	x = w << 3
	if e != j {
		goto M
	}
	Q = 0
N:
	if Q == 0 {
		goto O
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if k != 0 {
		goto P
	}
	R = e
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = R
	if k == 0 {
		goto e
	}
	if e == k {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	if l != 0 {
		goto R
	}
	S = e
S:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = S
	if l == 0 {
		goto f
	}
	if e == l {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if n != 0 {
		goto T
	}
	T = e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = T
	if n == 0 {
		goto g
	}
	if e == n {
		goto g
	}
	U = 4
	V = c + 32
	if V != 0 {
		g = g + U
		c = V
		w = w + U
		goto J
	}
	q = -1
V:
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(az+612))) = q
	if q == -1 {
		goto q
	}
	W = q
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	q = o
	goto V
e:
	o = g - 2
	p = x + 18733260
	goto a
f:
	o = g - 1
	p = x + 18733268
	goto a
g:
	o = g
	p = c + 18733532
	goto a
K:
	P = j
	goto L
M:
	Q = j
	goto N
O:
	o = g - 3
	p = x + 18733252
	goto a
P:
	R = k
	goto Q
R:
	S = l
	goto S
T:
	T = n
	goto U
z:
	Z = *(*int32)(unsafe.Add(a, uint32(y+232)))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if aa == 0 {
		goto d
	}
	ab = aa
	goto A
n:
	ae = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16778931, ae)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		ag = ae
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4013(m, 16937411, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	aI = m.G1
	if aI == af {
		ag = af
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ax, ay, az, aA, aB, i, aC, aD, aE, aF, c, x, Q, R, aG int32
	var aH, aI, aJ, aK, aL, aM, j, aN, aO, S, k, d, aP, y, T, l int32
	var z, aQ, e, U, aR, A, n, aS, aT, V, aU, aV, aW, aX, W, aY int32
	var X, aZ, Y, B, a0, a1, a2, a3, a4, Z, a5, a6, aa, ab, a7, a8 int32
	var a9, ba, bb, bc, bd, ac, be, bf, C, bg, D, E, bh, ad, bi, bj int32
	var bk, bl, bm, bn, bo, bp, ae, bq, br, bs, bt, bu, F, af, bv, bw int32
	var ag, ah, o, bx, ai, G, H, aj, ak, al, by, p, q, bz, bA, am int32
	var bB, r, bC, an, bD, ao, bE, bF, bG, bH, bI, bJ, bK, ap, bL, bM int32
	var bN, bO, bP, bQ, bR, f, bS, bT, s, bU, bV, g, bW, aq, bX, ar int32
	var as, bY, bZ, I, b0, at, b1, b2, t, b3, J, b4, b5, K, b6, au int32
	var b7, b8, av, b9, ca, cb, u, v, cc, cd, ce, cf, cg, aw, ch, ci int32
	var cj, ck, cl, cm, cn, L, N, O, P, co, cp, cq, cr, cs, ct, w int32
	var cu, cv, cw int32
	_ = b4
	h = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	c = l0
	x = h
	Q = h
	R = h
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	j = h
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	k = Q
	d = R
j:
	aP = m.G1
	if aP|k == 0 {
		goto k
	}
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(j == Y) != 0 {
		goto l
	}
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	F = x
	af = k
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F+328)))
	ag = bw
q:
	ah = F
	o = ag
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	q = ah
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	r = c
v:
	bC = m.G1
	if r != 0 {
		goto w
	}
	an = 1
x:
	if an == 0 {
		goto y
	}
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = aC
	x = aF
	Q = aD
	R = aE
	goto f
b:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = P
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	m.StepsLeft = b
	return 0
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto h
i:
	aO = m.G0
	S = aO - 16
	m.G0 = S
	k = base.B2i32(c < 0)
	d = S
	goto j
k:
	y = 0
	T = *(*int32)(unsafe.Add(a, _consts[67]))
	if T == y {
		goto C
	}
	e = T
D:
	if e != 0 {
		goto E
	}
F:
	A = e
	n = e
d:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if aS == 1 {
		goto G
	}
H:
	if n == 0 {
		goto I
	}
	W = n + 328
J:
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aY
K:
	ah = A
	o = X
	goto r
C:
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l == 0 {
		A = l
		n = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if z == 0 {
		A = z
		n = y
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	e = aQ
	goto D
E:
	U = *(*int32)(unsafe.Add(a, _consts[68]))
	aR = base.B2i32(U == 0)
	if U == 0 {
		F = e
		af = aR
		goto o
	}
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	V = aT + 616
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if aU != 0 {
		W = V
		goto J
	}
	goto H
I:
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	X = aX
	goto K
l:
	B = 0
	a0 = m.G1
	if a0 == 2 {
		goto L
	}
	aa = B
	ab = B
M:
	a7 = m.G1
	if a7 == 2 {
		goto N
	}
	ac = B
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	D = aa
	E = ab
Q:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(ac == ad) != 0 {
		goto R
	}
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
U:
	bt = m.G1
	if bt == 1 {
		L = c
		N = x
		O = k
		P = 0
		goto b
	}
	goto m
L:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = a6
	ab = a5
	goto M
V:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = D
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	goto U
N:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto O
P:
	bf = m.G0
	C = bf - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = 16864507
	bg = *(*int32)(unsafe.Add(a, _consts[69]))
	D = bg
	E = C
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4451(m, D, 16819710, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = af
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, _consts[67]))
	if ai == 0 {
		goto W
	}
	al = ai
X:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al+320))))
	p = by ^ 1
c:
	q = p & 1
	goto t
W:
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	H = 1
	if G == 0 {
		p = H
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if aj == 0 {
		p = H
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if ak == 0 {
		p = H
		goto c
	}
	al = ak
	goto X
u:
	m.StepsLeft = b - 1
	bA = Fn4539(m, o, c, q)
	a = m.M
	b = m.StepsLeft
	am = 1
	bB = m.G1
	if bB == am {
		L = c
		N = q
		O = o
		P = am
		goto b
	}
	r = bA
	goto v
w:
	an = bC
	goto x
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
z:
	ao = 0
	bE = m.G1
	if bE == 2 {
		goto Y
	}
	ap = ao
Z:
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	f = ao
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	s = ap
ad:
	bU = m.G1
	if bU == 0 {
		goto ae
	}
	g = s
af:
	bW = m.G1
	if g != 0 {
		goto ag
	}
	aq = 1
ah:
	if aq != 0 {
		goto ai
	}
	at = g
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	t = at
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
an:
	K = t
ao:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto ap
	}
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	av = K
as:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 3) != 0 {
		goto at
	}
au:
	cb = m.G1
	if cb == 0 {
		goto av
	}
aw:
	cm = m.G1
	if cm == 1 {
		L = r
		N = q
		O = o
		P = 2
		goto b
	}
	goto A
Y:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ap = bK
	goto Z
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = v
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aw
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = u
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aw
	goto aw
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	f = bR
	goto ab
ac:
	m.StepsLeft = b - 1
	bT = Fn8106(m)
	a = m.M
	b = m.StepsLeft
	s = bT
	goto ad
ae:
	if s != 0 {
		av = s
		goto as
	}
	m.StepsLeft = b - 1
	bV = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(bV == 0)
	goto af
ag:
	aq = bW
	goto ah
ai:
	bX = m.G1
	ar = 0
	if base.B2i32(bX == ar)|base.B2i32(f == ar) != 0 {
		goto ax
	}
	I = g
ay:
	b0 = m.G1
	if b0 == 0 {
		K = I
		goto ao
	}
	at = I
	goto aj
ax:
	as = 0
	m.StepsLeft = b - 1
	bY = Fn8105(m, 2539, as)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = g
		v = as
		goto a
	}
	I = bY
	goto ay
ak:
	b2 = *(*int32)(unsafe.Add(a, _consts[53]))
	t = b2
	goto al
am:
	J = 1
	m.StepsLeft = b - 1
	b4 = Fn9814(m, 16998418, 34, J, t)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == J {
		u = t
		v = J
		goto a
	}
	goto an
ap:
	au = 1
	m.StepsLeft = b - 1
	Fn9754(m, au)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == au {
		u = K
		v = 2
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = av
		v = 3
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4835(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, f, N, A, ar, as, at int32
	var au, av, aw, ax, g, ay, az, O, B, P, aA, aB, j, aC, aD, C int32
	var Q, aE, R, aF, aG, k, S, T, aH, U, l, D, aI, V, n, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, o, E, F, G, H int32
	var W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, I, a3, Y, a4, a5 int32
	var Z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, aa, bg, J, bh int32
	var c, ab, h, bi, i, bj, bk, p, q, ac, ad, bl, ae, bm, bn, bo int32
	var af, r, bp, bq, K, s, br, bs, bt, ag, bu, ah, ai, t, bv, bw int32
	var bx, u, v, w, x, by, bz, bA, bB, bC, bD, L, bE, bF, bG int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	N = y
	A = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	j = N
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = j
	D = A
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	J = f
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = J
	ab = l
	h = D
o:
	bi = m.G1
	if bi != 0 {
		goto p
	}
	i = base.B2i32(c == 0)
q:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto r
	}
	if i != 0 {
		t = i
		goto b
	}
	if c&3 != 0 {
		t = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		t = p
		goto b
	}
	q = p
	ac = base.B2i32(p&16415 != 16389)
s:
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	if ad != 0 {
		goto v
	}
	r = q
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	s = r
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = s
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = ao
	N = aq
	A = ap
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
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
	g = ax
	goto g
h:
	az = m.G0
	O = 16
	B = az - O
	m.G0 = B
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aB = Fn8588(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + O
	j = base.B2i32(aB != 0)
	goto i
j:
	if j != 0 {
		c = f
		ab = j
		h = A
		goto o
	}
	aD = m.G0
	C = aD - 16
	m.G0 = C
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	R = Fn8605(m, aE)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto F
	}
	k = 0
G:
	m.G0 = C + 16
	S = 0
	T = base.B2i32(k&1 == S)
	if T == S {
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn7945(m, k)
	a = m.M
	b = m.StepsLeft
	U = aH
I:
	l = U
	D = T
	goto k
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	k = aG
	goto G
H:
	U = k<<8 | 14
	goto I
l:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	o = f
	E = l
	F = n
	G = n
	H = 2622
	W = n
K:
	aU = m.G1
	if aU == 2 {
		goto L
	}
	X = n
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = W
O:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	Z = o
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		u = f
		v = l
		w = D
		x = 0
		goto a
	}
	J = aa
	goto m
J:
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
	o = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	W = aT
	goto K
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	aa = 0
	goto c
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	I = a2
	goto O
P:
	m.StepsLeft = b - 1
	a4 = Fn3843(m, o, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	Z = a4
	goto Q
R:
	aa = Z
	goto c
n:
	m.StepsLeft = b
	return J
p:
	i = ab
	goto q
r:
	q = i
	ac = h
	goto s
t:
	ad = bj
	goto u
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn != 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bo
W:
	r = af
	goto w
T:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		u = c
		v = q
		w = h
		x = ae
		goto a
	}
	goto U
V:
	af = q
	goto W
x:
	if r&32768 != 0 {
		goto X
	}
	K = int32(uint32(r)>>16) & 15
Y:
	if K == 0 {
		goto Z
	}
	s = K
	goto y
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = bq
	goto Y
Z:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2756, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = c
		v = s
		w = h
		x = 2
		goto a
	}
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bu
ab:
	if ah == s {
		goto ac
	}
	ai = c
ad:
	m.StepsLeft = b
	return ai
aa:
	ah = int32(uint32(ag)>>16) & 15
	goto ab
ac:
	ai = 2
	goto ad
C:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = c
		v = t
		w = h
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4837(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, f, N, A, ar, as, at int32
	var au, av, aw, ax, g, ay, az, O, B, P, aA, aB, j, aC, aD, C int32
	var Q, aE, R, aF, aG, k, S, T, aH, U, l, D, aI, V, n, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, o, E, F, G, H int32
	var W, aU, aV, aW, aX, aY, aZ, a0, X, a1, a2, I, a3, Y, a4, a5 int32
	var Z, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, aa, bg, J, bh int32
	var c, ab, h, bi, i, bj, bk, p, q, ac, ad, bl, ae, bm, bn, bo int32
	var af, r, bp, bq, K, s, br, bs, bt, ag, bu, ah, ai, t, bv, bw int32
	var bx, u, v, w, x, by, bz, bA, bB, bC, bD, L, bE, bF, bG int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	f = l0
	N = y
	A = y
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	g = y
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	j = N
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = j
	D = A
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(g == V) != 0 {
		goto l
	}
	J = f
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	c = J
	ab = l
	h = D
o:
	bi = m.G1
	if bi != 0 {
		goto p
	}
	i = base.B2i32(c == 0)
q:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto r
	}
	if i != 0 {
		t = i
		goto b
	}
	if c&3 != 0 {
		t = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&2048 != 0 {
		t = p
		goto b
	}
	q = p
	ac = base.B2i32(p&16415 != 16389)
s:
	if ac != 0 {
		goto t
	}
	ad = 1
u:
	if ad != 0 {
		goto v
	}
	r = q
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	s = r
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	t = s
b:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = ao
	N = aq
	A = ap
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(L))) = u
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = w
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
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
	g = ax
	goto g
h:
	az = m.G0
	O = 16
	B = az - O
	m.G0 = B
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = P
	aA = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aB = Fn8588(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + O
	j = base.B2i32(aB != 0)
	goto i
j:
	if j != 0 {
		c = f
		ab = j
		h = A
		goto o
	}
	aD = m.G0
	C = aD - 16
	m.G0 = C
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	aE = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	R = Fn8605(m, aE)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto F
	}
	k = 0
G:
	m.G0 = C + 16
	S = 0
	T = base.B2i32(k&1 == S)
	if T == S {
		goto H
	}
	m.StepsLeft = b - 1
	aH = Fn7945(m, k)
	a = m.M
	b = m.StepsLeft
	U = aH
I:
	l = U
	D = T
	goto k
F:
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	k = aG
	goto G
H:
	U = k<<8 | 14
	goto I
l:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto J
	}
	o = f
	E = l
	F = n
	G = n
	H = 2622
	W = n
K:
	aU = m.G1
	if aU == 2 {
		goto L
	}
	X = n
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	I = W
O:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto P
	}
	Z = o
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		u = f
		v = l
		w = D
		x = 0
		goto a
	}
	J = aa
	goto m
J:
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
	o = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	W = aT
	goto K
S:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	aa = 0
	goto c
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto M
N:
	m.StepsLeft = b - 1
	a2 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	I = a2
	goto O
P:
	m.StepsLeft = b - 1
	a4 = Fn3843(m, o, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto S
	}
	Z = a4
	goto Q
R:
	aa = Z
	goto c
n:
	m.StepsLeft = b
	return J
p:
	i = ab
	goto q
r:
	q = i
	ac = h
	goto s
t:
	ad = bj
	goto u
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn != 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bo
W:
	r = af
	goto w
T:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		u = c
		v = q
		w = h
		x = ae
		goto a
	}
	goto U
V:
	af = q
	goto W
x:
	if r&32768 != 0 {
		goto X
	}
	K = int32(uint32(r)>>16) & 15
Y:
	if K == 0 {
		goto Z
	}
	s = K
	goto y
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = bq
	goto Y
Z:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2623, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = c
		v = s
		w = h
		x = 2
		goto a
	}
	goto A
B:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&32768 == 0 {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ah = bu
ab:
	if ah == s {
		goto ac
	}
	ai = c
ad:
	m.StepsLeft = b
	return ai
aa:
	ah = int32(uint32(ag)>>16) & 15
	goto ab
ac:
	ai = 2
	goto ad
C:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		u = c
		v = t
		w = h
		x = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bS, bT, bU, bV, bW, D, bX, bY, bZ, b0, aP, aj, r, s, b1 int32
	var b2, b3, b4, b5, b6, b7, d, b8, b9, E, l, F, ca, aQ, ak, cb int32
	var cc, cd, ce, cf, aR, cg, ch, G, aS, ci, cj, ck, cl, cm, cn, co int32
	var aT, cp, aU, f, aV, cq, cr, cs, aW, ct, cu, al, cv, aX, cw, cx int32
	var cy, cz, cA, cB, cC, aY, cD, cE, cF, aZ, cG, a0, cH, cI, H, cJ int32
	var I, cK, cL, cM, cN, cO, t, cP, cQ, cR, cS, cT, c, n, am, a1 int32
	var an, cU, cV, cW, cX, cY, cZ, c0, u, c1, c2, a2, e, c3, a3, c4 int32
	var c5, o, c6, c7, v, c8, c9, a4, da, db, a5, dc, ao, ap, dd, de int32
	var a6, df, aq, dg, ar, w, dh, di, dj, J, K, dk, dl, dm, a7, as int32
	var a8, dn, do, at, dp, dq, dr, L, N, O, P, Q, ds, dt, du, dv int32
	var dw, dx, x, dy, dz, dA, a9, ba, dB, p, dC, au, dD, dE, dF, dG int32
	var dH, bb, dI, dJ, av, bc, dK, aw, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bd, dT, dU, ax, dV, be, dW, dX, ay, dY, dZ, d0, d1, d2, d3, bf int32
	var d4, d5, d6, bg, d7, q, d8, d9, R, ea, S, eb, y, ec, ed, ee int32
	var ef, eg, T, eh, ei, ej, ek, U, bh, bi, bj, el, em, en, eo, ep int32
	var eq, er, bk, es, et, az, bl, bm, bn, bo, bp, eu, V, ev, bq, W int32
	var br, X, ew, bs, ex, bt, bu, bv, bw, bx, ey, aA, aB, ez, by, eA int32
	var eB, eC, eD, eE, eF, eG, eH, Y, eI, eJ, eK, eL, Z, eM, z, eN int32
	var eO, eP, eQ, eR, eS, eT, g, eU, eV, eW, eX, eY, eZ, e0, e1, bz int32
	var e2, e3, bA, aC, e4, aD, bB, aE, aF, e5, bC, e6, bD, A, e7, e8 int32
	var e9, fa, fb, bE, fc, fd, fe, ff, fg, aG, fh, B, fi, fj, aa, fk int32
	var fl, fm, fn, fo, ab, fp, fq, fr, fs, ac, aH, aI, aJ, ft, fu, fv int32
	var fw, fx, fy, fz, aK, fA, fB, ad, fC, bF, bG, fD, fE, C, fF, fG int32
	var fH, fI, aL, aM, aN, fJ, fK, bH, fL, bI, fM, bJ, bK, bL, bM, bN int32
	var fN, fO, fP, fQ, fR, fS, ae, fT, fU, fV, bO, fW, bP, af, fX, fY int32
	var ag, fZ, f0, aO, f1, bQ, f2, f3, f4, f5, bR, f6, h, i, j, k int32
	var f7, f8, f9, ga, gb, gc, ah, gd, ge, gf int32
	ai = 0
	bS = m.G1
	if bS == 2 {
		goto q
	}
	aP = l0
	aj = l1
	r = ai
	s = ai
r:
	b1 = m.G1
	if b1 == 2 {
		goto s
	}
	d = ai
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	l = aP
	F = aj
v:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(d == aQ) != 0 {
		goto w
	}
	a0 = F
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	H = a0
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	p = H
B:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	q = s
D:
	d8 = m.G1
	if d8 == 0 {
		goto E
	}
	R = r
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	S = R
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	Z = S
K:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	B = p
M:
	fi = m.G1
	if fi|B != 0 {
		goto N
	}
	af = 2
O:
	fX = m.G1
	if fX == 0 {
		goto P
	}
Q:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	bR = af
S:
	f6 = m.G1
	if f6 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aP = bX
	aj = b0
	r = bY
	s = bZ
	goto r
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = k
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = l
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = j
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 16
	m.StepsLeft = b
	return 0
s:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d = b7
	goto t
u:
	b9 = m.G0
	E = b9 - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aj
	l = E
	F = E + 8
	goto v
w:
	ak = 0
	cb = m.G1
	if cb == 2 {
		goto U
	}
	G = F
	aS = ak
V:
	ci = m.G1
	if ci == 2 {
		goto W
	}
	aT = ak
X:
	cp = m.G1
	if cp == 0 {
		goto Y
	}
	f = aS
	aV = ak
Z:
	cq = m.G1
	if cq == 0 {
		goto aa
	}
ab:
	cs = m.G1
	aW = 0
	if base.B2i32(cs == aW)|base.B2i32(aT == aW) != 0 {
		goto ac
	}
	al = f
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
af:
	aX = al
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cG = m.G1
	if cG == 1 {
		h = F
		i = r
		j = s
		k = 0
		goto a
	}
	a0 = aZ
	goto x
U:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	G = cg
	aS = ch
	goto V
ai:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = G
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = f
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aZ = 0
	goto e
W:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aT = co
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	f = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if cr&31 == 5 {
		aX = f
		goto ag
	}
f:
	goto ab
ac:
	m.StepsLeft = b - 1
	ct = Fn6094(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ai
	}
	al = ct
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto af
ah:
	aZ = aX
	goto e
y:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = cI
	goto z
A:
	I = 0
	cK = m.G1
	if cK == 2 {
		goto aj
	}
	c = H
	n = 16878833
	am = I
	a1 = I
	an = I
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	u = I
am:
	c1 = m.G1
	if c1 == 0 {
		goto an
	}
	e = a1
ao:
	c3 = m.G1
	a3 = 0
	if base.B2i32(c3 == a3)|base.B2i32(u == a3) != 0 {
		goto ap
	}
	o = am
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	v = an
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	ap = o
au:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(u == 1) != 0 {
		goto av
	}
	aq = c
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	ar = aq
	w = ap
g:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
	J = ar
	K = n
az:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(u == 2) != 0 {
		goto aA
	}
aB:
	dm = m.G1
	if dm == 0 {
		goto aC
	}
	a7 = J
	as = K
	a8 = w
aD:
	dn = m.G1
	if dn == 0 {
		goto aE
	}
	at = a7
aF:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto aG
	}
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	dB = m.G1
	if dB == ba {
		h = H
		i = r
		j = s
		k = ba
		goto a
	}
	p = a9
	goto B
aj:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cP
	n = cT
	am = cQ
	a1 = cR
	an = cS
	goto ak
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = Q
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = P
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	a9 = 0
	goto h
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	u = c0
	goto am
an:
	c2 = m.G0
	a2 = c2 - 32
	m.G0 = a2
	e = a2
	goto ao
ap:
	m.StepsLeft = b - 1
	c4 = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		L = c
		N = n
		O = am
		P = an
		Q = 0
		goto b
	}
	o = c4
	goto aq
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	v = base.B2i32(c7 != 1)
	goto as
at:
	if v != 0 {
		ar = c
		w = o
		goto g
	}
	m.StepsLeft = b - 1
	c9 = Fn3565(m, o)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		ar = c
		w = o
		goto g
	}
	a4 = c + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aJ
	}
	a5 = a4
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ao = Fn9830(m, a5, 0, dc)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		a7 = c
		as = n
		a8 = ao
		goto aD
	}
	ap = ao
	goto au
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = db
	goto aK
av:
	m.StepsLeft = b - 1
	de = Fn7617(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	df = m.G1
	if df == a6 {
		L = c
		N = n
		O = ap
		P = v
		Q = a6
		goto b
	}
	aq = de
	goto aw
ax:
	m.G0 = e + 32
	a9 = aq
	goto h
ay:
	di = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = di
	dj = *(*int32)(unsafe.Add(a, _consts[21]))
	J = dj
	K = e + 16
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16816955, K)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		L = J
		N = K
		O = w
		P = v
		Q = 2
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	do = *(*int32)(unsafe.Add(a, _consts[21]))
	at = do
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16868106, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		L = at
		N = as
		O = a8
		P = v
		Q = 3
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	au = 0
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	av = au
	bc = au
aM:
	dK = m.G1
	if dK != 0 {
		goto aN
	}
	aw = 0
aO:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	bd = au
aQ:
	if base.B2i32(dL == 0)|base.B2i32(bd == 0) != 0 {
		goto aR
	}
	ax = av
aS:
	dV = m.G1
	if dV == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		h = p
		i = r
		j = s
		k = 2
		goto a
	}
	q = bg
	goto D
aL:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bb)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	av = dJ
	bc = dI
	goto aM
aU:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = av
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bg = 0
	goto i
aN:
	aw = bc
	goto aO
aP:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bd = dS
	goto aQ
aR:
	m.StepsLeft = b - 1
	dT = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aU
	}
	ax = dT
	goto aS
aT:
	if ax < 0 {
		ay = aw
		goto j
	}
	be = ax & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	if dW <= be {
		ay = 0
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(be<<4)+uint32(_consts[30])))
	ay = dX
j:
	bg = ay
	goto i
E:
	d9 = *(*int32)(unsafe.Add(a, _consts[67]))
	R = d9
	goto F
G:
	if R != 0 {
		Z = R
		goto K
	}
	S = l + 12
	goto H
I:
	y = 0
	ec = m.G1
	if ec == 2 {
		goto aV
	}
	U = S
	bh = y
	bi = y
	bj = y
aW:
	el = m.G1
	if el == 2 {
		goto aX
	}
	bk = y
aY:
	es = m.G1
	if es == 0 {
		goto aZ
	}
	bq = y
	W = bh
	br = bi
	X = bj
a0:
	ew = m.G1
	if ew == 0 {
		goto a1
	}
	aB = br
a2:
	ez = m.G1
	by = 0
	if base.B2i32(ez == by)|base.B2i32(bk == by) != 0 {
		goto a3
	}
k:
	eB = m.G1
	if eB == 0 {
		goto a4
	}
l:
	eL = m.G1
	if eL == 1 {
		h = p
		i = S
		j = q
		k = 3
		goto a
	}
	goto J
aV:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	ei = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = eh
	bh = ek
	bi = ei
	bj = ej
	goto aW
a5:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	goto l
aX:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bk = er
	goto aY
aZ:
	et = m.G0
	az = et - 16
	m.G0 = az
	bl = *(*int32)(unsafe.Add(a, _consts[61]))
	bm = *(*int32)(unsafe.Add(a, _consts[67]))
	if bm != 0 {
		V = bm
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if bp == bo {
		V = bo
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	V = eu
m:
	ev = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	bq = base.B2i32(V != ev)
	W = az
	br = V
	X = bl
	goto a0
a1:
	if bq == 0 {
		goto a6
	}
	bu = *(*int32)(unsafe.Add(a, _consts[67]))
	if bu != 0 {
		aA = bu
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bv
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	if bx == bw {
		aA = bw
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	aA = ey
n:
	aB = aA
	goto a2
a6:
	bs = X + 48
	ex = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = ex + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	goto k
a3:
	m.StepsLeft = b - 1
	Fn9086(m, aB, X, U)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a5
	}
	goto k
a4:
	m.G0 = W + 16
	goto l
L:
	z = 0
	eN = m.G1
	if eN == 2 {
		goto a7
	}
	g = p
a8:
	eU = m.G1
	eV = m.G1
	if eV == 2 {
		goto a9
	}
	bz = z
ba:
	if base.B2i32(eU == 0)|base.B2i32(bz == 0) != 0 {
		goto bb
	}
bc:
	e3 = m.G1
	if e3 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fh = m.G1
	if fh == 1 {
		h = p
		i = Z
		j = q
		k = 4
		goto a
	}
	B = aG
	goto M
a7:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	g = eT
	goto a8
be:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bE
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = g
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + bE
	aG = 0
	goto d
a9:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bz = e1
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto be
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	bA = Fn9834(m, g, 61)
	a = m.M
	b = m.StepsLeft
	if g == bA {
		goto bf
	}
	aC = bA - g
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+g))))
	if e4 != 0 {
		A = z
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[70]))
	if aD == 0 {
		A = z
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bB == 0 {
		A = z
		goto c
	}
	aE = bB
	aF = aD + 4
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e5 = Fn9842(m, g, aE, aC)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		goto bh
	}
bi:
	bD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bD != 0 {
		aE = bD
		aF = aF + 4
		goto bg
	}
	A = z
c:
	aG = A
	goto d
bf:
	aG = 0
	goto d
bj:
	A = bC + 1
	goto c
bh:
	bC = aE + aC
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if e6 == 61 {
		goto bj
	}
	goto bi
N:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 5) != 0 {
		goto bk
	}
	bP = B
bl:
	af = bP
	goto O
bk:
	aa = 0
	fk = m.G1
	if fk == 2 {
		goto bm
	}
	ac = B
	aH = aa
	aI = aa
	aJ = aa
bn:
	ft = m.G1
	if ft == 2 {
		goto bo
	}
	aK = aa
bp:
	fA = m.G1
	if fA == 0 {
		goto bq
	}
	ad = ac
br:
	fC = m.G1
	bF = 0
	if base.B2i32(fC == bF)|base.B2i32(aK == bF) != 0 {
		goto bs
	}
bt:
	fE = m.G1
	if fE == 0 {
		goto bu
	}
	C = ad
bv:
	fF = m.G1
	if fF == 0 {
		goto bw
	}
	aL = aH
	aM = aI
	aN = aJ
bx:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(aK == 1) != 0 {
		goto by
	}
	bI = C
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fW = m.G1
	if fW == 1 {
		h = B
		i = Z
		j = q
		k = 5
		goto a
	}
	bP = bO
	goto bl
bm:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 16
	fo = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	fq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = fp
	aH = fs
	aI = fq
	aJ = fr
	goto bn
p:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = bN
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bK
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	bO = 0
	goto o
bo:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	aK = fz
	goto bp
bq:
	if ac != 0 {
		C = ac
		goto bv
	}
	fB = *(*int32)(unsafe.Add(a, _consts[21]))
	ad = fB
	goto br
bs:
	bG = 0
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16845420, bG)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		bJ = ad
		bK = aH
		bL = aI
		bM = aJ
		bN = bG
		goto p
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fG = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	fH = Fn9840(m, C)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, _consts[22]))
	aL = fH
	aM = fI
	aN = fG
	goto bx
by:
	m.StepsLeft = b - 1
	fK = Fn7527(m, aN, C, aL, aM)
	a = m.M
	b = m.StepsLeft
	bH = 1
	fL = m.G1
	if fL == bH {
		bJ = C
		bK = aL
		bL = aM
		bM = aN
		bN = bH
		goto p
	}
	bI = fK
	goto bz
bA:
	bO = bI
	goto o
P:
	fY = *(*int32)(unsafe.Add(a, _consts[67]))
	if fY == 0 {
		goto bB
	}
bC:
	goto Q
bB:
	ag = *(*int32)(unsafe.Add(a, _consts[61]))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag+184)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if fZ == f0 {
	}
	aO = ag + 48
	f1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	bQ = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bQ
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if f2 == 0 {
		goto bD
	}
bE:
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(ag+44))) = 0
	goto bE
R:
	m.StepsLeft = b - 1
	f4 = Fn4806(m, af, q)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = af
		i = Z
		j = q
		k = 6
		goto a
	}
	bR = f4
	goto S
T:
	m.G0 = l + 16
	m.StepsLeft = b
	return bR
}
func Fn4863(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	aO = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aP = Fn8588(m, aO)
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
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	aS = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn8605(m, aS)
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
	aV = Fn7945(m, r)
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
	H = 2770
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
	bg = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	I = bg
	goto K
L:
	m.StepsLeft = b - 1
	bi = Fn3843(m, u, E, F, G, H, I)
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
	by = Fn4805(m, 0)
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
	bG = Fn8777(m, x)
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
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, al, l, d, n, aV int32
	var aW, aX, aY, aZ, a0, a1, o, a2, g, a3, a4, am, an, U, v, h int32
	var a5, w, V, W, a6, ao, a7, a8, ap, a9, aq, ba, X, bb, x, y int32
	var Y, bc, z, bd, be, bf, bg, bh, A, bi, bj, bk, bl, c, ar, i int32
	var as, bm, bn, bo, bp, bq, br, bs, Z, bt, j, f, bu, bv, at, au int32
	var aa, p, q, bw, B, ab, ac, bx, av, by, bz, aw, bA, ax, ad, bB int32
	var ay, az, ae, C, af, ag, bC, r, D, E, F, bD, aA, bE, bF, aB int32
	var aC, aD, aE, aF, bG, bH, bI, bJ, bK, bL, G, bM, bN, bO, aG, aH int32
	var bP, s, bQ, bR, H, bS, aI, aJ, ah, bT, bU, bV, aK, ai, bW, I int32
	var J, t, K, bX, bY, bZ, L, N, O, P, Q, b0, b1, b2, b3, b4 int32
	var b5, u, b6, b7, b8 int32
	var b9, e, aj, R, aL, S, T int64
	ak = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	al = l0
	l = l1
	d = l2
	n = ak
	e = 0
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	o = ak
j:
	a2 = m.G1
	if a2 != 0 {
		goto k
	}
	g = base.B2i32(d == 0)
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	U = g
	v = l
	h = n
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	W = U
p:
	a6 = m.G1
	ao = 0
	if base.B2i32(a6 == ao)|base.B2i32(o == ao) != 0 {
		goto q
	}
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	ap = W
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	x = ap
	y = v
	Y = d
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	s = Y
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	H = y
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	ah = x
	R = e
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aK = ah
D:
	ai = aK
	aL = R
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	I = ai
	J = H
	t = s
	K = h
	S = aL
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 3) != 0 {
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
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = aR
	l = aU
	d = aS
	n = aT
	e = b9
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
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
	o = a1
	goto j
k:
	g = al
	goto l
m:
	if g != 0 {
		I = g
		J = l
		t = d
		K = n
		S = e
		goto b
	}
	if d&3 != 0 {
		I = g
		J = l
		t = d
		K = n
		S = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4&31 != 12 {
		I = g
		J = l
		t = d
		K = n
		S = e
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	U = an
	v = an
	h = am
	goto n
o:
	w = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17968780 {
		ap = w
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if V != 0 {
		w = V
		goto J
	}
	W = V
	goto p
q:
	m.StepsLeft = b - 1
	Fn4019(m, v, 17968780)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		L = W
		N = v
		O = d
		P = h
		T = e
		Q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = d + 20
	if h&1 == 0 {
		goto K
	}
	X = aq
L:
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	x = 2
	y = bb
	Y = X
	goto v
K:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	X = ba
	goto L
w:
	z = 0
	bd = m.G1
	if bd == 2 {
		goto M
	}
	c = y
	ar = z
	i = z
	as = z
N:
	bm = m.G1
	if bm == 2 {
		goto O
	}
	Z = z
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	j = ar
	f = as
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	aa = j
	p = i
	q = f
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	ac = aa
V:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(Z == av) != 0 {
		goto W
	}
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	aw = ac
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	ay = c
	az = aw
ab:
	ae = ay
	C = az
	af = p
	ag = q
d:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	r = ae
	D = C
	E = af
	F = ag
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = 1
	bP = m.G1
	if bP == aH {
		L = x
		N = y
		O = Y
		P = h
		T = e
		Q = aH
		goto a
	}
	s = aG
	goto x
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = bi
	ar = bj
	i = bl
	as = bk
	goto N
f:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aF
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aD
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	aG = 0
	goto e
O:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Z = bs
	goto P
Q:
	j = 0
	f = base.B2i32(c == 2)
	goto R
S:
	if f != 0 {
		ae = c
		C = j
		af = i
		ag = f
		goto d
	}
	if c == 0 {
		r = c
		D = j
		E = i
		F = f
		goto c
	}
	if c&3 != 0 {
		r = c
		D = j
		E = i
		F = f
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&31 != 12 {
		r = c
		D = j
		E = i
		F = f
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	aa = au
	p = at
	q = au
	goto T
U:
	B = aa
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18080988 {
		aw = B
		goto Z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ab != 0 {
		B = ab
		goto ag
	}
	ac = ab
	goto V
W:
	m.StepsLeft = b - 1
	Fn4019(m, q, 18080988)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		aB = c
		aC = ac
		aD = p
		aE = q
		aF = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ax = c + 20
	ad = p & 1
	if ad != 0 {
		ae = ad
		C = ax
		af = p
		ag = q
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = ad
	az = bB
	goto ab
ac:
	aG = C
	goto e
ad:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16916253)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bE = m.G1
	if bE == aA {
		aB = r
		aC = D
		aD = E
		aE = F
		aF = aA
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(s+20))))
	H = base.B2i32(bR&16 == 0)
	goto z
A:
	if H != 0 {
		ai = x
		aL = e
		goto E
	}
	aj = *(*int64)(unsafe.Add(a, uint32(s+24)))
	aI = base.B2i32(1073741823 < uint64(aj))
	if aI != 0 {
		ah = aI
		R = aj
		goto B
	}
	aJ = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(aj)<<(uint(aJ)%32) | aJ
C:
	m.StepsLeft = b - 1
	bU = Fn3288(m, R)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		L = ah
		N = H
		O = s
		P = h
		T = R
		Q = 2
		goto a
	}
	aK = bU
	goto D
F:
	m.StepsLeft = b
	return ai
G:
	m.StepsLeft = b - 1
	Fn4020(m, t, 16885251)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		L = I
		N = J
		O = t
		P = K
		T = S
		Q = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5057(m *base.Module, l0 int32) int32 {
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
	Fn5055(m, l, R)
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
	aE = Fn8112(m, c)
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
	Fn5058(m, c, 0)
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
	Fn5055(m, c, 0)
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
	aP = *(*int32)(unsafe.Add(a, _consts[55]))
	J = aP
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16848498, 0)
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
func Fn5063(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ap, aq, ar, as, at, E, au, av, d, F, aw, ax, ay, az, aA int32
	var aB, aC, G, aD, aE, k, H, l, I, J, g, c, K, r, L, N int32
	var O, aF, s, aG, n, aH, o, aI, P, p, aJ, t, e, Q, R, S int32
	var T, u, U, V, W, v, X, Y, aK, h, Z, aa, w, x, ab, i int32
	var j, ac, ad, ae, y, z, A, af, ag, ah, ai, q, aj, ak, al, f int32
	var am, aL, B, C, aM, an, aN, aO, aP, aQ, aR, aS, aT, aU, ao, aV int32
	var aW, aX int32
	D = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	F = D
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	G = D
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	B = d
	C = F
l:
	aM = m.G1
	an = 0
	if base.B2i32(aM == an)|base.B2i32(G == an) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = au
	F = av
	goto h
p:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = C
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	m.StepsLeft = b
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = aC
	goto j
k:
	aE = m.G0
	k = aE - 16
	m.G0 = k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch H - 97 {
	case 0:
		goto q
	default:
	case 17:
		l = 1
		goto f
	case 22:
		goto r
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aL = *(*int32)(unsafe.Add(a, _consts[21]))
	B = aL
	C = k
	goto l
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if I == 0 {
		f = l
		goto a
	}
	J = d + 2
	g = l
	c = J
	K = I
	r = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K & 255
	switch L - 98 {
	case 0:
		q = 4
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21:
		goto b
	case 18:
		goto t
	case 22:
		goto u
	default:
	}
	switch L - 43 {
	case 0:
		goto v
	default:
		goto b
	case 15:
		goto w
	}
q:
	l = 194
	goto f
r:
	l = 2178
	goto f
a:
	am = 4100
	if f&am == am {
		goto b
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return f
x:
	f = ak
	goto a
c:
	aj = 1
	ak = g | q
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al != 0 {
		g = ak
		c = c + aj
		K = al
		r = r + aj
		goto s
	}
	goto x
t:
	q = 4096
	goto c
w:
	N = 58
	m.StepsLeft = b - 1
	O = Fn9834(m, c, N)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aF == N {
		goto y
	}
	s = 0
z:
	if s != 0 {
		goto A
	}
	if c&3 == 0 {
		e = c
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG == 0 {
		goto B
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aH == 0 {
		h = n
		goto e
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aI == 0 {
		h = o
		goto e
	}
	P = 3
	p = c + P
	if p&P == 0 {
		e = p
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aJ == 0 {
		h = p
		goto e
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto e
	}
	e = t
d:
	Q = e - 5
	R = e - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	T = Q + S
	u = R + S
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = u
		goto C
	}
	W = T
	v = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 1
	Y = W + X
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aK != 0 {
		W = Y
		v = v + X
		goto D
	}
	h = Y
e:
	Z = h - c
E:
	aa = Z
F:
	if aa < 5 {
		f = g
		goto a
	}
	w = c
	x = 17969342
	ab = 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if j != 0 {
		goto H
	}
	ac = 0
I:
	if ac == 0 {
		goto J
	}
	if uint32((i-65)&255) < 26 {
		goto K
	}
	y = i
L:
	if uint32((j-65)&255) < 26 {
		goto M
	}
	z = j
N:
	if y == z&255 {
		goto O
	}
	if base.I32_extend8_s(z) < base.I32_extend8_s(y) {
		goto P
	}
	ag = -1
Q:
	ah = ag
R:
	ai = ah
S:
	if ai != 0 {
		f = g
		goto a
	}
	f = g | 1048576
	goto a
u:
	if base.B2i32(H == 119) == 0 {
		goto b
	}
	q = 1024
	goto c
v:
	q = 3
	goto c
y:
	s = O
	goto z
A:
	aa = s - r
	goto F
B:
	Z = 0
	goto E
H:
	ac = i
	goto I
J:
	if j&255 != 0 {
		goto T
	}
	ad = 0
U:
	if i != 0 {
		goto V
	}
	ae = ad
W:
	ai = ae
	goto S
T:
	ad = -1
	goto U
V:
	ae = 1
	goto W
K:
	y = i | 32
	goto L
M:
	z = j | 32
	goto N
O:
	A = 1
	af = ab - A
	if af == 0 {
		ah = 0
		goto R
	}
	w = w + A
	x = x + A
	ab = af
	goto G
P:
	ag = 1
	goto Q
m:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16814705, C)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto p
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, be, bf, bg, bh, bi, y, bj, bk, bl, bm, bn, d, z, aC, Z int32
	var aD, bo, bp, bq, br, bs, bt, bu, h, bv, H, bw, aE, aF, i, aG int32
	var q, bx, by, I, bz, aH, aa, bA, bB, bC, bD, bE, ab, bF, bG, bH int32
	var J, K, A, bI, bJ, bK, bL, bM, bN, bO, g, bP, aI, ac, bQ, bR int32
	var L, bS, bT, aJ, bU, c, bV, bW, B, bX, aK, bY, bZ, b0, aL, r int32
	var b1, b2, ad, b3, aM, aN, N, b4, b5, b6, O, b7, C, ae, b8, b9 int32
	var ca, D, cb, cc, af, cd, ce, cf, ag, cg, aO, aP, aQ, ch, ci, cj int32
	var aR, P, ck, j, k, l, n, cl, cm, cn, co, cp, cq, ah, cr, cs int32
	var ct, aS, cu, Q, cv, ai, cw, cx, cy, cz, cA, aj, cB, cC, cD, e int32
	var aT, ak, cE, cF, cG, cH, cI, cJ, cK, al, cL, cM, aU, aV, cN, am int32
	var an, cO, aW, ao, cP, cQ, o, cR, ap, cS, cT, cU, cV, aX, cW, aY int32
	var aZ, cX, a0, a1, a2, cY, cZ, c0, c1, c2, c3, aq, c4, c5, c6, ar int32
	var a3, c7, R, c8, c9, da, E, db, a4, as, a5, at, dc, au, dd, av int32
	var de, aw, df, dg, dh, di, dj, S, dk, dl, dm, dn, p, T, a6, ax int32
	var do, dp, dq, dr, ds, dt, du, ay, dv, dw, U, dx, a7, dy, dz, f int32
	var dA, az, dB, dC, a8, dD, dE, a9, dF, ba, bb, bc, dG, dH, dI, dJ int32
	var dK, dL, V, dM, dN, dO, aA, dP, bd, W, X, F, dQ, dR, dS, s int32
	var dT, aB, dU, dV, dW, dX, dY, dZ, t, u, v, w, x, d0, d1, d2 int32
	var d3, d4, d5, G, d6, d7, d8 int32
	_ = dX
	Y = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	d = l0
	z = l1
	aC = l2
	Z = Y
	aD = Y
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	h = Y
q:
	bv = m.G1
	if bv != 0 {
		goto r
	}
	H = base.B2i32(0 < d)
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	aE = H
	aF = aD
u:
	i = aE
	aG = Z
	q = aF
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto w
	}
	I = aG
x:
	bz = m.G1
	aH = 0
	if base.B2i32(bz == aH)|base.B2i32(h == aH) != 0 {
		goto y
	}
	Q = I
z:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	R = Q
B:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	E = R
D:
	db = m.G1
	if db == 0 {
		goto E
	}
	a5 = i
	at = q
F:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	av = a5
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	bd = at
J:
	W = av
	X = E
	F = bd
i:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	s = W
L:
	dT = m.G1
	if dT != 0 {
		goto M
	}
	aB = base.B2i32(s == 0)
N:
	dU = m.G1
	if dU == 0 {
		goto O
	}
P:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
c:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = bj
	z = bn
	aC = bk
	Z = bl
	aD = bm
	goto o
b:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = x
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = w
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 20
	m.StepsLeft = b
	return 0
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	h = bu
	goto q
r:
	H = aC
	goto s
t:
	if H == 0 {
		W = H
		X = Z
		F = 2
		goto i
	}
	aE = z
	aF = d
	goto u
w:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	I = by
	goto x
y:
	aa = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	J = I
	K = aa
	A = aa
T:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	g = aa
V:
	bP = m.G1
	aI = 0
	if base.B2i32(bP == aI)|base.B2i32(g == aI) != 0 {
		goto W
	}
	L = J
X:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	c = L
Z:
	bV = m.G1
	if bV == 0 {
		goto aa
	}
	B = K
ab:
	bX = m.G1
	if B != 0 {
		goto ac
	}
	aK = 1
ad:
	if aK != 0 {
		goto ae
	}
	r = B
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	ad = A
ah:
	b3 = m.G1
	if b3|ad == 0 {
		goto ai
	}
	N = ad
aj:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 3) != 0 {
		goto ak
	}
	O = r
al:
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	C = O
	ae = N
an:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 4) != 0 {
		goto ao
	}
	D = ae
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
	af = C
ar:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto as
	}
	ag = af
at:
	cg = m.G1
	if ag != 0 {
		goto au
	}
	aO = 1
av:
	if aO == 0 {
		P = c
		goto d
	}
	aP = ag
	aQ = D
aw:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ax
	}
	aR = c
ay:
	P = aR
d:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cu = m.G1
	if cu == 1 {
		t = d
		u = i
		v = I
		w = q
		x = 0
		goto b
	}
	Q = aS
	goto z
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	J = bF
	K = bH
	A = bG
	goto T
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = n
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = j
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = l
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aS = 0
	goto j
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	g = bO
	goto V
W:
	ac = 0
	m.StepsLeft = b - 1
	bQ = Fn8712(m, J, 2865, ac, ac)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = J
		k = K
		l = A
		n = ac
		goto a
	}
	L = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	bT = Fn7586(m, L)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bU = m.G1
	if bU == aJ {
		j = L
		k = K
		l = A
		n = aJ
		goto a
	}
	c = bT
	goto Z
aa:
	m.StepsLeft = b - 1
	bW = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	B = bW
	goto ab
ac:
	aK = bX
	goto ad
ae:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	aL = B
aB:
	r = aL
	goto af
aA:
	m.StepsLeft = b - 1
	bZ = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = B
		l = A
		n = 2
		goto a
	}
	aL = bZ
	goto aB
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ad = base.B2i32(b2 != 1)
	goto ah
ai:
	m.StepsLeft = b - 1
	aM = Fn3565(m, r)
	a = m.M
	b = m.StepsLeft
	aN = base.B2i32(aM == 0)
	if aM == 0 {
		C = r
		ae = aN
		goto an
	}
	N = aN
	goto aj
ak:
	m.StepsLeft = b - 1
	b5 = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = c
		k = r
		l = N
		n = 3
		goto a
	}
	O = b5
	goto al
am:
	if O == 0 {
		aP = O
		aQ = N
		goto aw
	}
	P = c
	goto d
ao:
	m.StepsLeft = b - 1
	b9 = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = c
		k = C
		l = ae
		n = 4
		goto a
	}
	D = b9
	goto ap
aq:
	cc = base.B2i32(C == D)
	if C == D {
		P = c
		goto d
	}
	af = cc
	goto ar
as:
	m.StepsLeft = b - 1
	ce = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = c
		k = af
		l = D
		n = 5
		goto a
	}
	ag = ce
	goto at
au:
	aO = cg
	goto av
ax:
	m.StepsLeft = b - 1
	ci = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = c
		k = aP
		l = aQ
		n = 6
		goto a
	}
	aR = ci
	goto ay
az:
	aS = P
	goto j
A:
	ai = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	e = Q
	aT = ai
	ak = ai
aD:
	cE = m.G1
	if cE == 2 {
		goto aE
	}
	al = ai
aF:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	an = aT
aH:
	cO = m.G1
	aW = 0
	if base.B2i32(cO == aW)|base.B2i32(al == aW) != 0 {
		goto aI
	}
	o = an
aJ:
	cR = m.G1
	if cR != 0 {
		goto aK
	}
	ap = base.B2i32(o == 0)
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
aN:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(al == 1) != 0 {
		goto aO
	}
	aY = o
aP:
	aZ = aY
aQ:
	cX = m.G1
	if cX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a3 = 1
	c7 = m.G1
	if c7 == a3 {
		t = d
		u = i
		v = Q
		w = q
		x = a3
		goto b
	}
	R = ar
	goto B
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e = cB
	aT = cD
	ak = cC
	goto aD
k:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a2
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = e
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a1
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	ar = 0
	goto e
aE:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	al = cK
	goto aF
aG:
	cM = base.B2i32(e == 0)
	if e == 0 {
		am = cM
		goto f
	}
	aU = e & 3
	if aU != 0 {
		am = aU
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = base.B2i32(aV&31 != 5)
	if aV&31 != 5 {
		am = cN
		goto f
	}
	ar = e
	goto e
f:
	an = am
	goto aH
aI:
	ao = 0
	m.StepsLeft = b - 1
	cP = Fn8625(m, e, 3473, ao, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a0 = an
		a1 = ak
		a2 = ao
		goto k
	}
	o = cP
	goto aJ
aK:
	ap = ak
	goto aL
aM:
	if ap != 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if cT&31 == 5 {
		aZ = o
		goto aQ
	}
l:
	goto aN
aO:
	m.StepsLeft = b - 1
	cV = Fn6072(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cW = m.G1
	if cW == aX {
		a0 = o
		a1 = ap
		a2 = aX
		goto k
	}
	aY = cV
	goto aP
aR:
	ar = aZ
	goto e
C:
	m.StepsLeft = b - 1
	c9 = Fn8194(m, 2989, R)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		t = d
		u = i
		v = R
		w = q
		x = 2
		goto b
	}
	E = c9
	goto D
E:
	a4 = i + 4
	as = q - 1
	if as != 0 {
		i = a4
		aG = E
		q = as
		goto v
	}
	a5 = a4
	at = as
	goto F
G:
	au = base.B2i32(d != 1)
	if au != 0 {
		av = au
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	W = au
	X = E
	F = dd
	goto i
I:
	aw = 0
	df = m.G1
	if df == 2 {
		goto aS
	}
	p = d
	T = z
	a6 = aw
	ax = aw
aT:
	do = m.G1
	if do == 2 {
		goto aU
	}
	ay = aw
aV:
	dv = m.G1
	if dv == 0 {
		goto aW
	}
	U = a6
aX:
	dx = m.G1
	a7 = 0
	if base.B2i32(dx == a7)|base.B2i32(ay == a7) != 0 {
		goto aY
	}
	f = U
aZ:
	dA = m.G1
	if dA != 0 {
		goto a0
	}
	az = base.B2i32(p <= 0)
a1:
	dB = m.G1
	if dB == 0 {
		goto a2
	}
a3:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(ay == 1) != 0 {
		goto a4
	}
a5:
	dE = m.G1
	if dE == 0 {
		goto a6
	}
g:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		t = d
		u = av
		v = E
		w = at
		x = 3
		goto b
	}
	bd = aA
	goto J
aS:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p = dk
	T = dn
	a6 = dl
	ax = dm
	goto aT
m:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bc
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bb
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	aA = 0
	goto h
aU:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ay = du
	goto aV
aW:
	dw = *(*int32)(unsafe.Add(a, _consts[19]))
	U = dw
	goto aX
aY:
	m.StepsLeft = b - 1
	dy = Fn3063(m, U, p)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		ba = U
		bb = ax
		bc = 0
		goto m
	}
	f = dy
	goto aZ
a0:
	az = ax
	goto a1
a2:
	if az != 0 {
		goto g
	}
	if T == 0 {
		goto g
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3067(m, f, 0, p, T, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dD = m.G1
	if dD == a8 {
		ba = f
		bb = az
		bc = a8
		goto m
	}
	goto a5
a6:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9&-4161537 | p<<15
	aA = f
	goto h
a7:
	aA = f
	goto h
K:
	m.StepsLeft = b - 1
	dR = Fn6647(m)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		t = d
		u = W
		v = X
		w = F
		x = 4
		goto b
	}
	s = dR
	goto L
M:
	aB = d
	goto N
O:
	if aB != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if dV&31 != 11 {
		goto c
	}
	goto P
Q:
	m.StepsLeft = b - 1
	dX = Fn8194(m, 2898, s)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		t = aB
		u = s
		v = X
		w = F
		x = 5
		goto b
	}
	goto c
R:
	m.StepsLeft = b
	return F
}
func Fn5144(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, R, S, T, U, V, h, W, X, Y, Z, aa, ab, ac int32
	var d, ad, w, o, x, ae, af, y, c, z, i, A, B, p, ag, C int32
	var ah, ai, j, aj, ak, D, al, am, k, an, E, ao, ap, e, aq, ar int32
	var as, F, at, au, l, av, aw, ax, q, ay, r, az, aA, aB, aC, aD int32
	var G, aE, aF, H, I, aG, aH, aI, aJ, aK, aL, aM, J, aN, aO, s int32
	var K, t, u, aP, L, aQ, aR, aS, aT, aU, aV, aW, aX, N, aY, aZ int32
	var a0, a1, a2, a3, v, a4, a5, a6, f, g, a7, a8, a9, ba, bb, O int32
	var bc, bd, be, bf, bg int32
	n = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	h = l0
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	d = n
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	o = n
	x = n
i:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto j
	}
	if x != 0 {
		D = h
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o - -64)))
	if y != 0 {
		goto l
	}
	c = h
m:
	if c == 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		e = c
		goto b
	}
	i = c
	A = base.B2i32(z&16415 != 16389)
n:
	if A != 0 {
		goto o
	}
	B = 1
p:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(d == p) != 0 {
		goto q
	}
	C = p
r:
	if C != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	D = i
k:
	al = m.G1
	if al == 0 {
		goto v
	}
	k = D
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	e = k
b:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	as = m.G1
	if as == 0 {
		goto C
	}
	F = e
D:
	at = m.G1
	if at == 0 {
		goto E
	}
	l = F
F:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	ax = m.G1
	if ax == 0 {
		goto I
	}
	q = l
J:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	v = q
N:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = g
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + O
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + O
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
	d = ac
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	o = w
	x = base.B2i32(w == 0)
	goto i
j:
	i = h
	A = o
	goto n
l:
	c = y
	goto m
o:
	B = ae
	goto p
q:
	C = B
	goto r
s:
	m.StepsLeft = b - 1
	Fn7564(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		f = i
		g = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if j == 0 {
		F = j
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aj < 0 {
		q = j
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+12)))
	m.StepsLeft = b
	return ak << 28 >> 31 & 6
v:
	am = *(*int32)(unsafe.Add(a, _consts[55]))
	k = am
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	ao = m.G1
	if ao == E {
		f = k
		g = E
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = e
		g = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	au = *(*int32)(unsafe.Add(a, _consts[55]))
	l = au
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = l
		g = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	r = 0
	az = m.G1
	if az == 2 {
		goto R
	}
	H = r
	I = r
S:
	aG = m.G1
	if aG == 2 {
		goto T
	}
	J = r
U:
	aN = m.G1
	if aN == 0 {
		goto V
	}
	t = H
	u = I
W:
	aP = m.G1
	L = 0
	if base.B2i32(aP == L)|base.B2i32(J == L) != 0 {
		goto X
	}
Y:
	aR = m.G1
	if aR == 0 {
		goto Z
	}
c:
	a1 = m.G1
	if a1 == 1 {
		f = q
		g = 4
		goto a
	}
	goto L
R:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aF
	I = aE
	goto S
aa:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = t
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	goto c
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	J = aM
	goto U
V:
	aO = m.G0
	s = aO - 16
	m.G0 = s
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	t = K
	u = s
	goto W
X:
	m.StepsLeft = b - 1
	Fn8087(m, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto aa
	}
	goto Y
Z:
	m.G0 = u + 16
	goto c
M:
	a3 = *(*int32)(unsafe.Add(a, _consts[55]))
	v = a3
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, v, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		f = v
		g = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5146(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, af, ag, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as int32
	var d, at, q, au, av, G, H, I, r, aw, J, ax, ay, i, az, j int32
	var aA, K, aB, aC, s, L, l, aD, t, aE, aF, aG, aH, aI, u, aJ int32
	var aK, aL, k, N, O, aM, aN, aO, aP, aQ, aR, aS, P, aT, Q, aU int32
	var n, o, aV, R, v, aW, aX, e, aY, w, S, aZ, T, U, a0, a1 int32
	var a2, a3, a4, a5, x, a6, a7, a8, V, a9, y, ba, h, bb, bc, bd int32
	var W, be, bf, p, bg, bh, bi, z, bj, A, bk, bl, bm, bn, bo, X int32
	var bp, bq, Y, Z, br, bs, bt, bu, bv, bw, bx, aa, by, bz, B, ab int32
	var C, D, bA, ac, bB, bC, bD, bE, bF, bG, bH, bI, ad, bJ, bK, bL int32
	var bM, bN, bO, E, bP, bQ, bR, f, g, bS, bT, bU, bV, bW, ae, bX int32
	var bY, bZ, b0, b1 int32
	F = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	d = F
h:
	at = m.G1
	if at != 0 {
		goto i
	}
	q = base.B2i32(c == 0)
j:
	au = m.G1
	av = m.G1
	if av != 0 {
		goto k
	}
	if q != 0 {
		h = c
		goto b
	}
	if c&3 != 0 {
		h = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		h = c
		goto b
	}
	H = base.B2i32(G&16415 != 16389)
l:
	if H != 0 {
		goto m
	}
	I = 1
n:
	r = 0
	aw = m.G1
	if base.B2i32(aw == r)|base.B2i32(d == r) != 0 {
		goto o
	}
	J = r
p:
	if J != 0 {
		goto q
	}
r:
	ay = m.G1
	if ay == 0 {
		goto s
	}
	j = c
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	l = j
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	y = l
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	h = y
b:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	bd = m.G1
	if bd == 0 {
		goto D
	}
	W = h
E:
	be = m.G1
	if be == 0 {
		goto F
	}
	p = W
G:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
	z = p
K:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	E = z
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = al
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = g
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + ae
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = f
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + ae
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
	d = as
	goto h
i:
	q = F
	goto j
k:
	H = q
	goto l
m:
	I = au
	goto n
o:
	J = I
	goto p
q:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		f = c
		g = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		W = i
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if az < 0 {
		z = i
		goto K
	}
	j = i
	goto t
u:
	m.StepsLeft = b - 1
	Fn5016(m, j)
	a = m.M
	b = m.StepsLeft
	K = 1
	aB = m.G1
	if aB == K {
		f = j
		g = K
		goto a
	}
	goto v
w:
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if !(0 <= s+1073741824) {
		l = s
		goto x
	}
	L = 1
	m.StepsLeft = b
	return s<<(uint(L)%32) | L
y:
	t = 0
	aE = m.G1
	if aE == 2 {
		goto S
	}
	k = l
	N = t
	O = t
T:
	aM = m.G1
	if aM == 2 {
		goto U
	}
	P = t
V:
	aT = m.G1
	if aT == 0 {
		goto W
	}
	n = N
	o = O
X:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(P == R) != 0 {
		goto Y
	}
	e = n
Z:
	aY = m.G1
	if aY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a9 = m.G1
	if a9 == 1 {
		f = l
		g = 2
		goto a
	}
	y = V
	goto z
S:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = aJ
	N = aK
	O = aL
	goto T
ab:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	V = 0
	goto c
U:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = aS
	goto V
W:
	Q = k >> 31
	aU = *(*int32)(unsafe.Add(a, _consts[36]))
	n = aU
	o = Q ^ k - Q
	goto X
Y:
	v = 1
	m.StepsLeft = b - 1
	aW = Fn3252(m, n, v, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == v {
		goto ab
	}
	e = aW
	goto Z
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w&16384 != 0 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = o
	T = w
	U = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = U
	if k < 0 {
		goto ae
	}
af:
	V = e
	goto c
ac:
	S = w&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	T = S
	U = o
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e))) = T & -8193
	goto af
A:
	m.StepsLeft = b
	return y
B:
	m.StepsLeft = b - 1
	Fn4103(m, h)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		f = h
		g = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bf = *(*int32)(unsafe.Add(a, _consts[55]))
	p = bf
	goto G
H:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		f = p
		g = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	A = 0
	bk = m.G1
	if bk == 2 {
		goto ag
	}
	Y = A
	Z = A
ah:
	br = m.G1
	if br == 2 {
		goto ai
	}
	aa = A
aj:
	by = m.G1
	if by == 0 {
		goto ak
	}
	C = Y
	D = Z
al:
	bA = m.G1
	ac = 0
	if base.B2i32(bA == ac)|base.B2i32(aa == ac) != 0 {
		goto am
	}
an:
	bC = m.G1
	if bC == 0 {
		goto ao
	}
d:
	bM = m.G1
	if bM == 1 {
		f = z
		g = 5
		goto a
	}
	goto M
ag:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bq
	Z = bp
	goto ah
ap:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = C
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	goto d
ai:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aa = bx
	goto aj
ak:
	bz = m.G0
	B = bz - 16
	m.G0 = B
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = ab
	D = B
	goto al
am:
	m.StepsLeft = b - 1
	Fn8087(m, C)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ap
	}
	goto an
ao:
	m.G0 = D + 16
	goto d
N:
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
	E = bO
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, E, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = E
		g = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bX, bY, bZ, b0, b1, f, b2, b3, b4, b5, b6, b7, j, aY, aZ int32
	var a0, a1, a2, b8, b9, ca, cb, cc, cd, ce, k, cf, cg, a3, A, a4 int32
	var a5, ch, ci, a6, a7, cj, a8, B, as, l, C, D, at, ck, a9, au int32
	var cl, cm, cn, co, cp, n, cq, cr, cs, ct, cu, o, av, ba, bb, E int32
	var cv, cw, cx, cy, cz, cA, cB, F, cC, cD, bc, p, G, cE, q, cF int32
	var bd, be, cG, cH, aw, cI, H, bf, cJ, cK, I, J, cL, cM, bg, cN int32
	var bh, K, bi, bj, cO, bk, ax, ay, cP, cQ, L, cR, cS, cT, bl, bm int32
	var cU, az, aA, aB, aC, cV, cW, cX, cY, cZ, c0, r, c1, c2, c3, bn int32
	var c4, N, c5, O, c6, bo, s, bp, c7, aD, c8, aE, c9, P, da, db int32
	var dc, dd, de, aF, df, dg, dh, aG, bq, Q, di, dj, dk, dl, dm, dn int32
	var do, br, dp, dq, R, S, dr, bs, bt, ds, dt, bu, du, bv, dv, dw int32
	var dx, dy, dz, dA, aH, dB, dC, dD, bw, bx, dE, aI, dF, T, dG, aJ int32
	var dH, dI, dJ, dK, dL, t, dM, dN, dO, dP, dQ, u, aK, by, bz, U int32
	var dR, dS, dT, dU, dV, dW, dX, V, dY, dZ, bA, v, W, d0, w, d1 int32
	var bB, bC, d2, d3, aL, d4, X, bD, d5, d6, Y, Z, d7, d8, bE, d9 int32
	var bF, aa, bG, bH, ea, bI, aM, aN, eb, ec, ab, ed, ee, ef, bJ, bK int32
	var eg, aO, aP, aQ, aR, eh, ei, ej, ek, el, em, x, en, eo, ep, bL int32
	var eq, ac, er, bM, g, es, et, ad, eu, ev, ew, ex, ey, ae, ez, eA int32
	var eB, eC, d, aS, bN, aT, eD, eE, eF, eG, eH, eI, eJ, y, eK, eL int32
	var bO, c, eM, bP, bQ, bR, eN, eO, h, eP, af, eQ, bS, ag, z, eR int32
	var ah, eS, eT, bT, eU, ai, eV, bU, bV, eW, aU, aV, eX, eY, eZ, e0 int32
	var e1, e2, bW, aW, e3, e4, e5, aX, e6, e7, e8, aj, ak, al, am, e9 int32
	var fa, fb, fc, fd, fe, an, ff, fg, fh, fi, ao, fj, ap, aq, ar, fk int32
	var fl, fm, fn, fo, fp, i, fq, fr, fs int32
	e = 0
	bX = m.G1
	if bX == 2 {
		goto j
	}
	j = l0
	aY = e
	aZ = e
	a0 = e
	a1 = e
	a2 = e
k:
	b8 = m.G1
	if b8 == 2 {
		goto l
	}
	k = e
m:
	cf = m.G1
	if cf == 0 {
		goto n
	}
	B = j
	as = aY
	l = aZ
	C = a0
	D = a1
	at = a2
o:
	ck = m.G1
	a9 = 0
	if base.B2i32(ck == a9)|base.B2i32(k == a9) != 0 {
		goto p
	}
	N = as
q:
	c5 = m.G1
	if c5 != 0 {
		goto r
	}
	O = base.B2i32(N != -1)
s:
	c6 = m.G1
	if c6 == 0 {
		goto t
	}
	bo = O
u:
	s = bo
	bp = N
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	aE = bp
x:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	aI = aE
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
	T = s
B:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	ac = aI
D:
	er = m.G1
	if base.B2i32(er == 0)&base.B2i32(ac == -1) != 0 {
		s = T
		bp = ac
		goto v
	}
	bM = T
	g = ac
E:
	es = m.G1
	if base.B2i32(es == 0)&base.B2i32(2 < uint32(g)) != 0 {
		ao = g
		goto c
	}
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	ao = g
c:
	fj = m.G1
	if fj == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = b2
	aY = b7
	aZ = b3
	a0 = b4
	a1 = b5
	a2 = b6
	goto k
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ar
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = at
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 24
	m.StepsLeft = b
	return 0
l:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	k = ce
	goto m
n:
	cg = m.G0
	a3 = 32
	A = cg - a3
	m.G0 = A
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = a4 + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if ch&a3 != 0 {
		goto I
	}
	a6 = a5
J:
	a7 = j + 4
	cj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a8
	B = A + 16
	as = a7
	l = A
	C = a6
	D = cj
	at = a8
	goto o
I:
	ci = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ci
	goto J
p:
	au = 0
	cl = m.G1
	if cl == 2 {
		goto K
	}
	o = C
	av = D
	ba = B
	bb = au
	E = au
L:
	cv = m.G1
	if cv == 2 {
		goto M
	}
	F = au
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	p = ba
	G = bb
P:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	q = G
R:
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(F == bd) != 0 {
		goto S
	}
	aw = o
T:
	cI = m.G1
	if cI == 0 {
		K = aw
		bi = q
		bj = E
		goto U
	}
	H = aw
	bf = q
V:
	cJ = m.G1
	if cJ == 0 {
		goto W
	}
	I = bf
	J = E
X:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(F == 1) != 0 {
		goto Y
	}
	bh = H
Z:
	K = bh
	bi = I
	bj = J
U:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
	ax = bi
	ay = bj
ab:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
	L = ax
ad:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(F == 2) != 0 {
		goto ae
	}
	bl = L
af:
	bm = bl
ag:
	cU = m.G1
	if cU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c4 = m.G1
	if c4 == 1 {
		ap = B
		aq = as
		ar = 0
		goto a
	}
	N = bn
	goto q
K:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = cq
	av = cu
	ba = cr
	bb = cs
	E = ct
	goto L
d:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aC
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	bn = 0
	goto f
M:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	F = cB
	goto N
O:
	cD = m.G0
	bc = cD - 16
	m.G0 = bc
	p = bc
	G = 0
	goto P
Q:
	if G != 0 {
		H = o
		bf = G
		goto V
	}
	q = p + 12
	goto R
S:
	be = 1
	m.StepsLeft = b - 1
	cG = Fn9729(m, o, q, 18890516, 18890520, be)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == be {
		az = o
		aA = q
		aB = E
		aC = 0
		goto d
	}
	aw = cG
	goto T
W:
	cK = *(*int32)(unsafe.Add(a, _consts[71]))
	I = p + 12
	J = cK
	goto X
Y:
	m.StepsLeft = b - 1
	cM = Fn9748(m, H, I, 18890516, J)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cN = m.G1
	if cN == bg {
		az = H
		aA = I
		aB = J
		aC = bg
		goto d
	}
	bh = cM
	goto Z
aa:
	bk = -1
	ax = bk
	ay = base.B2i32(K != bk)
	goto ab
ac:
	if ay != 0 {
		cQ = *(*int32)(unsafe.Add(a, _consts[72]))
		L = cQ
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 44
	bm = ax
	goto ag
ae:
	m.StepsLeft = b - 1
	cS = Fn9719(m, K, L, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		az = K
		aA = L
		aB = ay
		aC = 2
		goto d
	}
	bl = cS
	goto af
ah:
	m.G0 = p + 16
	bn = bm
	goto f
r:
	O = B
	goto s
t:
	if O != 0 {
		bM = O
		g = N
		goto E
	}
	bo = 0
	goto u
w:
	aD = -1
	c8 = *(*int32)(unsafe.Add(a, _consts[57]))
	if c8 != 6 {
		ao = aD
		goto c
	}
	if 9999 < uint32(s) {
		ao = aD
		goto c
	}
	aE = aD
	goto x
y:
	P = 0
	da = m.G1
	if da == 2 {
		goto ai
	}
	aG = P
	bq = P
	Q = P
aj:
	di = m.G1
	if di == 2 {
		goto ak
	}
	br = P
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
	S = bq
an:
	dr = m.G1
	bs = 0
	if base.B2i32(dr == bs)|base.B2i32(br == bs) != 0 {
		goto ao
	}
	bu = aG
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = 1
	dE = m.G1
	if dE == bx {
		ap = s
		aq = aE
		ar = bx
		goto a
	}
	aI = bw
	goto z
ai:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = dh
	bq = dg
	Q = df
	goto aj
ar:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bt
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = Q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bw = 0
	goto g
ak:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	br = do
	goto al
am:
	dq = m.G0
	R = dq - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(Q)
	S = R
	goto an
ao:
	bt = 0
	m.StepsLeft = b - 1
	ds = Fn9696(m, S, bt)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto ar
	}
	bu = ds
	goto ap
aq:
	m.G0 = S + 16
	if bu != 0 {
		goto as
	}
	bv = 0
at:
	bw = bv
	goto g
as:
	bv = Q
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	T = s + 1
	goto B
C:
	aJ = 0
	dH = m.G1
	if dH == 2 {
		goto au
	}
	u = C
	aK = D
	by = l
	bz = aJ
	U = aJ
av:
	dR = m.G1
	if dR == 2 {
		goto aw
	}
	V = aJ
ax:
	dY = m.G1
	if dY == 0 {
		goto ay
	}
	v = by
	W = bz
az:
	d0 = m.G1
	if d0 == 0 {
		goto aA
	}
	w = W
aB:
	d1 = m.G1
	bB = 0
	if base.B2i32(d1 == bB)|base.B2i32(V == bB) != 0 {
		goto aC
	}
	aL = u
aD:
	d4 = m.G1
	if d4 == 0 {
		aa = aL
		bG = w
		bH = U
		goto aE
	}
	X = aL
	bD = w
aF:
	d5 = m.G1
	if d5 == 0 {
		goto aG
	}
	Y = bD
	Z = U
aH:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(V == 1) != 0 {
		goto aI
	}
	bF = X
aJ:
	aa = bF
	bG = Y
	bH = Z
aE:
	ea = m.G1
	if ea == 0 {
		goto aK
	}
	aM = bG
	aN = bH
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	ab = aM
aN:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(V == 2) != 0 {
		goto aO
	}
	bJ = ab
aP:
	bK = bJ
aQ:
	eg = m.G1
	if eg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		ap = T
		aq = aI
		ar = 2
		goto a
	}
	ac = bL
	goto D
au:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = dM
	aK = dQ
	by = dN
	bz = dO
	U = dP
	goto av
e:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bL = 0
	goto h
aw:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	V = dX
	goto ax
ay:
	dZ = m.G0
	bA = dZ - 16
	m.G0 = bA
	v = bA
	W = 0
	goto az
aA:
	if W != 0 {
		X = u
		bD = W
		goto aF
	}
	w = v + 12
	goto aB
aC:
	bC = 1
	m.StepsLeft = b - 1
	d2 = Fn9729(m, u, w, 18890516, 18890520, bC)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bC {
		aO = u
		aP = w
		aQ = U
		aR = 0
		goto e
	}
	aL = d2
	goto aD
aG:
	d6 = *(*int32)(unsafe.Add(a, _consts[71]))
	Y = v + 12
	Z = d6
	goto aH
aI:
	m.StepsLeft = b - 1
	d8 = Fn9748(m, X, Y, 18890516, Z)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d9 = m.G1
	if d9 == bE {
		aO = X
		aP = Y
		aQ = Z
		aR = bE
		goto e
	}
	bF = d8
	goto aJ
aK:
	bI = -1
	aM = bI
	aN = base.B2i32(aa != bI)
	goto aL
aM:
	if aN != 0 {
		ec = *(*int32)(unsafe.Add(a, _consts[72]))
		ab = ec
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 44
	bK = aM
	goto aQ
aO:
	m.StepsLeft = b - 1
	ee = Fn9719(m, aa, ab, aK)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aO = aa
		aP = ab
		aQ = aN
		aR = 2
		goto e
	}
	bJ = ee
	goto aP
aR:
	m.G0 = v + 16
	bL = bK
	goto h
F:
	ad = 0
	eu = m.G1
	if eu == 2 {
		goto aS
	}
	d = g
	aS = ad
	bN = ad
	aT = ad
aT:
	eD = m.G1
	if eD == 2 {
		goto aU
	}
	y = ad
aV:
	eK = m.G1
	if eK == 0 {
		goto aW
	}
	c = bN
aX:
	eM = m.G1
	bP = 0
	if base.B2i32(eM == bP)|base.B2i32(y == bP) != 0 {
		goto aY
	}
	h = aS
aZ:
	eP = m.G1
	if eP != 0 {
		goto a0
	}
	af = base.B2i32(h == -1)
a1:
	eQ = m.G1
	if eQ == 0 {
		goto a2
	}
	ag = h
	z = af
a3:
	eR = m.G1
	if eR == 0 {
		goto a4
	}
	ah = ag
a5:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(y == 1) != 0 {
		goto a6
	}
	ai = ah
a7:
	eV = m.G1
	if ai != 0 {
		goto a8
	}
	bU = 1
a9:
	if bU == 0 {
		bW = ai
		aW = z
		goto ba
	}
	bV = ai
bb:
	eW = m.G1
	if eW == 0 {
		goto bc
	}
	aU = bV
	aV = z
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
bf:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(y == 2) != 0 {
		goto bg
	}
bh:
	e2 = m.G1
	if e2 == 0 {
		goto bi
	}
	bW = aU
	aW = aV
ba:
	e3 = m.G1
	if e3 == 0 {
		goto bj
	}
	aX = d
bk:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(y == 3) != 0 {
		goto bl
	}
bm:
	e8 = m.G1
	if e8 == 0 {
		goto bn
	}
i:
	fi = m.G1
	if fi == 1 {
		ap = bM
		aq = g
		ar = 3
		goto a
	}
	goto G
aS:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(ae)))
	eA = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d = ez
	aS = eC
	bN = eA
	aT = eB
	goto aT
b:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = am
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto i
aU:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	y = eJ
	goto aV
aW:
	eL = m.G0
	bO = eL - 48
	m.G0 = bO
	c = bO
	goto aX
aY:
	bQ = 1
	bR = 0
	m.StepsLeft = b - 1
	eN = Fn9687(m, d, bQ, bR)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bQ {
		aj = d
		ak = aS
		al = aT
		am = bR
		goto b
	}
	h = eN
	goto aZ
a0:
	af = aT
	goto a1
a2:
	if af != 0 {
		aU = h
		aV = af
		goto bd
	}
	bS = h&-2 | base.B2i32(2 < d)
	ag = base.B2i32(bS == h)
	z = bS
	goto a3
a4:
	if ag != 0 {
		bV = ag
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	ah = c + 32
	goto a5
a6:
	m.StepsLeft = b - 1
	eT = Fn9687(m, d, 2, ah)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eU = m.G1
	if eU == bT {
		aj = d
		ak = ah
		al = z
		am = bT
		goto b
	}
	ai = eT
	goto a7
a8:
	bU = eV
	goto a9
bc:
	m.G0 = c + 48
	goto i
be:
	eY = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	eZ = Fn9752(m, eY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4013(m, 16818762, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		aj = d
		ak = aU
		al = aV
		am = 2
		goto b
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	e4 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	e5 = Fn9752(m, e4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aX = c + 16
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4013(m, 16818702, aX)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aj = aX
		ak = bW
		al = aW
		am = 3
		goto b
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = l + 32
	m.StepsLeft = b
	return ao
}
func Fn5318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ar, as, at, au, av, s, aw, ax, ay, az, e, c, P, Q, aA int32
	var aB, aC, aD, aE, aF, aG, f, aH, aI, R, aJ, aK, d, g, S, aL int32
	var aM, T, aN, aO, t, aP, U, V, j, W, aQ, k, aR, aS, aT, X int32
	var aU, Y, u, aV, v, aW, aX, aY, aZ, a0, w, a1, a2, a3, a4, x int32
	var D, Z, aa, a5, a6, a7, a8, a9, ba, bb, ab, bc, bd, be, E, F int32
	var bf, ac, bg, bh, ad, bi, bj, bk, bl, bm, bn, bo, y, bp, bq, br int32
	var ae, bs, l, bt, af, z, A, bu, G, bv, bw, bx, by, bz, h, bA int32
	var bB, bC, bD, bE, bF, H, I, J, B, ag, ah, bG, bH, bI, bJ, bK int32
	var bL, bM, ai, bN, bO, K, aj, L, N, bP, ak, bQ, bR, al, bS, bT int32
	var bU, bV, bW, bX, bY, i, bZ, b0, b1, am, b2, an, b3, ao, ap, aq int32
	var b4, b5, O, b6, b7, b8, n, o, p, q, b9, ca, cb, cc, cd, ce int32
	var C, cf, cg, ch int32
	r = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	e = l0
	c = l1
	P = r
	Q = r
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = r
g:
	aH = m.G1
	if aH != 0 {
		goto h
	}
	aI = m.G0
	R = aI - 32
	m.G0 = R
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	aK = *(*int32)(unsafe.Add(a, _consts[74]))
	d = R
	g = aJ
	S = base.B2i32(aK != e)
i:
	aL = m.G1
	if S|aL == 0 {
		goto j
	}
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(f == T) != 0 {
		goto k
	}
	t = g
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	V = t
n:
	j = e
	W = V
o:
	aQ = m.G1
	if aQ != 0 {
		goto p
	}
	k = base.B2i32(c&1 == 0)
q:
	aR = m.G1
	if k|aR != 0 {
		goto r
	}
	u = c >> 1
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	l = u
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	z = j
	A = k
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	an = z
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	ao = an
	ap = l
	aq = A
A:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
	O = ao
C:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = aw
	c = ax
	P = az
	Q = ay
	goto e
a:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = q
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	m.StepsLeft = b
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	f = aG
	goto g
h:
	d = P
	g = Q
	S = r
	goto i
j:
	j = g
	W = g
	goto o
k:
	m.StepsLeft = b - 1
	aN = Fn6083(m, e, g)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		n = e
		o = c
		p = g
		q = 0
		goto a
	}
	t = aN
	goto l
m:
	U = base.B2i32(t&-3 == 0)
	if t&-3 == 0 {
		ao = e
		ap = c
		aq = U
		goto A
	}
	V = U
	goto n
p:
	k = W
	goto q
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	Y = c
H:
	u = Y
	goto s
G:
	m.StepsLeft = b - 1
	aT = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aU = m.G1
	if aU == X {
		n = j
		o = c
		p = k
		q = X
		goto a
	}
	Y = aT
	goto H
t:
	v = 0
	aW = m.G1
	if aW == 2 {
		goto I
	}
	x = v
	D = u
	Z = v
	aa = v
J:
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	ab = v
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	E = Z
	F = aa
N:
	bf = m.G1
	ac = 0
	if base.B2i32(bf == ac)|base.B2i32(ab == ac) != 0 {
		goto O
	}
	ad = x
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bs = m.G1
	if bs == 1 {
		n = j
		o = u
		p = k
		q = 2
		goto a
	}
	l = ae
	goto u
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = a1
	D = a2
	Z = a4
	aa = a3
	goto J
R:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = E
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ae = 0
	goto b
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = bb
	goto L
M:
	bd = *(*int32)(unsafe.Add(a, _consts[22]))
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	E = be
	F = bd
	goto N
O:
	m.StepsLeft = b - 1
	bg = Fn7527(m, E, x, D, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto R
	}
	ad = bg
	goto P
Q:
	ae = ad
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	af = d + 12
	z = af
	A = af
	goto w
x:
	G = 0
	bv = m.G1
	if bv == 2 {
		goto S
	}
	H = 3032
	I = z
	J = 3033
	B = A
	ag = G
	ah = G
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	ai = G
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	L = ag
	N = ah
X:
	bP = m.G1
	ak = 0
	if base.B2i32(bP == ak)|base.B2i32(ai == ak) != 0 {
		goto Y
	}
	al = B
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
		n = z
		o = l
		p = A
		q = 3
		goto a
	}
	an = am
	goto y
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = bA
	I = bB
	J = bC
	B = bD
	ag = bF
	ah = bE
	goto T
ab:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	am = 0
	goto c
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ai = bM
	goto V
W:
	bO = m.G0
	K = bO - 16
	m.G0 = K
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aj
	L = aj
	N = K
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn4149(m, L, H, I, J, B)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ab
	}
	al = bQ
	goto Z
aa:
	m.G0 = N + 16
	am = al
	goto c
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return l
B:
	b5 = *(*int32)(unsafe.Add(a, _consts[59]))
	O = b5
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16986376, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = O
		o = ap
		p = aq
		q = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, i, t, u, v, e, j, P, Q, k, l, aG, aH, aI, aJ, aK int32
	var aL, aM, n, aN, R, S, T, g, aO, aP, o, p, aQ, U, V, w int32
	var aR, aS, aT, aU, aV, x, aW, aX, y, W, aY, aZ, a0, a1, a2, a3 int32
	var a4, z, a5, a6, X, f, Y, a7, a8, a9, Z, ba, bb, bc, bd, aa int32
	var be, bf, ab, bg, bh, bi, bj, bk, bl, A, bm, bn, bo, ac, bp, q int32
	var bq, ad, br, bs, ae, r, B, s, bt, bu, af, bv, C, bw, D, ag int32
	var E, ah, bx, ai, F, aj, ak, al, G, H, am, an, by, bz, bA, ao int32
	var bB, I, J, K, L, N, bC, bD, bE, bF, bG, bH, d, bI, bJ, bK int32
	var bL, ap, aq, O int64
	h = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	i = l0
	t = l1
	u = l2
	v = l3
	e = l4
	j = l5
	P = h
	Q = h
	k = h
	l = h
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	n = h
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	T = P
	g = Q
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	o = j
	p = T
k:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(n == U) != 0 {
		goto l
	}
	q = k
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	r = o
	B = p
	s = l
o:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	C = B
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aj = r
	ak = q
	al = s
s:
	G = aj
	H = C
	am = ak
	an = al
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ao = G
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 40
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aw
	t = aF
	u = ax
	v = ay
	e = az
	j = aA
	P = aB
	Q = aC
	k = aD
	l = aE
	goto e
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 40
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
	n = aM
	goto g
h:
	R = m.G0
	S = R - 16
	m.G0 = S
	T = R
	g = S
	goto i
j:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
		aP = *(*int32)(unsafe.Add(a, _consts[75]))
		o = 0
		p = aP
		goto k
	}
	G = j
	H = 0
	am = k
	an = l
	goto t
l:
	V = 4
	w = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	y = p
	W = w
	ap = 0
y:
	aY = m.G1
	if aY == 2 {
		goto z
	}
	z = w
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	f = W
	Y = w
	O = ap
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
E:
	a9 = m.G1
	Z = 0
	if base.B2i32(a9 == Z)|base.B2i32(z == Z) != 0 {
		goto F
	}
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
K:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(z == 1) != 0 {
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
b:
	bp = m.G1
	if bp == 1 {
		I = o
		J = p
		K = k
		L = l
		N = 0
		goto a
	}
	q = ac
	goto m
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = *(*int64)(unsafe.Add(a, uint32(x)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aW
	W = aX
	ap = bL
	goto y
c:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = O
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ac = 0
	goto b
z:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	z = a4
	goto A
B:
	a6 = m.G0
	X = a6 - 16
	m.G0 = X
	aq = base.I64_extend_i32_u(V) * base.I64_extend_i32_u(e)
	f = X
	Y = base.B2i32(int64(uint64(aq)>>32) == 0)
	O = aq
	goto C
D:
	if Y != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	a8 = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto E
F:
	m.StepsLeft = b - 1
	Fn4451(m, y, 16784172, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ab = 0
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = f + 16
	ac = base.I32_wrap_i64(O)
	goto b
L:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		ab = aa
		goto c
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	br = base.B2i32(ad&16 == 0)
	if ad&16 == 0 {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ae = bs
P:
	r = ae + 44
	B = br
	s = e
	goto o
O:
	ae = o
	goto P
p:
	m.StepsLeft = b - 1
	bu = Fn5418(m, r, q)
	a = m.M
	b = m.StepsLeft
	af = 1
	bv = m.G1
	if bv == af {
		I = r
		J = B
		K = q
		L = s
		N = af
		goto a
	}
	C = bu
	goto q
r:
	D = C
	ag = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E + ah
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	ai = D + ah
	F = ag - 1
	if F != 0 {
		D = ai
		ag = F
		goto Q
	}
	aj = ai
	ak = E
	al = F
	goto s
u:
	m.StepsLeft = b - 1
	bz = Fn5414(m, i, t, u, v, e, H)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		I = G
		J = H
		K = am
		L = an
		N = 2
		goto a
	}
	ao = bz
	goto v
w:
	m.G0 = g + 16
	m.StepsLeft = b
	return ao
}
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, f, ab, ac, ad, ae, af, g, h, c, w int32
	var x, ag, ah, ai, aj, ak, al, am, y, an, ao, z, A, B, C, d int32
	var ap, aq, ar, as, at, au, av, n, D, E, F, G, H, I, o, p int32
	var J, q, r, i, K, L, N, aw, j, l, ax, ay, O, P, s, Q int32
	var R, t, u, v, az, S, aA, aB, T, U, V, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, k, aK, aL, aM int32
	e = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	g = l0
	h = l1
	c = l3
	w = e
	x = e
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	y = e
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	q = h
	r = c
	i = w
	K = x
	L = e
	N = e
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	t = q
	u = r
	v = K
i:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(y == S) != 0 {
		goto j
	}
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	T = t
	U = u
	V = v
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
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
	h = ac
	c = ad
	w = af
	x = ae
	goto c
p:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = b
	return
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	y = am
	goto e
f:
	ao = m.G0
	z = ao - 16
	m.G0 = z
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	if c <= 0 {
		goto q
	}
	A = c & 7
	if 8 <= uint32(c) {
		goto r
	}
	E = h
s:
	F = E
	G = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(F+16)))
	I = G - 1
	if I != 0 {
		F = H
		G = I
		goto t
	}
	o = H
	p = c
a:
	J = l2 & 2147483647
	q = o
	r = p
	i = z
	K = J
	L = l2 - 1
	N = J - 4
	goto g
q:
	o = h
	p = 0
	goto a
r:
	B = h
	C = c & 2147483640
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 16
	ap = *(*int32)(unsafe.Add(a, uint32(B+d)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+d)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+d)))
	at = *(*int32)(unsafe.Add(a, uint32(as+d)))
	au = *(*int32)(unsafe.Add(a, uint32(at+d)))
	av = *(*int32)(unsafe.Add(a, uint32(au+d)))
	n = *(*int32)(unsafe.Add(a, uint32(av+d)))
	D = C - 8
	if D != 0 {
		B = n
		C = D
		goto u
	}
	if A == 0 {
		o = n
		p = c
		goto a
	}
	E = n
	goto s
h:
	j = q
	l = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if l2 < 0 {
		goto w
	}
	O = L
x:
	P = *(*int32)(unsafe.Add(a, uint32(ax+O<<2)))
	if P != -1 {
		T = j
		U = l
		V = P
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Q = 0
	R = base.B2i32(s == Q)
	if R == Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	t = s
	u = l
	v = R
	goto i
w:
	ay = *(*int32)(unsafe.Add(a, uint32(j+92)))
	O = N + ay
	goto x
y:
	j = s
	l = l + 1
	goto v
j:
	m.StepsLeft = b - 1
	Fn4013(m, 16786211, i)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto p
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	aD = *(*int32)(unsafe.Add(a, uint32(T+80)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD - V
	m.G0 = i + 16
	goto o
}
func Fn5571(m *base.Module, l0 int32, l1 int32) {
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
	aj = Fn7565(m, r, s, u)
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
	Fn4734(m, i, 3128, l)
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
func Fn5574(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, q, e, C int32
	var D, E, F, ai, aj, ak, al, am, an, ao, i, ap, aq, j, r, G int32
	var s, H, t, I, ar, J, K, L, N, as, O, at, P, f, h, Q int32
	var u, k, v, l, au, n, av, R, aw, ax, S, ay, az, aA, T, o int32
	var U, aB, p, aC, aD, V, aE, W, aF, aG, aH, w, x, aI, aJ, aK int32
	var aL, y, z, A, B, aM, aN, aO, aP, aQ, aR, g, aS, aT, aU int32
	_ = aJ
	c = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	q = l0
	e = l1
	C = c
	D = c
	E = c
	F = c
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	i = c
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	f = q
	h = e
	Q = c
	u = C
	k = D
	v = E
	l = F
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	n = k
i:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(i == R) != 0 {
		goto j
	}
	S = h
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	T = S
m:
	o = T
	U = n
n:
	aB = m.G1
	if aB != 0 {
		goto o
	}
	p = l + 12
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	W = o
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	w = f
	x = W
t:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = ac
	e = ad
	C = ah
	D = ae
	E = af
	F = ag
	goto c
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 24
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
	i = ao
	goto e
f:
	aq = m.G0
	j = aq - 16
	m.G0 = j
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = r & 8192
	if r&16384 != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if G != 0 {
		goto z
	}
	I = 0 - t
A:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	ar = *(*int32)(unsafe.Add(a, uint32(e+16)))
	J = t
	K = ar
B:
	L = 12
	N = q + L
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(O+L)))
	P = at & 3
	f = N
	h = O
	Q = base.B2i32(P == 0)
	u = K
	k = P
	v = J
	l = j
	goto g
y:
	s = int32(uint32(r)>>15) & 511
	if G != 0 {
		goto C
	}
	H = 0 - s
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	J = s
	K = e + 12
	goto B
C:
	H = s
	goto D
z:
	I = t
	goto A
h:
	if Q != 0 {
		o = h
		U = k
		goto n
	}
	n = 4 - k
	goto i
j:
	m.StepsLeft = b - 1
	aw = Fn7565(m, h, 17970007, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = f
		z = h
		A = n
		B = 0
		goto a
	}
	S = aw
	goto k
l:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	T = aA
	goto m
o:
	p = U
	goto p
q:
	m.StepsLeft = b - 1
	aD = Fn7565(m, o, p, 4)
	a = m.M
	b = m.StepsLeft
	V = 1
	aE = m.G1
	if aE == V {
		y = f
		z = o
		A = p
		B = V
		goto a
	}
	W = aD
	goto r
s:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	x = v << 2
	goto t
u:
	m.StepsLeft = b - 1
	aJ = Fn7565(m, w, u, x)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		y = w
		z = x
		A = p
		B = 2
		goto a
	}
	goto v
w:
	m.G0 = l + 16
	goto x
}
func Fn5796(m *base.Module, l0 int32, l1 int32) {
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
	Fn5790(m, d, f)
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
	aE = Fn7565(m, c, u, d)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[76]))
	C = a2
	D = w + 12
	E = w
	goto P
Q:
	Y = 1
	m.StepsLeft = b - 1
	a4 = Fn8712(m, A, C, Y, D)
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
	bi = Fn7528(m, c, 0)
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
	bm = *(*int32)(unsafe.Add(a, _consts[75]))
	J = bm
	goto C
D:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16833526, 0)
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
func Fn5799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, aS, f, d, ac int32
	var I, ad, J, aT, aU, aV, aW, aX, aY, aZ, i, a0, a1, ae, j, n int32
	var a2, af, a3, a4, g, a5, K, a6, a7, o, a8, ag, a9, w, ba, bb int32
	var bc, bd, be, x, bf, bg, bh, bi, c, ah, ai, L, bj, bk, bl, bm int32
	var bn, bo, bp, N, bq, br, aj, ak, y, O, bs, al, P, bt, am, bu int32
	var bv, Q, bw, an, bx, by, bz, bA, ao, z, R, S, bB, bC, ap, bD int32
	var T, bE, bF, aq, ar, as, at, bG, bH, bI, bJ, bK, bL, A, bM, bN int32
	var bO, au, av, bP, aw, p, bQ, bR, bS, e, B, bT, ax, bU, bV, ay int32
	var bW, az, C, D, bX, aA, aB, E, bY, U, bZ, b0, b1, b2, b3, F int32
	var b4, b5, b6, b7, V, W, aC, aD, b8, b9, ca, cb, cc, cd, ce, aE int32
	var cf, cg, G, ch, X, Y, Z, ci, aF, aG, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, H, cs, ct, cu, cv, cw, cx, cy, aa, cz, aH, ab, cA int32
	var q, r, s, t, u, v, cB, cC, cD, cE, cF, cG, k, cH, cI, cJ int32
	_, _ = cj, cx
	l = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	f = l0
	d = l1
	ac = l
	I = l
	ad = l
	J = l
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	i = l
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	j = ac
	n = ad
l:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(i == af) != 0 {
		goto m
	}
	g = J
n:
	a5 = m.G1
	if a5 != 0 {
		goto o
	}
	K = base.B2i32(g == 2)
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	o = K
r:
	a8 = m.G1
	if o != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	p = o
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	e = f
	B = j
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	ay = B
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	C = d
	D = ay
B:
	bX = m.G1
	if bX == 0 {
		goto C
	}
	E = D
D:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	aa = E
b:
	cz = m.G1
	if cz != 0 {
		goto I
	}
	aH = g
J:
	ab = aH
c:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aN
	d = aS
	ac = aO
	I = aP
	ad = aQ
	J = aR
	goto h
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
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
	i = aZ
	goto j
k:
	a1 = m.G0
	ae = a1 - 16
	m.G0 = ae
	j = 2
	n = ae
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn5794(m, f, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		q = f
		r = d
		s = j
		t = I
		u = J
		v = 0
		goto a
	}
	g = a3
	goto n
o:
	K = I
	goto p
q:
	if K != 0 {
		ab = j
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	o = a7 & 3145728
	goto r
s:
	ag = a8
	goto t
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 1) != 0 {
		goto L
	}
	aw = o
M:
	p = aw
	goto v
L:
	w = 0
	ba = m.G1
	if ba == 2 {
		goto N
	}
	c = f
	ah = w
	ai = w
	L = w
O:
	bj = m.G1
	if bj == 2 {
		goto P
	}
	N = w
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	y = ah
	O = ai
S:
	bs = m.G1
	if y != 0 {
		goto T
	}
	al = 1
U:
	P = 0
	bt = m.G1
	if base.B2i32(bt == P)|base.B2i32(N == P) != 0 {
		goto V
	}
	am = P
W:
	if am != 0 {
		goto X
	}
	Q = O
Y:
	bw = m.G1
	if bw == 0 {
		goto Z
	}
	z = y
	R = Q
	S = L
aa:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(N == 1) != 0 {
		goto ab
	}
	T = z
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bP = m.G1
	if bP == av {
		q = f
		r = d
		s = j
		t = o
		u = g
		v = av
		goto a
	}
	aw = au
	goto M
N:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bf
	ah = bi
	ai = bg
	L = bh
	goto O
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = at
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = as
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	au = 0
	goto d
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	N = bp
	goto Q
R:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = 127
	ak = int32(uint32(br)>>22) & aj
	y = base.B2i32(ak != aj)
	O = ak
	goto S
T:
	al = bs
	goto U
V:
	am = al
	goto W
X:
	m.StepsLeft = b - 1
	bu = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aq = y
		ar = O
		as = L
		at = 0
		goto e
	}
	Q = bu
	goto Y
Z:
	an = c + 16
	m.StepsLeft = b - 1
	bx = Fn3575(m, Q)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz&32 != 0 {
		goto ae
	}
	ao = an
af:
	z = ao
	R = bx
	S = by
	goto aa
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bA
	goto af
ab:
	m.StepsLeft = b - 1
	bC = Fn7540(m, z, S, R)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bD = m.G1
	if bD == ap {
		aq = z
		ar = R
		as = S
		at = ap
		goto e
	}
	T = bC
	goto ac
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF&-3145729 | T
	au = T
	goto d
w:
	if p == 1048576 {
		ab = j
		goto c
	}
	bR = 73
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bS
	B = n + 15
	goto x
y:
	ax = 1
	m.StepsLeft = b - 1
	bU = Fn7565(m, e, B, ax)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ax {
		q = e
		r = d
		s = B
		t = p
		u = g
		v = 2
		goto a
	}
	ay = bU
	goto z
A:
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	C = az
	D = base.B2i32(az == 0)
	goto B
C:
	if D != 0 {
		aa = D
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aB = base.B2i32(aA < 1024)
	if aA < 1024 {
		aa = aB
		goto b
	}
	E = aB
	goto D
E:
	U = 0
	bZ = m.G1
	if bZ == 2 {
		goto ag
	}
	V = C
	W = e
	aC = U
	aD = U
ah:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	aE = U
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
	X = W
	Y = aC
	Z = aD
al:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(aE == aF) != 0 {
		goto am
	}
an:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		q = e
		r = C
		s = E
		t = p
		u = g
		v = 3
		goto a
	}
	goto F
ag:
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
	V = b4
	W = b5
	aC = b7
	aD = b6
	goto ah
ap:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(H))) = V
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	goto f
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aE = ce
	goto aj
ak:
	cg = m.G0
	G = cg - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = W
	ch = *(*int32)(unsafe.Add(a, _consts[76]))
	X = ch
	Y = G + 12
	Z = G
	goto al
am:
	aG = 1
	m.StepsLeft = b - 1
	cj = Fn8712(m, V, X, aG, Y)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aG {
		goto ap
	}
	goto an
ao:
	m.G0 = Z + 16
	goto f
G:
	m.StepsLeft = b - 1
	cx = Fn7528(m, e, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = e
		r = C
		s = E
		t = p
		u = g
		v = 4
		goto a
	}
	goto H
I:
	aH = aa
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
}
func Fn5916(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = Fn5917(m, g, c)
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
	aG = Fn3322(m, e, c)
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
	u = 3284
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
	a3 = Fn4500(m, v)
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
	a6 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	H = a6
	goto R
S:
	m.StepsLeft = b - 1
	a8 = Fn8127(m, u, C, G, D, 0, H)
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
	bn = Fn8625(m, c, 42, ad, w)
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
	br = Fn8625(m, f, 45, ae, d)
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
func Fn5985(m *base.Module, l0 int32) int32 {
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
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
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
	ba = Fn8618(m, g, H, ae)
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
	bt = *(*int32)(unsafe.Add(a, _consts[36]))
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
	bM = Fn8618(m, i, L, ao)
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
	cm = Fn8637(m, x, P, Q, R, 10, at)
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
	Fn3479(m, T, U, 16836454)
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
func Fn6021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, be, bf, bg, bh, bi, o, bj, bk, bl, bm, e, c, aa, aP, bn int32
	var bo, bp, bq, br, bs, bt, i, bu, bv, aQ, p, d, bw, q, bx, ab int32
	var j, by, ac, aR, bz, bA, ad, aS, bB, bC, ae, aT, bD, bE, aU, r int32
	var af, ag, aV, bF, bG, f, h, bH, bI, bJ, ah, ai, bK, aW, aX, bL int32
	var bM, bN, bO, bP, s, bQ, bR, bS, bT, t, u, v, aY, bU, bV, bW int32
	var bX, bY, bZ, b0, w, b1, b2, aj, k, b3, aZ, b4, b5, ak, b6, b7 int32
	var b8, x, y, b9, ca, a0, cb, al, cc, cd, ce, am, an, ao, cf, cg int32
	var ch, ci, cj, ck, z, cl, cm, cn, co, cp, ap, cq, aq, cr, cs, ct int32
	var cu, cv, A, cw, cx, cy, cz, B, ar, as, at, cA, cB, cC, cD, cE int32
	var cF, cG, cH, a1, a2, cI, cJ, a3, cK, cL, cM, cN, cO, cP, cQ, C int32
	var cR, cS, cT, a4, a5, cU, au, cV, g, av, cW, cX, aw, D, ax, cY int32
	var a6, cZ, c0, c1, c2, c3, E, c4, c5, c6, c7, F, G, H, a7, c8 int32
	var c9, da, db, dc, dd, de, I, df, dg, ay, l, dh, a8, di, dj, az int32
	var dk, dl, dm, J, K, dn, do, a9, dp, aA, dq, dr, ds, aB, aC, aD int32
	var dt, du, dv, dw, dx, dy, L, dz, dA, dB, dC, dD, aE, aF, aG, dE int32
	var aH, dF, ba, dG, dH, dI, dJ, dK, N, dL, dM, dN, dO, O, P, Q int32
	var bb, dP, dQ, dR, dS, dT, dU, dV, R, dW, dX, aI, n, dY, bc, dZ int32
	var d0, aJ, d1, d2, d3, S, T, d4, d5, bd, d6, aK, d7, d8, d9, aL int32
	var aM, aN, ea, eb, ec, ed, ee, ef, U, eg, eh, ei, ej, ek, V, W int32
	var X, Y, el, em, en, eo, ep, eq, Z, er, es, et int32
	aO = 0
	be = m.G1
	if be == 2 {
		goto j
	}
	e = l0
	c = l1
	aa = l2
	aP = aO
k:
	bn = m.G1
	if bn == 2 {
		goto l
	}
	i = aO
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	p = aa
	d = aP
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
	ai = p
q:
	bK = m.G1
	aW = 0
	if base.B2i32(bK == aW)|base.B2i32(i == aW) != 0 {
		goto r
	}
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ap = ai
u:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	au = c
w:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	g = au
	av = ap
f:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	D = e
	ax = av
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	aE = D
	aF = g
	aG = ax
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	aH = aE
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = bj
	c = bm
	aa = bk
	aP = bl
	goto k
b:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = Y
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = d
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	i = bt
	goto m
n:
	bv = m.G0
	aQ = bv - 48
	m.G0 = aQ
	p = base.B2i32(aa == 0)
	d = aQ
	goto o
p:
	if p != 0 {
		ap = p
		goto u
	}
	q = 0
	bx = m.G0
	ab = bx - 16
	if 174 < uint32(c) {
		goto J
	}
	j = c
K:
	if j == 0 {
		f = q
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(by) <= uint32(j) {
		f = q
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	aR = ac + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bz&1 == 0 {
		goto L
	}
	ad = aR
M:
	aS = int32(uint32(j) >> 9)
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bB) <= uint32(aS) {
		r = q
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bC+aS<<2)))
	if ae == 0 {
		r = q
		goto g
	}
	aT = ae + 20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bD&1 != 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bE
O:
	r = aU + j&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ab + 12
	af = 0
	if r == af {
		f = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ag == 0 {
		f = af
		goto a
	}
	aV = ag + 16
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if bF&32 == 0 {
		f = aV
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	f = bG
a:
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 4294967269 < uint32(h&-33-91) {
		g = c
		av = h
		goto f
	}
	if 4294967286 <= uint32(h-58) {
		g = c
		av = h
		goto f
	}
	if h == 0 {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bH != 64 {
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bI == 0 {
		aE = e
		aF = c
		aG = h
		goto D
	}
h:
	if c&1 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bJ = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	ah = bJ
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = ah
	goto q
J:
	j = int32(uint32(c) >> 4)
	goto K
L:
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	ad = bA
	goto M
N:
	aU = aT
	goto O
P:
	ah = c<<8 | 14
	goto Q
r:
	aX = 0
	bL = m.G1
	if bL == 2 {
		goto R
	}
	t = c
	u = 16997739
	v = d
	aY = aX
S:
	bU = m.G1
	if bU == 2 {
		goto T
	}
	w = aX
U:
	b1 = m.G1
	if b1 == 0 {
		goto V
	}
	k = aY
W:
	b3 = m.G1
	aZ = 0
	if base.B2i32(b3 == aZ)|base.B2i32(w == aZ) != 0 {
		goto X
	}
	ak = u
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
	x = t
	y = ak
aa:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(w == 1) != 0 {
		goto ab
	}
	al = x
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(w == 2) != 0 {
		goto ad
	}
ae:
	ce = m.G1
	if ce == 0 {
		goto af
	}
ag:
	co = m.G1
	if co == 1 {
		V = e
		W = c
		X = ai
		Y = 0
		goto b
	}
	goto s
R:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bQ
	u = bT
	v = bR
	aY = bS
	goto S
c:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ao
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	goto ag
T:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	w = b0
	goto U
V:
	b2 = m.G0
	aj = b2 - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = v
	k = aj
	goto W
X:
	m.StepsLeft = b - 1
	b4 = Fn7448(m, u, v)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		am = t
		an = u
		ao = 0
		goto c
	}
	ak = b4
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	m.StepsLeft = b - 1
	b7 = Fn4010(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b7
	b8 = *(*int32)(unsafe.Add(a, _consts[79]))
	x = k + 8
	y = b8
	goto aa
ab:
	m.StepsLeft = b - 1
	ca = Fn6087(m, 2, x, y)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cb = m.G1
	if cb == a0 {
		am = x
		an = y
		ao = a0
		goto c
	}
	al = ca
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4122(m, al)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		am = al
		an = y
		ao = 2
		goto c
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aq = 0
	cr = m.G1
	if cr == 2 {
		goto ah
	}
	B = e
	ar = c
	as = aq
	at = aq
ai:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto aj
	}
	a1 = aq
ak:
	if base.B2i32(cA == 0)|base.B2i32(a1 == 0) != 0 {
		goto al
	}
	a3 = B
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = 1
	cU = m.G1
	if cU == a5 {
		V = e
		W = c
		X = ap
		Y = a5
		goto b
	}
	au = a4
	goto w
ah:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = cw
	ar = cx
	as = cy
	at = cz
	goto ai
ao:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	a4 = 0
	goto i
aj:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a1 = cH
	goto ak
al:
	a2 = 1
	m.StepsLeft = b - 1
	cI = Fn8649(m, B, ar, as, at, a2)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a2 {
		goto ao
	}
	a3 = cI
	goto am
an:
	a4 = a3
	goto i
x:
	m.G0 = d + 48
	m.StepsLeft = b
	return au
y:
	if g&1 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cX = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	aw = cX
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	D = d + 32
	ax = aw
	goto z
ap:
	aw = g<<8 | 14
	goto aq
A:
	a6 = 0
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	F = g
	G = 16994879
	H = D
	a7 = a6
as:
	c8 = m.G1
	if c8 == 2 {
		goto at
	}
	I = a6
au:
	df = m.G1
	if df == 0 {
		goto av
	}
	l = a7
aw:
	dh = m.G1
	a8 = 0
	if base.B2i32(dh == a8)|base.B2i32(I == a8) != 0 {
		goto ax
	}
	az = G
ay:
	dk = m.G1
	if dk == 0 {
		goto az
	}
	J = F
	K = az
aA:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
	aA = J
aC:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(I == 2) != 0 {
		goto aD
	}
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 1 {
		V = D
		W = g
		X = ax
		Y = 2
		goto b
	}
	goto B
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = c4
	G = c7
	H = c5
	a7 = c6
	goto as
d:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aD
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	goto aG
at:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	I = de
	goto au
av:
	dg = m.G0
	ay = dg - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = H
	l = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	di = Fn7448(m, G, H)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aB = F
		aC = G
		aD = 0
		goto d
	}
	az = di
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	m.StepsLeft = b - 1
	dl = Fn4010(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, _consts[79]))
	J = l + 8
	K = dm
	goto aA
aB:
	m.StepsLeft = b - 1
	do = Fn6087(m, 2, J, K)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dp = m.G1
	if dp == a9 {
		aB = J
		aC = K
		aD = a9
		goto d
	}
	aA = do
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4122(m, aA)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aB = aA
		aC = K
		aD = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	aH = d + 16
	goto F
G:
	ba = 0
	dG = m.G1
	if dG == 2 {
		goto aH
	}
	O = aF
	P = 16994787
	Q = aH
	bb = ba
aI:
	dP = m.G1
	if dP == 2 {
		goto aJ
	}
	R = ba
aK:
	dW = m.G1
	if dW == 0 {
		goto aL
	}
	n = bb
aM:
	dY = m.G1
	bc = 0
	if base.B2i32(dY == bc)|base.B2i32(R == bc) != 0 {
		goto aN
	}
	aJ = P
aO:
	d1 = m.G1
	if d1 == 0 {
		goto aP
	}
	S = O
	T = aJ
aQ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(R == 1) != 0 {
		goto aR
	}
	aK = S
aS:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(R == 2) != 0 {
		goto aT
	}
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
aW:
	ej = m.G1
	if ej == 1 {
		V = aH
		W = aF
		X = aG
		Y = 3
		goto b
	}
	goto H
aH:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(N)))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dL
	P = dO
	Q = dM
	bb = dN
	goto aI
e:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aN
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto aW
aJ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	R = dV
	goto aK
aL:
	dX = m.G0
	aI = dX - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = Q
	n = aI
	goto aM
aN:
	m.StepsLeft = b - 1
	dZ = Fn7448(m, P, Q)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aL = O
		aM = P
		aN = 0
		goto e
	}
	aJ = dZ
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	m.StepsLeft = b - 1
	d2 = Fn4010(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d2
	d3 = *(*int32)(unsafe.Add(a, _consts[79]))
	S = n + 8
	T = d3
	goto aQ
aR:
	m.StepsLeft = b - 1
	d5 = Fn6087(m, 2, S, T)
	a = m.M
	b = m.StepsLeft
	bd = 1
	d6 = m.G1
	if d6 == bd {
		aL = S
		aM = T
		aN = bd
		goto e
	}
	aK = d5
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4122(m, aK)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aL = aK
		aM = T
		aN = 2
		goto e
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6060(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ad
	aX = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	ae = Fn8587(m, aX)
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
	bg = Fn4745(m, g, s)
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
	bm = Fn4745(m, j, N)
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
	bC = Fn3477(m, c, t, Q, u)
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
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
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
		k = 18725124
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
	ax = 18726620
af:
	k = ax
	goto b
ad:
	k = 18725120
	goto b
ac:
	k = 18725116
	goto b
ae:
	ax = 18725052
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
	Fn3993(m, w, 16997045, e)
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
	Fn8601(m, l, aC, aC)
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
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, c, d, I int32
	var aa, J, K, aP, aQ, aR, aS, aT, aU, aV, g, aW, aX, w, ab, aY int32
	var ac, L, aZ, a0, a1, a2, a3, ad, N, ae, a4, a5, x, h, i, a6 int32
	var a7, O, a8, a9, ba, bb, bc, af, bd, be, j, ag, bf, bg, bh, bi int32
	var bj, bk, bl, P, bm, ah, y, ai, bn, z, bo, aj, bp, bq, Q, br int32
	var l, ak, bs, bt, R, bu, bv, al, bw, am, bx, an, ao, ap, by, bz int32
	var bA, bB, bC, bD, aq, bE, bF, bG, S, ar, bH, as, bI, at, n, bJ int32
	var bK, e, bL, bM, bN, o, bO, A, bP, bQ, bR, B, bS, bT, bU, bV int32
	var bW, C, bX, bY, bZ, b0, T, au, av, aw, b1, b2, b3, b4, b5, b6 int32
	var b7, U, b8, b9, V, ca, D, ax, W, E, cb, ay, cc, cd, F, ce int32
	var cf, az, aA, cg, ch, aB, ci, cj, aC, aD, ck, cl, cm, cn, co, cp int32
	var G, cq, cr, cs, ct, cu, X, Y, H, cv, Z, cw, cx, p, q, r int32
	var s, t, u, cy, cz, cA, cB, cC, cD, k, cE, cF, cG int32
	_ = ch
	v = 0
	aE = m.G1
	if aE == 2 {
		goto j
	}
	c = l0
	d = l1
	I = l2
	aa = v
	J = v
	K = v
k:
	aP = m.G1
	if aP == 2 {
		goto l
	}
	g = v
m:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto n
	}
	w = base.B2i32(0 < c)
o:
	if w != 0 {
		goto p
	}
	ab = 1
q:
	if ab != 0 {
		goto r
	}
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	x = w
	h = J
	i = K
u:
	a6 = m.G1
	if i&base.B2i32(a6 == 0) != 0 {
		n = x
		goto c
	}
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	as = x
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	n = as
c:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	e = n
z:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	o = c
B:
	bO = m.G1
	if bO != 0 {
		goto C
	}
	A = base.B2i32(e == 0)
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
F:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
d:
	cu = m.G1
	if cu == 0 {
		goto H
	}
	X = o
	Y = A
	H = e
e:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aJ
	d = aO
	I = aK
	aa = aL
	J = aM
	K = aN
	goto k
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = u
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = b
	return 0
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto m
n:
	w = aa
	goto o
p:
	ab = aW
	goto q
r:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(g == ac) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	goto s
L:
	L = 1
	m.StepsLeft = b - 1
	Fn8601(m, c, L, L)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == L {
		p = c
		q = d
		r = w
		s = J
		t = K
		u = 0
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(c<<2+d-4)))
	a3 = m.G0
	ad = 16
	N = a3 - ad
	m.G0 = N
	ae = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	a4 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	a5 = Fn8587(m, a4)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ad
	x = c
	h = a2
	i = base.B2i32(a5 == 0)
	goto u
v:
	O = 0
	a8 = m.G1
	if a8 == 2 {
		goto O
	}
	j = h
	ag = O
P:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	P = O
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	y = ag
	ai = O
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	z = y
V:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(P == aj) != 0 {
		goto W
	}
	Q = j
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	l = Q
	ak = z
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	R = ak
ab:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(P == 1) != 0 {
		goto ac
	}
	am = l
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bH = m.G1
	if bH == ar {
		p = c
		q = d
		r = x
		s = h
		t = i
		u = ar
		goto a
	}
	as = S
	goto w
O:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	be = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j = bd
	ag = be
	goto P
f:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ap
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	S = 0
	goto b
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	P = bl
	goto R
S:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	y = ah
	ai = ah & 32768
	goto T
U:
	if ai != 0 {
		l = j
		ak = y
		goto Z
	}
	z = int32(uint32(y)>>16) & 15
	goto V
W:
	m.StepsLeft = b - 1
	bp = Fn4745(m, j, z)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		an = j
		ao = z
		ap = 0
		goto f
	}
	Q = bp
	goto X
Y:
	S = Q
	goto b
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l+28)))
	R = bt
	goto ab
ac:
	m.StepsLeft = b - 1
	bv = Fn4745(m, l, R)
	a = m.M
	b = m.StepsLeft
	al = 1
	bw = m.G1
	if bw == al {
		an = l
		ao = R
		ap = al
		goto f
	}
	am = bv
	goto ad
ae:
	S = am
	goto b
x:
	at = c - 1
	if at != 0 {
		n = at
		goto c
	}
	X = c
	Y = d
	H = 0
	goto e
y:
	if n != 1 {
		X = c
		Y = d
		H = n
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bK
	goto z
A:
	m.StepsLeft = b - 1
	bM = Fn6125(m, c, d, I)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = c
		q = d
		r = e
		s = h
		t = i
		u = 2
		goto a
	}
	o = bM
	goto B
C:
	A = d
	goto D
E:
	if A != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bQ&8 == 0 {
		goto d
	}
g:
	goto F
G:
	B = 0
	bS = m.G1
	if bS == 2 {
		goto af
	}
	T = o
	au = B
	av = B
	aw = B
ag:
	b1 = m.G1
	if b1 == 2 {
		goto ah
	}
	U = B
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	D = T
	ax = au
	W = av
	E = aw
ak:
	cb = m.G1
	ay = 0
	if base.B2i32(cb == ay)|base.B2i32(U == ay) != 0 {
		goto al
	}
	F = D
am:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto an
	}
	az = base.B2i32(F == 2)
ao:
	if az != 0 {
		goto ap
	}
	aA = 1
aq:
	if aA != 0 {
		goto ar
	}
as:
	cj = m.G1
	if cj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ct = m.G1
	if ct == 1 {
		p = o
		q = A
		r = e
		s = h
		t = i
		u = 3
		goto a
	}
	goto d
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = bX
	au = b0
	av = bY
	aw = bZ
	goto ag
i:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aD
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	goto h
ah:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	U = b7
	goto ai
aj:
	b9 = m.G0
	V = b9 - 16
	m.G0 = V
	m.StepsLeft = b - 1
	ca = Fn6056(m, T)
	a = m.M
	b = m.StepsLeft
	D = ca
	ax = 2
	W = V
	E = V + 15
	goto ak
al:
	m.StepsLeft = b - 1
	cc = Fn8430(m, D, E, 4644)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aC = D
		aD = 0
		goto i
	}
	F = cc
	goto am
an:
	az = E
	goto ao
ap:
	aA = ce
	goto aq
ar:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(U == 1) != 0 {
		goto au
	}
av:
	goto as
au:
	m.StepsLeft = b - 1
	ch = Fn7560(m, F)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ci = m.G1
	if ci == aB {
		aC = F
		aD = aB
		goto i
	}
	goto av
at:
	m.G0 = W + 16
	goto h
H:
	m.StepsLeft = b
	return o
I:
	Z = 1
	m.StepsLeft = b - 1
	Fn8601(m, H, Z, Z)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == Z {
		p = X
		q = Y
		r = H
		s = h
		t = i
		u = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	z = 16845688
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
	bb = Fn5032(m, t)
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
	bk = Fn3992(m, G, H, E, D, v, z, s)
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
	bA = Fn5868(m, w, 47, 76)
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
func Fn6288(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, i, aD, aE, aF, aG, aH, x, K, L, N int32
	var O, aI, aJ, aK, aL, aM, aN, aO, y, aP, aQ, P, aR, Q, p, j int32
	var q, k, R, aS, aT, aU, aV, aW, aX, aY, S, z, aZ, a0, a1, a2 int32
	var a3, T, a4, a5, U, V, a6, a7, a8, a9, ba, bb, bc, W, bd, be int32
	var X, bf, Y, r, l, bg, bh, Z, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, aa, br, bs, bt, ab, bu, ac, s, bv, A, bw, f, bx, by, bz int32
	var bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK, b, n, B, t int32
	var C, ad, ae, af, D, bL, bM, bN, bO, bP, bQ, bR, E, bS, bT, ag int32
	var bU, bV, bW, ah, ai, bX, bY, u, v, F, G, bZ, aj, b0, b1, ak int32
	var b2, al, b3, b4, am, b5, b6, b7, w, H, I, J, b8, b9, an, ca int32
	var ao, cb, ap, aq, ar, as, at, cc, cd, ce, cf, cg, ch, e, ci, cj int32
	var ck, au, cl, g, cm, av, aw, ax, cn, co, cp, cq, cr, cs, o, ct int32
	var cu, cv int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto g
	}
	x = l0
	K = h
	L = h
	N = h
	O = h
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	y = h
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	p = K
	j = L
	q = N
	k = O
	R = h
l:
	aS = m.G1
	if aS == 0 {
		goto m
	}
n:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(y == S) != 0 {
		goto o
	}
	ac = q
p:
	s = ac
b:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	A = p
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(y == 1) != 0 {
		goto s
	}
t:
	g = A
a:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = aD
	K = aE
	L = aH
	N = aG
	O = aF
	goto h
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ax
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 20
	m.StepsLeft = c
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	y = aO
	goto j
k:
	aQ = m.G0
	P = aQ - 16
	m.G0 = P
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(uint32(aR)>>8) & 127
	p = 0
	j = Q
	q = 16922759
	k = P
	R = Q - 14
	goto l
m:
	switch R {
	case 0, 1, 25, 28, 32, 33:
		g = p
		goto a
	default:
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 26:
		goto y
	case 27:
		goto z
	case 99:
		s = q
		goto b
	case 100:
		goto A
	}
	goto n
A:
	s = 16918203
	goto b
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	g = aX
	goto a
y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aW
	goto a
x:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = aV
	goto a
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aU
	goto a
v:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	g = aT
	goto a
o:
	z = 0
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	U = z
	V = z
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	W = z
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	r = U
	l = V
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
I:
	bh = m.G1
	Z = 0
	if base.B2i32(bh == Z)|base.B2i32(W == Z) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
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
		av = p
		aw = q
		ax = 0
		goto c
	}
	ac = ab
	goto p
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = a5
	V = a4
	goto C
O:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = l
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = r
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 8
	ab = 0
	goto d
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = bc
	goto E
F:
	be = m.G0
	X = be - 16
	m.G0 = X
	if uint32(j) <= 111 {
		goto P
	}
	Y = 0
Q:
	r = Y
	l = X
	goto G
P:
	bf = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[80])))
	Y = bf
	goto Q
H:
	if r != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	goto I
J:
	m.StepsLeft = c - 1
	Fn4013(m, 16907063, l)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto O
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = l + 16
	ab = r
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	A = 0
	goto r
s:
	f = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	b = x
	n = f
	B = 16818172
	t = k
	C = f
	ad = f
	ae = f
	af = f
	D = f
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	E = f
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
	u = n
	v = ad
	F = ae
	G = af
W:
	bZ = m.G1
	aj = 0
	if base.B2i32(bZ == aj)|base.B2i32(E == aj) != 0 {
		goto X
	}
	ak = u
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	w = b
	H = ak
	I = C
	J = D
aa:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	ao = w
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
e:
	au = 1
	cl = m.G1
	if cl == au {
		av = A
		aw = s
		ax = au
		goto c
	}
	goto t
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = bC
	n = bK
	B = bD
	t = bE
	C = bF
	ad = bG
	ae = bH
	af = bI
	D = bJ
	goto S
f:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = at
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 36
	goto e
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	E = bR
	goto U
V:
	bT = m.G0
	ag = bT - 16
	m.G0 = ag
	if n != 0 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ah = bV - bW
	ai = b + 144
af:
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	bY = *(*int32)(unsafe.Add(a, uint32(b+180)))
	u = bY
	v = ag
	F = ah
	G = bX
	goto W
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ah = bU
	ai = n + 8
	goto af
X:
	m.StepsLeft = c - 1
	b0 = Fn5032(m, u)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ap = b
		aq = u
		ar = C
		as = D
		at = 0
		goto f
	}
	ak = b0
	goto Y
Z:
	al = b + 240
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	b4 = b3 | 4096
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	am = b + 260
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	w = b7
	H = am
	I = b5
	J = b6
	goto aa
ab:
	m.StepsLeft = c - 1
	b9 = Fn3992(m, I, J, G, F, w, B, t)
	a = m.M
	c = m.StepsLeft
	an = 1
	ca = m.G1
	if ca == an {
		ap = w
		aq = H
		ar = I
		as = J
		at = an
		goto f
	}
	ao = b9
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(H))) = ao
	m.G0 = v + 16
	goto e
u:
	m.G0 = k + 16
	m.StepsLeft = c
	return g
}
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var f, o, g, ae, d, af, h, b, y, z, A, B, p, C, D, E int32
	var F, G, H, ag, I, s, J, i int32
	var q, K, L, ah, ai, c, e, N, O, P, Q, t, u, j, r, R int64
	var S, k, v, T, U, V, w, W, X, Y, Z, l, x, aa, ab, ac int64
	var ad int64
	f = 0
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = q
	if g == f {
		i = f
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l1+144)))
		if ae != base.I32_wrap_i64(q) {
			i = f
		} else {
			if q < 0 {
				i = f
			} else {
				d = base.I32_wrap_i64(int64(uint64(q) >> 32))
				af = *(*int32)(unsafe.Add(a, uint32(l1+44)))
				if af-g < d {
					i = f
				} else {
					K = 0
					L = 1
					if o <= 0 {
						h = g
						c = K
						e = L
						b = 0
					} else {
						if d < o {
							h = g
							c = K
							e = L
							b = 0
						} else {
							ah = int64(*(*int32)(unsafe.Add(a, uint32(l1+60))))
							ai = int64(*(*int32)(unsafe.Add(a, uint32(l1+56))))
							h = g + o
							c = ah
							e = ai
							b = o
						}
					}
					if b < d {
						if (d-b)&1 != 0 {
							y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
							if y != 9 {
								if c != 0 {
									N = c
								} else {
									N = e
								}
								if y == 32 {
									O = c
								} else {
									O = N
								}
								P = O
								Q = e
							} else {
								P = c
								Q = (e-1)&-8 + 8
							}
							z = 1
							A = h + z
							t = P
							u = Q + 1
							B = b + z
						} else {
							A = h
							t = c
							u = e
							B = b
						}
						if d-1 != b {
							p = A
							j = t
							r = u
							C = d - B
							for {
								n--
								if n < 0 {
									n = base.StepsOut(m, n)
								}
								D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
								if D == 9 {
									k = j
									v = (r-1)&-8 + 8
								} else {
									if j != 0 {
										R = j
									} else {
										R = r
									}
									if D == 32 {
										S = j
									} else {
										S = R
									}
									k = S
									v = r
								}
								E = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
								if E != 9 {
									T = v + 1
									if k != 0 {
										U = k
									} else {
										U = T
									}
									if E == 32 {
										V = k
									} else {
										V = U
									}
									w = V
									W = T
								} else {
									w = k
									W = v&-8 + 8
								}
								F = 2
								X = W + 1
								G = C - F
								if G != 0 {
									p = p + F
									j = w
									r = X
									C = G
									continue
								}
								break
								break
							}
							Y = w
							Z = X
						} else {
							Y = t
							Z = u
						}
						l = Y
						x = Z
						H = d
					} else {
						l = c
						x = e
						H = b
					}
					*(*int32)(unsafe.Add(a, uint32(l1+52))) = H
					ag = base.B2i32(l != 0)
					*(*int32)(unsafe.Add(a, uint32(l0+16))) = ag
					aa = 2147483647
					if uint64(aa) <= uint64(l) {
						ab = aa
					} else {
						ab = l
					}
					I = base.I32_wrap_i64(ab)
					*(*int32)(unsafe.Add(a, uint32(l1+60))) = I
					ac = 2147483647
					if uint64(ac) <= uint64(x) {
						ad = ac
					} else {
						ad = x
					}
					s = base.I32_wrap_i64(ad)
					*(*int32)(unsafe.Add(a, uint32(l1+56))) = s
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
					if l != 0 {
						J = I
					} else {
						J = s
					}
					i = J
				}
			}
		}
	}
	m.StepsLeft = n
	return i
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, d, c, l int32
	var K, n, o, ah, ai, aj, ak, al, am, an, g, ao, p, ap, C, h int32
	var aq, D, L, ar, as, E, N, at, au, F, O, av, aw, P, q, ax int32
	var G, i, ay, Q, az, aA, H, aB, r, aC, s, t, aD, R, S, aE int32
	var aF, I, aG, aH, u, T, aI, U, aJ, aK, aL, V, aM, j, v, w int32
	var aN, aO, aP, aQ, aR, aS, J, aT, aU, aV, x, y, z, A, B, aW int32
	var aX, aY, aZ, a0, a1, f, a2, a3, a4 int32
	_ = aU
	k = 0
	W = m.G1
	if W == 2 {
		goto g
	}
	d = l0
	c = l1
	l = l2
	K = k
	n = k
	o = k
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	g = k
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	s = K
	t = n
l:
	aD = m.G1
	R = 0
	if base.B2i32(aD == R)|base.B2i32(g == R) != 0 {
		goto m
	}
	I = s
n:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto o
	}
	u = base.B2i32(I == 0)
p:
	if u != 0 {
		goto q
	}
	T = 1
r:
	if T != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	j = u
	v = t
	w = o
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
x:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
d:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	J = d
C:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ab
	c = ag
	l = ac
	K = ad
	n = ae
	o = af
	goto h
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto j
k:
	if c == 3889 {
		goto a
	}
	if uint32(c) < 175 {
		r = n
		goto c
	}
	if c&14 != 0 {
		r = n
		goto c
	}
	p = 0
	ap = m.G0
	C = ap - 16
	if 174 < uint32(c) {
		goto E
	}
	h = c
F:
	if h == 0 {
		G = p
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(aq) <= uint32(h) {
		G = p
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	L = D + 20
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if ar&1 == 0 {
		goto G
	}
	E = L
H:
	N = int32(uint32(h) >> 9)
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(at) <= uint32(N) {
		q = p
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(au+N<<2)))
	if F == 0 {
		q = p
		goto f
	}
	O = F + 20
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if av&1 != 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aw
J:
	q = P + h&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	if q == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
	G = ax
e:
	i = G
L:
	ay = base.B2i32(i == 0)
	if i == 0 {
		r = ay
		goto c
	}
	Q = i + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if az&32 != 0 {
		goto M
	}
	H = Q
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aB == 95 {
		goto a
	}
	r = H
c:
	aC = *(*int32)(unsafe.Add(a, uint32(d+132)))
	s = aC
	t = r
	goto l
E:
	h = int32(uint32(c) >> 4)
	goto F
G:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	E = as
	goto H
I:
	P = O
	goto J
K:
	i = 0
	goto L
M:
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	H = aA
	goto N
m:
	S = 0
	m.StepsLeft = b - 1
	aE = Fn7464(m, s, c, S)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		x = d
		y = s
		z = t
		A = o
		B = S
		goto b
	}
	I = aE
	goto n
o:
	u = I
	goto p
q:
	T = aG
	goto r
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
P:
	aK = m.G1
	if aK == 0 {
		goto Q
	}
	goto t
O:
	m.StepsLeft = b - 1
	Fn6219(m, d, l, 16878731)
	a = m.M
	b = m.StepsLeft
	U = 1
	aJ = m.G1
	if aJ == U {
		x = d
		y = u
		z = t
		A = o
		B = U
		goto b
	}
	goto P
Q:
	m.StepsLeft = b
	return
u:
	V = d + 224
	aM = *(*int32)(unsafe.Add(a, uint32(V)))
	j = aM
	v = V
	w = base.B2i32(c == 0)
	goto v
w:
	if w != 0 {
		goto d
	}
	if j&268435456 == 0 {
		goto d
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn6219(m, d, l, 16837810)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		x = d
		y = j
		z = v
		A = w
		B = 2
		goto b
	}
	goto z
A:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(v))) = j | 536870912
	aS = *(*int32)(unsafe.Add(a, uint32(d+132)))
	J = aS
	goto C
D:
	m.StepsLeft = b - 1
	aU = Fn7467(m, J, c, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		x = J
		y = j
		z = v
		A = w
		B = 3
		goto b
	}
	goto a
	goto a
}
func Fn6431(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Y, Z, aa, ab, ac, n, ad, ae, af, ag, c, H, f, g, ah int32
	var ai, aj, ak, al, am, an, o, ao, d, ap, aq, I, J, p, w, h int32
	var ar, q, x, y, as, K, at, au, L, av, N, O, aw, P, ax, Q int32
	var R, z, S, T, ay, U, az, V, e, i, j, aA, aB, aC, r, aD int32
	var aE, W, aF, A, aG, B, aH, aI, X, aJ, k, s, t, u, aK, aL int32
	var aM, C, D, E, F, G, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV int32
	l = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	H = l
	f = l
	g = l
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	o = l
f:
	ao = m.G1
	if ao != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	p = d
	w = f
	h = g
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	y = w
l:
	as = m.G1
	K = 0
	if base.B2i32(as == K)|base.B2i32(o == K) != 0 {
		goto m
	}
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	L = y
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	Q = c
	R = p
r:
	z = Q
	S = R
	T = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto t
	}
	e = z
	i = S
	j = T
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	r = e
w:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	A = r
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	B = A
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	X = B
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	k = X
	s = i
	t = j
	u = h
a:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
F:
	aM = m.G1
	if aM == 0 {
		goto G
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
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ad
	H = ag
	f = ae
	g = af
	goto d
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = C
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = F
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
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
	o = an
	goto f
g:
	d = H
	goto h
i:
	if d != 0 {
		k = c
		s = d
		t = f
		u = g
		goto a
	}
	if c&3 != 0 {
		k = c
		s = d
		t = f
		u = g
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 != 12 {
		k = c
		s = d
		t = f
		u = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = I & -2
	p = J
	w = J
	h = I
	goto j
k:
	q = w
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18074624 {
		L = q
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if x != 0 {
		q = x
		goto H
	}
	y = x
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, p, 18074624)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		C = c
		D = p
		E = y
		F = h
		G = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = c + 20
	O = h & 1
	if O != 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	P = aw
J:
	ax = *(*int32)(unsafe.Add(a, uint32(P+16)))
	Q = ax
	R = O
	goto r
I:
	P = N
	goto J
t:
	U = *(*int32)(unsafe.Add(a, uint32(z+8)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = az & 15
	e = U
	i = base.B2i32(V == 6)
	j = V
	goto u
v:
	if i != 0 {
		B = e
		goto A
	}
	switch j {
	case 0:
		goto K
	default:
		X = e
		goto C
	case 4:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	r = aC
	goto w
K:
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b
	return aB
x:
	m.StepsLeft = b - 1
	aE = Fn6429(m, r, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	aF = m.G1
	if aF == W {
		C = r
		D = i
		E = j
		F = h
		G = W
		goto b
	}
	A = aE
	goto y
z:
	m.StepsLeft = b
	return A
B:
	aI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	z = aI
	S = i
	T = j
	goto s
D:
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16892237)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		C = k
		D = s
		E = t
		F = u
		G = 2
		goto b
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6470(m *base.Module, l0 int32, l1 int32) int32 {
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
	if U == 18074496 {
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
	if V == 18074624 {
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
	bP = Fn8731(m, c, 3569, aH)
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
	bT = Fn7536(m, 16897857, 27)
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
	bW = *(*int32)(unsafe.Add(a, _consts[59]))
	C = bW
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn3997(m, C, B)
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
	Fn4122(m, D)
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
	cx = Fn3063(m, L, g)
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
	Fn3067(m, e, 0, g, K, e)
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
	if ae == 18074496 {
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
	cT = *(*int32)(unsafe.Add(a, _consts[81]))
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
	q = 3610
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
	dh = Fn6413(m, q, aj, a1, -1)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a2
	ap = r + 8
	aq = a2
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn8784(m, 4743, ap, ao, aq)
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
func Fn6508(m *base.Module, l0 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[82]))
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
	t = 18074432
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
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+328)))
	D = a6
	E = C
	goto Q
R:
	m.StepsLeft = b - 1
	a8 = Fn4474(m, D, A, B, t)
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
	Fn4467(m, d, c)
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
	Fn4467(m, d, e)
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
func Fn6628(m *base.Module, l0 int32) {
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
	bS = *(*int32)(unsafe.Add(a, _consts[61]))
	if bS != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn9849(m, z)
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
	bY = *(*int32)(unsafe.Add(a, _consts[61]))
	if bY != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn9849(m, B)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = ae + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(y-24)))
	d = y
	e = b3 - 1
	goto L
W:
	aZ = *(*int32)(unsafe.Add(a, _consts[67]))
	if aZ == 0 {
		goto Y
	}
	j = aZ
Z:
	if j == 0 {
		A = j
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[68]))
	if bU != 0 {
		A = j
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+328)))
	m.StepsLeft = b - 1
	Fn4538(m, bV, z)
	a = m.M
	b = m.StepsLeft
	goto n
b:
	m.StepsLeft = b - 1
	bW = Fn4448(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, bW, z)
	a = m.M
	b = m.StepsLeft
	goto n
Y:
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a1 == 0 {
		goto aa
	}
	k = a1
ab:
	if k == 0 {
		C = k
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[68]))
	if b0 != 0 {
		C = k
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+328)))
	m.StepsLeft = b - 1
	Fn4538(m, b1, B)
	a = m.M
	b = m.StepsLeft
	goto o
c:
	m.StepsLeft = b - 1
	b2 = Fn4448(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, b2, B)
	a = m.M
	b = m.StepsLeft
	goto o
aa:
	af = *(*int32)(unsafe.Add(a, _consts[20]))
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
	cA = *(*int32)(unsafe.Add(a, _consts[61]))
	if cA != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn9849(m, O)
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
	cu = *(*int32)(unsafe.Add(a, _consts[61]))
	if cu != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn9849(m, L)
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
	co = *(*int32)(unsafe.Add(a, _consts[61]))
	if co != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn9849(m, J)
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
	ci = *(*int32)(unsafe.Add(a, _consts[61]))
	if ci != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn9849(m, H)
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
	cc = *(*int32)(unsafe.Add(a, _consts[61]))
	if cc != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn9849(m, F)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if b6 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn9849(m, D)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = ah + 16
	f = e
	goto a
an:
	a3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a3 == 0 {
		goto ao
	}
	l = a3
ap:
	if l == 0 {
		E = l
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[68]))
	if b8 != 0 {
		E = l
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn4538(m, b9, D)
	a = m.M
	b = m.StepsLeft
	goto u
d:
	m.StepsLeft = b - 1
	ca = Fn4448(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ca, D)
	a = m.M
	b = m.StepsLeft
	goto u
ao:
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a5 == 0 {
		goto aq
	}
	n = a5
ar:
	if n == 0 {
		G = n
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, _consts[68]))
	if ce != 0 {
		G = n
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cf, F)
	a = m.M
	b = m.StepsLeft
	goto t
e:
	m.StepsLeft = b - 1
	cg = Fn4448(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, cg, F)
	a = m.M
	b = m.StepsLeft
	goto t
aq:
	al = *(*int32)(unsafe.Add(a, _consts[20]))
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
	a7 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a7 == 0 {
		goto as
	}
	o = a7
at:
	if o == 0 {
		I = o
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, _consts[68]))
	if ck != 0 {
		I = o
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cl, H)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	m.StepsLeft = b - 1
	cm = Fn4448(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, cm, H)
	a = m.M
	b = m.StepsLeft
	goto s
as:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a9 == 0 {
		goto au
	}
	p = a9
av:
	if p == 0 {
		K = p
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, _consts[68]))
	if cq != 0 {
		K = p
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cr, J)
	a = m.M
	b = m.StepsLeft
	goto r
g:
	m.StepsLeft = b - 1
	cs = Fn4448(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, cs, J)
	a = m.M
	b = m.StepsLeft
	goto r
au:
	ar = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[67]))
	if bb == 0 {
		goto aw
	}
	q = bb
ax:
	if q == 0 {
		N = q
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, _consts[68]))
	if cw != 0 {
		N = q
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cx, L)
	a = m.M
	b = m.StepsLeft
	goto q
h:
	m.StepsLeft = b - 1
	cy = Fn4448(m, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, cy, L)
	a = m.M
	b = m.StepsLeft
	goto q
aw:
	au = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[67]))
	if bd == 0 {
		goto ay
	}
	r = bd
az:
	if r == 0 {
		P = r
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, _consts[68]))
	if cC != 0 {
		P = r
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(r+328)))
	m.StepsLeft = b - 1
	Fn4538(m, cD, O)
	a = m.M
	b = m.StepsLeft
	goto p
i:
	m.StepsLeft = b - 1
	cE = Fn4448(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, cE, O)
	a = m.M
	b = m.StepsLeft
	goto p
ay:
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn5054(m, s)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aI
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4541(m, s)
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
	de = *(*int32)(unsafe.Add(a, _consts[61]))
	if de != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn9849(m, R)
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
	dk = *(*int32)(unsafe.Add(a, _consts[61]))
	if dk != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn9849(m, T)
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
	dq = *(*int32)(unsafe.Add(a, _consts[61]))
	if dq != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn9849(m, V)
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
	dw = *(*int32)(unsafe.Add(a, _consts[61]))
	if dw != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = aL + 16
	goto U
aJ:
	bl = *(*int32)(unsafe.Add(a, _consts[67]))
	if bl == 0 {
		goto aN
	}
	t = bl
aO:
	if t == 0 {
		S = t
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, _consts[68]))
	if dg != 0 {
		S = t
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(t+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dh, R)
	a = m.M
	b = m.StepsLeft
	goto w
j:
	m.StepsLeft = b - 1
	di = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, di, R)
	a = m.M
	b = m.StepsLeft
	goto w
aN:
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[67]))
	if bn == 0 {
		goto aP
	}
	u = bn
aQ:
	if u == 0 {
		U = u
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, _consts[68]))
	if dm != 0 {
		U = u
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dn, T)
	a = m.M
	b = m.StepsLeft
	goto x
k:
	m.StepsLeft = b - 1
	do = Fn4448(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, do, T)
	a = m.M
	b = m.StepsLeft
	goto x
aP:
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
	if bq == 0 {
		goto aR
	}
	v = bq
aS:
	if v == 0 {
		W = v
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, _consts[68]))
	if ds != 0 {
		W = v
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dt, V)
	a = m.M
	b = m.StepsLeft
	goto y
l:
	m.StepsLeft = b - 1
	du = Fn4448(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, du, V)
	a = m.M
	b = m.StepsLeft
	goto y
aR:
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[67]))
	if bs == 0 {
		goto aT
	}
	w = bs
aU:
	if w == 0 {
		X = w
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, _consts[68]))
	if dy != 0 {
		X = w
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dz, c)
	a = m.M
	b = m.StepsLeft
	goto z
m:
	m.StepsLeft = b - 1
	dA = Fn4448(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dA, c)
	a = m.M
	b = m.StepsLeft
	goto z
aT:
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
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
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a4 = Fn4613(m, q, z, A, Z)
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
	bB = Fn4613(m, u, E, F, ae)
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
	bS = Fn6677(m, I, k)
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
func Fn6761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, by, bz, bA, bB, bC, e, bD, bE, bF, bG, bH, bI, bJ, h, o int32
	var aJ, aK, aL, aM, A, bK, bL, bM, bN, bO, bP, bQ, B, bR, bS, aN int32
	var aO, aP, p, C, W, q, bT, X, bU, aQ, bV, bW, D, bX, bY, i int32
	var bZ, b0, E, aR, aS, b1, r, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	var ca, cb, cc, Y, Z, aT, aU, aa, ab, cd, ce, cf, cg, ch, ci, cj int32
	var ac, ck, cl, s, cm, F, G, H, I, cn, aV, co, cp, ad, cq, ae int32
	var cr, af, aW, aX, ag, t, cs, aY, c, aZ, a0, a1, ct, ah, a2, a3 int32
	var ai, cu, u, J, K, aj, cv, ak, al, L, N, cw, a4, cx, cy, am int32
	var an, cz, cA, cB, cC, a5, a6, a7, a8, a9, ba, cD, cE, cF, cG, cH int32
	var cI, k, cJ, cK, cL, bb, cM, cN, cO, ao, cP, cQ, cR, ap, bc, cS int32
	var v, cT, cU, cV, cW, cX, l, cY, cZ, c0, c1, c2, c3, aq, ar, bd int32
	var be, as, at, c4, c5, c6, c7, c8, c9, da, au, db, dc, w, dd, O int32
	var P, Q, R, de, bf, df, dg, av, dh, aw, di, ax, bg, bh, ay, x int32
	var dj, bi, d, bj, bk, bl, dk, az, bm, bn, aA, dl, y, S, T, aB int32
	var dm, aC, aD, U, V, dn, bo, do, dp, aE, aF, dq, dr, ds, dt, bp int32
	var bq, br, bs, bt, bu, du, dv, dw, dx, dy, dz, n, dA, dB, dC, dD int32
	var dE, bv, dF, dG, dH, bw, dI, bx, z, dJ, aG, aH, aI, dK, dL, dM int32
	var dN, dO, dP, f, dQ, dR, dS int32
	g = 0
	by = m.G1
	if by == 2 {
		goto k
	}
	h = l0
	o = l1
	aJ = g
	aK = g
	aL = g
	aM = g
	A = g
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	B = g
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	p = aJ
	C = aK
	W = aL
	q = aM
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	X = W
r:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(B == aQ) != 0 {
		goto s
	}
	D = C
t:
	bX = m.G1
	bY = m.G1
	if bY != 0 {
		goto u
	}
	if D == 0 {
		z = p
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bZ != 1 {
		z = i
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if i != b0 {
		z = i
		goto a
	}
	E = i
	aR = base.B2i32(A == 0)
v:
	if aR != 0 {
		goto w
	}
	aS = 1
x:
	if aS != 0 {
		goto y
	}
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	ap = E
	bc = D
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(B == 2) != 0 {
		goto C
	}
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
F:
	bw = ap
G:
	dI = m.G1
	if dI != 0 {
		goto H
	}
	bx = 0
I:
	z = bx
a:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = bD
	o = bJ
	aJ = bF
	aK = bG
	aL = bH
	aM = bI
	A = bE
	goto l
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aI
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 28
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
	B = bQ
	goto n
o:
	bS = m.G0
	aN = bS - 16
	m.G0 = aN
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(h+84)))
	p = aO
	C = aP
	W = base.B2i32(aP == aO)
	q = aN
	goto p
q:
	if W != 0 {
		z = p
		goto a
	}
	X = q + 12
	goto r
s:
	m.StepsLeft = b - 1
	bV = Fn7464(m, C, o, X)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aG = p
		aH = C
		aI = 0
		goto b
	}
	D = bV
	goto t
u:
	E = p
	aR = A
	goto v
w:
	aS = bX
	goto x
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(B == 1) != 0 {
		goto K
	}
L:
	cN = m.G1
	if cN == 0 {
		bw = E
		goto G
	}
	goto z
K:
	r = 0
	b2 = m.G1
	if b2 == 2 {
		goto M
	}
	Y = h
	Z = o
	aT = r
	aU = r
	aa = r
	ab = r
N:
	cd = m.G1
	if cd == 2 {
		goto O
	}
	ac = r
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	F = Y
	G = Z
	H = aT
	I = aU
R:
	cn = m.G1
	aV = 0
	if base.B2i32(cn == aV)|base.B2i32(ac == aV) != 0 {
		goto S
	}
	ad = F
T:
	cq = m.G1
	if cq != 0 {
		goto U
	}
	ae = base.B2i32(ad == 0)
V:
	cr = m.G1
	if cr == 0 {
		goto W
	}
	aX = ae
	ag = G
	t = aa
X:
	cs = m.G1
	if ag != 0 {
		goto Y
	}
	aY = 1
Z:
	if aY != 0 {
		goto aa
	}
ab:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
c:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
d:
	bb = 1
	cM = m.G1
	if cM == bb {
		aG = E
		aH = D
		aI = bb
		goto b
	}
	goto L
M:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = b7
	Z = cc
	aT = b8
	aU = b9
	aa = ca
	ab = cb
	goto N
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ba
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a9
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	goto d
O:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ac = cj
	goto P
Q:
	cl = m.G0
	s = cl - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	cm = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	F = cm
	G = s + 12
	H = s + 8
	I = s
	goto R
S:
	m.StepsLeft = b - 1
	co = Fn7475(m, F, G, H)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		a5 = F
		a6 = G
		a7 = H
		a8 = aa
		a9 = ab
		ba = 0
		goto e
	}
	ad = co
	goto T
U:
	ae = ad
	goto V
W:
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	aX = aW
	ag = base.B2i32(aW == af)
	t = af
	goto X
Y:
	aY = cs
	goto Z
aa:
	c = aX
	aZ = ag
	a0 = H
	a1 = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto af
	}
	u = c
	J = aZ
	K = a0
	aj = a1
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	L = K
	N = aj
ai:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ac == 1) != 0 {
		goto aj
	}
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
am:
	am = L
	an = N
f:
	cz = m.G1
	if cz == 0 {
		goto an
	}
ao:
	goto ab
af:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 4
	a3 = c + a2
	ai = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(ah+a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	u = ah
	J = c
	K = base.B2i32(cu != 1)
	aj = ai
	goto ag
ah:
	if K != 0 {
		am = K
		an = aj
		goto f
	}
	ak = J - 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		am = ak
		an = al
		goto f
	}
	L = ak
	N = al
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn6628(m, N)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cx = m.G1
	if cx == a4 {
		a5 = u
		a6 = J
		a7 = L
		a8 = t
		a9 = N
		ba = a4
		goto e
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto am
an:
	m.StepsLeft = b - 1
	Fn4615(m, J-12)
	a = m.M
	b = m.StepsLeft
	cA = base.B2i32(u != t)
	if u != t {
		c = u
		aZ = cA
		a0 = am
		a1 = an
		goto ae
	}
	goto ao
ac:
	m.StepsLeft = b - 1
	Fn4615(m, t)
	a = m.M
	b = m.StepsLeft
	goto c
ad:
	m.G0 = I + 16
	goto d
A:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	if ao != 0 {
		goto ap
	}
aq:
	ap = h - -64
	bc = ao
	goto B
ap:
	cP = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ+320))) = uint8(cR)
	goto aq
C:
	v = 0
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	aq = h
	ar = o
	bd = v
	be = v
	as = v
	at = v
as:
	c4 = m.G1
	if c4 == 2 {
		goto at
	}
	au = v
au:
	db = m.G1
	if db == 0 {
		goto av
	}
	O = aq
	P = ar
	Q = bd
	R = be
aw:
	de = m.G1
	bf = 0
	if base.B2i32(de == bf)|base.B2i32(au == bf) != 0 {
		goto ax
	}
	av = O
ay:
	dh = m.G1
	if dh != 0 {
		goto az
	}
	aw = base.B2i32(av == 0)
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	bh = aw
	ay = P
	x = as
aC:
	dj = m.G1
	if ay != 0 {
		goto aD
	}
	bi = 1
aE:
	if bi != 0 {
		goto aF
	}
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
g:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
h:
	dD = m.G1
	if dD == 1 {
		aG = ap
		aH = bc
		aI = 2
		goto b
	}
	goto D
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = cY
	ar = c3
	bd = cZ
	be = c0
	as = c1
	at = c2
	goto as
i:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bu
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bt
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	goto h
at:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	au = da
	goto au
av:
	dc = m.G0
	w = dc - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	dd = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	O = dd
	P = w + 12
	Q = w + 8
	R = w
	goto aw
ax:
	m.StepsLeft = b - 1
	df = Fn7475(m, O, P, Q)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		bp = O
		bq = P
		br = Q
		bs = as
		bt = at
		bu = 0
		goto i
	}
	av = df
	goto ay
az:
	aw = av
	goto aA
aB:
	if aw != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	bh = bg
	ay = base.B2i32(bg == ax)
	x = ax
	goto aC
aD:
	bi = dj
	goto aE
aF:
	d = bh
	bj = ay
	bk = Q
	bl = at
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	y = d
	S = bj
	T = bk
	aB = bl
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	U = T
	V = aB
aN:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
aR:
	aE = U
	aF = V
j:
	dq = m.G1
	if dq == 0 {
		goto aS
	}
aT:
	goto aG
aK:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = 4
	bn = d + bm
	aA = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(az+bm))) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(bn))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	y = az
	S = d
	T = base.B2i32(dl != 1)
	aB = aA
	goto aL
aM:
	if T != 0 {
		aE = T
		aF = aB
		goto j
	}
	aC = S - 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		aE = aC
		aF = aD
		goto j
	}
	U = aC
	V = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn6628(m, V)
	a = m.M
	b = m.StepsLeft
	bo = 1
	do = m.G1
	if do == bo {
		bp = y
		bq = S
		br = U
		bs = x
		bt = V
		bu = bo
		goto i
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4615(m, S-12)
	a = m.M
	b = m.StepsLeft
	dr = base.B2i32(y != x)
	if y != x {
		d = y
		bj = dr
		bk = aE
		bl = aF
		goto aJ
	}
	goto aT
aH:
	m.StepsLeft = b - 1
	Fn4615(m, x)
	a = m.M
	b = m.StepsLeft
	goto g
aI:
	m.G0 = R + 16
	goto h
E:
	bv = *(*int32)(unsafe.Add(a, _consts[20]))
	if bv != 0 {
		goto aU
	}
aV:
	goto F
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(dG+320))) = uint8(dH)
	goto aV
H:
	bx = bw
	goto I
J:
	m.G0 = q + 16
	m.StepsLeft = b
	return z
}
func Fn6773(m *base.Module) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[83]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[67]))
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
	af = *(*int32)(unsafe.Add(a, _consts[67]))
	if af != 0 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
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
	br = Fn7464(m, H, t, u)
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
	bI = Fn4475(m, K, 2508)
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
	bL = *(*int32)(unsafe.Add(a, _consts[83]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[67]))
	if ar != 0 {
		goto ao
	}
	as = *(*int32)(unsafe.Add(a, _consts[20]))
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
	cb = Fn7454(m)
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
	cf = Fn7467(m, Q, z, A)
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
	ci = *(*int32)(unsafe.Add(a, _consts[67]))
	if ci == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = A
aw:
	m.G0 = B + 16
	goto d
au:
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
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
	cA = Fn6775(m, d, 16, c)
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
	cF = Fn3274(m, d, D, aG, 0, 66)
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
	cJ = Fn6776(m, 18076100, c, E)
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
func Fn6823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, l, an, ao, ap, aq, ar, e, c, d, E int32
	var Q, as, at, au, av, aw, ax, ay, g, az, f, aA, aB, R, h, S int32
	var z, aC, aD, A, i, j, k, T, aE, U, aF, V, aG, aH, aI, W int32
	var F, aJ, G, H, aK, X, aL, aM, n, B, C, D, aN, Y, aO, aP int32
	var o, p, q, r, aQ, aR, aS, Z, aa, ab, ac, aT, ad, aU, aV, aW int32
	var aX, aY, I, aZ, a0, a1, J, K, L, a2, a3, a4, a5, a6, a7, a8 int32
	var N, a9, ae, ba, bb, O, bc, af, bd, be, ag, ah, bf, bg, bh, bi int32
	var bj, bk, P, bl, bm, bn, bo, bp, s, t, u, v, w, bq, br, bs int32
	var bt, bu, bv, x, bw, bx, by int32
	y = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	e = l0
	c = l1
	d = l2
	E = y
	Q = y
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	g = y
h:
	az = m.G1
	if az != 0 {
		goto i
	}
	f = base.B2i32(e < 2)
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	A = e
	i = c
	j = E
	k = f
	T = y
l:
	aE = m.G1
	U = 0
	if T&base.B2i32(aE == U) == U {
		goto m
	}
	F = A
n:
	aJ = m.G1
	if aJ == 0 {
		goto o
	}
	H = F
p:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	n = H
	B = i
	C = j
	D = k
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	aP = m.G1
	if aP == 0 {
		goto v
	}
	o = n
	p = B
	q = C
	r = D
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	aS = m.G1
	if aS == 0 {
		goto y
	}
	Z = o
	aa = p
	ab = q
	ac = r
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = an
	c = ao
	d = ap
	E = ar
	Q = aq
	goto f
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = w
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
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
	g = ay
	goto h
i:
	f = Q
	goto j
k:
	if f != 0 {
		n = e
		B = c
		C = E
		D = f
		goto c
	}
	if e == 2 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB&-3 != 0 {
		goto E
	}
	R = 0
F:
	h = R
	S = base.B2i32(e == 3)
G:
	if S == 0 {
		n = e
		B = c
		C = h
		D = f
		goto c
	}
	if d == 0 {
		o = e
		p = c
		q = h
		r = f
		goto b
	}
	if d&3 != 0 {
		o = e
		p = c
		q = h
		r = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&2048 != 0 {
		o = z
		p = c
		q = h
		r = f
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	A = z
	i = aD
	j = h
	k = aC
	T = base.B2i32(z&16415 != 16389)
	goto l
D:
	h = 0
	S = 1
	goto G
E:
	R = 6
	goto F
m:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(g == V) != 0 {
		goto H
	}
I:
	aH = m.G1
	if aH != 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aI
K:
	F = W
	goto n
H:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		s = A
		t = i
		u = j
		v = k
		w = 0
		goto a
	}
	goto I
J:
	W = A
	goto K
o:
	G = F & 1073741824
	if G != 0 {
		Z = G
		aa = i
		ab = j
		ac = k
		goto z
	}
	H = G
	goto p
q:
	m.StepsLeft = b - 1
	Fn6816(m, d, i, k, j)
	a = m.M
	b = m.StepsLeft
	X = 1
	aL = m.G1
	if aL == X {
		s = H
		t = i
		u = j
		v = k
		w = X
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return 2
t:
	Y = 2
	m.StepsLeft = b - 1
	Fn8601(m, n, Y, 3)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = n
		t = B
		u = C
		v = D
		w = Y
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		s = o
		t = p
		u = q
		v = r
		w = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ad = 0
	aU = m.G1
	if aU == 2 {
		goto L
	}
	J = d
	K = ad
	L = 839950
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	N = ad
O:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(N == ae) != 0 {
		goto P
	}
	O = K
Q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(N == 1) != 0 {
		goto R
	}
S:
	be = m.G1
	if be == 0 {
		goto T
	}
U:
	bo = m.G1
	if bo == 1 {
		s = Z
		t = aa
		u = ab
		v = ac
		w = 4
		goto a
	}
	goto B
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = aZ
	K = a1
	L = a0
	goto M
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = J
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ag
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	goto U
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	N = a8
	goto O
P:
	m.StepsLeft = b - 1
	ba = Fn7538(m, 16890247)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ag = K
		ah = 0
		goto d
	}
	O = ba
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4121(m, O, J, L)
	a = m.M
	b = m.StepsLeft
	af = 1
	bd = m.G1
	if bd == af {
		ag = O
		ah = af
		goto d
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6859(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, R, S, T, U, V, o, W, X, Y, Z, d, F, j, G, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, A, aj, p, k, ak, H, al int32
	var am, q, an, I, ao, ap, J, aq, K, c, ar, r, as, at, au, av int32
	var aw, ax, s, ay, az, aA, aB, t, B, C, D, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, L, N, aK, aL, O, aM, aN, aO, aP, aQ, aR, aS, u int32
	var aT, aU, aV, P, aW, v, aX, aY, w, aZ, a0, a1, l, a2, x, a3 int32
	var a4, y, a5, a6, a7, Q, a8, a9, E, ba, bb, bc, f, g, h, i int32
	var bd, be, bf, bg, bh, bi, z, bj, bk, bl int32
	n = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	F = n
	j = n
	G = n
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = n
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	p = F
	k = G
h:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(e == H) != 0 {
		goto i
	}
	q = p
j:
	an = m.G1
	if q != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
	c = d
n:
	ar = m.G1
	if ar != 0 {
		goto o
	}
	r = k + 12
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
	v = r
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	w = j
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
	l = v
v:
	a2 = m.G1
	if a2 != 0 {
		goto w
	}
	x = base.B2i32(l < 0)
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	y = c
z:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 4) != 0 {
		goto A
	}
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	Q = y
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	E = Q
F:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = W
	F = Z
	j = X
	G = Y
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = i
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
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
	e = ag
	goto f
g:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	p = aj
	k = A
	goto h
i:
	m.StepsLeft = b - 1
	al = Fn6075(m, d, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		f = d
		g = p
		h = j
		i = 0
		goto a
	}
	q = al
	goto j
k:
	I = an
	goto l
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	K = d
K:
	c = K
	goto n
J:
	m.StepsLeft = b - 1
	ap = Fn6098(m, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aq = m.G1
	if aq == J {
		f = d
		g = q
		h = j
		i = J
		goto a
	}
	K = ap
	goto K
o:
	r = q
	goto p
q:
	at = m.G1
	if at == 2 {
		goto L
	}
	t = c
	B = 135
	C = 1
	D = r
M:
	aC = m.G1
	aD = m.G1
	if aD == 2 {
		goto N
	}
	L = 0
O:
	if base.B2i32(aC == 0)|base.B2i32(L == 0) != 0 {
		goto P
	}
	O = t
Q:
	aM = m.G1
	if aM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		f = c
		g = r
		h = j
		i = 2
		goto a
	}
	v = P
	goto r
L:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = ay
	B = az
	C = aA
	D = aB
	goto M
S:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	P = 0
	goto b
N:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	L = aJ
	goto O
P:
	N = 1
	m.StepsLeft = b - 1
	aK = Fn8649(m, t, B, C, D, N)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == N {
		goto S
	}
	O = aK
	goto Q
R:
	P = O
	goto b
s:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = aY
	goto t
u:
	m.StepsLeft = b - 1
	a0 = Fn3263(m, v, c, w)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		f = c
		g = v
		h = w
		i = 3
		goto a
	}
	l = a0
	goto v
w:
	x = w
	goto x
y:
	if x != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[21]))
		y = a4
		goto z
	}
	if l == 0 {
		Q = c
		goto D
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16866279, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = y
		g = l
		h = x
		i = 4
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = *(*int32)(unsafe.Add(a, _consts[21]))
	E = a9
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16951807, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = E
		g = l
		h = x
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6897(m *base.Module, l0 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	s = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = Fn6075(m, c, s)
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
	bh = Fn7606(m, y)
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
	Fn7610(m, z)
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
	bs = Fn3281(m, B, A, C, 0, h, 7)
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
	Fn3286(m, D)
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
	bN = Fn8625(m, K, 3489, as, as)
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
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	N = bR
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn6075(m, n, N)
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
	bW = *(*int32)(unsafe.Add(a, _consts[59]))
	aa = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16829342, 0)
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
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aZ = Fn3568(m, h)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[29]))
	if a2 <= J {
		v = 0
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[30])))
	v = a3
e:
	L = v
	goto d
w:
	m.StepsLeft = b - 1
	bf = Fn6966(m, r, s, i, o, p)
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
	Fn4134(m, x, 6, 10)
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
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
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
	aI = Fn6944(m, b, n)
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
	a9 = Fn7622(m, v, C, w)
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
	Fn7608(m, x, v)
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
	bq = *(*int32)(unsafe.Add(a, _consts[84]))
	L = bq
	goto x
y:
	m.StepsLeft = c - 1
	Fn3993(m, L, 16810026, j)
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
func Fn7046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var e, h, i, z, N, O, A, P, B, a3, a4, a5, a6, a7, a8, a9 int32
	var j, ba, af, ag, bb, bc, bd, be, bf, ah, bg, bh, C, ai, bi, bj int32
	var bk, bl, bm, bn, bo, aj, bp, bq, Q, br, ak, bs, bt, al, bu, bv int32
	var bw, bx, by, bz, bA, am, bB, bC, bD, an, bE, f, bF, D, bG, ao int32
	var k, ap, l, aq, bH, ar, o, n, as, bI, bJ, R, bK, bL, bM, bN int32
	var bO, S, bP, bQ, bR, p, at, au, bS, bT, bU, bV, bW, bX, bY, av int32
	var bZ, aw, b0, E, F, b1, ax, T, b2, b3, g, b4, U, ay, b5, az int32
	var aA, b6, b7, b8, b9, ca, cb, V, cc, cd, ce, aB, aC, cf, aD, G int32
	var cg, ch, ci, aE, H, aF, aG, aH, aI, W, X, Y, Z, cj, I, ck int32
	var aa, cl, cm, cn, co, cp, J, cq, cr, cs, ct, K, ab, aJ, aK, cu int32
	var cv, cw, cx, cy, cz, cA, aL, cB, cC, cD, ac, ad, cE, aM, cF, cG int32
	var aN, cH, cI, cJ, cK, cL, cM, cN, L, cO, cP, cQ, aO, cR, ae, cS int32
	var cT, cU, cV, q, r, s, t, u, v, w, x, cW, cX, cY, cZ, c0 int32
	var c1, d, c2, c3, c4 int32
	_ = cT
	y = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	e = l0
	h = l1
	i = l2
	z = l3
	N = l4
	O = l5
	A = y
	P = y
	B = y
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	j = y
h:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(j == af) != 0 {
		goto i
	}
	f = P
j:
	bF = m.G1
	if bF != 0 {
		goto k
	}
	D = base.B2i32(i <= 0)
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	ao = A
n:
	k = z
	ap = D
	l = ao
	aq = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto p
	}
	o = ap
	n = aq
q:
	as = 1
	bI = m.G1
	if bI|n == 0 {
		G = o<<(uint(as)%32) | as
		goto r
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	aD = o
t:
	G = aD
r:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aG = k
	aH = G
	aI = l
x:
	W = aG
	X = aH
	Y = aI
	Z = n
y:
	cj = m.G1
	if cj != 0 {
		goto z
	}
	I = h - e
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	ae = e
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	cV = m.G1
	if cV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aU
	h = a2
	i = aV
	z = aW
	N = aX
	O = aY
	A = aZ
	P = a0
	B = a1
	goto f
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = x
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 36
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	j = a9
	goto h
i:
	ag = 0
	bb = m.G1
	if bb == 2 {
		goto G
	}
	C = i
	ai = ag
H:
	bi = m.G1
	if bi == 2 {
		goto I
	}
	aj = ag
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	Q = ai
L:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(aj == ak) != 0 {
		goto M
	}
	al = C
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		q = e
		r = h
		s = z
		t = N
		u = A
		v = P
		w = B
		x = 0
		goto a
	}
	f = an
	goto j
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	C = bg
	ai = bh
	goto H
P:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = Q
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	an = 0
	goto b
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	aj = bo
	goto J
K:
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = bq
	goto L
M:
	m.StepsLeft = b - 1
	bs = Fn3063(m, Q, C)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto P
	}
	al = bs
	goto N
O:
	an = al
	goto b
k:
	D = N
	goto l
m:
	if D != 0 {
		W = z
		X = D
		Y = A
		Z = B
		goto y
	}
	ao = 0
	goto n
p:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	o = ar
	n = base.B2i32(ar+1073741824 < 0)
	goto q
s:
	R = 0
	bK = m.G1
	if bK == 2 {
		goto Q
	}
	p = o
	at = R
	au = R
R:
	bS = m.G1
	if bS == 2 {
		goto S
	}
	av = R
T:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
	E = at
	F = au
V:
	b1 = m.G1
	ax = 0
	if base.B2i32(b1 == ax)|base.B2i32(av == ax) != 0 {
		goto W
	}
	g = E
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = 1
	cf = m.G1
	if cf == aC {
		q = e
		r = h
		s = k
		t = o
		u = l
		v = f
		w = n
		x = aC
		goto a
	}
	aD = aB
	goto t
Q:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	p = bP
	at = bQ
	au = bR
	goto R
Z:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aB = 0
	goto c
S:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	av = bY
	goto T
U:
	aw = p >> 31
	b0 = *(*int32)(unsafe.Add(a, _consts[36]))
	E = b0
	F = aw ^ p - aw
	goto V
W:
	T = 1
	m.StepsLeft = b - 1
	b2 = Fn3252(m, E, T, T)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == T {
		goto Z
	}
	g = b2
	goto X
Y:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U&16384 != 0 {
		goto aa
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	az = U
	aA = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aA
	if p < 0 {
		goto ac
	}
ad:
	aB = g
	goto c
aa:
	ay = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	az = ay
	aA = F
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = az & -8193
	goto ad
u:
	m.StepsLeft = b - 1
	Fn3075(m, f, l, G)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = e
		r = h
		s = k
		t = G
		u = l
		v = f
		w = n
		x = 2
		goto a
	}
	goto v
w:
	aE = k + 4
	H = l + 1
	aF = base.B2i32(H != i)
	if H != i {
		k = aE
		ap = aF
		l = H
		aq = n
		goto o
	}
	aG = aE
	aH = aF
	aI = H
	goto x
z:
	I = h
	goto A
B:
	aa = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	K = e
	ab = I
	aJ = aa
	aK = aa
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	aL = aa
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	ac = aJ
	ad = aK
aj:
	cE = m.G1
	aM = 0
	if base.B2i32(cE == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aN = K
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		q = e
		r = I
		s = W
		t = X
		u = Y
		v = f
		w = Z
		x = 3
		goto a
	}
	ae = aO
	goto C
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cq
	ab = cr
	aJ = ct
	aK = cs
	goto af
an:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ac
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aO = 0
	goto d
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aL = cA
	goto ah
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	cD = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = cD
	ad = cC
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn7527(m, ac, K, ab, ad)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	aN = cF
	goto al
am:
	aO = aN
	goto d
D:
	m.StepsLeft = b - 1
	cT = Fn4775(m, O, ae, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		q = ae
		r = I
		s = W
		t = X
		u = Y
		v = f
		w = Z
		x = 4
		goto a
	}
	goto E
F:
	m.StepsLeft = b
	return 0
}
func Fn7070(m *base.Module, l0 int32, l1 int32) int32 {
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
	aH = Fn7070(m, p, o)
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
	aQ = Fn7078(m, t, o, F)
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
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ba = *(*int32)(unsafe.Add(a, _consts[22]))
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	L = bb
	N = ba
	goto R
S:
	m.StepsLeft = b - 1
	bd = Fn7527(m, L, v, K, N)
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
	bt = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bw = Fn7939(m, 16833703, 7)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	goto Z
v:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bA
	y = e + 16
	goto w
x:
	ar = 1
	m.StepsLeft = b - 1
	bC = Fn8625(m, i, x, ar, y)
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
	bF = *(*int32)(unsafe.Add(a, _consts[75]))
	R = bF
	S = as
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16995800, e)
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
func Fn7340(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, c, h, G, i int32
	var H, ak, al, am, an, ao, ap, aq, k, ar, as, I, d, e, at, au int32
	var J, K, x, l, n, av, o, y, z, aw, L, ax, ay, N, az, O int32
	var aA, P, p, Q, R, S, q, r, A, aB, s, aC, T, aD, aE, aF int32
	var U, t, V, aG, W, X, Y, Z, B, u, v, w, aH, aI, aJ, C int32
	var D, E, F, aK, aL, aM, aN, aO, aP, j, aQ, aR, aS int32
	f = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	h = f
	G = f
	i = f
	H = f
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	k = f
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	d = G
	e = H
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	x = h
	l = d
	n = i
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	z = x
l:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(k == L) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	N = z
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	q = N
	r = l
	A = n
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	s = r
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	U = q
x:
	t = U
	V = s
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	u = t
	v = V
	w = A
a:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = af
	h = ag
	G = ah
	i = aj
	H = ai
	goto d
b:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = F
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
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
	k = aq
	goto f
g:
	as = m.G0
	I = as - 16
	m.G0 = I
	d = base.B2i32(c == 0)
	e = I
	goto h
i:
	if d != 0 {
		u = h
		v = d
		w = i
		goto a
	}
	if c&3 != 0 {
		u = h
		v = d
		w = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		u = h
		v = d
		w = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	x = K
	l = K
	n = J
	goto j
k:
	o = x
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18081180 {
		N = o
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if y != 0 {
		o = y
		goto D
	}
	z = y
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18081180)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		C = z
		D = l
		E = n
		F = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if n&1 != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aA
F:
	p = *(*int32)(unsafe.Add(a, uint32(P+12)))
	Q = p + 4081
	R = int32(uint32(Q*-862048943)>>15) | Q*1520566272 ^ p
	S = int32(uint32(R*461845907)>>21) | R*967612416
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	q = S
	r = base.B2i32(p == 0)
	A = p
	goto r
E:
	P = O
	goto F
s:
	if r != 0 {
		t = q
		V = r
		goto y
	}
	s = e + 12
	goto t
u:
	m.StepsLeft = b - 1
	Fn7304(m, c, 4118, s)
	a = m.M
	b = m.StepsLeft
	T = 1
	aD = m.G1
	if aD == T {
		C = q
		D = s
		E = A
		F = T
		goto b
	}
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = aF
	goto x
z:
	W = 16
	X = (int32(uint32(t)>>(uint(W)%32)) ^ t) * -2048144789
	Y = (int32(uint32(X)>>13) ^ X) * -1028477387
	Z = int32(uint32(Y)>>(uint(W)%32)) ^ Y
	m.G0 = e + 16
	B = 1
	m.StepsLeft = b
	return (Z&1073741823|int32(uint32(Z)>>(uint(B)%32))&1073741824)<<(uint(B)%32) | B
A:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		C = u
		D = v
		E = w
		F = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(J+8)))
	m.StepsLeft = b - 1
	ar = Fn8587(m, aq)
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
	Fn7564(m, d)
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
	Fn7367(m, d, i)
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
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	t = aF
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16897180, 0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	u = aK
	goto F
G:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16841588, 0)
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
	Fn4103(m, d)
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
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ai, aj, ak, al, am, g, an, ao, ap, aq, ar, z, A, B, L int32
	var l, as, at, au, av, aw, ax, ay, e, az, aA, n, o, c, aB, N int32
	var C, aC, aD, aE, aF, aG, O, aH, aI, p, P, aJ, aK, aL, aM, aN int32
	var aO, aP, Q, aQ, R, d, S, aR, aS, aT, T, aU, aV, D, aW, U int32
	var aX, aY, aZ, a0, a1, a2, a3, V, a4, a5, a6, W, a7, X, a8, a9 int32
	var q, ba, Y, bb, bc, bd, be, bf, Z, bg, bh, r, aa, bi, E, bj int32
	var bk, bl, bm, bn, bo, bp, bq, ab, br, bs, F, bt, ac, bu, bv, G int32
	var bw, bx, by, bz, bA, bB, ad, bC, bD, bE, ae, af, bF, f, bG, bH int32
	var s, bI, bJ, H, bK, t, I, bL, bM, bN, u, ag, bO, bP, ah, bQ int32
	var v, w, bR, bS, bT, bU, x, J, bV, bW, bX, K, bY, bZ, b0, h int32
	var i, j, b1, b2, b3, b4, b5, b6, k, b7, b8, b9 int32
	y = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	z = l0
	A = l1
	B = l2
	L = y
	l = y
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	e = y
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	o = z
	c = L
l:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(e == N) != 0 {
		goto m
	}
	X = o
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	q = X
p:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	f = q
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	s = l
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	t = f
	I = s
v:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	v = t
	w = I
z:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	x = v
	J = w
b:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	K = x
E:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	b0 = m.G1
	if b0 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = an
	A = ar
	B = ao
	L = ap
	l = aq
	goto h
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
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
	e = ay
	goto j
k:
	aA = m.G0
	n = aA - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	o = n + 12
	c = n
	goto l
m:
	C = 0
	aC = m.G1
	if aC == 2 {
		goto I
	}
	p = o
	P = C
J:
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	Q = C
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	d = P
	S = C
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
P:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(Q == T) != 0 {
		goto Q
	}
	D = d
R:
	aW = m.G1
	if aW == 0 {
		goto S
	}
T:
	U = D
U:
	aX = m.G1
	if aX == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = m.G1
	if a7 == 1 {
		h = o
		i = l
		j = 0
		goto a
	}
	X = W
	goto n
I:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	p = aH
	P = aI
	goto J
W:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = d
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	W = 0
	goto c
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Q = aP
	goto L
M:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	d = R
	S = base.B2i32(R == 0)
	goto N
O:
	if S != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&31 == 5 {
		U = d
		goto U
	}
d:
	goto P
Q:
	m.StepsLeft = b - 1
	aU = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto W
	}
	D = aU
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	goto T
V:
	W = U
	goto c
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = a9
	goto p
q:
	Y = 0
	bb = m.G1
	if bb == 2 {
		goto X
	}
	r = q
	aa = Y
Y:
	bi = m.G1
	if bi != 0 {
		goto Z
	}
	E = 0
aa:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto ab
	}
	ab = Y
ac:
	if base.B2i32(bj == 0)|base.B2i32(ab == 0) != 0 {
		goto ad
	}
	F = r
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bF = m.G1
	if bF == af {
		h = q
		i = l
		j = af
		goto a
	}
	f = ae
	goto r
ag:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = E
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	ae = 0
	goto e
X:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	r = bg
	aa = bh
	goto Y
Z:
	E = aa
	goto aa
ab:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = bq
	goto ac
ad:
	m.StepsLeft = b - 1
	br = Fn3568(m, r)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ag
	}
	F = br
	goto ae
af:
	if F < 0 {
		G = E
		goto f
	}
	ac = F & 16777215
	bu = *(*int32)(unsafe.Add(a, _consts[29]))
	if bu <= ac {
		G = 0
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[30])))
	G = bv
f:
	ae = G
	goto e
s:
	bH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	s = base.B2i32(bH != 1)
	goto t
u:
	if s != 0 {
		x = f
		J = s
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	H = bJ & 1
	if H != 0 {
		x = f
		J = H
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = bK
	I = H
	goto v
w:
	m.StepsLeft = b - 1
	Fn7564(m, t)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = t
		i = I
		j = 2
		goto a
	}
	goto x
y:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = u + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if bO&32 != 0 {
		goto ah
	}
	ah = ag
ai:
	bQ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = u
	w = ah + bQ
	goto z
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bP
	goto ai
A:
	m.StepsLeft = b - 1
	Fn7445(m, v, w, A, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = v
		i = w
		j = 3
		goto a
	}
	goto B
C:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return bU
D:
	bW = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	bX = *(*int32)(unsafe.Add(a, _consts[86]))
	K = bX
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16816984, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		h = K
		i = J
		j = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7602(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, e, aj, ak, al, am, b, H, I, f, an int32
	var ao, ap, aq, ar, as, at, g, au, av, J, K, t, h, aw, L, u int32
	var ax, N, ay, az, i, aA, j, aB, O, k, l, aC, P, Q, n, o int32
	var aD, R, aE, aF, S, aG, T, p, aH, U, V, W, aI, aJ, v, aK int32
	var aL, aM, X, q, r, w, aN, aO, aP, x, aQ, aR, Y, Z, y, aa int32
	var aS, z, A, aT, aU, ab, ac, aV, aW, B, aX, ad, C, aY, D, E int32
	var F, G, aZ, a0, a1, a2, a3, a4, s, a5, a6, a7 int32
	d = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	b = l0
	H = d
	I = d
	f = d
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	g = d
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	t = H
	h = I
j:
	aw = m.G1
	if h != 0 {
		goto k
	}
	L = 1
l:
	u = 0
	ax = m.G1
	if base.B2i32(ax == u)|base.B2i32(g == u) != 0 {
		goto m
	}
	N = u
n:
	if N != 0 {
		goto o
	}
	i = t
p:
	aA = m.G1
	if aA != 0 {
		goto q
	}
	j = 1
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	k = i
	l = j
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	n = k
	o = l
v:
	aD = m.G1
	if n != 0 {
		goto w
	}
	R = 1
x:
	if R != 0 {
		goto y
	}
	p = o
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	q = n
	r = p
	w = f
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	x = q
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	Z = r
F:
	y = x
	aa = Z
G:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	z = y
	A = aa
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	ad = A
K:
	C = ad
b:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aj
	H = am
	I = ak
	f = al
	goto f
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	g = at
	goto h
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	J = 127
	K = int32(uint32(av)>>22) & J
	t = K
	h = base.B2i32(K != J)
	goto j
k:
	L = aw
	goto l
m:
	N = L
	goto n
o:
	m.StepsLeft = c - 1
	ay = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		D = t
		E = h
		F = f
		G = 0
		goto a
	}
	i = ay
	goto p
q:
	j = h
	goto r
s:
	switch i {
	case 0, 2:
		C = j
		goto b
	case 1:
	default:
		z = i
		A = j
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	k = O & 3145728
	l = O
	goto t
u:
	if k != 0 {
		y = k
		aa = l
		goto G
	}
	P = 127
	Q = int32(uint32(l)>>22) & P
	n = base.B2i32(Q != P)
	o = Q
	goto v
w:
	R = aD
	goto x
y:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	T = o
N:
	p = T
	goto z
M:
	m.StepsLeft = c - 1
	aF = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	S = 1
	aG = m.G1
	if aG == S {
		D = n
		E = o
		F = f
		G = S
		goto a
	}
	T = aF
	goto N
A:
	U = b + 16
	V = 0
	if p < V {
		v = V
		goto c
	}
	W = p & 16777215
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	if aI <= W {
		v = 0
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[30])))
	v = aJ
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aL&32 != 0 {
		goto O
	}
	X = U
P:
	q = X
	r = v
	w = aK
	goto B
O:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	X = aM
	goto P
C:
	m.StepsLeft = c - 1
	aO = Fn7540(m, q, w, r)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		D = q
		E = r
		F = w
		G = 2
		goto a
	}
	x = aO
	goto D
E:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aR&-3145729 | x
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = Y
	goto F
H:
	m.StepsLeft = c
	return base.B2i32(y == 1048576)
J:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU&3145728 == 1048576 {
		C = A
		goto b
	}
	ab = 0
	if z < ab {
		B = ab
		goto d
	}
	ac = z & 16777215
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	if aV <= ac {
		B = 0
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[30])))
	B = aW
d:
	aX = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ad = base.B2i32(aX == 1)
	goto K
L:
	m.StepsLeft = c
	return C
}
func Fn7957(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, Z, aa, ab, ac, ad, l, ae, af, ag, ah, d, D, E, F, ai int32
	var aj, ak, al, am, an, ao, h, ap, aq, G, H, w, b, i, ar, n int32
	var as, I, at, x, J, au, y, z, av, K, L, aw, ax, ay, az, aA int32
	var aB, aC, e, aD, aE, aF, aG, aH, aI, aJ, N, aK, O, aL, aM, aN int32
	var P, aO, aP, Q, R, aQ, aR, aS, aT, aU, aV, S, aW, aX, aY, aZ int32
	var a0, T, a1, f, a2, U, o, g, a3, a4, V, a5, A, a6, a7, a8 int32
	var W, p, j, q, a9, X, Y, B, ba, bb, C, bc, bd, be, r, s int32
	var t, u, bf, bg, bh, bi, bj, bk, v, bl, bm, bn int32
	k = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	d = l0
	D = k
	E = k
	F = k
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	h = k
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	w = D
	b = E
	i = F
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	n = w
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	z = n
o:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(h == K) != 0 {
		goto p
	}
	f = z
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	U = b
s:
	o = f
	g = U
t:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	A = d
v:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	W = o
x:
	p = A
	j = W
	q = g
b:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	X = p
	Y = j
	B = q
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
	C = X
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ae
	D = ah
	E = af
	F = ag
	goto g
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = u
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = c
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto i
j:
	aq = m.G0
	G = aq - 16
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	w = base.B2i32(H&255 != 14)
	b = H
	i = G
	goto k
l:
	if w != 0 {
		n = base.B2i32(b == 0)
		goto m
	}
	p = d
	j = int32(uint32(b) >> 8)
	q = b
	goto b
n:
	if n != 0 {
		y = n
		goto c
	}
	I = b & 3
	if I != 0 {
		y = I
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	x = at&31 - 5
	switch x {
	case 0:
		o = x
		g = b
		goto t
	default:
		y = x
	case 15:
		goto F
	}
c:
	z = y
	goto o
F:
	J = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if J&-15 != 0 {
		p = d
		j = J
		q = b
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	p = d
	j = 0
	q = b
	goto b
p:
	L = 0
	aw = m.G1
	if aw == 2 {
		goto G
	}
	e = b
H:
	aD = m.G1
	if aD == 2 {
		goto I
	}
	N = L
J:
	aK = m.G1
	if aK != 0 {
		goto K
	}
	O = base.B2i32(e == 0)
L:
	aL = m.G1
	if aL == 0 {
		goto M
	}
N:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(N == P) != 0 {
		goto O
	}
	Q = e
P:
	R = Q
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a1 = m.G1
	if a1 == 1 {
		r = d
		s = z
		t = b
		u = 0
		goto a
	}
	f = T
	goto q
G:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto H
S:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + S
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + S
	T = 0
	goto d
I:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto J
K:
	O = L
	goto L
M:
	if O != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM&31 == 5 {
		R = e
		goto Q
	}
e:
	goto N
O:
	m.StepsLeft = c - 1
	aO = Fn6096(m, e, 5, 16860765, 3377)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto S
	}
	Q = aO
	goto P
R:
	T = R
	goto d
r:
	if f == 2 {
		X = d
		Y = f
		B = b
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	U = f
	goto s
u:
	m.StepsLeft = c - 1
	a4 = Fn7931(m, g, 0)
	a = m.M
	c = m.StepsLeft
	V = 1
	a5 = m.G1
	if a5 == V {
		r = d
		s = o
		t = g
		u = V
		goto a
	}
	A = a4
	goto v
w:
	m.StepsLeft = c - 1
	a7 = Fn7958(m, g)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		r = A
		s = o
		t = g
		u = 2
		goto a
	}
	W = a7
	goto x
y:
	m.G0 = i + 16
	m.StepsLeft = c
	return j
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	bb = *(*int32)(unsafe.Add(a, _consts[59]))
	C = bb
	goto B
C:
	m.StepsLeft = c - 1
	Fn3993(m, C, 16860708, i)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		r = C
		s = Y
		t = B
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, i, Q, R, S, T, U, e, c, B, j int32
	var k, V, W, X, Y, Z, aa, ab, l, ac, ad, x, y, d, ae, af int32
	var C, D, E, f, g, ag, z, F, ah, G, ai, aj, ak, H, al, I int32
	var p, am, J, an, ao, q, ap, aq, ar, A, as, n, r, s, at, au int32
	var av, t, u, v, w, aw, ax, ay, az, aA, aB, o, aC, aD, aE int32
	var aF int64
	h = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	e = l0
	c = l1
	B = h
	j = h
	k = h
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = h
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	y = h
	d = B
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	E = y
	f = j
	g = k
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(l == G) != 0 {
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
	p = c
r:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	ao = m.G1
	if ao != 0 {
		goto u
	}
	q = d + 8
v:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	A = q
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	n = A
	r = f
	s = g
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
A:
	av = m.G1
	if av == 0 {
		goto B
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = Q
	c = R
	B = S
	j = U
	k = T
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
	o = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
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
	l = ab
	goto f
g:
	ad = m.G0
	x = ad - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	y = base.B2i32(c == 0)
	d = x
	goto h
i:
	if y != 0 {
		n = c
		r = j
		s = k
		goto b
	}
	if c&3 != 0 {
		n = c
		r = j
		s = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 12 {
		n = c
		r = j
		s = k
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	f = D
	g = C
	goto j
k:
	z = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 18085408 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if F != 0 {
		z = F
		goto C
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, f, 18085408)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		t = c
		u = f
		v = g
		w = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = c + 20
	if g&1 != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(e+32)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	p = d + 8
	goto r
D:
	I = H
	goto E
s:
	m.StepsLeft = b - 1
	Fn8070(m, p)
	a = m.M
	b = m.StepsLeft
	J = 1
	an = m.G1
	if an == J {
		t = p
		u = f
		v = g
		w = J
		goto a
	}
	goto t
u:
	q = p
	goto v
w:
	m.StepsLeft = b - 1
	aq = Fn4149(m, e, 4408, e, 4414, q)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		t = q
		u = f
		v = g
		w = 2
		goto a
	}
	A = aq
	goto x
y:
	m.G0 = d + 32
	m.StepsLeft = b
	return A
z:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16820694)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		t = n
		u = r
		v = s
		w = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8081(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, d, J, K int32
	var L, i, j, aj, ak, al, am, an, ao, ap, p, aq, ar, N, O, c int32
	var g, q, as, at, P, Q, y, k, l, au, r, z, A, av, R, aw int32
	var ax, S, ay, T, az, B, U, V, n, s, t, aA, aB, aC, W, aD int32
	var X, C, aE, u, o, v, w, x, aF, aG, aH, D, E, F, G, H int32
	var I, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ int32
	var aR int64
	e = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	d = l0
	J = e
	K = e
	L = e
	i = e
	j = e
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	p = e
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	c = J
	g = K
	q = L
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	y = g
	k = i
	l = j
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	A = y
l:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(p == R) != 0 {
		goto m
	}
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	S = A
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	n = d
	s = c
	t = S
r:
	aA = m.G1
	if aA|t == 0 {
		C = n >> 1
		goto s
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	X = n
u:
	C = X
s:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	u = C
	o = s
	v = t
	w = k
	x = l
a:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ad
	J = ai
	K = ae
	L = af
	i = ag
	j = ah
	goto d
b:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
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
	p = ap
	goto f
g:
	ar = m.G0
	N = ar - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	c = O
	g = base.B2i32(O == 0)
	q = N
	goto h
i:
	if g != 0 {
		u = d
		o = c
		v = g
		w = i
		x = j
		goto a
	}
	if c&3 != 0 {
		u = d
		o = c
		v = g
		w = i
		x = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		u = d
		o = c
		v = g
		w = i
		x = j
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	y = Q
	k = P
	l = Q
	goto j
k:
	r = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18085408 {
		S = r
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if z != 0 {
		r = z
		goto z
	}
	A = z
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18085408)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		D = d
		E = c
		F = A
		G = k
		H = l
		I = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	if k&1 == 0 {
		goto A
	}
	B = T
B:
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	aR = *(*int64)(unsafe.Add(a, uint32(U+32)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = aR
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = V
	s = B
	t = base.B2i32(V&1 == 0)
	goto r
A:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	B = az
	goto B
t:
	m.StepsLeft = b - 1
	aC = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	W = 1
	aD = m.G1
	if aD == W {
		D = n
		E = s
		F = t
		G = k
		H = l
		I = W
		goto b
	}
	X = aC
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	m.G0 = q + 16
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn4020(m, o, 16820694)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		D = u
		E = o
		F = v
		G = w
		H = x
		I = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8114(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, f, ab, E int32
	var ac, ad, F, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX, ae, af, t int32
	var u, j, aY, ag, aZ, ah, k, a0, a1, a2, a3, a4, v, a5, a6, a7 int32
	var a8, c, ai, l, n, a9, ba, bb, bc, bd, be, bf, w, bg, bh, G int32
	var H, g, bi, bj, aj, ak, al, o, p, bk, I, am, bl, an, bm, bn int32
	var bo, ao, bp, ap, J, K, bq, L, br, bs, N, bt, q, x, y, bu int32
	var bv, bw, O, P, Q, R, bx, by, bz, bA, bB, bC, z, bD, bE, bF int32
	var aq, bG, ar, bH, bI, as, d, A, r, bJ, at, S, bK, bL, au, B int32
	var bM, bN, av, bO, bP, bQ, aw, ax, ay, bR, az, bS, bT, bU, bV, T int32
	var U, V, W, bW, bX, bY, bZ, b0, b1, h, b2, b3, b4 int32
	var b5, X, aA, b6, Y, C, D, aB, aC, Z, aD, aa int64
	_ = bN
	i = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	f = l0
	ab = i
	E = i
	ac = i
	ad = i
	F = i
	X = 0
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	s = i
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	t = ab
	u = ac
	j = ad
j:
	aY = m.G1
	if t != 0 {
		goto k
	}
	ag = 1
l:
	if ag != 0 {
		goto m
	}
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aJ
	ab = aO
	E = aK
	ac = aL
	ad = aM
	F = aN
	X = b5
	goto f
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = W
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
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
	s = aV
	goto h
i:
	aX = m.G0
	ae = aX - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, uint32(f+144)))
	t = base.B2i32(af&-3 == 0)
	u = ae
	j = af
	goto j
k:
	ag = aY
	goto l
m:
	aZ = m.G1
	ah = 0
	if base.B2i32(aZ == ah)|base.B2i32(s == ah) != 0 {
		goto q
	}
	ar = t
r:
	bH = m.G1
	if bH == 0 {
		goto s
	}
	d = ar
	A = E
	r = F
	Y = X
t:
	bJ = m.G1
	if A != 0 {
		goto u
	}
	at = 1
v:
	if at != 0 {
		goto w
	}
	ay = A
	Z = Y
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
z:
	az = ay
	aD = Z
A:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
E:
	goto n
q:
	k = 0
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	c = j
	ai = k
	l = k
	n = k
G:
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	w = k
I:
	bg = m.G1
	if bg == 0 {
		goto J
	}
	H = k
	g = ai
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	al = H
	o = l
	p = n
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
O:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(w == an) != 0 {
		goto P
	}
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	K = c
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(w == 1) != 0 {
		goto V
	}
	N = K
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	q = N
	x = o
	y = p
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(w == 2) != 0 {
		goto Y
	}
Z:
	bw = m.G1
	if bw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bG = m.G1
	if bG == 1 {
		T = t
		U = E
		V = F
		aa = X
		W = 0
		goto a
	}
	ar = aq
	goto r
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = a5
	ai = a6
	l = a8
	n = a7
	goto G
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = R
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	aq = 0
	goto d
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	w = bf
	goto I
J:
	bh = m.G0
	G = bh - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = base.B2i32(c == 0)
	g = G
	goto K
L:
	if H != 0 {
		q = c
		x = l
		y = n
		goto b
	}
	if c&3 != 0 {
		q = c
		x = l
		y = n
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 12 {
		q = c
		x = l
		y = n
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	al = ak
	o = ak
	p = aj
	goto M
N:
	I = al
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 18084512 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if am != 0 {
		I = am
		goto ab
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18084512)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		O = c
		P = o
		Q = p
		R = 0
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ao = c + 20
	if p&1 != 0 {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bp
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	K = J
	goto U
ac:
	ap = ao
	goto ad
V:
	L = 1
	m.StepsLeft = b - 1
	br = Fn8019(m, g, L)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == L {
		O = K
		P = o
		Q = p
		R = L
		goto c
	}
	N = br
	goto W
X:
	m.G0 = g + 16
	aq = N
	goto d
Y:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16782526)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		O = q
		P = x
		Q = y
		R = 2
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bI = *(*int32)(unsafe.Add(a, _consts[61]))
	aA = *(*int64)(unsafe.Add(a, uint32(bI+192)))
	as = f + 152
	b6 = *(*int64)(unsafe.Add(a, uint32(as)))
	d = f + 132
	A = base.B2i32(aA != b6)
	r = as
	Y = aA
	goto t
u:
	at = bJ
	goto v
w:
	S = A
	C = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto af
	}
	B = S
ag:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(s == 1) != 0 {
		goto ah
	}
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	ax = B
	aC = C
ak:
	ay = ax
	Z = aC
	goto x
af:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == bL {
		az = S
		aD = C
		goto A
	}
	au = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	B = au
	goto ag
ah:
	m.StepsLeft = b - 1
	bN = Fn8029(m, B, j, 2)
	a = m.M
	b = m.StepsLeft
	av = 1
	bO = m.G1
	if bO == av {
		T = d
		U = B
		V = r
		aa = C
		W = av
		goto a
	}
	goto ai
aj:
	bQ = *(*int32)(unsafe.Add(a, _consts[61]))
	D = *(*int64)(unsafe.Add(a, uint32(bQ+192)))
	aB = *(*int64)(unsafe.Add(a, uint32(r)))
	aw = base.B2i32(D == aB)
	if D == aB {
		S = aw
		C = D
		goto ae
	}
	ax = aw
	aC = D
	goto ak
y:
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	*(*int32)(unsafe.Add(a, uint32(f+136))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto z
B:
	m.StepsLeft = b - 1
	Fn8027(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		T = d
		U = az
		V = r
		aa = aD
		W = 2
		goto a
	}
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(f+140))) = 8589934592
	goto E
o:
	m.G0 = u + 16
	goto p
}
func Fn8417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, g, Q, e, l, R, f, S, n, v, w, x, d, T, o int32
	var c, h, y, z, A, B, C, p, D, q, i, r, E, j, F, s int32
	var G, H, t, k, U, I, u int32
	var J, K, V, W, L, N int64
	_ = R
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O == 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if Q != 0 {
		goto a
	}
	if 1 < g {
		goto a
	}
f:
	m.StepsLeft = b - 1
	e = Fn9848(m, 24)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	J = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e+12))) = J
	*(*int64)(unsafe.Add(a, uint32(e+4))) = J
	m.StepsLeft = b
	return e
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = base.B2i32(l < g)
	if l < g {
		goto h
	}
	f = l0
i:
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l < g {
		goto j
	}
	n = l1
k:
	v = 16
	w = *(*int32)(unsafe.Add(a, uint32(n+v)))
	x = *(*int32)(unsafe.Add(a, uint32(f+v)))
	d = w + x
	T = *(*int32)(unsafe.Add(a, uint32(f+8)))
	o = S + base.B2i32(T < d)
	m.StepsLeft = b - 1
	c = Fn9848(m, int32(int64(int32(4)<<(uint(o)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(1) << (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+4))) = o
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	h = c + 20
	y = d << 2
	if uint32(h+y) <= uint32(h) {
		goto b
	}
	z = y + c + 20
	A = c + 24
	if uint32(A) < uint32(z) {
		goto m
	}
	B = A
n:
	C = (B-c-21)&-4 + 4
	if C == 0 {
		goto b
	}
	base.MemoryFill(m, h, int32(0), C)
b:
	p = n + 20
	D = p + w<<2
	if uint32(p) < uint32(D) {
		goto o
	}
p:
	if d <= 0 {
		u = d
		goto c
	}
	t = d<<2 + c + 16
	k = d
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U != 0 {
		u = k
		goto c
	}
	I = 1
	if I < k {
		t = t - 4
		k = k - I
		goto q
	}
	u = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	m.StepsLeft = b
	return c
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if P < 2 {
		goto f
	}
	goto e
g:
	m.StepsLeft = b
	return 0
h:
	f = l1
	goto i
j:
	n = l0
	goto k
l:
	m.StepsLeft = b
	return 0
m:
	B = z
	goto n
o:
	q = f + 20
	i = h
	r = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto s
	}
t:
	G = 4
	H = r + G
	if uint32(H) < uint32(D) {
		i = i + G
		r = H
		goto r
	}
	goto p
s:
	j = 0
	K = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = j + i
	V = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(j+q))))
	L = K + V + W*base.I64_extend_i32_u(E)
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(L)
	N = int64(uint64(L) >> 32)
	s = j + 4
	if uint32(q+s) < uint32(q+x<<2) {
		j = s
		K = N
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(s+i))) = uint32(N)
	goto t
}
func Fn8538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, d, ag, ah, ai, aj, ak, al, am, an, g int32
	var c, w, l, n, L, N, x, ao, ap, aq, ar, as, at, au, o, av int32
	var aw, y, ax, O, p, h, e, ay, P, az, aA, i, aB, q, aC, Q int32
	var aD, aE, r, s, aF, aG, R, aH, S, j, z, aI, T, U, aJ, aK int32
	var A, B, C, aL, aM, aN, aO, aP, aQ, t, aR, aS, aT, aU, u, D int32
	var E, F, aV, aW, aX, aY, aZ, a0, a1, a2, V, W, a3, a4, X, a5 int32
	var a6, a7, a8, a9, ba, bb, v, bc, bd, be, Y, bf, Z, bg, bh, bi int32
	var aa, bj, G, H, I, J, K, bk, bl, bm, bn, bo, bp, f, bq, br int32
	var bs int32
	_ = bh
	k = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	g = l0
	c = l1
	w = l2
	l = l3
	n = l4
	L = k
	N = k
	x = k
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	o = k
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	p = w
	h = L
	e = N
i:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(o == P) != 0 {
		goto j
	}
	i = p
k:
	aB = m.G1
	if aB != 0 {
		goto l
	}
	q = base.B2i32(i != 10)
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	r = i
	s = e
o:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	S = r
q:
	j = S
	z = s
b:
	aI = m.G1
	if base.B2i32(aI == 0)&base.B2i32(j != 10) != 0 {
		aa = j
		goto r
	}
	T = j
	U = z
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	B = c
	C = T
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
	Z = C
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
y:
	aa = Z
r:
	bj = m.G1
	if bj == 0 {
		goto z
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
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ag
	c = an
	w = ah
	l = ai
	n = aj
	L = ak
	N = al
	x = am
	goto e
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = K
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 32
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
	o = au
	goto g
h:
	aw = m.G0
	y = aw - 16
	m.G0 = y
	ax = *(*int32)(unsafe.Add(a, _consts[87]))
	if ax != g {
		goto A
	}
	O = 0
B:
	p = y + 8
	h = y
	e = O
	goto i
A:
	O = w
	goto B
j:
	m.StepsLeft = b - 1
	az = Fn8436(m, g, c, e, l, n, p)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		G = c
		H = p
		I = e
		J = x
		K = 0
		goto a
	}
	i = az
	goto k
l:
	q = x
	goto m
n:
	if q != 0 {
		j = i
		z = e
		goto b
	}
	if e != 0 {
		j = i
		z = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = base.B2i32(Q&31 != 3)
	if Q&31 != 3 {
		T = aD
		U = e
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, _consts[87]))
	r = aE
	s = h + 8
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn8436(m, r, c, 0, l, n, s)
	a = m.M
	b = m.StepsLeft
	R = 1
	aH = m.G1
	if aH == R {
		G = c
		H = r
		I = s
		J = q
		K = R
		goto a
	}
	S = aG
	goto q
t:
	if c&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aK = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	A = aK
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	B = h + 12
	C = A
	goto u
C:
	A = c<<8 | 14
	goto D
v:
	aM = m.G1
	if aM == 2 {
		goto E
	}
	u = g
	D = 2945
	E = 1
	F = B
F:
	aV = m.G1
	aW = m.G1
	if aW == 2 {
		goto G
	}
	V = 0
H:
	if base.B2i32(aV == 0)|base.B2i32(V == 0) != 0 {
		goto I
	}
	X = u
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		G = B
		H = C
		I = U
		J = q
		K = 2
		goto a
	}
	Z = Y
	goto w
E:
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
	u = aR
	D = aS
	E = aT
	F = aU
	goto F
L:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = F
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	Y = 0
	goto c
G:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	V = a2
	goto H
I:
	W = 1
	m.StepsLeft = b - 1
	a3 = Fn8649(m, u, D, E, F, W)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == W {
		goto L
	}
	X = a3
	goto J
K:
	Y = X
	goto c
x:
	bh = 18728168
	bi = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bi + 1
	goto y
z:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4467(m, g, i)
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
	Fn4467(m, g, e)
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
	Fn4467(m, g, r)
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
func Fn8889(m *base.Module, l0 int32) int32 {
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
	n = 16804078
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
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	c = A
	B = aB
	goto v
w:
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aE = *(*int32)(unsafe.Add(a, uint32(D+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	if aD == aF {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	aG = *(*int32)(unsafe.Add(a, _consts[90]))
	o = aG
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16819710, c)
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
	bb = *(*int32)(unsafe.Add(a, _consts[89]))
	g = bb
	goto I
J:
	K = 0
	m.StepsLeft = b - 1
	bd = Fn6416(m, g, K)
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
	s = 2289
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
	bL = Fn4592(m, 12)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto W
	}
	d = bL
	goto U
V:
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	bO = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+156)))
	if bP != 0 {
		goto X
	}
	t = 18720288
Y:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	m.G0 = i + 16
	goto e
X:
	t = 18720284
	goto Y
p:
	m.StepsLeft = b
	return 2
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, l, h int32
	var aa, ab, ac, ad, ae, aO, aP, aQ, aR, aS, aT, aU, q, aV, aW, A int32
	var af, B, ag, C, ah, aX, aY, r, D, E, F, G, aZ, a0, a1, ai int32
	var a2, a3, a4, a5, a6, a7, a8, s, a9, ba, bb, bc, bd, be, bf, bg int32
	var aj, bh, bi, ak, bj, bk, bl, bm, bn, bo, al, bp, bq, br, bs, bt int32
	var am, bu, c, bv, bw, bx, an, by, bz, n, bA, H, I, bB, J, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, bM, d, t, K, L, N int32
	var O, bN, bO, bP, bQ, bR, bS, bT, u, bU, v, bV, bW, ao, bX, ap int32
	var bY, w, aq, x, o, p, bZ, ar, b0, b1, e, b2, b3, y, as, P int32
	var b4, b5, at, b6, au, z, av, aw, ax, b7, b8, b9, Q, R, S, T int32
	var U, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, ay, cj, az, ck, aA int32
	var aB, V, W, X, Y, cl, cm, cn, co, cp, cq, g, cr, cs, ct int32
	var Z int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	l = l0
	h = l1
	aa = l2
	ab = k
	ac = k
	ad = k
	ae = k
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	q = k
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = aa
	D = ab
	E = ac
	F = ad
	G = ae
m:
	aZ = m.G1
	if aZ|r == 0 {
		goto n
	}
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
	c = r
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	n = c
c:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	H = l
	I = h
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	az = n
y:
	ck = m.G1
	if ck == 0 {
		goto z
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
	l = aH
	h = aN
	aa = aI
	ab = aJ
	ac = aK
	ad = aL
	ae = aM
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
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
	q = aU
	goto k
l:
	aW = m.G0
	A = aW - 16
	m.G0 = A
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	ag = B + 8
	C = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 28
	ah = C + 32
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	r = base.B2i32(af != 2)
	D = af
	E = A
	F = B
	G = aX
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, _consts[91]))
	n = a0
	goto c
o:
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	s = D
B:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto C
	}
	aj = 0
D:
	if base.B2i32(a9 == 0)|base.B2i32(aj == 0) != 0 {
		goto E
	}
	ak = s
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		V = l
		W = h
		X = r
		Y = 0
		goto a
	}
	c = am
	goto p
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	s = a8
	goto B
H:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + al
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + al
	am = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aj = bg
	goto D
E:
	m.StepsLeft = b - 1
	bh = Fn6094(m, s, 8, 16857692, 3409)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto H
	}
	ak = bh
	goto F
G:
	am = ak
	goto d
q:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw&31 == 8 {
		n = c
		goto c
	}
e:
	goto r
s:
	m.StepsLeft = b - 1
	Fn3996(m, c, 8)
	a = m.M
	b = m.StepsLeft
	an = 1
	by = m.G1
	if by == an {
		V = l
		W = h
		X = c
		Y = an
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	H = l - 1
	I = h + 4
	goto w
x:
	J = 0
	bC = m.G1
	if bC == 2 {
		goto I
	}
	d = n
	t = H
	K = I
	L = 1
	N = J
	O = J
J:
	bN = m.G1
	if bN == 2 {
		goto K
	}
	u = J
L:
	bU = m.G1
	if bU != 0 {
		goto M
	}
	v = base.B2i32(L == 0)
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	x = v
	o = N
	p = O
P:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(u == ar) != 0 {
		goto Q
	}
	e = x
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	P = o
T:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(u == 1) != 0 {
		goto U
	}
	au = d
V:
	z = au
	av = e
	aw = P
	ax = p
W:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(u == 2) != 0 {
		goto X
	}
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		V = H
		W = I
		X = n
		Y = 2
		goto a
	}
	az = ay
	goto y
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bH
	t = bM
	K = bI
	L = bJ
	N = bK
	O = bL
	goto J
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	ay = 0
	goto f
K:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	u = bT
	goto L
M:
	v = L
	goto N
O:
	if v != 0 {
		z = d
		av = v
		aw = N
		ax = O
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao&32768 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = bX
ab:
	bY = base.I32_div_s(t, int32(2))
	w = ap + bY
	if 4 < uint32(w) {
		goto g
	}
	if uint32(w) <= 2 {
		goto g
	}
	aq = w<<3 + 20
ac:
	x = aq
	o = w
	p = bW
	goto P
g:
	aq = 40
	goto ac
aa:
	ap = int32(uint32(ao)>>16) & 15
	goto ab
Q:
	m.StepsLeft = b - 1
	b0 = Fn4463(m, p, 8, x)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		Q = d
		R = x
		S = o
		T = p
		U = 0
		goto b
	}
	e = b0
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(o) {
		goto ad
	}
	as = o
ae:
	P = as
	goto T
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 | 32768
	y = e + 16
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(y))) = Z
	as = y
	goto ae
U:
	m.StepsLeft = b - 1
	b5 = Fn4746(m, e, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	b6 = m.G1
	if b6 == at {
		Q = d
		R = e
		S = P
		T = p
		U = at
		goto b
	}
	au = b5
	goto V
X:
	m.StepsLeft = b - 1
	Fn4800(m, t, K, z)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Q = z
		R = av
		S = aw
		T = ax
		U = 2
		goto b
	}
	goto Y
Z:
	ay = z
	goto f
z:
	aA = F + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = G
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB - 28
	m.G0 = E + 16
	m.StepsLeft = b
	return az
}
func Fn8892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, l, h int32
	var aa, ab, ac, ad, ae, aO, aP, aQ, aR, aS, aT, aU, q, aV, aW, B int32
	var af, C, ag, D, ah, aX, aY, r, E, F, G, H, aZ, a0, a1, ai int32
	var a2, a3, a4, a5, a6, a7, a8, s, a9, ba, bb, bc, bd, be, bf, bg int32
	var aj, bh, bi, ak, bj, bk, bl, bm, bn, bo, al, bp, bq, br, bs, bt int32
	var am, bu, c, bv, bw, bx, an, by, bz, n, bA, I, J, bB, t, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, bK, bL, bM, d, u, K, L, N int32
	var O, bN, bO, bP, bQ, bR, bS, bT, v, bU, w, bV, bW, ao, bX, ap int32
	var bY, x, aq, y, o, p, bZ, ar, b0, b1, e, b2, b3, z, as, P int32
	var b4, b5, at, b6, au, A, av, aw, ax, b7, b8, b9, Q, R, S, T int32
	var U, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, ay, cj, az, ck, aA int32
	var aB, V, W, X, Y, cl, cm, cn, co, cp, cq, g, cr, cs, ct int32
	var Z int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	l = l0
	h = l1
	aa = l2
	ab = k
	ac = k
	ad = k
	ae = k
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	q = k
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = aa
	E = ab
	F = ac
	G = ad
	H = ae
m:
	aZ = m.G1
	if aZ|r == 0 {
		goto n
	}
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
	c = r
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
r:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	n = c
c:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	I = l
	J = h
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	az = n
y:
	ck = m.G1
	if ck == 0 {
		goto z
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
	l = aH
	h = aN
	aa = aI
	ab = aJ
	ac = aK
	ad = aL
	ae = aM
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = H
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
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
	q = aU
	goto k
l:
	aW = m.G0
	B = aW - 16
	m.G0 = B
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	ag = C + 8
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = D + 28
	ah = D + 32
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	r = base.B2i32(af != 2)
	E = af
	F = B
	G = C
	H = aX
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, _consts[91]))
	n = a0
	goto c
o:
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	s = E
B:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto C
	}
	aj = 0
D:
	if base.B2i32(a9 == 0)|base.B2i32(aj == 0) != 0 {
		goto E
	}
	ak = s
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		V = l
		W = h
		X = r
		Y = 0
		goto a
	}
	c = am
	goto p
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	s = a8
	goto B
H:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + al
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = s
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + al
	am = 0
	goto d
C:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	aj = bg
	goto D
E:
	m.StepsLeft = b - 1
	bh = Fn6094(m, s, 8, 16857692, 3409)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto H
	}
	ak = bh
	goto F
G:
	am = ak
	goto d
q:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw&31 == 8 {
		n = c
		goto c
	}
e:
	goto r
s:
	m.StepsLeft = b - 1
	Fn3996(m, c, 8)
	a = m.M
	b = m.StepsLeft
	an = 1
	by = m.G1
	if by == an {
		V = l
		W = h
		X = c
		Y = an
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	I = l - 1
	J = h + 4
	goto w
x:
	t = 0
	bC = m.G1
	if bC == 2 {
		goto I
	}
	d = n
	u = I
	K = J
	L = t
	N = t
	O = t
J:
	bN = m.G1
	if bN == 2 {
		goto K
	}
	v = t
L:
	bU = m.G1
	if bU != 0 {
		goto M
	}
	w = base.B2i32(L == 0)
N:
	bV = m.G1
	if bV == 0 {
		goto O
	}
	y = w
	o = N
	p = O
P:
	bZ = m.G1
	ar = 0
	if base.B2i32(bZ == ar)|base.B2i32(v == ar) != 0 {
		goto Q
	}
	e = y
R:
	b2 = m.G1
	if b2 == 0 {
		goto S
	}
	P = o
T:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	au = d
V:
	A = au
	av = e
	aw = P
	ax = p
W:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(v == 2) != 0 {
		goto X
	}
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cj = m.G1
	if cj == 1 {
		V = I
		W = J
		X = n
		Y = 2
		goto a
	}
	az = ay
	goto y
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bH
	u = bM
	K = bI
	L = bJ
	N = bK
	O = bL
	goto J
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	ay = 0
	goto f
K:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = bT
	goto L
M:
	w = L
	goto N
O:
	if w != 0 {
		A = d
		av = w
		aw = N
		ax = O
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao&32768 == 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = bX
ab:
	bY = base.I32_div_s(u, int32(2))
	x = ap + bY
	if 4 < uint32(x) {
		goto g
	}
	if uint32(x) <= 2 {
		goto g
	}
	aq = x<<3 + 20
ac:
	y = aq
	o = x
	p = bW
	goto P
g:
	aq = 40
	goto ac
aa:
	ap = int32(uint32(ao)>>16) & 15
	goto ab
Q:
	m.StepsLeft = b - 1
	b0 = Fn4463(m, p, 8, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		Q = d
		R = y
		S = o
		T = p
		U = 0
		goto b
	}
	e = b0
	goto R
S:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	if 5 <= uint32(o) {
		goto ad
	}
	as = o
ae:
	P = as
	goto T
ad:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 | 32768
	z = e + 16
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(z))) = Z
	as = z
	goto ae
U:
	m.StepsLeft = b - 1
	b5 = Fn4746(m, e, d)
	a = m.M
	b = m.StepsLeft
	at = 1
	b6 = m.G1
	if b6 == at {
		Q = d
		R = e
		S = P
		T = p
		U = at
		goto b
	}
	au = b5
	goto V
X:
	m.StepsLeft = b - 1
	Fn4800(m, u, K, A)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		Q = A
		R = av
		S = aw
		T = ax
		U = 2
		goto b
	}
	goto Y
Z:
	ay = A
	goto f
z:
	aA = G + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = H
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB - 28
	m.G0 = F + 16
	m.StepsLeft = b
	return az
}
func Fn8907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(C))) = 4797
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
	af = Fn8920(m, d, h, e)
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
	*(*int32)(unsafe.Add(a, uint32(ak+12))) = 4798
	goto q
r:
	m.StepsLeft = c - 1
	am = Fn8921(m, l, h, e)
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
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 4799
	goto v
w:
	m.StepsLeft = c - 1
	as = Fn8922(m, f, h, e)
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
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ag, ah, ai, aj, ak, c, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, h, J, b, k, l, n, o, p, q, r, s, t, ax int32
	var ay, az, aA, aB, aC, aD, u, aE, aF, i, aG, aH, v, w, K, L int32
	var N, aI, O, P, aJ, j, x, aK, Q, R, aL, aM, g, y, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, z, A, B, C, D, E, F int32
	var G, H, I, aY, aZ, S, a0, T, a1, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	e = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	J = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	u = e
f:
	aE = m.G1
	if aE == 0 {
		goto g
	}
	i = J
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	j = h
	x = i
j:
	aK = m.G1
	Q = 0
	if base.B2i32(aK == Q)|base.B2i32(u == Q) != 0 {
		goto k
	}
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	g = j
	y = x
a:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	z = y
	A = b
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	H = s
	I = t
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	T = g
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 48
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h = al
	J = am
	b = an
	k = ao
	l = aw
	n = ap
	o = aq
	p = ar
	q = as
	r = at
	s = au
	t = av
	goto d
b:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = af
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 48
	m.StepsLeft = f
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aD
	goto f
g:
	aF = *(*int32)(unsafe.Add(a, _consts[67]))
	i = aF
	goto h
i:
	if i != 0 {
		g = h
		y = i
		goto a
	}
	aH = m.G0
	v = 16
	w = aH - v
	m.G0 = w
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K+28)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(L+v)))
	O = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	m.G0 = w + v
	P = base.B2i32(O == N)
	if O == N {
		g = h
		y = P
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[93]))
	j = aJ
	x = P
	goto j
k:
	R = 0
	m.StepsLeft = f - 1
	Fn3993(m, j, 16820765, R)
	a = m.M
	f = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		U = j
		V = x
		W = b
		X = l
		Y = n
		Z = o
		aa = p
		ab = q
		ac = r
		ad = s
		ae = t
		af = R
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+36)))
	z = aO
	A = aX
	B = aW
	C = aP
	D = aQ
	E = aR
	F = aS
	G = aT
	H = aU
	I = aV
	goto o
p:
	m.StepsLeft = f - 1
	aZ = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, z, C, D, E, F, G, H, I, B, A)
	a = m.M
	f = m.StepsLeft
	S = 1
	a0 = m.G1
	if a0 == S {
		U = g
		V = z
		W = A
		X = B
		Y = C
		Z = D
		aa = E
		ab = F
		ac = G
		ad = H
		ae = I
		af = S
		goto b
	}
	T = aZ
	goto q
r:
	m.StepsLeft = f
	return T
}
func Fn9066(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aI, aJ, aK, aL, aM, A, aN, aO, aP, c, i, ab, aQ, aR, aS int32
	var aT, aU, aV, aW, p, aX, d, aY, aZ, ac, ad, ae, e, j, a0, B int32
	var af, a1, ag, a2, a3, a4, ah, a5, ai, C, aj, D, a6, a7, a8, f int32
	var ak, a9, al, ba, q, am, bb, bc, E, an, F, g, G, k, ao, H int32
	var ap, aq, r, s, ar, as, bd, be, bf, at, I, t, bg, J, l, bh int32
	var K, au, bi, bj, L, av, bk, bl, N, aw, bm, bn, ax, u, bo, O int32
	var P, ay, Q, bp, v, R, bq, S, br, bs, bt, bu, bv, az, bw, bx int32
	var h, aA, by, bz, bA, bB, bC, bD, bE, aB, bF, bG, T, bH, w, bI int32
	var bJ, U, aC, aD, bK, aE, bL, bM, aF, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, aG, bX, bY, bZ, x, aH, b0, V, b1, n, y, z, b2 int32
	var b3, b4, W, X, Y, Z, b5, b6, b7, b8, b9, ca, aa, cb, cc, cd int32
	o = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	c = l0
	i = o
	ab = o
l:
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	p = o
n:
	aX = m.G1
	if aX != 0 {
		goto o
	}
	d = base.B2i32(c == 0)
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	ae = o
	e = i
	j = d
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
t:
	a1 = m.G1
	ag = 0
	if base.B2i32(a1 == ag)|base.B2i32(p == ag) != 0 {
		goto u
	}
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
x:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	v = c
	R = e
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
	V = v
B:
	b1 = m.G1
	if b1 == 0 {
		goto C
	}
	n = V
	y = R
	z = j
a:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(p == 2) != 0 {
		goto D
	}
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aN
	i = aP
	ab = aO
	goto l
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = Z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	m.StepsLeft = b
	return 0
m:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	p = aW
	goto n
o:
	d = ab
	goto p
q:
	if d != 0 {
		n = c
		y = i
		z = d
		goto a
	}
	if c&3 != 0 {
		n = c
		y = i
		z = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		n = c
		y = i
		z = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	ae = ad
	e = ac
	j = ad
	goto r
s:
	B = ae
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18090968 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if af != 0 {
		B = af
		goto G
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4019(m, j, 18090968)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		W = c
		X = e
		Y = j
		Z = 0
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ah = c + 20
	if e&1 != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a5
I:
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj == 0 {
		Q = e
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a6 & 15 {
	case 0:
		goto J
	case 1:
		at = D
		goto f
	default:
		Q = e
	}
e:
	bp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	v = bp
	R = Q
	goto z
H:
	ai = ah
	goto I
f:
	I = *(*int32)(unsafe.Add(a, uint32(at+32)))
	t = 0
	bg = m.G0
	J = bg - 16
	if 174 < uint32(I) {
		goto K
	}
	l = I
L:
	if l == 0 {
		O = t
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(bh) <= uint32(l) {
		O = t
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	au = K + 20
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if bi&1 == 0 {
		goto M
	}
	L = au
N:
	av = int32(uint32(l) >> 9)
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bk) <= uint32(av) {
		u = t
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = *(*int32)(unsafe.Add(a, uint32(bl+av<<2)))
	if N == 0 {
		u = t
		goto h
	}
	aw = N + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bm&1 != 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bn
P:
	u = ax + l&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = J + 12
	if u == 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u+4)))
	O = bo
g:
	P = O
R:
	if P != 0 {
		goto S
	}
	ay = 2
T:
	m.StepsLeft = b
	return ay
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	f = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	if ak&31 == 5 {
		q = f
		goto U
	}
i:
	if ak&8192 != 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	al = a9
W:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	q = ba
U:
	am = q + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bb&32 != 0 {
		goto X
	}
	E = am
Y:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if an == 0 {
		goto Z
	}
	F = 18091097
	g = E
	G = 9
	k = an
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != ao {
		r = g
		s = k
		goto c
	}
	if ao == 0 {
		r = g
		s = k
		goto c
	}
	if G == 0 {
		r = g
		s = k
		goto c
	}
	H = 1
	ap = g + H
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aq != 0 {
		F = F + H
		g = ap
		G = G - H
		k = aq
		goto aa
	}
	r = ap
	s = 0
c:
	ar = r
	as = s
ab:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as-bd != 0 {
		Q = q
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	at = bf
	goto f
V:
	al = f + 12
	goto W
X:
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bc
	goto Y
Z:
	ar = E
	as = 0
	goto ab
K:
	l = int32(uint32(I) >> 4)
	goto L
M:
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	L = bj
	goto N
O:
	ax = aw
	goto P
Q:
	P = 0
	goto R
S:
	ay = P
	goto T
A:
	S = 0
	br = m.G1
	if br == 2 {
		goto ac
	}
	h = v
	aA = S
ad:
	by = m.G1
	if by == 2 {
		goto ae
	}
	aB = S
af:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto ag
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T+86))))
	if bH&32 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(T+108)))
	if w == 0 {
		goto j
	}
	if h != w {
		goto ah
	}
j:
	bI = *(*int32)(unsafe.Add(a, uint32(T+32)))
	x = bI
d:
	aH = 1
	b0 = m.G1
	if b0 == aH {
		W = v
		X = R
		Y = j
		Z = aH
		goto b
	}
	V = x
	goto B
ac:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	bx = *(*int32)(unsafe.Add(a, uint32(az)+4))
	h = bw
	aA = bx
	goto ad
ai:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = h
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = U
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	x = 0
	goto d
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aB = bE
	goto af
ag:
	U = aA
	aC = S
aj:
	if aC != 0 {
		goto ak
	}
	aD = 1
al:
	if aD != 0 {
		goto am
	}
an:
	bO = m.G1
	if bO == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bJ = *(*int32)(unsafe.Add(a, _consts[95]))
	U = w
	aC = base.B2i32(bJ != w)
	goto aj
ak:
	aD = bF
	goto al
am:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(aB == aE) != 0 {
		goto ap
	}
	aF = h
aq:
	bN = m.G1
	if bN == 0 {
		goto ar
	}
	goto an
ap:
	m.StepsLeft = b - 1
	bL = Fn5669(m, h)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ai
	}
	aF = bL
	goto aq
ar:
	x = aF
	goto d
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+32)))
	x = bQ
	goto d
C:
	m.StepsLeft = b
	return V
D:
	m.StepsLeft = b - 1
	Fn4020(m, n, 16836960)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		W = n
		X = y
		Y = z
		Z = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, e, T, U, V, W, X, Y, h, d, u int32
	var i, E, j, Z, aa, ab, ac, ad, ae, af, n, ag, f, ah, ai, F int32
	var G, v, k, o, aj, p, w, x, ak, H, al, am, I, an, J, ao int32
	var y, ap, z, q, aq, ar, K, as, c, at, L, au, N, av, r, s int32
	var t, aw, ax, ay, A, B, C, D, az, aA, aB, aC, aD, aE, g, aF int32
	var aG, aH int32
	l = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	h = l0
	d = l1
	u = l2
	i = l
	E = l
	j = l
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	n = l
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	f = base.B2i32(d == 0)
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	v = i
	k = f
	o = j
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	x = v
l:
	ak = m.G1
	H = 0
	if base.B2i32(ak == H)|base.B2i32(n == H) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	I = x
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	z = I
	q = o
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	c = z
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	r = c
	s = k
	t = q
a:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	m.StepsLeft = b
	return
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = T
	d = Y
	u = U
	i = V
	E = W
	j = X
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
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
	n = af
	goto f
g:
	f = E
	goto h
i:
	if f != 0 {
		r = i
		s = f
		t = j
		goto a
	}
	if d&3 != 0 {
		r = i
		s = f
		t = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&31 != 12 {
		r = i
		s = f
		t = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+16)))
	G = F & -2
	v = G
	k = G
	o = F
	goto j
k:
	p = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18091472 {
		I = p
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if w != 0 {
		p = w
		goto y
	}
	x = w
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, k, 18091472)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		A = x
		B = k
		C = o
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = d + 20
	if o&1 == 0 {
		goto z
	}
	y = J
A:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	q = ap
	goto r
z:
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	y = ao
	goto A
s:
	m.StepsLeft = b - 1
	ar = Fn4592(m, 28)
	a = m.M
	b = m.StepsLeft
	K = 1
	as = m.G1
	if as == K {
		A = z
		B = k
		C = q
		D = K
		goto b
	}
	c = ar
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4932
	L = q & 20351
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	N = h + 4
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | av
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16789107)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		A = r
		B = s
		C = t
		D = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9194(m *base.Module, l0 int32, l1 int32) {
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[96]))))
	z = 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(z)%32)))+uint32(_consts[96]))))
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
	aR = Fn4610(m, t, o, g)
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
	bc = *(*int32)(unsafe.Add(a, _consts[53]))
	L = bc
	goto E
F:
	ad = 1
	m.StepsLeft = b - 1
	be = Fn9814(m, 17003065, 33, ad, L)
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
func Fn9246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, n, c, u int32
	var z, A, B, aj, ak, al, am, an, ao, ap, v, aq, w, C, d, g int32
	var o, ar, h, D, e, i, p, E, as, at, x, F, G, q, au, H int32
	var av, aw, I, l, ax, J, ay, K, az, L, r, s, t, aA, N, aB int32
	var aC, aD, aE, aF, aG, aH, O, aI, aJ, aK, aL, aM, aN, aO, P, aP int32
	var aQ, y, aR, Q, R, aS, aT, aU, aV, aW, aX, aY, aZ, S, a0, a1 int32
	var a2, a3, a4, T, a5, a6, U, V, W, X, a7, a8, a9, ba, bb, bc int32
	var j, bd, be, bf int32
	_ = aS
	k = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	n = l0
	c = l1
	u = l2
	z = k
	A = k
	B = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	v = k
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	d = z
	g = A
	o = B
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	e = d
	i = g
	p = o
	E = k
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(v == H) != 0 {
		goto n
	}
	I = e
o:
	l = I
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	r = l
	s = i
	t = p
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = ad
	c = ai
	u = ae
	z = af
	A = ag
	B = ah
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = int32(uint32(w) >> 1)
	d = w
	g = base.B2i32(uint32(C^-1) < uint32(w))
	o = C
	goto i
j:
	if g != 0 {
		r = d
		s = g
		t = o
		goto a
	}
	h = d + o
	if uint32(h) <= uint32(d) {
		r = d
		s = g
		t = h
		goto a
	}
	if 1073741824 <= uint32(h) {
		r = d
		s = g
		t = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	e = D
	i = h << 2
	p = h
	E = base.B2i32(D == 0)
	goto k
l:
	if E != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	F = at - x
	G = e + x
	q = (-12 - G) & 3
	if uint32(F) < uint32(q) {
		goto c
	}
	if !(uint32(F-q) < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = q + (i + x)
		l = q + (G + 12)
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = b - 1
	av = Fn9182(m, n, i, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		U = e
		V = i
		W = p
		X = 0
		goto b
	}
	I = av
	goto o
q:
	J = c + 8
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ay << 2
	if K != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l+L<<2))) = u
	m.StepsLeft = b
	return
u:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, l, az, K)
	goto v
r:
	N = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	O = N
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	P = N
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	y = O
B:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(P == Q) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
F:
	T = 1
	a5 = m.G1
	if a5 == T {
		U = r
		V = s
		W = t
		X = T
		goto b
	}
	goto s
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto x
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + S
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	goto F
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	y = aQ
	goto B
C:
	R = 1
	m.StepsLeft = b - 1
	aS = Fn9814(m, 17003065, 33, R, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == R {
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
func Fn9282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, g, j, k, l, n, o, p, q, r, s, t, v, V int32
	var W, X, Y, Z, aa, ab, w, ac, x, e, y, ad, ae, u, z, A int32
	var h, af, B, ag, ah, C, b, ai, aj, ak, al, am, an, ao, ap, d int32
	var aq, ar, as int32
	var at, au, av, aw, ax, ay int64
	i = 0
	D = m.G1
	if D == 2 {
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
	t = l10
	v = i
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	w = i
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	e = v
	y = i
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(w == B) != 0 {
		goto j
	}
	C = e
k:
	b = C
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 48
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = I
	j = U
	k = J
	l = K
	n = L
	o = N
	p = O
	q = P
	r = Q
	s = R
	t = S
	v = T
	goto c
n:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 48
	m.StepsLeft = f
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
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	y = base.B2i32(x == 0)
	goto g
h:
	if y != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = ae - u
	A = e + u
	h = (-12 - A) & 3
	if uint32(z) < uint32(h) {
		goto a
	}
	if !(uint32(z-h) < 64) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = h + u - -64
		b = h + (A + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	ag = Fn9182(m, g, 64, 4)
	a = m.M
	f = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto n
	}
	C = ag
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(k)
	aj = 106
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aj)
	at = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = au
	av = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	m.StepsLeft = f
	return b
}
func Fn9349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, O, P, Q, R, S, f, T, U, V, W, X, Y, g, h, c int32
	var p, d, D, Z, aa, ab, ac, ad, ae, af, l, ag, ah, E, e, i int32
	var F, ai, q, aj, G, ak, al, j, am, r, H, s, z, an, I, ao int32
	var ap, n, J, aq, K, ar, A, t, B, as, at, au, C, L, av, N int32
	var u, o, aw, ax, v, w, x, ay, az, aA, aB, aC, aD, k, aE, aF int32
	var aG int32
	y = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	g = l0
	h = l1
	c = l2
	p = l3
	d = l4
	D = y
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	l = y
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	e = p
	i = D
	F = y
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	q = e
k:
	aj = m.G1
	G = 0
	if base.B2i32(aj == G)|base.B2i32(l == G) != 0 {
		goto l
	}
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	j = q
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	s = j
	z = i
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	n = s
	J = z
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	t = n
	B = J
w:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	C = t
	L = B
A:
	av = m.G1
	if av != 0 {
		goto B
	}
	N = C + 2
C:
	u = C
	o = N
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
c:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 24
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = T
	h = U
	c = V
	p = W
	d = X
	D = Y
	goto e
a:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto g
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = base.B2i32(ah == 43) + p
	e = E
	i = E
	F = base.I32_rotl(c-2, int32(31))
	goto i
j:
	switch F {
	case 0:
	default:
		u = e
		o = i
		goto b
	case 3:
		j = e
		goto o
	case 4:
		n = e
		J = i
		goto u
	case 7:
		C = e
		L = i
		goto A
	}
	q = e + 2
	goto k
l:
	m.StepsLeft = b - 1
	Fn9350(m, g, h, c, q, d)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = q
		w = i
		x = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = b
	return
p:
	r = j + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch H - 95 {
	case 0, 16:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		u = j
		o = r
		goto b
	default:
	}
	if H != 79 {
		u = j
		o = r
		goto b
	}
E:
	s = j + 2
	z = r
	goto q
r:
	m.StepsLeft = b - 1
	Fn9350(m, g, h, c, s, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	ao = m.G1
	if ao == I {
		v = s
		w = z
		x = I
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return
v:
	if 1 < d-n {
		goto F
	}
	K = 0
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == 48 {
		goto H
	}
	A = 0
I:
	t = A + n
	B = A
	goto w
F:
	K = 2
	goto G
H:
	A = K
	goto I
x:
	m.StepsLeft = b - 1
	Fn9350(m, g, h, c, t, d)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		v = t
		w = B
		x = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b
	return
B:
	N = L
	goto C
D:
	m.StepsLeft = b - 1
	Fn9350(m, g, h, c, o, d)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		v = u
		w = o
		x = 3
		goto a
	}
	goto c
	goto c
}
func Fn9366(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, T, c, s, t, u int32
	var j, U, V, W, X, Y, Z, aa, v, ab, w, x, ac, k, y, d int32
	var n, ad, ae, z, f, af, o, A, B, l, p, q, ag, C, ah, ai int32
	var D, b, aj, r, ak, al, am, E, F, G, H, an, ao, ap, aq, ar int32
	var as, at, i, au, av, aw int32
	var I int64
	g = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	s = g
	t = g
	u = g
	j = 1
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	v = g
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	k = s
	y = g
	d = t
	n = u
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	p = k
	q = n
j:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	D = p
l:
	b = D
b:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = P
	s = T
	t = R
	u = Q
	j = S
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
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = aa
	goto f
g:
	w = c + 312
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+288)))
	k = x
	y = w
	d = ac
	n = base.B2i32(x == 0)
	goto h
i:
	if n == 0 {
		goto p
	}
	z = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	o = *(*int32)(unsafe.Add(a, uint32(f+8)))
	A = af - o
	B = f + o
	l = (-12 - B) & 3
	if uint32(A) < uint32(l) {
		goto a
	}
	if uint32(A-l) < 32 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l + o + 32
	b = B + 12 + l
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	b = k
	goto b
a:
	p = f
	q = z
	goto j
k:
	m.StepsLeft = e - 1
	ah = Fn9182(m, q, 32, 4)
	a = m.M
	e = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto o
	}
	D = ah
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(c+296)))
	if d == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	if j != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = am
s:
	F = ak + 1
	G = al
	H = E
t:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = I
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c+288))) = b
	goto n
q:
	F = 1
	G = 0
	H = r
	goto t
r:
	E = r
	goto s
}
func Fn9518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var i, k, l, n, D, E, F, G, H, ao, ap, aq, ar, as, at, au int32
	var o, av, I, J, aw, K, L, N, O, s, t, u, P, Q, p, ax int32
	var ay, R, az, q, j, aA, S, aB, v, d, aC, T, U, aD, aE, h int32
	var aF, aG, aH, V, aI, aJ, w, W, aK, r, aL, X, Y, x, y, aM int32
	var aN, f, aO, z, Z, aP, A, B, C, aQ, aR, aS, aT, aU, aV, e int32
	var aW, aX, aY int32
	g = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	i = l0
	k = l1
	l = l2
	n = l3
	D = g
	E = g
	F = g
	G = g
	H = g
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	o = g
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	L = l
	N = D
	O = F
	s = G
	t = H
i:
	u = L
	P = N
	Q = E
	p = O
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto k
	}
	q = P
	j = Q
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	v = q
	d = j
n:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(o == T) != 0 {
		goto o
	}
	h = v
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		f = d
		goto a
	}
	w = h
	W = d
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	x = w
	y = W
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
y:
	f = y
a:
	aO = m.G1
	if aO == 0 {
		goto z
	}
b:
	m.StepsLeft = b
	return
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
	i = af
	k = an
	l = ag
	n = ah
	D = ai
	E = aj
	F = ak
	G = al
	H = am
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = C
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 36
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
	o = au
	goto g
h:
	I = l + 24
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aw = base.B2i32(J == 0)
	if J == 0 {
		goto b
	}
	K = 0
	L = K
	N = aw
	O = K
	s = I
	t = l + 28
	goto i
k:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(p+ay)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	q = R
	j = az - 8
	goto l
m:
	switch j {
	case 0:
	case 1:
		w = q
		W = j
		goto u
	default:
		f = j
		goto a
	}
	S = q + 16
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	v = S
	d = aB
	goto n
o:
	U = 1
	m.StepsLeft = b - 1
	aD = Fn9580(m, i, k, d, U)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == U {
		A = v
		B = d
		C = 0
		goto c
	}
	h = aD
	goto p
q:
	if h == 0 {
		f = d
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(n) <= uint32(aG) {
		f = d
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn9488(m, i, h, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		A = h
		B = d
		C = V
		goto c
	}
	goto t
v:
	r = *(*int32)(unsafe.Add(a, uint32(w+16)))
	aL = base.B2i32(r == 0)
	if r == 0 {
		f = aL
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	Y = base.B2i32(X != 66)
	if X != 66 {
		f = Y
		goto a
	}
	x = r
	y = Y
	goto w
x:
	m.StepsLeft = b - 1
	Fn9518(m, i, k, x, n)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = x
		B = y
		C = 2
		goto c
	}
	goto y
z:
	z = u + 1
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = base.B2i32(uint32(z) < uint32(Z))
	if uint32(z) < uint32(Z) {
		u = z
		P = aP
		Q = f
		p = p + 4
		goto j
	}
	goto b
	goto b
}
func Fn9536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, V, W, X, Y, Z, g, aa, ab, ac, ad, ae, c, e, A, B int32
	var C, af, ag, ah, ai, aj, ak, al, s, am, D, l, t, d, an, u int32
	var ao, ap, n, v, h, aq, E, F, ar, as, at, au, av, G, aw, ax int32
	var o, i, ay, az, aA, aB, aC, aD, aE, H, aF, aG, I, aH, aI, J int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, L, aW int32
	var p, aX, aY, aZ, a0, a1, a2, w, x, q, r, a3, N, a4, a5, O int32
	var y, a6, z, a7, P, f, a8, Q, R, S, T, U, a9, ba, bb, bc int32
	var bd, be, j, bf, bg, bh int32
	k = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	c = l0
	e = l1
	A = k
	B = k
	C = k
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	s = k
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	l = A
	t = B
	d = C
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	u = t
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	n = l
	v = u
	h = d
n:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(s == E) != 0 {
		goto o
	}
	p = n
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	w = c
	x = e
	q = p
	r = h
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	O = q
	y = r
v:
	a6 = m.G1
	if base.B2i32(a6 == 0)&base.B2i32(O == 140) != 0 {
		f = y
		goto a
	}
	z = y
b:
	a7 = m.G1
	if a7 != 0 {
		goto w
	}
	P = 0
x:
	f = P
a:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aa
	e = ae
	A = ab
	B = ac
	C = ad
	goto f
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = T
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = al
	goto h
i:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = D
	t = D - 7
	d = 1
	goto j
k:
	switch t {
	case 0, 1, 2, 16, 46, 60, 63:
		f = d
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 61, 62:
		z = d
		goto b
	default:
	}
	u = l - 98
	goto l
m:
	switch u {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		z = d
		goto b
	case 19:
		f = d
		goto a
	default:
		O = l
		y = d
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = e + 364
	v = ap
	h = 0
	goto n
o:
	F = 0
	ar = m.G1
	if ar == 2 {
		goto z
	}
	o = n
	i = v
A:
	ay = m.G1
	if ay == 2 {
		goto B
	}
	H = F
C:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto D
	}
	I = base.B2i32(i == 0)
E:
	if aF|I == 0 {
		goto F
	}
G:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(H == J) != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G1
	if aW == 1 {
		Q = c
		R = e
		S = n
		T = h
		U = 0
		goto c
	}
	p = L
	goto p
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = aw
	i = ax
	goto A
M:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = i
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	L = 0
	goto d
B:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto C
D:
	I = F
	goto E
F:
	aH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if uint32(i) <= uint32(aH) {
		goto K
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn9753(m, 16864301, 16908837, 310, 16793404)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto M
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aM = *(*int32)(unsafe.Add(a, uint32(o+4)))
	L = aM + i<<3 - 8
	goto d
q:
	aY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aY == 0 {
		f = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 == 95 {
		f = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = a2
	x = e + 276
	q = e + 4
	r = a1
	goto r
s:
	m.StepsLeft = b - 1
	Fn9227(m, q, x, r, w, 222)
	a = m.M
	b = m.StepsLeft
	N = 1
	a4 = m.G1
	if a4 == N {
		Q = w
		R = x
		S = q
		T = r
		U = N
		goto c
	}
	goto t
u:
	m.StepsLeft = b
	return 0
w:
	P = z
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Z = Fn9711(m, i, k)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = f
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
	af = Fn9712(m, i, n)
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
		*(*int32)(unsafe.Add(a, _consts[57])) = g
		r = g
		goto b
	}
	c = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[57])) = 28
	goto w
x:
	z = r
	goto y
z:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
}
func Fn9740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ao, ap, aq, ar, as, e, at, au, av, aw, ax, f, d, O, P int32
	var l, ay, az, aA, aB, aC, aD, aE, n, aF, aG, Q, o, c, aH, g int32
	var aI, R, S, aJ, aK, A, aL, p, T, aM, aN, q, r, aO, U, aP int32
	var aQ, aR, aS, aT, h, aU, aV, aW, aX, aY, s, t, u, B, V, aZ int32
	var a0, a1, a2, a3, a4, a5, C, a6, a7, D, v, w, a8, x, a9, W int32
	var X, ba, bb, E, bc, F, bd, be, Y, bf, Z, aa, bg, ab, ac, bh int32
	var bi, bj, bk, bl, bm, i, bn, bo, bp, ad, ae, bq, af, y, ag, ah int32
	var br, ai, G, H, bs, bt, aj, bu, ak, bv, al, z, I, bw, bx, by int32
	var am, an, bz, J, K, L, N, bA, bB, bC, bD, bE, bF, j, bG, bH int32
	var bI int32
	var bJ, bK int64
	k = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	f = l0
	d = l1
	O = k
	P = k
	l = k
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	n = k
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	o = O
	c = P
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	g = o
k:
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(n == R) != 0 {
		goto l
	}
	A = f
m:
	aL = m.G1
	if aL == 0 {
		y = A
		ag = g
		ah = l
		goto n
	}
	p = A
	T = g
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	q = T
	r = l
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	af = p
s:
	y = af
	ag = q
	ah = r
n:
	br = m.G1
	if br == 0 {
		goto t
	}
	G = ag
	H = ah
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	z = G
	I = H
w:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
	am = z
y:
	an = am
z:
	bz = m.G1
	if bz == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = at
	d = ax
	O = au
	P = av
	l = aw
	goto e
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = N
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
	m.StepsLeft = b
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto g
h:
	aG = m.G0
	Q = aG - 48
	m.G0 = Q
	o = 0
	c = Q
	goto i
j:
	if o != 0 {
		p = f
		T = o
		goto o
	}
	g = c + 44
	goto k
l:
	S = 1
	m.StepsLeft = b - 1
	aJ = Fn9729(m, f, g, 18890516, 18890520, S)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == S {
		J = f
		K = g
		L = l
		N = 0
		goto a
	}
	A = aJ
	goto m
p:
	aN = *(*int32)(unsafe.Add(a, _consts[71]))
	q = c + 44
	r = aN
	goto q
r:
	U = 0
	aP = m.G1
	if aP == 2 {
		goto B
	}
	s = p
	t = q
	u = 18890516
	B = r
	V = U
C:
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	C = U
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	v = B
	w = V
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	x = v
I:
	a9 = m.G1
	W = 0
	if base.B2i32(a9 == W)|base.B2i32(C == W) != 0 {
		goto J
	}
	E = x
K:
	bc = m.G1
	if bc == 0 {
		aa = E
		goto L
	}
	F = E
M:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
	Z = F
O:
	aa = Z
L:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ae = 1
	bq = m.G1
	if bq == ae {
		J = p
		K = q
		L = r
		N = ae
		goto a
	}
	af = ad
	goto s
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = aU
	t = aY
	u = aV
	B = aW
	V = aX
	goto C
c:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	ad = 0
	goto b
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	C = a5
	goto E
F:
	a7 = m.G0
	D = a7 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	v = 0
	w = D
	goto G
H:
	if v != 0 {
		F = v
		goto M
	}
	x = w + 12
	goto I
J:
	X = 0
	m.StepsLeft = b - 1
	ba = Fn9729(m, s, t, u, x, X)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ab = x
		ac = X
		goto c
	}
	E = ba
	goto K
N:
	m.StepsLeft = b - 1
	be = Fn9749(m, s, t, u)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		ab = F
		ac = Y
		goto c
	}
	Z = be
	goto O
P:
	m.G0 = w + 16
	ad = aa
	goto b
t:
	ai = -1
	G = ai
	H = base.B2i32(y != ai)
	goto u
v:
	if H == 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	if d != 0 {
		goto R
	}
	al = 0
S:
	z = al
	I = bt
	goto w
Q:
	*(*int32)(unsafe.Add(a, _consts[57])) = 44
	an = G
	goto z
R:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aj
	bJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = 1000
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu * ak
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bv * ak
	al = c + 8
	goto S
x:
	m.StepsLeft = b - 1
	bx = Fn9722(m, y, I, z, 0)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		J = y
		K = z
		L = I
		N = 2
		goto a
	}
	am = bx
	goto y
A:
	m.G0 = c + 48
	m.StepsLeft = b
	return an
}
