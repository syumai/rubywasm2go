package p171

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p161"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, d, e, u, v, w, x, y int32
	var z, A, B, f, g, C, D, E, F, G, H, I, J, K, h, L int32
	var N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z, j, aa int32
	var ab, ac, k, ad, ae, af, ag, ah int32
	_ = C
	l = m.G1
	if l == 2 {
		goto e
	}
	c = 0
f:
	t = m.G1
	d = 0
	if base.B2i32(t == d)|base.B2i32(c == d) != 0 {
		goto g
	}
h:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(c == 1) != 0 {
		goto i
	}
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	m.StepsLeft = b
	return
e:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto f
g:
	e = 0
	u = m.G1
	v = m.G1
	if v == 2 {
		goto l
	}
	f = e
m:
	if base.B2i32(u == e)|base.B2i32(f == 0) != 0 {
		goto n
	}
c:
	J = m.G1
	if J == 1 {
		k = 0
		goto b
	}
	goto h
o:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	goto c
l:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = B
	goto m
n:
	g = 1
	m.StepsLeft = b - 1
	C = Fn12526(m, g, 0, 28757608)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == g {
		goto o
	}
	goto c
i:
	h = 0
	L = m.G1
	N = m.G1
	if N == 2 {
		goto p
	}
	i = h
q:
	if base.B2i32(L == h)|base.B2i32(i == 0) != 0 {
		goto r
	}
d:
	j = 1
	aa = m.G1
	if aa == j {
		k = j
		goto b
	}
	goto j
s:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	goto d
p:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = T
	goto q
r:
	m.StepsLeft = b - 1
	Fn12581(m)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto s
	}
	goto d
k:
	m.StepsLeft = b - 1
	ac = Fn12440(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	goto a
	goto a
}
func Fn44(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, r, s, t, f, g, u, v, w, x, y int32
	var z, A, h, B, C, D, E, F, G, H, i, I, J, c, d, K int32
	var j, L, N, O, P, Q, R, S, k, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	e = 0
	l = m.G1
	n = m.G1
	if n == 2 {
		goto a
	}
	f = e
b:
	if base.B2i32(l == e)|base.B2i32(f == 0) != 0 {
		goto c
	}
d:
	Z = m.G1
	if Z == 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	f = t
	goto b
c:
	g = 0
	u = m.G1
	if u == 2 {
		goto g
	}
	h = g
h:
	B = m.G1
	if B == 2 {
		goto i
	}
	i = g
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	d = h
l:
	K = m.G1
	j = 0
	if base.B2i32(K == j)|base.B2i32(i == j) != 0 {
		goto m
	}
n:
	N = m.G1
	if N == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 1 {
		goto f
	}
	goto d
g:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto h
q:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + k
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + k
	goto p
i:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = H
	goto j
k:
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 25249803
	d = c
	goto l
m:
	m.StepsLeft = b - 1
	Fn12479(m, 25373280, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn70(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, f, e, j, k, l, c int32
	d = 0
	if l0 != 1 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = l1
	*(*int32)(unsafe.Add(a, _consts[4])) = base.B2i32(uint64(l3-1) < 2)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if i != 0 {
		goto d
	}
	f = 25356571
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = f
	e = 0
	m.StepsLeft = b - 1
	j = Fn12427(m, 16, e, e)
	a = m.M
	b = m.StepsLeft
	if j == e {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	c = l
a:
	m.StepsLeft = b
	return c
b:
	if l3 != 2 {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if h&1 == 0 {
		c = d
		goto a
	}
	goto c
d:
	f = l2
	goto e
}
func Fn75(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, e, C, D, E, F, G, H, I, J int32
	var k, c, K, L, N, O, P, f, Q, R, S, d, l, n, T, U int32
	var V, W, X, Y, Z, o, aa, ab, g, p, h, i, ac, q, ad, ae int32
	var r, af, ag, ah, ai, aj, ak, al, j, am, an, ao, s, ap, t, aq int32
	var ar, as, at, au, av, u, aw, ax, ay, az, aA int32
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	D = m.G1
	if D == 2 {
		goto d
	}
	k = 0
e:
	if base.B2i32(C == 0)|base.B2i32(k == 0) != 0 {
		goto f
	}
	t = e
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
i:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + u
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = e
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + u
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
	k = J
	goto e
f:
	c = 0
	K = m.G1
	if K == 2 {
		goto j
	}
	d = c
	l = c
	n = c
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	o = c
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	h = l
	i = n
o:
	ac = m.G1
	q = 0
	if base.B2i32(ac == q)|base.B2i32(o == q) != 0 {
		goto p
	}
	r = d
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ap = m.G1
	if ap == 1 {
		goto i
	}
	t = s
	goto g
j:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = Q
	l = S
	n = R
	goto k
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	s = 0
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	o = Z
	goto m
n:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	m.StepsLeft = b - 1
	p = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	h = p
	i = g
	goto o
p:
	m.StepsLeft = b - 1
	ad = Fn5288(m, h, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto s
	}
	r = ad
	goto q
r:
	m.G0 = i + 16
	s = r
	goto a
h:
	m.StepsLeft = b
	return t
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, n, P, Q, R, S, T, U, V, W int32
	var z, e, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, g, d, A int32
	var B, o, ah, ai, aj, ak, al, am, an, i, ao, ap, C, aq, ar, p int32
	var c, as, j, at, D, au, av, k, aw, ax, l, ay, az, E, aA, q int32
	var aB, aC, aD, r, s, t, aE, F, aF, aG, aH, u, v, w, x, y int32
	var aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, G, aY, aZ, a0, a1, a2 int32
	_ = aF
	H = m.G1
	if H == 2 {
		goto d
	}
	n = l2
e:
	P = m.G1
	Q = m.G1
	if Q == 2 {
		goto f
	}
	z = 0
g:
	if base.B2i32(P == 0)|base.B2i32(z == 0) != 0 {
		goto h
	}
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = O
	goto e
k:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + G
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + G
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
	z = W
	goto g
h:
	e = 0
	X = m.G1
	if X == 2 {
		goto l
	}
	g = 25301886
	d = e
	A = e
	B = e
	o = e
m:
	ah = m.G1
	if ah == 2 {
		goto n
	}
	i = e
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	p = A
	c = B
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	j = p
s:
	at = m.G1
	D = 0
	if base.B2i32(at == D)|base.B2i32(i == D) != 0 {
		goto t
	}
	k = j
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	l = o
w:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	q = d
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	r = g
	s = q
	t = k
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
b:
	aH = m.G1
	if aH == 0 {
		goto C
	}
c:
	aR = m.G1
	if aR == 1 {
		goto k
	}
	goto i
l:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = ac
	d = ag
	A = ad
	B = ae
	o = af
	goto m
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = y
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	goto c
n:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto o
p:
	ap = m.G0
	C = ap - 16
	m.G0 = C
	m.StepsLeft = b - 1
	aq = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = base.B2i32(ar == 2)
	c = C
	goto q
r:
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	j = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	au = Fn11179(m, j)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		u = g
		v = d
		w = j
		x = o
		y = 0
		goto a
	}
	k = au
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = ax
	goto w
x:
	m.StepsLeft = b - 1
	az = Fn5107(m, 0, k, l, g, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	aA = m.G1
	if aA == E {
		u = g
		v = d
		w = k
		x = l
		y = E
		goto a
	}
	q = az
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	r = aC
	s = aD
	t = c + 12
	goto A
B:
	F = 1
	m.StepsLeft = b - 1
	aF = Fn11034(m, r, s, F, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == F {
		u = r
		v = s
		w = t
		x = l
		y = 2
		goto a
	}
	goto b
C:
	m.G0 = c + 16
	goto c
j:
	m.StepsLeft = b
	return n
}
func Fn244(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, d, i, e, j, f, n, o, c, p, q, k, r, s, g int32
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l - d
	if 1073741822 < i {
		g = h
	} else {
		e = 1
		j = i << (uint(e) % 32)
		if uint32(j) <= uint32(e) {
			f = e
		} else {
			f = j
		}
		if d != 0 {
			m.StepsLeft = b - 1
			n = Fn12773(m, d, f)
			a = m.M
			b = m.StepsLeft
			c = n
		} else {
			m.StepsLeft = b - 1
			o = Fn12768(m, f)
			a = m.M
			b = m.StepsLeft
			c = o
		}
		if c == 0 {
			g = h
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			q = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + (p - q)
			k = 1
			r = *(*int32)(unsafe.Add(a, uint32(l2)))
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l2))) = c + (r-s)<<(uint(k)%32)
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			g = k
		}
	}
	m.StepsLeft = b
	return g
}
func Fn307(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25338130, 25592192)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn321(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25337570, 25596404)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn362(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25337192, 25601600)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn436(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn432(m, c, 3)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn565(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, q, r, b, f, g, d, h, i, j, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&128 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if c&8 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c | 8
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			b = q + r
			f = 86400
			if 86399 < uint32(b) {
				g = b - f
			} else {
				g = b
			}
			if b < 0 {
				d = b + f
			} else {
				d = g
			}
			h = 3600
			i = base.I32_div_s(d, h)
			j = d - i*h
			k = 60
			l = base.I32_div_s(base.I32_extend16_s(j), k)
			n = e&66977792 | i<<12 | base.I32_extend16_s(j-l*k) | base.I32_extend16_s(l)<<6
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
			o = n
		} else {
			o = e
		}
		p = int32(uint32(o)>>12) & 31
	} else {
		p = 0
	}
	return p
}
func Fn566(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, q, r, b, f, g, d, h, i, j, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&128 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if c&8 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c | 8
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			b = q + r
			f = 86400
			if 86399 < uint32(b) {
				g = b - f
			} else {
				g = b
			}
			if b < 0 {
				d = b + f
			} else {
				d = g
			}
			h = 3600
			i = base.I32_div_s(d, h)
			j = d - i*h
			k = 60
			l = base.I32_div_s(base.I32_extend16_s(j), k)
			n = e&66977792 | i<<12 | base.I32_extend16_s(j-l*k) | base.I32_extend16_s(l)<<6
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
			o = n
		} else {
			o = e
		}
		p = int32(uint32(o)>>6) & 63
	} else {
		p = 0
	}
	return p
}
func Fn567(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, q, r, b, f, g, d, h, i, j, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&128 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if c&8 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c | 8
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			b = q + r
			f = 86400
			if 86399 < uint32(b) {
				g = b - f
			} else {
				g = b
			}
			if b < 0 {
				d = b + f
			} else {
				d = g
			}
			h = 3600
			i = base.I32_div_s(d, h)
			j = d - i*h
			k = 60
			l = base.I32_div_s(base.I32_extend16_s(j), k)
			n = e&66977792 | i<<12 | base.I32_extend16_s(j-l*k) | base.I32_extend16_s(l)<<6
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
			o = n
		} else {
			o = e
		}
		p = o & 63
	} else {
		p = 0
	}
	return p
}
func Fn749(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn772(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, e int32
	var f, g, h, b, c, i, n, j, o, k, l int64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if d == 1 {
		goto a
	}
	if d == 65535 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if e == 65535 {
		goto a
	}
	if e != 1 {
		goto b
	}
a:
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(g) < uint64(f) {
		goto c
	}
	h = g
d:
	return h
b:
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if c < b {
		goto e
	}
	i = c
f:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	j = b - n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = c - o
	if j < k {
		goto g
	}
	l = k
h:
	return i - l
c:
	h = f
	goto d
e:
	i = b
	goto f
g:
	l = j
	goto h
}
func Fn786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var k, d, e, b, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = k - d
	if e == 0 {
		goto a
	}
	j = e
b:
	m.StepsLeft = a
	return j
a:
	b = d<<2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+b)))
	g = *(*int32)(unsafe.Add(c, uint32(l1+b)))
	if f != g {
		goto d
	}
	i = 4
	if 24 < b+i {
		b = b - i
		goto c
	}
	j = 0
	goto b
d:
	if uint32(f) < uint32(g) {
		goto e
	}
	h = 1
f:
	m.StepsLeft = a
	return h
e:
	h = -1
	goto f
}
func Fn789(m *base.Module, l0 int32) int32 {
	var k, d, a, l, e, b, n, f, c, o, g, h, i, j int32
	_, _, _, _ = k, l, n, o
	k = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if uint32(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	l = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	n = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	o = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if uint32(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if uint32(h) < 1073741824 {
		i = 32
	} else {
		i = g + 1
	}
	if h < 0 {
		j = g
	} else {
		j = i
	}
	return j
}
func Fn795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, g, D, E, F, G, H, I, J, K int32
	var n, h, L, N, O, P, Q, d, R, S, T, U, e, i, o, p int32
	var V, W, X, Y, Z, aa, ab, j, ac, ad, q, ae, c, k, af, r int32
	var ag, ah, l, ai, aj, s, ak, al, t, u, am, an, ao, ap, aq, ar int32
	var f, as, at, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, aE, aF int32
	var aG int32
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
c:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	n = 0
e:
	if base.B2i32(D == 0)|base.B2i32(n == 0) != 0 {
		goto f
	}
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto c
i:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + v
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + v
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
	n = K
	goto e
f:
	h = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	e = g
	i = 25261426
	o = h
	p = h
k:
	V = m.G1
	if V == 2 {
		goto l
	}
	j = h
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	c = o
	k = p
o:
	af = m.G1
	r = 0
	if base.B2i32(af == r)|base.B2i32(j == r) != 0 {
		goto p
	}
	l = e
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	al = m.G1
	if al == 0 {
		goto v
	}
w:
	av = m.G1
	if av == 1 {
		goto i
	}
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = R
	i = U
	o = S
	p = T
	goto k
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	goto w
l:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto m
n:
	ad = m.G0
	q = ad - 16
	m.G0 = q
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	c = q
	k = ae
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn10653(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = e
		u = 0
		goto a
	}
	l = ag
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto s
t:
	m.StepsLeft = b - 1
	Fn5099(m, k, 25365361, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ak = m.G1
	if ak == s {
		t = l
		u = s
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn796(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, g, D, E, F, G, H, I, J, K int32
	var n, h, L, N, O, P, Q, d, R, S, T, U, e, i, o, p int32
	var V, W, X, Y, Z, aa, ab, j, ac, ad, q, ae, c, k, af, r int32
	var ag, ah, l, ai, aj, s, ak, al, t, u, am, an, ao, ap, aq, ar int32
	var f, as, at, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, aE, aF int32
	var aG int32
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
c:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	n = 0
e:
	if base.B2i32(D == 0)|base.B2i32(n == 0) != 0 {
		goto f
	}
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto c
i:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + v
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + v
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
	n = K
	goto e
f:
	h = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	e = g
	i = 25247264
	o = h
	p = h
k:
	V = m.G1
	if V == 2 {
		goto l
	}
	j = h
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	c = o
	k = p
o:
	af = m.G1
	r = 0
	if base.B2i32(af == r)|base.B2i32(j == r) != 0 {
		goto p
	}
	l = e
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	al = m.G1
	if al == 0 {
		goto v
	}
w:
	av = m.G1
	if av == 1 {
		goto i
	}
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = R
	i = U
	o = S
	p = T
	goto k
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	goto w
l:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto m
n:
	ad = m.G0
	q = ad - 16
	m.G0 = q
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	c = q
	k = ae
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn10653(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = e
		u = 0
		goto a
	}
	l = ag
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto s
t:
	m.StepsLeft = b - 1
	Fn5099(m, k, 25365361, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ak = m.G1
	if ak == s {
		t = l
		u = s
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn797(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, g, D, E, F, G, H, I, J, K int32
	var n, h, L, N, O, P, Q, d, R, S, T, U, e, i, o, p int32
	var V, W, X, Y, Z, aa, ab, j, ac, ad, q, ae, c, k, af, r int32
	var ag, ah, l, ai, aj, s, ak, al, t, u, am, an, ao, ap, aq, ar int32
	var f, as, at, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, aE, aF int32
	var aG int32
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
c:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	n = 0
e:
	if base.B2i32(D == 0)|base.B2i32(n == 0) != 0 {
		goto f
	}
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto c
i:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + v
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + v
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
	n = K
	goto e
f:
	h = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	e = g
	i = 25184671
	o = h
	p = h
k:
	V = m.G1
	if V == 2 {
		goto l
	}
	j = h
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	c = o
	k = p
o:
	af = m.G1
	r = 0
	if base.B2i32(af == r)|base.B2i32(j == r) != 0 {
		goto p
	}
	l = e
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	al = m.G1
	if al == 0 {
		goto v
	}
w:
	av = m.G1
	if av == 1 {
		goto i
	}
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = R
	i = U
	o = S
	p = T
	goto k
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	goto w
l:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto m
n:
	ad = m.G0
	q = ad - 16
	m.G0 = q
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	c = q
	k = ae
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn10653(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = e
		u = 0
		goto a
	}
	l = ag
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto s
t:
	m.StepsLeft = b - 1
	Fn5099(m, k, 25365361, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ak = m.G1
	if ak == s {
		t = l
		u = s
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn799(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, g, D, E, F, G, H, I, J, K int32
	var n, h, L, N, O, P, Q, d, R, S, T, U, e, i, o, p int32
	var V, W, X, Y, Z, aa, ab, j, ac, ad, q, ae, c, k, af, r int32
	var ag, ah, l, ai, aj, s, ak, al, t, u, am, an, ao, ap, aq, ar int32
	var f, as, at, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, aE, aF int32
	var aG int32
	w = m.G1
	if w == 2 {
		goto b
	}
	g = l0
c:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	n = 0
e:
	if base.B2i32(D == 0)|base.B2i32(n == 0) != 0 {
		goto f
	}
g:
	aw = m.G1
	if aw == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto c
i:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + v
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + v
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
	n = K
	goto e
f:
	h = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	e = g
	i = 25246486
	o = h
	p = h
k:
	V = m.G1
	if V == 2 {
		goto l
	}
	j = h
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	c = o
	k = p
o:
	af = m.G1
	r = 0
	if base.B2i32(af == r)|base.B2i32(j == r) != 0 {
		goto p
	}
	l = e
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	al = m.G1
	if al == 0 {
		goto v
	}
w:
	av = m.G1
	if av == 1 {
		goto i
	}
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = R
	i = U
	o = S
	p = T
	goto k
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	goto w
l:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto m
n:
	ad = m.G0
	q = ad - 16
	m.G0 = q
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	c = q
	k = ae
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn10653(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = e
		u = 0
		goto a
	}
	l = ag
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto s
t:
	m.StepsLeft = b - 1
	Fn5099(m, k, 25365361, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ak = m.G1
	if ak == s {
		t = l
		u = s
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn821(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25269520, 25615920)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, c, e, d, a int32
	b = 0
	if uint32(l0) <= 127 {
		c = 1
		e = int32(*(*uint16)(unsafe.Add(f, uint32(l0<<(uint(c)%32))+uint32(_consts[13]))))
		return int32(uint32(e)>>(uint(l1)%32)) & c
	}
	if 12 < uint32(l1) {
		a = b
	} else {
		if int32(1)<<(uint(l1)%32)&4256 == 0 {
			a = b
		} else {
			d = -2139062144
			a = base.B2i32(l0&d == d) | base.B2i32(l0&-8355712 == 8421504) | base.B2i32(l0&-32640 == 32896)
		}
	}
	return a
}
func Fn863(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, d, A, B, C, D, E, F, G, H int32
	var j, e, I, J, K, L, N, f, O, P, Q, c, k, l, R, S int32
	var T, U, V, W, X, n, Y, Z, aa, g, h, ab, o, ac, ad, p int32
	var ae, af, ag, ah, ai, aj, ak, i, al, am, an, q, ao, r, ap, aq int32
	var ar, as, at, au, s, av, aw, ax, ay, az int32
	t = m.G1
	if t == 2 {
		goto b
	}
	d = l0
c:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto d
	}
	j = 0
e:
	if base.B2i32(A == 0)|base.B2i32(j == 0) != 0 {
		goto f
	}
	r = d
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = z
	goto c
i:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + s
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = d
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + s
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
	j = H
	goto e
f:
	e = 0
	I = m.G1
	if I == 2 {
		goto j
	}
	c = 25297856
	k = e
	l = e
k:
	R = m.G1
	if R == 2 {
		goto l
	}
	n = e
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
	g = k
	h = l
o:
	ab = m.G1
	o = 0
	if base.B2i32(ab == o)|base.B2i32(n == o) != 0 {
		goto p
	}
	p = c
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = m.G1
	if ao == 1 {
		goto i
	}
	r = q
	goto g
j:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = O
	k = Q
	l = P
	goto k
s:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
	q = 0
	goto a
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto m
n:
	m.StepsLeft = b - 1
	Z = Fn12754(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn4681(m)
	a = m.M
	b = m.StepsLeft
	g = Z
	h = aa
	goto o
p:
	m.StepsLeft = b - 1
	ac = Fn9601(m, c, g, h)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto s
	}
	p = ac
	goto q
r:
	q = p
	goto a
h:
	m.StepsLeft = b
	return r
}
func Fn865(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25313511, 25618840)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, k, l, d, g, h, i, n, o, p, j int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))))
	if c < 0 {
		e = -1
		if c == e {
			f = 1
		} else {
			f = e
		}
		return f
	}
	if l1 == l0+1 {
		k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
		return 0 - k
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(l|c<<8)+uint32(_consts[14]))))
	if d < 0 {
		g = -1
		if d == g {
			h = 2
		} else {
			h = g
		}
		return h
	}
	i = l0 + 2
	if l1 == i {
		n = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
		return 1 - n
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o|d<<8)+uint32(_consts[14]))))
	if p == 255 {
		j = 3
	} else {
		j = -1
	}
	return j
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, w, o, p, q, d, r, e, f, g, s, t, u, h, x int32
	var c, i, j, y, v, k int32
	_ = x
	l = 0
	if uint32(l1) <= 14 {
		goto b
	}
	p = l1 - 15
	if 5 < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(p<<2)+uint32(_consts[16])))
	d = 0
	r = q + 4
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	if e != 0 {
		goto d
	}
	j = d
e:
	if uint32(j) < uint32(e) {
		goto f
	}
	v = d
g:
	k = v
a:
	m.StepsLeft = a
	return k
b:
	if uint32(l0) <= 127 {
		goto h
	}
	if 16777215 < uint32(l0) {
		k = l
		goto a
	}
	if base.B2i32(l1 != 12)&base.B2i32(l1&13 != 5) != 0 {
		k = l
		goto a
	}
	o = 8421504
	if l0&o == o {
		goto i
	}
	m.StepsLeft = a
	return base.B2i32(l0&16744576 == 32896)
h:
	n = 1
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(n)%32))+uint32(_consts[13]))))
	m.StepsLeft = a
	return int32(uint32(w)>>(uint(l1)%32)) & n
i:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a
	return -6
d:
	f = e
	g = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = f + g
	t = 1
	u = int32(uint32(s) >> (uint(t) % 32))
	h = *(*int32)(unsafe.Add(b, uint32(r+(s<<2|4))))
	x = base.B2i32(uint32(h) < uint32(l0))
	if uint32(h) < uint32(l0) {
		goto k
	}
	c = g
l:
	if uint32(h) < uint32(l0) {
		goto m
	}
	i = u
n:
	if uint32(c) < uint32(i) {
		f = i
		g = c
		goto j
	}
	j = c
	goto e
k:
	c = u + t
	goto l
m:
	i = f
	goto n
f:
	y = *(*int32)(unsafe.Add(b, uint32(r+j<<3)))
	v = base.B2i32(uint32(y) <= uint32(l0))
	goto g
}
func Fn878(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25311815, 25621828)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, i, j, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))))
	if uint32((b+1)&255) <= 161 {
		d = -1
		if c == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[18])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|c<<8)+uint32(_consts[17]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn886(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25306405, 25623440)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn900(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25341892, 25626292)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn909(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25317914, 25627648)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, i, j, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	if uint32((b+1)&255) <= 129 {
		d = -1
		if c == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[20])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|c<<8)+uint32(_consts[19]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn917(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25340918, 25629520)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn923(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25342058, 25630352)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn929(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25340788, 25631552)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn931(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25339465, 25632144)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn937(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25339014, 25633264)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn943(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4631(m, 25338527, 25634464)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1035(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5732(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn1069(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn1070(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5719(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn1131(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, B int32
	var i, C, D, E, f, F, j, g, h, k, G, d, H, I, e, J int32
	var K, L, N, O, P, l, Q, R, S, T, U int32
	n = m.G1
	if n == 2 {
		goto c
	}
	c = l0
d:
	u = m.G1
	v = m.G1
	if v == 2 {
		goto e
	}
	i = 0
f:
	if base.B2i32(u == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = t
	goto d
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = P + l
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + l
	m.StepsLeft = b
	return
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
	goto f
g:
	m.StepsLeft = b - 1
	Fn289(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto k
	}
	goto h
i:
	E = m.G0
	f = E - 16
	m.G0 = f
	if c == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	if F != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	goto j
l:
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == 0 {
		goto m
	}
	d = j
n:
	if d == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	if H != 0 {
		e = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5763(m, I, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	J = Fn5645(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, J, c)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	m.StepsLeft = b - 1
	g = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		e = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = G
	goto n
}
func Fn1139(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, B int32
	var i, C, D, E, f, F, j, g, h, k, G, d, H, I, e, J int32
	var K, L, N, O, P, l, Q, R, S, T, U int32
	n = m.G1
	if n == 2 {
		goto c
	}
	c = l0
d:
	u = m.G1
	v = m.G1
	if v == 2 {
		goto e
	}
	i = 0
f:
	if base.B2i32(u == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
h:
	D = m.G1
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
c:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = t
	goto d
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = P + l
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + l
	m.StepsLeft = b
	return
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
	goto f
g:
	m.StepsLeft = b - 1
	Fn282(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		goto k
	}
	goto h
i:
	E = m.G0
	f = E - 16
	m.G0 = f
	if c == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	if F != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	goto j
l:
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	if j == 0 {
		goto m
	}
	d = j
n:
	if d == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	if H != 0 {
		e = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5763(m, I, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	J = Fn5645(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, J, c)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	m.StepsLeft = b - 1
	g = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		e = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = G
	goto n
}
func Fn1164(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var g, d, l, j, e, h, b, i, n, o, p, q, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	l = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if g < l {
		goto b
	}
c:
	m.StepsLeft = c
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto d
	}
	h = d
	i = j
	e = h
	b = i
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n < g {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k != 0 {
		h = b
		i = k
		e = h
		b = i
		goto e
	}
	f = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = g
	goto c
d:
	f = d
	goto a
f:
	f = e
	goto a
}
func Fn1271(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var j, k, e, f, b, p, q, g, h, l, c, n, o, d int32
	j = *(*int32)(unsafe.Add(i, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(i, uint32(l0)+44))
	if uint32(k) <= uint32(j) {
		d = 1
		goto a
	}
	e = 0
	f = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(i, uint32(f))))
	p = base.B2i32(b == 10)
	q = base.B2i32(b == 35)
	g = p | q
	if b == 10 {
		d = g
		goto a
	}
	if b == 35 {
		d = g
		goto a
	}
	h = b - 9
	if uint32(h&255) < 5 {
		goto c
	}
	l = g
d:
	if b == 32 {
		goto e
	}
	c = l
f:
	if 23 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&8388637 == 0 {
		goto h
	}
	n = 1
	o = f + n
	if o != k {
		e = c
		f = o
		goto b
	}
	d = n
a:
	m.StepsLeft = a
	return d
c:
	l = e
	goto d
e:
	c = e
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn1276(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ag, c, ah, s, L, t, u, N, O, P, v, k, w, l, Q int32
	var ai, x, aj, ak, e, n, f, R, al, y, S, am, T, U, V, an int32
	var o, W, ao, X, z, ap, g, p, d, A, B, C, aq, ar, h, q int32
	var i, Y, as, D, Z, at, aa, ab, au, r, ac, av, ad, E, F, aw int32
	var G, ax, ae, af, ay, az, H, aA, j, I, J, aB int32
	K = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if l1 == K {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(ah)>>8)&127 - 25 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB | -2147483648
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if 2 <= uint32(C) {
		goto o
	}
	ae = C
p:
	af = 0
	if ae != 1 {
		j = af
		goto b
	}
	if uint32(d) < 3904 {
		goto g
	}
	if d&14 != 0 {
		goto g
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		j = af
		goto b
	}
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	az = Fn6833(m, d, ay)
	a = m.M
	b = m.StepsLeft
	I = az
h:
	if I == 0 {
		goto a
	}
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = c + 12
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if P == t {
		goto q
	}
	v = O
	k = N
	w = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 2 <= uint32(l) {
		goto s
	}
	if l != 1 {
		e = v
		n = k
		f = w
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	m.StepsLeft = b - 1
	ak = Fn8041(m, l0, s, aj)
	a = m.M
	b = m.StepsLeft
	p = ak
e:
	if p != 0 {
		goto f
	}
	goto a
d:
	if uint32(e) < 2 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R <= 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	y = al
	S = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if s == am {
		goto u
	}
	T = S - 1
	if T != 0 {
		y = y + 4
		S = T
		goto t
	}
i:
	U = 0
	if uint32(f) < 2 {
		g = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V <= 0 {
		g = U
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	W = V
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+an)))
	if ao == s {
		goto w
	}
	X = W - 1
	if X != 0 {
		o = o + 4
		W = X
		goto v
	}
	p = 0
	goto e
q:
	e = O
	n = N
	f = t
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if k != 0 {
		goto x
	}
	x = 0
y:
	if l != 0 {
		v = Q
		k = x
		w = l
		goto r
	}
	e = Q
	n = x
	f = t
	goto d
x:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = ai
	goto y
u:
	p = 1
	goto e
c:
	p = g
	goto e
w:
	z = 1
	if L == 0 {
		g = z
		goto c
	}
	if n == 0 {
		g = z
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + o
	g = z
	goto c
b:
	I = j
	goto h
z:
	H = 1
	if A == 0 {
		j = H
		goto b
	}
	if h == 0 {
		j = H
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + r
	j = H
	goto b
o:
	aq = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	h = aq
	q = C
	i = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Y <= 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = as
	Z = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == at {
		goto C
	}
	aa = Z - 1
	if aa != 0 {
		D = D + 4
		Z = aa
		goto B
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < ab {
		goto D
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(q+12)))
	F = 0
	if A == F {
		G = F
		goto l
	}
	if h == 0 {
		G = F
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+12)))
	G = aw
l:
	ax = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(E) {
		h = G
		q = E
		i = ax
		goto A
	}
	ae = E
	goto p
C:
	I = 1
	goto h
D:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ac = ab
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av == d {
		goto z
	}
	ad = ac - 1
	if ad != 0 {
		r = r + 4
		ac = ad
		goto E
	}
	goto k
	goto k
}
func Fn1333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, o, d, i, p, j, e, k, q, f, l, r, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(c) < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	d = o
	i = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 == p {
		goto d
	}
	j = i - 1
	if j != 0 {
		d = d + 4
		i = j
		goto c
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if uint32(e) < 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if k <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	f = q
	l = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	if l1 == r {
		goto f
	}
	n = l - 1
	if n != 0 {
		f = f + 4
		l = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, w, H, d, e, f, I, J, g, K, L, x, y, h, z, N int32
	var A, i, j, k, O, P, l, Q, R, B, C, n, o, p, S, T int32
	var q, U, V, D, E, r, s, t, W, X, u, Y, Z, F, G, c int32
	if 6 <= l2 {
		goto d
	}
	if l2 != 5 {
		goto b
	}
c:
	h = l2 - 4
	z = l1 + h
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if N != 45 {
		goto b
	}
	A = z + 1
	i = A
	j = 25194863
	k = 3
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[24]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[24]))))
	B = Q - R
	if B == 0 {
		i = i + l
		j = j + l
		k = k - l
		goto e
	}
	C = B
g:
	if C == 0 {
		c = h
		goto a
	}
	n = A
	o = 25299148
	p = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	q = 1
	U = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[24]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[24]))))
	D = U - V
	if D == 0 {
		n = n + q
		o = o + q
		p = p - q
		goto h
	}
	E = D
j:
	if E != 0 {
		goto b
	}
	if l2 != 8 {
		c = h
		goto a
	}
	r = l1
	s = 25299143
	t = 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	u = 1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X)+uint32(_consts[24]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[24]))))
	F = Y - Z
	if F == 0 {
		r = r + u
		s = s + u
		t = t - u
		goto k
	}
	G = F
m:
	if G != 0 {
		c = 4
		goto a
	}
b:
	c = l2
a:
	m.StepsLeft = b
	return c
d:
	v = l2 - 5
	w = l1 + v
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if H != 45 {
		goto c
	}
	d = w + 1
	e = 25170880
	f = 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[24]))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[24]))))
	x = K - L
	if x == 0 {
		d = d + g
		e = e + g
		f = f - g
		goto n
	}
	y = x
p:
	if y != 0 {
		goto c
	}
	c = v
	goto a
o:
	y = 0
	goto p
f:
	C = 0
	goto g
i:
	E = 0
	goto j
l:
	G = 0
	goto m
}
func Fn1414(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 36 {
	case 0, 5, 6, 7, 10, 26, 27, 57, 58, 88, 89:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn1428(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, i, j, f, c, k, r, l, n, g, s, t, o, d, p int32
	var e int32
	if l0 == 0 {
		e = 1
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch int32(uint32(q)>>8)&127 - 43 {
	case 0:
		j = l0
		goto e
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto b
	case 2:
		goto g
	default:
		e = h
	}
a:
	m.StepsLeft = a
	return e
b:
	e = 1
	goto a
e:
	f = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if c == 0 {
		d = 1
		goto c
	}
	k = 0
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	switch int32(uint32(r)>>8)&127 - 43 {
	case 0:
		n = c
		goto f
	case 1, 16, 17, 18, 19, 20, 25, 52, 53, 54, 58, 66, 67, 68:
		goto d
	case 2:
		goto i
	default:
		d = k
	}
c:
	if d == 0 {
		e = h
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+32))
	if p != 0 {
		f = p
		goto h
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	j = i
	goto e
d:
	d = 1
	goto c
f:
	g = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+24))
	m.StepsLeft = a - 1
	t = Fn1428(m, s)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		d = k
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+32))
	if o != 0 {
		g = o
		goto j
	}
	goto d
i:
	l = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l == 0 {
		goto d
	}
	n = l
	goto f
}
func Fn1491(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn1495(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var a, i, f, n, o, j, p, g, e, k, l, q, h, c int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	i = int32(*(*int8)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))))
	if i < 0 {
		c = a
		goto a
	}
	f = l0 + 1
	if l1 != f {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[42])))
	g = 0 - p
c:
	if g < 2 {
		c = a
		goto a
	}
	if uint32(l1) <= uint32(f) {
		c = a
		goto a
	}
	e = 0
	k = a
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = l0 + e
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	h = q | k<<8
	if g <= e+2 {
		c = h
		goto a
	}
	if uint32(l+2) < uint32(l1) {
		e = e + 1
		k = h
		goto d
	}
	c = h
a:
	m.StepsLeft = d
	return c
b:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n|i<<8)+uint32(_consts[41]))))
	if o == 255 {
		goto e
	}
	j = -1
f:
	g = j
	goto c
e:
	j = 2
	goto f
}
func Fn1582(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5732(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn1647(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 26318468
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11517(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10530(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[43]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11521(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25290274, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 26318560
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11517(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10530(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[43]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11521(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25290274, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, k, b, c, l, d, e, f, n, g, o, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	b = 63
	c = 128
	l = k&b | c
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(l)
	d = 15
	e = 6
	f = i&b<<10 | j&d<<16 | h&d<<(uint(e)%32)
	n = int32(uint32(f)>>(uint(e)%32))&b | c
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(n)
	g = f + 65536
	o = int32(uint32(g)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
	p = int32(uint32(g)>>12)&b | c
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(p)
	return 4
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, k, c, b, d, l, e, n, f, g, o, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	c = 237
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
	b = 63
	d = 128
	l = k&b | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(l)
	e = j & b
	n = e | 176
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(n)
	f = 6
	g = i & b << 12
	o = int32(uint32(e<<(uint(f)%32)|g)>>10)&b | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(o)
	p = int32(uint32(h&7<<18|g+8323072)>>16) | 160
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(p)
	return f
}
func Fn1655(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 26498520
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11517(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10530(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[43]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11521(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25290274, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 26498612
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11517(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10530(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[43]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11521(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25290274, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d, i, j, k, l int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	b = e + (f*12600 + g*1260 + h*10) - 1810682
	c = 63
	d = 128
	i = b&c | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(i)
	j = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	k = int32(uint32(b)>>6)&c | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(k)
	l = int32(uint32(b)>>12)&c | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(l)
	return 4
}
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, e, i, j, f, b, g, h, k, l, n int32
	c = int32(uint32(l3) >> 8)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l3&33554432 != 0 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		f = 10
		b = i - c + (j+(e*f+d)*126)*f - 1507328
	} else {
		b = e<<8 | d - c + 24055
	}
	g = 63
	h = 128
	k = b&g | h
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(k)
	l = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(l)
	n = int32(uint32(b)>>6)&g | h
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(n)
	return 3
}
func Fn1658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, k, l, d, e, n, o, p, q, f, r int32
	var s int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	c = 63
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	b = g&c | (h&7<<18 | i&c<<12) | j&c<<6 - 65536
	k = base.I32_div_u_s(b, int32(12600))
	l = k - 112
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(l)
	d = 10
	e = base.I32_div_u_s(b, d)
	n = base.I32_rem_u_s(e, int32(126))
	o = n - 127
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(o)
	p = base.I32_div_u_s(b, int32(1260))
	q = base.I32_rem_u_s(p, d)
	f = 48
	r = q | f
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(r)
	s = b - e*d | f
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(s)
	return 4
}
func Fn1660(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 26670480
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11517(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10530(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[43]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11521(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25290274, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 26670572
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11517(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10530(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[43]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11521(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25290274, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1675(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 26862256
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11517(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10530(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[43]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11521(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25290274, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 26862348
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11517(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10530(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[43]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11521(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25290274, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, c, d, e, i, f, j int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 142 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(g)
		return 1
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b & 1
	d = h + c*-94
	if 129 < d {
		e = 254
	} else {
		e = 253
	}
	i = e + d
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(i)
	if uint32(b) < 223 {
		f = 48
	} else {
		f = 112
	}
	j = int32(uint32(b+c)>>1) + f
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	return 2
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, d, b, n, e, f, g, h, o, i, j int32
	_ = n
	if l2 == 1 {
		k = 142
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = l
	} else {
		c = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		if 0 <= c {
			d = 97
		} else {
			d = 96
		}
		b = d + c&255
		n = base.B2i32(254 < uint32(b))
		if 254 < uint32(b) {
			e = -96
		} else {
			e = -97
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		g = f << 1
		if 223 < uint32(f) {
			h = g ^ 128
		} else {
			h = g
		}
		o = e + h
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
		if 254 < uint32(b) {
			i = b + 162
		} else {
			i = b
		}
		j = i
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(j)
	return 2
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b&248 != 216 {
		goto c
	}
	if b&220 != 216 {
		goto a
	}
	switch l0 ^ -1 + l1 {
	case 0:
		e = -4
		goto b
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g&252 != 220 {
		goto a
	}
	return 4
c:
	c = 2
	if l1-l0 < c {
		goto f
	}
	d = c
g:
	return d
f:
	d = -2
	goto g
b:
	return e
a:
	e = -1
	goto b
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if f&252 != 220 {
		goto a
	}
	return -2
d:
	return -3
}
func Fn1771(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 27696416
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11517(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10530(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[43]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11521(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn5099(m, B, 25290274, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 27696508
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11517(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10530(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[43]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11521(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn5099(m, I, 25290274, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var a, i, f, n, o, j, p, g, e, k, l, q, h, c int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	i = int32(*(*int8)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))))
	if i < 0 {
		c = a
		goto a
	}
	f = l0 + 1
	if l1 != f {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[45])))
	g = 0 - p
c:
	if g < 2 {
		c = a
		goto a
	}
	if uint32(l1) <= uint32(f) {
		c = a
		goto a
	}
	e = 0
	k = a
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	l = l0 + e
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	h = q | k<<8
	if g <= e+2 {
		c = h
		goto a
	}
	if uint32(l+2) < uint32(l1) {
		e = e + 1
		k = h
		goto d
	}
	c = h
a:
	m.StepsLeft = d
	return c
b:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n|i<<8)+uint32(_consts[44]))))
	if o == 255 {
		goto e
	}
	j = -1
f:
	g = j
	goto c
e:
	j = 2
	goto f
}
func Fn1791(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	var e, f, g, b, o, h, i, c, j, k, d, l, a, n int32
	var p int64
	if l2 < 0 {
		return -1
	}
	e = 16
	p = base.I64_rem_u_s(l2, int64(65521))
	f = base.I32_wrap_i64(p)
	g = l0 & 65535
	b = 65521
	o = base.I32_rem_u_s(g*f, b)
	h = int32(uint32(l0)>>(uint(e)%32)) + int32(uint32(l1)>>(uint(e)%32)) - f + o
	i = h + b
	if 131041 < uint32(i) {
		c = h - b
	} else {
		c = i
	}
	j = c << 16
	if 65520 < uint32(c) {
		k = j + 983040
	} else {
		k = j
	}
	d = 65520
	l = g + l1&65535
	if uint32(l+d) <= uint32(d) {
		a = d
	} else {
		a = l - 1
	}
	if 65520 < uint32(a) {
		n = a - 65521
	} else {
		n = a
	}
	return k | n
}
func Fn1806(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn1880(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, l, Y, Z, aa, ab, ac, ad, ae, af int32
	var z, n, ag, ah, ai, aj, ak, t, al, am, an, c, g, A, ao, ap int32
	var aq, ar, as, at, au, h, av, d, aw, ax, B, C, D, e, f, ay int32
	var u, E, az, F, aA, aB, aC, G, aD, i, H, j, k, aE, I, aF int32
	var aG, J, v, w, aH, aI, o, aJ, aK, aL, K, L, N, aM, aN, x int32
	var aO, aP, aQ, p, q, r, s, aR, aS, aT, aU, aV, aW, y, aX, aY int32
	var aZ, O, a0, P, a1, a2, a3, a4, a5, a6, a7, Q, a8, a9, ba, bb int32
	var bc int32
	R = m.G1
	if R == 2 {
		goto d
	}
	l = l0
e:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto f
	}
	z = 0
g:
	if base.B2i32(Y == 0)|base.B2i32(z == 0) != 0 {
		goto h
	}
	P = l
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	l = X
	goto e
k:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + Q
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + Q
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
	z = af
	goto g
h:
	n = 0
	ag = m.G1
	if ag == 2 {
		goto l
	}
	c = l
	g = n
	A = n
m:
	ao = m.G1
	if ao == 2 {
		goto n
	}
	h = n
o:
	av = m.G1
	if av != 0 {
		goto p
	}
	d = base.B2i32(c == 0)
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	D = n
	e = g
	f = d
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
u:
	az = m.G1
	F = 0
	if base.B2i32(az == F)|base.B2i32(h == F) != 0 {
		goto v
	}
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	j = e
	k = f
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	J = c
	v = j
	w = k
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	o = J
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	K = o
	L = v
	N = w
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	x = K
L:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
N:
	aQ = m.G1
	if aQ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		goto k
	}
	P = O
	goto i
l:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = al
	g = an
	A = am
	goto m
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	O = 0
	goto c
n:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	h = au
	goto o
p:
	d = A
	goto q
r:
	if d != 0 {
		j = g
		k = d
		goto b
	}
	if c&3 != 0 {
		j = g
		k = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		j = g
		k = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = B & -2
	D = C
	e = B
	f = C
	goto s
t:
	u = D
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27717632 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if E != 0 {
		u = E
		goto P
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, f, 27717632)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		p = c
		q = e
		r = f
		s = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	G = c + 20
	if e&1 == 0 {
		goto Q
	}
	i = G
R:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H&1 == 0 {
		J = i
		v = e
		w = f
		goto D
	}
	if H&64 != 0 {
		K = i
		L = e
		N = f
		goto J
	}
	O = i
	goto c
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	i = aD
	goto R
A:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25269691)
	a = m.M
	b = m.StepsLeft
	I = 1
	aF = m.G1
	if aF == I {
		p = c
		q = j
		r = k
		s = I
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aI = *(*int32)(unsafe.Add(a, _consts[49]))
	o = aI
	goto F
G:
	m.StepsLeft = b - 1
	Fn5099(m, o, 25238637, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		p = o
		q = v
		r = w
		s = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aN = *(*int32)(unsafe.Add(a, _consts[50]))
	x = aN
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, x, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = x
		q = L
		r = N
		s = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+80))
	m.StepsLeft = b
	return a2
}
func Fn1937(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn1929(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn1968(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, d int32
	var v, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	v = m.G1
	if v == 0 {
		goto f
	}
g:
	x = m.G1
	e = 0
	if base.B2i32(x == e)|base.B2i32(d == e) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
i:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w | 8
	goto g
h:
	m.StepsLeft = b - 1
	Fn1929(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn1975(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn1940(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn2041(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, Y, Z, c, aa, ab, ac, ad, ae, af, ag, w int32
	var ah, ai, x, h, aj, ak, al, am, an, i, ao, ap, aq, ar, e, y int32
	var z, A, as, at, au, av, aw, ax, ay, p, az, B, C, q, j, k int32
	var aA, D, l, E, aB, aC, d, f, aD, F, aE, aF, G, H, r, I int32
	var aG, J, aH, aI, K, s, L, N, O, P, aJ, aK, aL, aM, aN, aO int32
	var n, aP, aQ, aR, aS, aT, aU, t, aV, Q, u, v, R, aW, g, aX int32
	var aY, o, aZ, a0, a1, a2, a3, a4, S, a5, a6, a7, a8, a9 int32
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	w = 0
h:
	ah = m.G1
	if ah|c != 0 {
		goto i
	}
j:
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
	c = Z
	goto f
k:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + S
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
	w = ag
	goto h
i:
	ai = m.G1
	x = 0
	if base.B2i32(ai == x)|base.B2i32(w == x) != 0 {
		goto l
	}
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
o:
	goto j
l:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	e = c
	y = h
	z = h
	A = h
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	p = h
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	q = y
	j = z
	k = A
u:
	aA = m.G1
	if j != 0 {
		goto v
	}
	D = 1
w:
	if D != 0 {
		goto x
	}
	r = q
	I = j
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
c:
	aS = m.G1
	if aS == 1 {
		goto k
	}
	goto m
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
	e = ao
	y = ap
	z = aq
	A = ar
	goto q
d:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	goto c
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto s
t:
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	C = e + 8
	q = B
	j = base.B2i32(B == C)
	k = C
	goto u
v:
	D = aA
	goto w
x:
	l = q
	E = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto D
	}
	d = l
	f = E
E:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(p == F) != 0 {
		goto F
	}
G:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	H = f
I:
	r = d
	I = H
	goto y
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = aC
	f = l
	goto E
F:
	m.StepsLeft = b - 1
	Fn1998(m, f)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		N = d
		O = f
		P = 0
		goto d
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5766(m, f)
	a = m.M
	b = m.StepsLeft
	G = base.B2i32(d != k)
	if d != k {
		l = d
		E = G
		goto C
	}
	H = G
	goto I
z:
	m.StepsLeft = b - 1
	Fn1998(m, r)
	a = m.M
	b = m.StepsLeft
	J = 1
	aH = m.G1
	if aH == J {
		N = r
		O = I
		P = J
		goto d
	}
	goto A
B:
	K = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if K != 0 {
		goto J
	}
K:
	goto c
J:
	s = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn5766(m, s)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		s = L
		goto L
	}
	goto K
n:
	aU = m.G0
	t = aU - 16
	m.G0 = t
	if c == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	if aV != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
	goto o
M:
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q == 0 {
		goto N
	}
	g = Q
O:
	if g == 0 {
		o = g
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[23]))
	if aX != 0 {
		o = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn5763(m, aY, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	aZ = Fn5645(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, aZ, c)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	m.StepsLeft = b - 1
	u = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	v = 0
	if u == v {
		o = v
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if R == 0 {
		o = v
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R+12)))
	g = aW
	goto O
}
func Fn2044(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, l, S, T, U, V, W, X, Y, Z int32
	var r, f, aa, ab, ac, ad, ae, g, af, ag, ah, ai, d, s, t, u int32
	var aj, ak, al, am, an, ao, ap, n, aq, v, w, o, h, i, ar, x int32
	var j, y, as, at, c, e, au, z, av, aw, A, B, p, C, ax, D int32
	var ay, az, E, q, F, G, H, I, aA, aB, aC, aD, aE, aF, k, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, J, aP, aQ, aR, aS, aT int32
	K = m.G1
	if K == 2 {
		goto d
	}
	l = l0
e:
	S = m.G1
	T = m.G1
	if T == 2 {
		goto f
	}
	r = 0
g:
	if base.B2i32(S == 0)|base.B2i32(r == 0) != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = R
	goto e
j:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + J
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + J
	m.StepsLeft = b
	return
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
	f = 0
	aa = m.G1
	if aa == 2 {
		goto k
	}
	d = l
	s = f
	t = f
	u = f
l:
	aj = m.G1
	if aj == 2 {
		goto m
	}
	n = f
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	o = s
	h = t
	i = u
p:
	ar = m.G1
	if h != 0 {
		goto q
	}
	x = 1
r:
	if x != 0 {
		goto s
	}
	p = o
	C = h
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		goto w
	}
a:
	aJ = m.G1
	if aJ == 1 {
		goto j
	}
	goto i
k:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = af
	s = ag
	t = ah
	u = ai
	goto l
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = I
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 16
	goto a
m:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = ap
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = d + 8
	o = v
	h = base.B2i32(v == w)
	i = w
	goto p
q:
	x = ar
	goto r
s:
	j = o
	y = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = m.G1
	if as == 0 {
		goto y
	}
	c = j
	e = y
z:
	au = m.G1
	z = 0
	if base.B2i32(au == z)|base.B2i32(n == z) != 0 {
		goto A
	}
B:
	aw = m.G1
	if aw == 0 {
		goto C
	}
	B = e
D:
	p = c
	C = B
	goto t
y:
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = at
	e = j
	goto z
A:
	m.StepsLeft = b - 1
	Fn1998(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		G = c
		H = e
		I = 0
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn5766(m, e)
	a = m.M
	b = m.StepsLeft
	A = base.B2i32(c != i)
	if c != i {
		j = c
		y = A
		goto x
	}
	B = A
	goto D
u:
	m.StepsLeft = b - 1
	Fn1998(m, p)
	a = m.M
	b = m.StepsLeft
	D = 1
	ay = m.G1
	if ay == D {
		G = p
		H = C
		I = D
		goto b
	}
	goto v
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E != 0 {
		goto E
	}
c:
	goto a
E:
	q = E
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	Fn5766(m, q)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		q = F
		goto F
	}
	goto c
	goto c
}
func Fn2064(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, x, c, y, z, A, B, C, D, E, j int32
	var F, G, k, H, I, J, K, L, N, O, f, P, Q, R, S, T int32
	var U, V, W, l, X, Y, Z, aa, ab, ac, n, ad, ae, af, ag, ah int32
	var ai, aj, ak, g, al, o, h, i, p, am, d, an, ao, e, ap, aq int32
	var ar, as, at, au, q, av, aw, ax, ay, az int32
	r = m.G1
	if r == 2 {
		goto d
	}
	c = l0
e:
	y = m.G1
	if y == 2 {
		goto f
	}
	j = 0
g:
	F = m.G1
	if F|c != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	c = x
	goto e
j:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + q
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + q
	m.StepsLeft = b
	return
f:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	j = E
	goto g
h:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(j == k) != 0 {
		goto k
	}
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	goto i
k:
	H = m.G1
	if H == 2 {
		goto o
	}
	f = c
p:
	P = m.G1
	Q = m.G1
	if Q == 2 {
		goto q
	}
	l = 0
r:
	if base.B2i32(P == 0)|base.B2i32(l == 0) != 0 {
		goto s
	}
c:
	ai = m.G1
	if ai == 1 {
		goto j
	}
	goto l
o:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	f = O
	goto p
t:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + n
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = f
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + n
	goto c
q:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = W
	goto r
s:
	m.StepsLeft = b - 1
	Fn1997(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto t
	}
	goto c
m:
	ak = m.G0
	g = ak - 16
	m.G0 = g
	if c == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	if al != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	goto n
u:
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	if o == 0 {
		goto v
	}
	d = o
w:
	if d == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	if an != 0 {
		e = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5763(m, ao, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	ap = Fn5645(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, ap, c)
	a = m.M
	b = m.StepsLeft
	goto b
v:
	m.StepsLeft = b - 1
	h = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	i = 0
	if h == i {
		e = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if p == 0 {
		e = i
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(p+12)))
	d = am
	goto w
}
func Fn2197(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn2279(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn2326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, c, d, e, g, k, l, h, i, j int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = l0
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if e == g {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[51]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[51]))))
	h = k - l
	if h != 0 {
		j = h
		goto a
	}
f:
	i = 1
	c = c + i
	d = d + i
	goto d
a:
	m.StepsLeft = a
	return j
b:
	if l1 != 0 {
		goto g
	}
	f = 0
h:
	j = f
	goto a
g:
	f = -1
	goto h
c:
	m.StepsLeft = a
	return 1
e:
	if e != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, e, c, g, h, i, l, n, d, j, k, o, p int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 0 < l2 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	if l1 != 0 {
		goto f
	}
	f = 0
g:
	m.StepsLeft = a
	return f
f:
	f = -1
	goto g
c:
	m.StepsLeft = a
	return 1
a:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[51]))))
	m.StepsLeft = a
	return k - p
d:
	e = l0
	c = l1
	g = l2 + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h == 0 {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[51]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[51]))))
	if i != n {
		k = i
		goto a
	}
	d = 1
	j = g - d
	if uint32(d) < uint32(j) {
		e = e + d
		c = c + d
		g = j
		goto h
	}
	goto e
i:
	k = 0
	goto a
}
func Fn2346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var p, h, i, q, j, c, r, k, l, n, d, s, e, f, t, u int32
	var g, o, v, w, x, y, z int32
	p = 0
	if l1 == p {
		goto c
	}
	h = 28477888
	i = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if c == 0 {
		e = j
		f = c
		goto a
	}
	if j != c {
		e = j
		f = c
		goto a
	}
	r = 1
	k = l1 + r
	l = q + r
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if d == 0 {
		e = n
		f = d
		goto a
	}
	s = 1
	if n == d {
		k = k + s
		l = l + s
		goto e
	}
	e = n
	f = d
a:
	if f-e == 0 {
		goto f
	}
	t = 28
	u = i + 1
	if u != t {
		h = h + 12
		i = u
		goto d
	}
	g = t
b:
	o = g*12 + 28477888
	v = g - 29
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v + 1
	if w == 0 {
		goto h
	}
	x = o + 12
	y = *(*int32)(unsafe.Add(b, uint32(o+16)))
	if y == 0 {
		o = x
		v = w
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a
	return z
c:
	g = -1
	goto b
f:
	g = i
	goto b
h:
	m.StepsLeft = a
	return 0
}
func Fn2442(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return base.I32_wrap_i64(i)
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 0
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return -1
		}
		m.StepsLeft = a
		return base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn2511(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return base.I32_wrap_i64(d)
}
func Fn2443(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return i
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return int64(-9223372036854775807 - 1)
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 9223372036854775807
		}
		m.StepsLeft = a
		return base.I64_trunc_sat_f64_s(f)
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn2511(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return d
}
func Fn2444(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return i
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return int64(-9223372036854775807 - 1)
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 9223372036854775807
		}
		m.StepsLeft = a
		return base.I64_trunc_sat_f64_s(f)
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn2511(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return d
}
func Fn2499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var R, g, S, h, T, w, i, U, n, c, x, y, z, A, o, B int32
	var C, D, p, E, F, V, e, G, q, r, W, s, j, H, I, t int32
	var d, u, f, J, v, K, L, k, l, N, O, X, P, Y, Z, aa int32
	var Q int32
	if l1 == 0 {
		goto a
	}
	if l1&3 == 0 {
		c = l1
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if R == 0 {
		goto f
	}
	g = l1 + 1
	if g&3 == 0 {
		c = g
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		e = g
		goto c
	}
	h = l1 + 2
	if h&3 == 0 {
		c = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		e = h
		goto c
	}
	w = 3
	i = l1 + w
	if i&w == 0 {
		c = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		e = i
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	c = n
b:
	x = c - 5
	y = c - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 4
	A = x + z
	o = y + z
	B = *(*int32)(unsafe.Add(b, uint32(o)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = o
		goto g
	}
	D = A
	p = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	F = D + E
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 0 {
		D = F
		p = p + E
		goto h
	}
	e = F
c:
	G = e - l1
i:
	if l0 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if q == 0 {
		goto a
	}
	r = G & 1073741823
	W = *(*int32)(unsafe.Add(b, uint32(q)+4))
	s = 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q + s<<2
	H = j + 8
	if r == 0 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if I == 0 {
		goto l
	}
	t = j + 9
	d = l1
	u = r - 1
	f = I
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f != J {
		k = d
		l = f
		goto d
	}
	if J == 0 {
		k = d
		l = f
		goto d
	}
	if u == 0 {
		k = d
		l = f
		goto d
	}
	v = 1
	K = d + v
	L = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if L != 0 {
		t = t + v
		d = K
		u = u - v
		f = L
		goto m
	}
	k = K
	l = 0
d:
	N = k
	O = l
n:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	P = O - X
o:
	if P != 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r+H))))
	if Y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a
	return Z
a:
	m.StepsLeft = a
	return 0
f:
	G = 0
	goto i
e:
	aa = *(*int32)(unsafe.Add(b, uint32(j+4)))
	Q = aa + s
	if Q < W {
		s = Q
		goto j
	}
	goto a
k:
	P = 0
	goto o
l:
	N = l1
	O = 0
	goto n
}
func Fn2551(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, g, f, h, q, b, i, j, r, k, s, d, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 192 <= uint32(f) {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))))
		q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
		if q <= -65 {
			b = e + 2
			i = h
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				*(*int32)(unsafe.Add(a, uint32(l0))) = b
				j = 1
				r = int32(*(*uint8)(unsafe.Add(a, uint32(b-j))))
				k = r&63 | i<<6
				s = int32(*(*int8)(unsafe.Add(a, uint32(b))))
				if s < -64 {
					b = b + j
					i = k
					continue
				}
				break
				break
			}
			d = k
		} else {
			d = h
		}
		l = 65533
		if d&-2048 == 55296 {
			n = l
		} else {
			n = d
		}
		if uint32(d) < 128 {
			o = l
		} else {
			o = n
		}
		p = o
	} else {
		p = f
	}
	m.StepsLeft = c
	return p
}
func Fn2584(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn2582(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var d, e, t, n, b, f, u, o, c, h, i, j, p, v, w, q int32
	var k, r, l, s int32
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	e = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(g, uint32(e+(l2-1)))))
	if t != 32 {
		b = e
		goto a
	}
	n = e - 1
	if n != 0 {
		e = n
		goto c
	}
	b = 0
a:
	if l3 == 0 {
		c = d
		goto b
	}
	f = l3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(g, uint32(l4-1+f))))
	if u != 32 {
		goto e
	}
	o = f - 1
	if o != 0 {
		f = o
		goto d
	}
	c = d
b:
	if b < c {
		goto f
	}
	h = c
g:
	if h != 0 {
		goto h
	}
i:
	l = 0
j:
	if l != 0 {
		goto k
	}
	s = b - c
l:
	m.StepsLeft = a
	return s
e:
	c = f
	goto b
f:
	h = b
	goto g
h:
	i = l2
	j = l4
	p = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(g, uint32(j))))
	q = v - w
	if q != 0 {
		l = q
		goto j
	}
	k = 1
	r = p - k
	if r != 0 {
		i = i + k
		j = j + k
		p = r
		goto m
	}
	goto i
k:
	s = l
	goto l
}
func Fn2628(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	v := m.M
	var i, j, k, c, l, n, o, p, d, u, q int32
	var e, r, b, f, s, g, t, h int64
	if 8 <= uint64(l0) {
		goto b
	}
	if uint64(l0) < 2 {
		q = 0
		goto c
	}
	g = l0
	o = 40
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = g << 1
	p = o - 10
	if uint64(g) < 4 {
		g = t
		o = p
		goto d
	}
	h = t
	d = p
a:
	u = int32(*(*uint16)(unsafe.Add(v, uint32(base.I32_wrap_i64(h)&7<<1)+uint32(_consts[53]))))
	q = d + u - 10
c:
	m.StepsLeft = a
	return base.I32_extend16_s(q)
b:
	i = 40
	if 256 <= uint64(l0) {
		goto e
	}
	b = l0
	c = i
f:
	if uint64(b) < 16 {
		h = b
		d = c
		goto a
	}
	f = b
	l = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int64(uint64(f) >> 1)
	n = l + 10
	if 31 < uint64(f) {
		f = s
		l = n
		goto g
	}
	h = s
	d = n
	goto a
e:
	e = l0
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int64(uint64(e) >> 4)
	k = j + 40
	if 4095 < uint64(e) {
		e = r
		j = k
		goto h
	}
	b = r
	c = k
	goto f
}
func Fn2654(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn2638(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn2665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var b, d, e, g, h, c int32
	var i, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int64)(unsafe.Add(a, uint32(b)))
	if i < l3+base.I64_extend_i32_s(l2) {
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	c = 0
a:
	return c
b:
	if l2 != 0 {
		goto e
	}
f:
	d = 522
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if f <= l3 {
		c = d
		goto a
	}
	e = base.I32_wrap_i64(f - l3)
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l1, g+base.I32_wrap_i64(l3), e)
	return 522
e:
	base.MemoryFill(m, l1, int32(0), l2)
	goto f
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l1, h+base.I32_wrap_i64(l3), l2)
	goto d
}
func Fn2700(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, b, d, g, h, i int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if c&17 == 0 {
	} else {
		e = c & 65519
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(e)
		if c&1 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
			f = e ^ 3
			*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(f)
			b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
				g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
				if g == 0 {
				} else {
					h = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(h)
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			if c&8 != 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if i != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
				}
			}
		}
	}
	return
}
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, b, h, i, c, j int32
	var d, k, f, l int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = g
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
		i = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
		c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if j == 0 {
			b = c
			continue
		}
		break
		break
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k + f
	l = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l + f
	m.StepsLeft = e
	return c
}
func Fn2811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var l, e, f, c, g, n, h, i, d, j, o, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l+l1<<4)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f != 0 {
		c = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+8))
			n = *(*int32)(unsafe.Add(a, uint32(g)+20))
			if l2 == n {
				*(*int32)(unsafe.Add(a, uint32(g)+20)) = l3
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if i != 0 {
		d = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(d)+8))
			o = *(*int32)(unsafe.Add(a, uint32(j)+44))
			if l2 == o {
				*(*int32)(unsafe.Add(a, uint32(j)+44)) = l3
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2842(m *base.Module, l0 int32, l1 int64) int32 {
	c := m.M
	var a, b int64
	a = *(*int64)(unsafe.Add(c, uint32(l0)))
	if l1 == int64(-9223372036854775807-1) {
		goto c
	}
	if l1 <= 0 {
		goto d
	}
	if 0 <= a {
		goto a
	}
	if -9223372036854775807-a <= 1-l1 {
		goto a
	}
	return 1
b:
	*(*int64)(unsafe.Add(c, uint32(l0))) = b
	return 0
c:
	if !(0 <= a) {
		b = a & 9223372036854775807
		goto b
	}
	return 1
a:
	b = a - l1
	goto b
d:
	if a <= 0 {
		goto a
	}
	if uint64(0-l1) <= uint64(a^9223372036854775807) {
		goto a
	}
	return 1
}
func Fn2875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, l, n, c, q, r, s, d, e, f, o, p, g, t int32
	var u, v, k, w int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
	if 2 <= l1 {
		i = l1 - 1
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if j == 0 {
			d = 0
		} else {
			if 2 <= i {
				l = i - 1
				m.StepsLeft = b - 1
				n = Fn2875(m, l0, l)
				a = m.M
				b = m.StepsLeft
				c = *(*int32)(unsafe.Add(a, uint32(l0)))
				if c == 0 {
					d = n
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
					q = *(*int32)(unsafe.Add(a, uint32(c)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = q
					m.StepsLeft = b - 1
					r = Fn2875(m, l0, l)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					d = c
				}
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(j)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
				d = j
			}
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			m.StepsLeft = b
			return d
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		if f == 0 {
			k = 0
		} else {
			if 2 <= i {
				o = i - 1
				m.StepsLeft = b - 1
				p = Fn2875(m, l0, o)
				a = m.M
				b = m.StepsLeft
				g = *(*int32)(unsafe.Add(a, uint32(l0)))
				if g == 0 {
					k = p
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
					t = *(*int32)(unsafe.Add(a, uint32(g)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = t
					m.StepsLeft = b - 1
					u = Fn2875(m, l0, o)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
					k = g
				}
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = v
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
				k = f
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
		m.StepsLeft = b
		return e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b
	return h
}
func Fn2910(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, g, c, h, d, e, i, f, j, k, l, n, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	c = q + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+c<<2))) = l1
	h = int32(uint32(c) >> (uint(g) % 32))
	if h == 0 {
		goto a
	}
	e = h
	f = c
	d = e
	i = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 2
	k = l0 + d<<(uint(j)%32)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l0 + i<<(uint(j)%32)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l) <= uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	p = int32(uint32(d) >> 1)
	if p != 0 {
		e = p
		f = d
		d = e
		i = f
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn2922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, b, o, p, f, c, q, r, d, g, h int32
	var s, i, j, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l1 != 0 {
		if l1 < 0 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+36))
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			s = base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10, base.I64_extend_i32_s(o+p))
			f = base.I32_wrap_i64(s)
		} else {
			f = l1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		i = 1000000000
		q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = *(*int32)(unsafe.Add(a, uint32(b)+32))
		j = base.I64_div_s(0-base.I64_extend_i32_s(c)<<10, base.I64_extend_i32_s(q+r))
		if i <= j {
			k = i
		} else {
			k = j
		}
		d = base.I32_wrap_i64(k)
	} else {
		d = c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g < d {
		h = d
	} else {
		h = g
	}
	return h
}
func Fn2977(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, a, b, c, e, g, h, i int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
	a = 1
	b = 7
	c = 9
	e = 15
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+2)))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+3)))
	return (int32(uint32(base.I32_extend8_s(f<<(uint(a)%32)))>>(uint(b)%32))&c+f)&e<<8 | (int32(uint32(base.I32_extend8_s(g<<(uint(a)%32)))>>(uint(b)%32))&c+g)&e<<12 | (int32(uint32(base.I32_extend8_s(h<<(uint(a)%32)))>>(uint(b)%32))&c+h)<<4&240 | (int32(uint32(base.I32_extend8_s(i<<(uint(a)%32)))>>(uint(b)%32))&c+i)&e
}
func Fn3011(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var b, e, k, f, g, h, l, n, o, p, i, c, q, r, s, t int32
	var u, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if b == 0 {
	} else {
		e = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
		if e <= 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(b)+4))
			f = k + e*12
			g = 8
			h = f - g
			l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			n = l&240 | l1&15
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(n)
			o = *(*int32)(unsafe.Add(a, uint32(b)+28))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = o | 2048
			p = int32(*(*uint8)(unsafe.Add(a, uint32(f-2))))
			if p&g == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if i == 0 {
				} else {
					c = i
					for {
						d--
						if d < 0 {
							d = base.StepsOut(m, d)
						}
						q = *(*int32)(unsafe.Add(a, uint32(c)+4))
						r = int32(*(*int16)(unsafe.Add(a, uint32(q))))
						s = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
						if r == s-1 {
							t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
							u = t | 8
							*(*uint16)(unsafe.Add(a, uint32(c)+55)) = uint16(u)
						} else {
						}
						j = *(*int32)(unsafe.Add(a, uint32(c)+20))
						if j != 0 {
							c = j
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	m.StepsLeft = d
	return
}
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, e, c, j, f, k, d, l, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(i)+300))
	if e == 0 {
		goto a
	}
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == j {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		c = f
		goto b
	}
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if k&3 != 0 {
		goto a
	}
	d = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1+44 == l {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != 0 {
		d = h
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
f:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a
	return g
}
func Fn3135(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, h, l, n, g, i, e, o, p, j, k int32
	var c, d int64
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -1
		m.StepsLeft = b
		return
	}
	h = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = l + f<<(uint(h)%32) - 2
	c = 0
	i = f + h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		e = int32(*(*int16)(unsafe.Add(a, uint32(g))))
		if e < 0 {
			d = c
		} else {
			if 62 < uint32(e) {
				d = c
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(n)+4))
				p = int32(*(*uint16)(unsafe.Add(a, uint32(o+e*12)+10)))
				if p&32 != 0 {
					d = c
				} else {
					d = int64(1)<<(uint(base.I64_extend_i32_u(e))%64) | c
				}
			}
		}
		j = 1
		k = i - j
		if uint32(j) < uint32(k) {
			g = g - 2
			c = d
			i = k
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = d ^ -1
	m.StepsLeft = b
	return
}
func Fn3164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, c, g, h, r, i, s, t, u, e, j, v, d, k, l int32
	var w, n, x, y, z, A, o, B, p, C int32
	f = 0
	if l1 == f {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		if q <= 0 {
		} else {
			c = l1 + 52
			g = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = c - 28
				r = *(*int32)(unsafe.Add(a, uint32(h)))
				if 0 <= r {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
					*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i + 1
					*(*int32)(unsafe.Add(a, uint32(h))) = i
					s = int32(*(*uint8)(unsafe.Add(a, uint32(c-31))))
					if s&4 == 0 {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(c)))
						u = *(*int32)(unsafe.Add(a, uint32(t)))
						e = *(*int32)(unsafe.Add(a, uint32(u)+24))
						j = 0
						if e == j {
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(e)))
							if v <= 0 {
							} else {
								d = e + 52
								k = j
								for {
									b--
									if b < 0 {
										b = base.StepsOut(m, b)
									}
									l = d - 28
									w = *(*int32)(unsafe.Add(a, uint32(l)))
									if 0 <= w {
									} else {
										n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
										*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 1
										*(*int32)(unsafe.Add(a, uint32(l))) = n
										x = int32(*(*uint8)(unsafe.Add(a, uint32(d-31))))
										if x&4 == 0 {
										} else {
											y = *(*int32)(unsafe.Add(a, uint32(d)))
											z = *(*int32)(unsafe.Add(a, uint32(y)))
											A = *(*int32)(unsafe.Add(a, uint32(z)+24))
											m.StepsLeft = b - 1
											Fn3164(m, l0, A)
											a = m.M
											b = m.StepsLeft
										}
									}
									o = k + 1
									B = *(*int32)(unsafe.Add(a, uint32(e)))
									if o < B {
										d = d + 48
										k = o
										continue
									}
									break
									break
								}
							}
						}
					}
				}
				p = g + 1
				C = *(*int32)(unsafe.Add(a, uint32(l1)))
				if p < C {
					c = c + 48
					g = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn3196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, g int32
	if l1 == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
		if b == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			c = h + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
			return c
		}
		d = b - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d)
		i = *(*int32)(unsafe.Add(a, uint32(l0+d&255<<2)+132))
		return i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 <= e {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e - l1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f + l1
		return f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + l1
	return g + 1
}
func Fn3201(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, i, f, g, h, j, e, k int32
	if l0 == 0 {
		goto a
	}
	a = l0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if d&532480 != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	e = j
d:
	if e == 176 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l1
	k = 176
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(k)
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d & -8193
a:
	m.StepsLeft = c
	return
c:
	if d&524288 != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if f != 114 {
		e = f
		goto d
	}
	g = a + 12
f:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		a = h
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(b, uint32(a)+20))
	g = i + 8
	goto f
}
func Fn3208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, f, j, d, k, l, n, o, g, p, e, q, r, s, t int32
	var u, v, h, b int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		b = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = *(*int32)(unsafe.Add(a, uint32(f)))
		if j != 1 {
			b = c
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			if k != 1 {
				b = c
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
				if l&4 != 0 {
					b = c
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
					if n != 1 {
						b = c
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
						if o != 0 {
							b = c
						} else {
							g = *(*int32)(unsafe.Add(a, uint32(d)+16))
							p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
							if p != 0 {
								b = c
							} else {
								e = *(*int32)(unsafe.Add(a, uint32(f)+8))
								q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
								if q != 169 {
									b = c
								} else {
									r = *(*int32)(unsafe.Add(a, uint32(e)+40))
									if r != l1 {
										b = c
									} else {
										s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
										t = *(*int32)(unsafe.Add(a, uint32(s)+4))
										u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
										if u&1 == 0 {
											b = c
										} else {
											v = *(*int32)(unsafe.Add(a, uint32(e)+4))
											if v&16777220 != 0 {
												h = 0
											} else {
												h = g
											}
											b = h
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3214(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, k, l, i, d, n, o, p, j int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if e < g {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c << 4
	k = *(*int32)(unsafe.Add(b, uint32(f+8+h)))
	m.StepsLeft = a - 1
	l = Fn3230(m, k)
	b = m.M
	a = m.StepsLeft
	i = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(i)+44))
	if d == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n+h)+8))
	m.StepsLeft = a - 1
	p = Fn3230(m, o)
	b = m.M
	a = m.StepsLeft
	if p == l {
		i = d
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	j = c + 1
	if j != g {
		c = j
		goto c
	}
	goto a
	goto a
}
func Fn3215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, x, k, e, l, n, o, d, p, q, y, r int32
	var f, z, A, s, t, u, v, w int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g < h {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
e:
	c = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	i = l0 + 8 + c*48
	j = int32(*(*uint16)(unsafe.Add(b, uint32(i)+13)))
	if j&64 != 0 {
		goto c
	}
	if j&4 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(i)+44))
	k = *(*int32)(unsafe.Add(b, uint32(x)))
	if k == 0 {
		goto a
	}
	e = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+24))
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	if n < o {
		goto i
	}
j:
	u = 0
k:
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+44))
	if v != 0 {
		e = v
		goto h
	}
a:
	w = c + 1
	if w != h {
		c = w
		goto g
	}
	goto f
c:
	m.StepsLeft = a
	return 1
i:
	d = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if -1 == d {
		goto b
	}
	p = l + 8 + d*48
	q = int32(*(*uint16)(unsafe.Add(b, uint32(p)+13)))
	if q&64 != 0 {
		goto d
	}
	if q&4 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)+44))
	r = *(*int32)(unsafe.Add(b, uint32(y)))
	if r == 0 {
		goto b
	}
	f = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	A = Fn3215(m, z, -1)
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+44))
	if s != 0 {
		f = s
		goto m
	}
b:
	t = d + 1
	if t != o {
		d = t
		goto l
	}
	goto j
d:
	u = 1
	goto k
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, G, g, n, o, p, d, q, h, H, i, r, s, I int32
	var t, u, J, K, v, w, x, L, y, e, z, j, N, k, A, B int32
	var O, C, D, P, Q, E, F int32
	if l0 != 0 {
		c = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(c)+36)) = l1
			l = *(*int32)(unsafe.Add(b, uint32(c)+4))
			*(*int32)(unsafe.Add(b, uint32(c)+4)) = l | l2
			if l&4096 != 0 {
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(c)+20))
				if f == 0 {
				} else {
					G = *(*int32)(unsafe.Add(b, uint32(f)))
					if G <= 0 {
					} else {
						g = 8
						n = f
						o = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							p = *(*int32)(unsafe.Add(b, uint32(g+n)))
							if p != 0 {
								d = p
								for {
									a--
									if a < 0 {
										a = base.StepsOut(m, a)
									}
									*(*int32)(unsafe.Add(b, uint32(d)+36)) = l1
									q = *(*int32)(unsafe.Add(b, uint32(d)+4))
									*(*int32)(unsafe.Add(b, uint32(d)+4)) = q | l2
									if q&4096 != 0 {
									} else {
										h = *(*int32)(unsafe.Add(b, uint32(d)+20))
										if h == 0 {
										} else {
											H = *(*int32)(unsafe.Add(b, uint32(h)))
											if H <= 0 {
											} else {
												i = 8
												r = h
												s = 0
												for {
													a--
													if a < 0 {
														a = base.StepsOut(m, a)
													}
													I = *(*int32)(unsafe.Add(b, uint32(i+r)))
													m.StepsLeft = a - 1
													Fn3220(m, I, l1, l2)
													b = m.M
													a = m.StepsLeft
													t = s + 1
													u = *(*int32)(unsafe.Add(b, uint32(d)+20))
													J = *(*int32)(unsafe.Add(b, uint32(u)))
													if t < J {
														i = i + 16
														r = u
														s = t
														continue
													}
													break
													break
												}
											}
										}
									}
									K = *(*int32)(unsafe.Add(b, uint32(d)+12))
									m.StepsLeft = a - 1
									Fn3220(m, K, l1, l2)
									b = m.M
									a = m.StepsLeft
									v = *(*int32)(unsafe.Add(b, uint32(d)+16))
									if v != 0 {
										d = v
										continue
									}
									break
									break
								}
							} else {
							}
							w = o + 1
							x = *(*int32)(unsafe.Add(b, uint32(c)+20))
							L = *(*int32)(unsafe.Add(b, uint32(x)))
							if w < L {
								g = g + 16
								n = x
								o = w
								continue
							}
							break
							break
						}
					}
				}
			}
			y = *(*int32)(unsafe.Add(b, uint32(c)+12))
			if y != 0 {
				e = y
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					*(*int32)(unsafe.Add(b, uint32(e)+36)) = l1
					z = *(*int32)(unsafe.Add(b, uint32(e)+4))
					*(*int32)(unsafe.Add(b, uint32(e)+4)) = z | l2
					if z&4096 != 0 {
					} else {
						j = *(*int32)(unsafe.Add(b, uint32(e)+20))
						if j == 0 {
						} else {
							N = *(*int32)(unsafe.Add(b, uint32(j)))
							if N <= 0 {
							} else {
								k = 8
								A = j
								B = 0
								for {
									a--
									if a < 0 {
										a = base.StepsOut(m, a)
									}
									O = *(*int32)(unsafe.Add(b, uint32(k+A)))
									m.StepsLeft = a - 1
									Fn3220(m, O, l1, l2)
									b = m.M
									a = m.StepsLeft
									C = B + 1
									D = *(*int32)(unsafe.Add(b, uint32(e)+20))
									P = *(*int32)(unsafe.Add(b, uint32(D)))
									if C < P {
										k = k + 16
										A = D
										B = C
										continue
									}
									break
									break
								}
							}
						}
					}
					Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
					m.StepsLeft = a - 1
					Fn3220(m, Q, l1, l2)
					b = m.M
					a = m.StepsLeft
					E = *(*int32)(unsafe.Add(b, uint32(e)+16))
					if E != 0 {
						e = E
						continue
					}
					break
					break
				}
			} else {
			}
			F = *(*int32)(unsafe.Add(b, uint32(c)+16))
			if F != 0 {
				c = F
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
func Fn3310(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, c, d, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, g, E, F, G int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 8
	l = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = n
	d = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C + 4
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 8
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
	m.StepsLeft = b - 1
	Fn2886(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3336(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, D, i, E, j, r, s, t, u, k, e, d, l, F int32
	var n, G, o, v, w, x, y, p, f, z, A, B, C, q int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 1 < uint32((g-43)&255) {
		q = l0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((h-43)&255) {
		k = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn3336(m, D)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn3336(m, E)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if r&268435457 != 268435456 {
		goto d
	}
e:
	if h == 44 {
		goto f
	}
	t = j
g:
	e = t
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 1 < uint32((l-43)&255) {
		p = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	n = Fn3336(m, F)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o = Fn3336(m, G)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if v&268435457 != 268435456 {
		goto i
	}
j:
	if l == 44 {
		goto k
	}
	x = o
l:
	f = x
m:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&268435457 != 268435456 {
		goto n
	}
o:
	if g == 44 {
		goto p
	}
	B = f
q:
	m.StepsLeft = b
	return B
a:
	m.StepsLeft = b
	return q
b:
	e = k
	goto h
r:
	if base.B2i32(r&536870913 != 536870912)&base.B2i32(s&268435457 != 268435456) != 0 {
		k = c
		goto b
	}
	if h == 44 {
		goto s
	}
	u = i
t:
	k = u
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&536870913 != 536870912 {
		goto r
	}
	goto e
f:
	t = i
	goto g
s:
	u = j
	goto t
u:
	if base.B2i32(z&536870913 != 536870912)&base.B2i32(A&268435457 != 268435456) != 0 {
		q = l0
		goto a
	}
	if g == 44 {
		goto v
	}
	C = e
w:
	q = C
	goto a
c:
	f = p
	goto m
x:
	if base.B2i32(v&536870913 != 536870912)&base.B2i32(w&268435457 != 268435456) != 0 {
		p = d
		goto c
	}
	if l == 44 {
		goto y
	}
	y = n
z:
	p = y
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w&536870913 != 536870912 {
		goto x
	}
	goto j
k:
	x = n
	goto l
y:
	y = o
	goto z
n:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&536870913 != 536870912 {
		goto u
	}
	goto o
p:
	B = e
	goto q
v:
	C = f
	goto w
}
func Fn3358(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, V, W, t, g, c, X, j, Y, k, Z, u, l, aa, n int32
	var f, v, w, x, y, o, z, A, B, p, C, D, ab, h, E, q int32
	var F, e, G, ac, ad, H, i, I, ae, r, J, K, L int32
	var N, O, P, Q, af, R, S, T, U int64
	d = l0
	N = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if s&131072 != 0 {
		g = 52
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if V != 0 {
		g = 28
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if W != 0 {
		goto h
	}
	t = 12
i:
	g = t
c:
	if s&2048 != 0 {
		q = g
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if c == 0 {
		q = g
		goto d
	}
	if c&3 == 0 {
		f = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if X == 0 {
		goto j
	}
	j = c + 1
	if j&3 == 0 {
		f = j
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		h = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		f = k
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		h = k
		goto b
	}
	u = 3
	l = c + u
	if l&u == 0 {
		f = l
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aa == 0 {
		h = l
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		h = n
		goto b
	}
	f = n
a:
	v = f - 5
	w = f - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto k
	}
	B = y
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ab != 0 {
		B = D
		p = p + C
		goto l
	}
	h = D
b:
	E = h - c
m:
	q = E&1073741823 + g + 1
d:
	O = base.I64_extend_i32_u((q + 7) & -8)
	F = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if F != 0 {
		goto n
	}
	T = O
o:
	U = N + T
	L = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if L != 0 {
		d = L
		N = U
		goto g
	}
	m.StepsLeft = a
	return U
h:
	t = 28
	goto i
j:
	E = 0
	goto m
n:
	e = F
	P = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if G&131072 != 0 {
		i = 52
		goto e
	}
	ac = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if ac != 0 {
		i = 28
		goto e
	}
	ad = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if ad != 0 {
		goto q
	}
	H = 12
r:
	i = H
e:
	if G&2048 != 0 {
		r = i
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if I == 0 {
		r = i
		goto f
	}
	m.StepsLeft = a - 1
	ae = Fn12754(m, I)
	b = m.M
	a = m.StepsLeft
	r = ae&1073741823 + i + 1
f:
	Q = base.I64_extend_i32_u((r + 7) & -8)
	J = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if J != 0 {
		goto s
	}
	R = Q
t:
	S = P + R
	K = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if K != 0 {
		e = K
		P = S
		goto p
	}
	T = S + O
	goto o
q:
	H = 28
	goto r
s:
	m.StepsLeft = a - 1
	af = Fn3358(m, J)
	b = m.M
	a = m.StepsLeft
	R = af + Q
	goto t
}
func Fn3363(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, e, h, i, j, d int32
	var f float64
	_ = j
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = -4616189618054758400
	e = -1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h != 154 {
		d = e
	} else {
		i = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		m.StepsLeft = a - 1
		j = Fn2627(m, i, b+8)
		c = m.M
		a = m.StepsLeft
		f = *(*float64)(unsafe.Add(c, uint32(b)+8))
		if base.F64_gt(f, float64(1)) != 0 {
			d = e
		} else {
			d = base.I32_trunc_sat_f64_s(base.F64_mul(f, float64(1.34217728e+08)))
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn3412(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var h, i, f, g, d, j, o, k, p, c, q, r, l, s, e, n int32
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if i == h {
		goto a
	}
	f = h
	g = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+f*104)+848))
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if j&1024 != 0 {
		goto e
	}
	if j&13 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k == 0 {
		e = g
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	c = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q != p {
		goto c
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if r&16399 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l != 0 {
		c = l
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	e = s
b:
	n = f + 1
	if uint32(n) < uint32(e) {
		f = n
		g = e
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+44)))
	if o != 0 {
		e = g
		goto b
	}
	goto a
	goto a
}
func Fn3413(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var e, f, b, g, i, j, k, l, n int32
	var d, o, h int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < f {
		goto c
	}
b:
	m.StepsLeft = c
	return
c:
	b = e + 52
	d = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b-31))))
	if g&512 == 0 {
		goto a
	}
	if g&4 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b-8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if n != 0 {
		goto e
	}
a:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = o | int64(1)<<(uint(d)%64)
e:
	h = d + 1
	if base.I64_extend_i32_u(f) != h {
		b = b + 48
		d = h
		goto d
	}
	goto b
	goto b
}
func Fn3434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, i, e, f, g, j, k, l, n, h, o, p, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == b {
		c = b
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		e = i - 169
		if int32(1)<<(uint(e)%32)&1027 != 0 {
			f = base.B2i32(uint32(e) <= 10)
		} else {
			f = 0
		}
		if f != 0 {
			c = b
		} else {
			g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
			j = *(*int32)(unsafe.Add(a, uint32(d)+28))
			if j <= g {
				c = b
			} else {
				k = 170
				*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
				l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l & -532993
				n = *(*int32)(unsafe.Add(a, uint32(d)+24))
				h = n + g*20
				o = *(*int32)(unsafe.Add(a, uint32(h)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
				p = *(*int32)(unsafe.Add(a, uint32(h)+12))
				*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(p)
				c = 1
			}
		}
	}
	return c
}
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, d, j, e, f, k, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h - 168 {
	case 0, 11:
		b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if i <= b {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+b<<2+4)))
			if d <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
			}
		}
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&3 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		if k <= e {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f+e<<2+4)))
			if g <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
			}
		}
	}
	return 0
}
func Fn3461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, h, i, c, j, k, d, f, l, n, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if i != 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if c != j {
		goto a
	}
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = k
	f = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l)+12)))
	if n&384 != 0 {
		goto a
	}
	g = f - 1
	if g != 0 {
		d = d + 4
		f = g
		goto c
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
}
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, k, l, f, n, g, h, o, p, e, i, q, j, r, c int32
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l != n {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if h != 0 {
		goto c
	}
b:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(r)
	c = 2
a:
	m.StepsLeft = b
	return c
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	e = o
	i = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p == q {
		c = d
		goto a
	}
	j = i - 1
	if j != 0 {
		e = e + 2
		i = j
		goto d
	}
	goto b
	goto b
}
func Fn3472(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	s := m.M
	var f, c, g, b, d, h, i int64
	var j, k, l, e, n, o, p, r, q int32
	if 11 <= l0 {
		f = base.I64_extend_i32_s(l0)
		j = 40
		if 256 <= uint32(l0) {
			k = j
			c = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = int64(uint64(c) >> 4)
				l = k + 40
				if 4095 < uint64(c) {
					k = l
					c = g
					continue
				}
				break
				break
			}
			e = l
			b = g
		} else {
			e = j
			b = f
		}
		if 16 <= uint64(b) {
			n = e
			d = b
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = int64(uint64(d) >> 1)
				o = n + 10
				if 31 < uint64(d) {
					n = o
					d = h
					continue
				}
				break
				break
			}
			p = o
			i = h
		} else {
			p = e
			i = b
		}
		r = int32(*(*uint16)(unsafe.Add(s, uint32(base.I32_wrap_i64(i)&7<<1)+uint32(_consts[53]))))
		q = p + r - 43
	} else {
		q = 0
	}
	m.StepsLeft = a
	return base.I32_extend16_s(q)
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, k, d, l, e, n, o, p, i, j, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto c
	}
d:
	f = 1
b:
	m.StepsLeft = a
	return f
c:
	c = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	if h == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*int16)(unsafe.Add(b, uint32(d+k))))
	if l == l1 {
		goto g
	}
	i = d + 2
	if h<<1 != i {
		d = i
		goto f
	}
a:
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if j != 0 {
		c = j
		goto e
	}
	goto d
g:
	e = 0
	if d == e {
		f = e
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+55)))
	if n&128 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	p = int32(*(*int16)(unsafe.Add(b, uint32(o+d+2))))
	if p <= 20 {
		goto a
	}
	f = e
	goto b
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, h, c, f, i, g, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e <= 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = d + 16
	f = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != i {
		goto c
	}
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k | 536870912
a:
	m.StepsLeft = b
	return 0
c:
	g = f - 1
	if g != 0 {
		c = c + 48
		f = g
		goto b
	}
	goto a
	goto a
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, f, x, y, z, A, B, C, g, D, E, F, G, H int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + g
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + g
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
	d = w
	goto e
f:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	Fn2451(m, c, 27718344, -1, e, f)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == e {
		goto g
	}
	goto a
	goto a
}
func Fn3548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, f, x, y, z, A, B, C, g, D, E, F, G, H int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + g
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + g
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
	d = w
	goto e
f:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	Fn2451(m, c, 25338171, -1, e, f)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == e {
		goto g
	}
	goto a
	goto a
}
func Fn3589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, h, d, c, l, g, e, n, f, i, o, p, q int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 118 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&128 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == l {
		goto b
	}
	g = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != l1 {
		g = e
		goto c
	}
	f = e
	i = g + 12
d:
	if c != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(i))) = o
		p = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 1
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	f = d
	i = h + 300
	goto d
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var e, d, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(o == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	d = 0
	m.StepsLeft = b - 1
	Fn3627(m, c, d, d)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var e, d, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(o == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	d = 0
	m.StepsLeft = b - 1
	Fn3628(m, c, d, d)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var e, d, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(o == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	d = 0
	m.StepsLeft = b - 1
	Fn3626(m, c, d, d)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3639(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, h, i, a, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if int32(1)<<(uint(d)%32)&5546 != 0 {
		goto b
	}
	if d != 2 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c&3 == 0 {
		goto d
	}
e:
	a = 28
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if a < f {
		goto f
	}
	g = 0
g:
	*(*uint8)(unsafe.Add(b, uint32(l0)+43)) = uint8(g)
	return
b:
	a = 31
	goto a
c:
	a = 30
	goto a
d:
	e = 29
	h = base.I32_rem_s(c, int32(100))
	if h != 0 {
		a = e
		goto a
	}
	i = base.I32_rem_s(c, int32(400))
	if i == 0 {
		a = e
		goto a
	}
	goto e
f:
	g = f - a
	goto g
}
func Fn3660(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 1
	m.StepsLeft = b - 1
	Fn3661(m, c, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == e {
		goto g
	}
	goto a
	goto a
}
func Fn3662(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 0
	m.StepsLeft = b - 1
	Fn3661(m, c, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3665(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 1
	m.StepsLeft = b - 1
	Fn3666(m, c, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == e {
		goto g
	}
	goto a
	goto a
}
func Fn3667(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 0
	m.StepsLeft = b - 1
	Fn3666(m, c, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, i, f, c, g, j, h, k, l int32
	d = l1 - 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = i - 1
	c = e + f&l2<<2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if d != g {
			c = g + 16
			continue
		}
		break
		break
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	h = e + l3&f<<2
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1-4))) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l) < uint32(l3) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, f, x, y, z, A, B, C, g, D, E, F, G, H int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + g
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + g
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
	d = w
	goto e
f:
	e = -1
	f = 1
	m.StepsLeft = b - 1
	Fn2451(m, c, 25338165, e, f, e)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == f {
		goto g
	}
	goto a
	goto a
}
func Fn3768(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn3717(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn3843(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t int64
	var u, v, d, i, c, w, x, e, j, y, k, z, l, A, n, B int32
	var C, f, o, D, p, E, g, F, h, q, G, r, H int32
	s = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	if s != l1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch u - 4 {
	case 0, 5:
		goto d
	default:
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if v <= 0 {
		goto c
	}
	d = l0 + 40
	i = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int64)(unsafe.Add(b, uint32(c)+24))
	if t != l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	switch w - 4 {
	case 0, 5:
		goto f
	default:
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if x <= 0 {
		goto b
	}
	e = c + 40
	j = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn3843(m, y, l1)
	b = m.M
	a = m.StepsLeft
	k = j + 1
	z = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if k < z {
		e = e + 4
		j = k
		goto g
	}
b:
	l = i + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l < A {
		d = d + 4
		i = l
		goto e
	}
c:
	m.StepsLeft = a
	return
d:
	n = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch B - 4 {
	case 0, 5:
		goto h
	default:
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if C <= 0 {
		goto a
	}
	f = l0 + 40
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn3844(m, D)
	b = m.M
	a = m.StepsLeft
	p = o + 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if p < E {
		f = f + 4
		o = p
		goto i
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3844(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if F <= 0 {
		goto a
	}
	h = g + 12
	q = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = 0
	r = q + 1
	H = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if r < H {
		h = h + 4
		q = r
		goto j
	}
	goto a
	goto a
}
func Fn3844(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, u, v, d, k, c, l, w, x, e, n, y, o, z, f, A int32
	var g, p, B, q, C, r, D, h, E, i, s, F, t, G int32
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch u - 4 {
	case 0, 5:
		h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		E = *(*int32)(unsafe.Add(b, uint32(h)+8))
		if E <= 0 {
		} else {
			i = h + 12
			s = j
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = *(*int32)(unsafe.Add(b, uint32(i)))
				*(*int32)(unsafe.Add(b, uint32(F)+8)) = 0
				t = s + 1
				G = *(*int32)(unsafe.Add(b, uint32(h)+8))
				if t < G {
					i = i + 4
					s = t
					continue
				}
				break
				break
			}
		}
	default:
		v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
		if v <= 0 {
		} else {
			d = l0 + 40
			k = j
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = *(*int32)(unsafe.Add(b, uint32(d)))
				l = 0
				w = *(*int32)(unsafe.Add(b, uint32(c)))
				switch w - 4 {
				case 0, 5:
					f = *(*int32)(unsafe.Add(b, uint32(c)+32))
					A = *(*int32)(unsafe.Add(b, uint32(f)+8))
					if A <= 0 {
					} else {
						g = f + 12
						p = l
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							B = *(*int32)(unsafe.Add(b, uint32(g)))
							*(*int32)(unsafe.Add(b, uint32(B)+8)) = 0
							q = p + 1
							C = *(*int32)(unsafe.Add(b, uint32(f)+8))
							if q < C {
								g = g + 4
								p = q
								continue
							}
							break
							break
						}
					}
				default:
					x = *(*int32)(unsafe.Add(b, uint32(c)+36))
					if x <= 0 {
					} else {
						e = c + 40
						n = l
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							y = *(*int32)(unsafe.Add(b, uint32(e)))
							m.StepsLeft = a - 1
							Fn3844(m, y)
							b = m.M
							a = m.StepsLeft
							o = n + 1
							z = *(*int32)(unsafe.Add(b, uint32(c)+36))
							if o < z {
								e = e + 4
								n = o
								continue
							}
							break
							break
						}
					}
				}
				r = k + 1
				D = *(*int32)(unsafe.Add(b, uint32(l0)+36))
				if r < D {
					d = d + 4
					k = r
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, g, h, e, i, f, j, k, b int32
	c = 25
	if l1 < 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		g = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if g <= l1 {
			b = c
		} else {
			if l2 < 0 {
				b = c
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(d)+20))
				e = *(*int32)(unsafe.Add(a, uint32(h+l1<<2)))
				i = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if i <= l2 {
					b = c
				} else {
					f = e + l2*24
					j = *(*int32)(unsafe.Add(a, uint32(f)+24))
					*(*int32)(unsafe.Add(a, uint32(l3))) = j
					k = *(*int32)(unsafe.Add(a, uint32(f)+32))
					*(*int32)(unsafe.Add(a, uint32(l4))) = k
					b = 0
				}
			}
		}
	}
	return b
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, d int32
	if l3 < 2 {
		goto a
	}
	if l5 < 3 {
		goto a
	}
	if l1 != 25 {
		goto d
	}
	b = 0
e:
	if b != 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	c = 63
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e&c)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g&c)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(i)
	return l4
c:
	if l5 < 3 {
		goto f
	}
	d = 28
g:
	*(*int32)(unsafe.Add(a, _consts[54])) = d
	return 0
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(j)
	goto c
a:
	if l5 <= 0 {
		goto c
	}
	goto b
d:
	b = l1
	goto e
f:
	d = 68
	goto g
}
func Fn4016(m *base.Module, l0 int32) int32 {
	k := m.M
	var b, d, e, f, c, g, h, i, j, a int32
	b = *(*int32)(unsafe.Add(k, uint32(l0)))
	if b&8192 != 0 {
		d = 12
		e = int32(uint32(b)>>13) & 508
		if uint32(e) <= uint32(d) {
			f = d
		} else {
			f = e
		}
		return f + 12
	}
	c = 24
	if b&16777216 != 0 {
		a = c
	} else {
		if l0 == 0 {
			a = c
		} else {
			if b&6144|l0&3 != 0 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(k, uint32(l0+16)))
				if 127 < g {
					a = c
				} else {
					h = 24
					i = g<<2 + 12
					if uint32(i) <= uint32(h) {
						j = h
					} else {
						j = i
					}
					a = j
				}
			}
		}
	}
	return a
}
func Fn4021(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, g, c, e, h, i, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if b&131072 != 0 {
		goto b
	}
	d = 1610612736
c:
	c = d
d:
	e = 66584576
	if c&e != e {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+16))))
	f = i - 12
f:
	return int32(uint32(f) >> 2)
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = g
	goto d
b:
	d = 1879048193
	goto c
e:
	f = int32(uint32(c)>>17) & 508
	goto f
}
func Fn4033(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn4026(m, e, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn4056(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, i, j, f, a, d, g, h, k, b int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e&8192 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	f = i
	a = j
c:
	d = 2
	if a == 0 {
		b = d
		goto a
	}
	if l1 < 0 {
		goto d
	}
	if a <= l1 {
		b = d
		goto a
	}
	h = l1
e:
	k = *(*int32)(unsafe.Add(c, uint32(f+h<<2)))
	b = k
a:
	return b
b:
	f = l0 + 12
	a = int32(uint32(e)>>15) & 127
	goto c
d:
	g = a + l1
	if 0 <= g {
		h = g
		goto e
	}
	b = d
	goto a
}
func Fn4142(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, P, Q, f, R, S, T, U, V, W, X, Y int32
	var t, e, Z, aa, ab, ac, ad, n, ae, af, ag, c, u, v, ah, ai int32
	var aj, ak, al, am, an, g, ao, ap, w, o, aq, x, h, i, d, y int32
	var ar, as, z, A, p, at, B, au, av, C, aw, ax, ay, az, j, D int32
	var k, l, aA, q, E, aB, F, aC, aD, aE, r, aF, aG, aH, aI, aJ int32
	var aK, s, aL, aM, aN, G, aO, H, aP, aQ, aR, aS, aT, aU, I, aV int32
	var aW, aX, aY, aZ int32
	J = m.G1
	if J == 2 {
		goto d
	}
	f = l0
e:
	R = m.G1
	S = m.G1
	if S == 2 {
		goto f
	}
	t = 0
g:
	if base.B2i32(R == 0)|base.B2i32(t == 0) != 0 {
		goto h
	}
	H = f
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Q
	goto e
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + I
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = f
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + I
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	t = Y
	goto g
h:
	e = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	c = f
	u = e
	v = e
m:
	ah = m.G1
	if ah == 2 {
		goto n
	}
	g = e
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	h = e
	i = u
	d = v
	y = e
q:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto r
	}
	if y != 0 {
		goto b
	}
	if h&2048|c&3 != 0 {
		goto b
	}
	z = base.B2i32(h&16415 != 16389)
s:
	if z != 0 {
		goto t
	}
	A = 1
u:
	p = 0
	at = m.G1
	if base.B2i32(at == p)|base.B2i32(g == p) != 0 {
		goto v
	}
	B = p
w:
	if B != 0 {
		goto x
	}
y:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
b:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	H = G
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = ae
	u = af
	v = ag
	goto m
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	G = 0
	goto c
n:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto o
p:
	ap = m.G0
	w = ap - 16
	m.G0 = w
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&8192 != 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x = aq
G:
	h = o
	i = x
	d = w
	y = base.B2i32(c == 0)
	goto q
F:
	x = int32(uint32(o)>>15) & 127
	goto G
r:
	z = h
	goto s
t:
	A = ar
	goto u
v:
	B = A
	goto w
x:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		r = 0
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	aw = m.G1
	if aw == C {
		r = C
		goto a
	}
	goto A
B:
	if 2 <= i {
		goto H
	}
I:
	m.G0 = d + 16
	G = c
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ay&32 != 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+20)))
	j = az
K:
	D = i<<2 + j
	if uint32(j) < uint32(D-4) {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	goto I
J:
	j = c + 12
	goto K
L:
	k = j
	l = D - 8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	q = 4
	E = l + q
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	F = k + q
	if uint32(F) < uint32(l) {
		k = F
		l = l - q
		goto N
	}
	goto M
C:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b
	return H
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn4250(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, i, j, b, f, d, g, k, h int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e&16384 == 0 {
		goto a
	}
	b = int32(uint32(e)>>15) & 511
	f = l0 + 12
b:
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
a:
	i = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	j = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = i
	f = j
	goto b
c:
	d = b<<2 + f - 4
	g = b
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(c, uint32(d)))
	if k != 0 {
		goto f
	}
	h = g - 1
	if h != 0 {
		d = d - 4
		g = h
		goto e
	}
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn4254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4255(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn4341(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, e, f, g, c, k int32
	var h int64
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d&16384 == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		j = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		e = i
		f = j
	} else {
		e = l0 + 12
		f = int32(uint32(d)>>15) & 511
	}
	m.StepsLeft = a - 1
	h = Fn8591(m, 28519112, e, f<<2)
	b = m.M
	a = m.StepsLeft
	g = base.I32_wrap_i64(int64(uint64(h)>>32) ^ h)
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return (int32(uint32(g)>>(uint(c)%32))&1073741824|(int32(uint32(k)>>13)&c^g&1073741823))<<(uint(c)%32) | c
}
func Fn4366(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, B, bx, C, aM, D, aN, by, p, bz, E, bA, bB, F, c, bC int32
	var bD, bE, bF, bG, aO, G, bH, H, bI, I, aP, J, aQ, bJ, q, bK int32
	var K, bL, bM, L, d, bN, bO, bP, bQ, bR, aR, aS, N, bS, O, aT int32
	var P, aU, bT, r, bU, Q, bV, bW, R, e, bX, bY, bZ, b0, b1, aV int32
	var aW, S, b2, T, aX, U, aY, b3, s, b4, V, b5, b6, W, f, b7 int32
	var b8, b9, ca, cb, aZ, a0, a1, X, cc, Y, a2, Z, a3, cd, t, ce int32
	var aa, cf, cg, ab, g, ch, ci, cj, ck, cl, a4, ac, cm, ad, cn, ae int32
	var a5, af, a6, co, u, cp, ag, cq, cr, ah, h, cs, ct, cu, cv, cw int32
	var a7, a8, ai, cx, aj, a9, ak, ba, cy, v, cz, al, cA, cB, am, i int32
	var cC, cD, cE, cF, cG, bb, bc, an, cH, ao, bd, ap, be, cI, w, cJ int32
	var aq, cK, cL, ar, j, cM, cN, cO, cP, cQ, bf, bg, as, cR, at, bh int32
	var au, bi, cS, x, cT, av, cU, cV, aw, k, cW, cX, cY, cZ, c0, bj int32
	var bk, ax, c1, ay, bl, az, bm, c2, y, c3, aA, c4, c5, aB, l, c6 int32
	var c7, c8, c9, da, bn, bo, aC, db, aD, bp, aE, bq, dc, z, dd, aF int32
	var de, df, aG, n, dg, dh, di, dj, dk, br, bs, aH, dl, aI, bt, aJ int32
	var bu, dm, A, dn, aK, do, dp, aL, o, dq, dr, ds, dt, du, bv int32
	if l0 != 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
L:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bw != 0 {
		goto N
	}
O:
	G = l0 + 8
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if bH != 0 {
		goto P
	}
Q:
	aS = l0 + 12
	N = 0
	bS = m.G0
	O = bS - 16
	m.G0 = O
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	if aT == N {
		goto R
	}
	r = aT
S:
	if r != 0 {
		goto T
	}
U:
	Q = r
m:
	m.StepsLeft = b - 1
	bV = Fn5645(m, Q)
	a = m.M
	b = m.StepsLeft
	R = bV
V:
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bX == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+36)))
	if bZ == R {
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if b0&128 == 0 {
		goto a
	}
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1&31 != 30 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aV == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
a:
	m.G0 = O + 16
	aW = l0 + 24
	S = 0
	b2 = m.G0
	T = b2 - 16
	m.G0 = T
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	if aX == S {
		goto W
	}
	s = aX
X:
	if s != 0 {
		goto Y
	}
Z:
	V = s
o:
	m.StepsLeft = b - 1
	b5 = Fn5645(m, V)
	a = m.M
	b = m.StepsLeft
	W = b5
aa:
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if b7 == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+36)))
	if b9 == W {
		goto p
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if ca&128 == 0 {
		goto b
	}
p:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb&31 != 30 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aZ == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = aZ
b:
	m.G0 = T + 16
	a0 = 16
	a1 = l0 + a0
	X = 0
	cc = m.G0
	Y = cc - a0
	m.G0 = Y
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a2 == X {
		goto ab
	}
	t = a2
ac:
	if t != 0 {
		goto ad
	}
ae:
	aa = t
q:
	m.StepsLeft = b - 1
	cf = Fn5645(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = cf
af:
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ch == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+36)))
	if cj == ab {
		goto r
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if ck&128 == 0 {
		goto c
	}
r:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if cl&31 != 30 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a4 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = a4
c:
	m.G0 = Y + 16
	ac = l0 + 20
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cm != 0 {
		goto ag
	}
ah:
	a8 = l0 + 32
	ai = 0
	cx = m.G0
	aj = cx - 16
	m.G0 = aj
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a9 == ai {
		goto ai
	}
	v = a9
aj:
	if v != 0 {
		goto ak
	}
al:
	al = v
s:
	m.StepsLeft = b - 1
	cA = Fn5645(m, al)
	a = m.M
	b = m.StepsLeft
	am = cA
am:
	i = *(*int32)(unsafe.Add(a, uint32(a8)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if cC == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+36)))
	if cE == am {
		goto t
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cF&128 == 0 {
		goto d
	}
t:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if cG&31 != 30 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bb == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bb
d:
	m.G0 = aj + 16
	bc = l0 + 36
	an = 0
	cH = m.G0
	ao = cH - 16
	m.G0 = ao
	bd = *(*int32)(unsafe.Add(a, _consts[22]))
	if bd == an {
		goto an
	}
	w = bd
ao:
	if w != 0 {
		goto ap
	}
aq:
	aq = w
u:
	m.StepsLeft = b - 1
	cK = Fn5645(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = cK
ar:
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if cM == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+36)))
	if cO == ar {
		goto v
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+16))))
	if cP&128 == 0 {
		goto e
	}
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cQ&31 != 30 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bf == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf
e:
	m.G0 = ao + 16
	bg = l0 + 40
	as = 0
	cR = m.G0
	at = cR - 16
	m.G0 = at
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	if bh == as {
		goto as
	}
	x = bh
at:
	if x != 0 {
		goto au
	}
av:
	av = x
w:
	m.StepsLeft = b - 1
	cU = Fn5645(m, av)
	a = m.M
	b = m.StepsLeft
	aw = cU
aw:
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if cW == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+36)))
	if cY == aw {
		goto x
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if cZ&128 == 0 {
		goto f
	}
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c0&31 != 30 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bj == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bj
f:
	m.G0 = at + 16
	bk = l0 + 44
	ax = 0
	c1 = m.G0
	ay = c1 - 16
	m.G0 = ay
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	if bl == ax {
		goto ax
	}
	y = bl
ay:
	if y != 0 {
		goto az
	}
aA:
	aA = y
y:
	m.StepsLeft = b - 1
	c4 = Fn5645(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = c4
aB:
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	if l == 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if c6 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+36)))
	if c8 == aB {
		goto z
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+16))))
	if c9&128 == 0 {
		goto g
	}
z:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if da&31 != 30 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bn == l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bn
g:
	m.G0 = ay + 16
	bo = l0 + 60
	aC = 0
	db = m.G0
	aD = db - 16
	m.G0 = aD
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	if bp == aC {
		goto aC
	}
	z = bp
aD:
	if z != 0 {
		goto aE
	}
aF:
	aF = z
A:
	m.StepsLeft = b - 1
	de = Fn5645(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = de
aG:
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	if n == 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if dg == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n&-65536)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+36)))
	if di == aG {
		goto B
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	if dj&128 == 0 {
		goto h
	}
B:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if dk&31 != 30 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if br == n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
h:
	m.G0 = aD + 16
	bs = l0 - -64
	aH = 0
	dl = m.G0
	aI = dl - 16
	m.G0 = aI
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	if bt == aH {
		goto aH
	}
	A = bt
aI:
	if A != 0 {
		goto aJ
	}
C:
	aK = A
D:
	m.StepsLeft = b - 1
	do = Fn5645(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = do
aK:
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	if o == 0 {
		goto i
	}
	if o&3 != 0 {
		goto i
	}
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if dq == 0 {
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+36)))
	if ds == aL {
		goto E
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aL+16))))
	if dt&128 == 0 {
		goto i
	}
E:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if du&31 != 30 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = bv
i:
	m.G0 = aI + 16
	goto M
N:
	B = 0
	bx = m.G0
	C = bx - 16
	m.G0 = C
	aM = *(*int32)(unsafe.Add(a, _consts[22]))
	if aM == B {
		goto aL
	}
	p = aM
aM:
	if p != 0 {
		goto aN
	}
aO:
	E = p
F:
	m.StepsLeft = b - 1
	bA = Fn5645(m, E)
	a = m.M
	b = m.StepsLeft
	F = bA
aP:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bC == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+36)))
	if bE == F {
		goto G
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if bF&128 == 0 {
		goto j
	}
G:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 30 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aO == c {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
j:
	m.G0 = C + 16
	goto O
aQ:
	bB = *(*int32)(unsafe.Add(a, uint32(p+328)))
	F = bB
	goto aP
aL:
	m.StepsLeft = b - 1
	D = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	if D == 0 {
		E = B
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if aN == 0 {
		E = B
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	p = by
	goto aM
aN:
	bz = *(*int32)(unsafe.Add(a, _consts[23]))
	if bz == 0 {
		goto aQ
	}
	goto aO
P:
	H = 0
	bI = m.G0
	I = bI - 16
	m.G0 = I
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	if aP == H {
		goto aR
	}
	q = aP
aS:
	if q != 0 {
		goto aT
	}
aU:
	K = q
H:
	m.StepsLeft = b - 1
	bL = Fn5645(m, K)
	a = m.M
	b = m.StepsLeft
	L = bL
aV:
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bN == 0 {
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+36)))
	if bP == L {
		goto I
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bQ&128 == 0 {
		goto k
	}
I:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR&31 != 30 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aR == d {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
k:
	m.G0 = I + 16
	goto Q
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(q+328)))
	L = bM
	goto aV
aR:
	m.StepsLeft = b - 1
	J = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	if J == 0 {
		K = H
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if aQ == 0 {
		K = H
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	q = bJ
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	if bK == 0 {
		goto aW
	}
	goto aU
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(r+328)))
	R = bW
	goto V
R:
	m.StepsLeft = b - 1
	P = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	if P == 0 {
		Q = N
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if aU == 0 {
		Q = N
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	r = bT
	goto S
T:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	if bU == 0 {
		goto aX
	}
	goto U
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+328)))
	W = b6
	goto aa
W:
	m.StepsLeft = b - 1
	U = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	if U == 0 {
		V = S
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aY == 0 {
		V = S
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	s = b3
	goto X
Y:
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
	if b4 == 0 {
		goto aY
	}
	goto Z
aZ:
	cg = *(*int32)(unsafe.Add(a, uint32(t+328)))
	ab = cg
	goto af
ab:
	m.StepsLeft = b - 1
	Z = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	if Z == 0 {
		aa = X
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if a3 == 0 {
		aa = X
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	t = cd
	goto ac
ad:
	ce = *(*int32)(unsafe.Add(a, _consts[23]))
	if ce == 0 {
		goto aZ
	}
	goto ae
ag:
	ad = 0
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	a5 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a5 == ad {
		goto a0
	}
	u = a5
a1:
	if u != 0 {
		goto a2
	}
a3:
	ag = u
J:
	m.StepsLeft = b - 1
	cq = Fn5645(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = cq
a4:
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h == 0 {
		goto l
	}
	if h&3 != 0 {
		goto l
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if cs == 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+36)))
	if cu == ah {
		goto K
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if cv&128 == 0 {
		goto l
	}
K:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if cw&31 != 30 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7
l:
	m.G0 = ae + 16
	goto ah
a5:
	cr = *(*int32)(unsafe.Add(a, uint32(u+328)))
	ah = cr
	goto a4
a0:
	m.StepsLeft = b - 1
	af = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = ad
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if a6 == 0 {
		ag = ad
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	u = co
	goto a1
a2:
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
	if cp == 0 {
		goto a5
	}
	goto a3
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(v+328)))
	am = cB
	goto am
ai:
	m.StepsLeft = b - 1
	ak = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	if ak == 0 {
		al = ai
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if ba == 0 {
		al = ai
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	v = cy
	goto aj
ak:
	cz = *(*int32)(unsafe.Add(a, _consts[23]))
	if cz == 0 {
		goto a6
	}
	goto al
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ar = cL
	goto ar
an:
	m.StepsLeft = b - 1
	ap = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ap
	if ap == 0 {
		aq = an
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if be == 0 {
		aq = an
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be+12)))
	w = cI
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, _consts[23]))
	if cJ == 0 {
		goto a7
	}
	goto aq
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aw = cV
	goto aw
as:
	m.StepsLeft = b - 1
	au = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	if au == 0 {
		av = as
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if bi == 0 {
		av = as
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	x = cS
	goto at
au:
	cT = *(*int32)(unsafe.Add(a, _consts[23]))
	if cT == 0 {
		goto a8
	}
	goto av
a9:
	c5 = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = c5
	goto aB
ax:
	m.StepsLeft = b - 1
	az = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	if az == 0 {
		aA = ax
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if bm == 0 {
		aA = ax
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	y = c2
	goto ay
az:
	c3 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c3 == 0 {
		goto a9
	}
	goto aA
ba:
	df = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aG = df
	goto aG
aC:
	m.StepsLeft = b - 1
	aE = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	if aE == 0 {
		aF = aC
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if bq == 0 {
		aF = aC
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	z = dc
	goto aD
aE:
	dd = *(*int32)(unsafe.Add(a, _consts[23]))
	if dd == 0 {
		goto ba
	}
	goto aF
bb:
	dp = *(*int32)(unsafe.Add(a, uint32(A+328)))
	aL = dp
	goto aK
aH:
	m.StepsLeft = b - 1
	aJ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aJ
	if aJ == 0 {
		aK = aH
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if bu == 0 {
		aK = aH
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	A = dm
	goto aI
aJ:
	dn = *(*int32)(unsafe.Add(a, _consts[23]))
	if dn == 0 {
		goto bb
	}
	goto C
	goto C
}
func Fn4374(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, R, S, x, T, U, V, W, y, f, X, Y int32
	var Z, aa, ab, g, ac, ad, ae, af, c, z, A, h, ag, ah, ai, aj int32
	var ak, al, am, i, an, ao, B, j, d, ap, e, aq, C, D, ar, as int32
	var q, at, k, E, au, av, l, n, aw, ax, F, ay, G, o, H, I int32
	var az, J, K, r, aA, aB, s, aC, aD, aE, aF, t, u, v, w, aG int32
	var aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW int32
	_ = aD
	L = m.G1
	if L == 2 {
		goto e
	}
	x = 0
f:
	T = m.G1
	if T == 0 {
		goto g
	}
h:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(x == y) != 0 {
		goto i
	}
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	m.StepsLeft = b
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	x = S
	goto f
g:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[58]))
	if V != 42 {
		goto a
	}
	goto h
i:
	f = 0
	X = m.G1
	if X == 2 {
		goto m
	}
	c = 28502640
	z = f
	A = f
	h = f
n:
	ag = m.G1
	if ag == 2 {
		goto o
	}
	i = f
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	j = z
	d = A
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	e = j
t:
	aq = m.G1
	C = 0
	if base.B2i32(aq == C)|base.B2i32(i == C) != 0 {
		goto u
	}
	q = c
v:
	at = m.G1
	if at == 0 {
		o = q
		H = e
		I = h
		goto w
	}
	k = q
	E = e
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	l = E
	n = h
z:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	G = k
B:
	o = G
	H = l
	I = n
w:
	az = m.G1
	if az == 0 {
		goto C
	}
	K = H
	r = I
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	s = K
F:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
c:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = m.G1
	if aP == 1 {
		goto l
	}
	goto j
m:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ac
	z = af
	A = ad
	h = ae
	goto n
b:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 16
	goto d
o:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am
	goto p
q:
	ao = m.G0
	B = ao - 16
	m.G0 = B
	j = 0
	d = B
	goto r
s:
	if j != 0 {
		k = c
		E = j
		goto x
	}
	e = d + 12
	goto t
u:
	D = 1
	m.StepsLeft = b - 1
	ar = Fn12579(m, c, e, 28757652, 28757656, D)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == D {
		t = c
		u = e
		v = h
		w = 0
		goto b
	}
	q = ar
	goto v
y:
	av = *(*int32)(unsafe.Add(a, _consts[59]))
	l = d + 12
	n = av
	goto z
A:
	m.StepsLeft = b - 1
	ax = Fn12606(m, k, l, 28757652, n)
	a = m.M
	b = m.StepsLeft
	F = 1
	ay = m.G1
	if ay == F {
		t = k
		u = l
		v = n
		w = F
		goto b
	}
	G = ax
	goto B
C:
	J = -1
	K = J
	r = base.B2i32(o != J)
	goto D
E:
	if r != 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[60]))
		s = aB
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	goto c
G:
	m.StepsLeft = b - 1
	aD = Fn12571(m, o, s)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		t = o
		u = s
		v = r
		w = 2
		goto b
	}
	goto c
H:
	m.G0 = d + 16
	goto d
k:
	aR = 0
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(aR)
	goto a
}
func Fn4404(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, c, ab, ac, ad, ae, af, ag, ah, ai int32
	var D, h, aj, ak, al, am, an, i, ao, ap, aq, ar, d, E, F, j int32
	var as, at, au, av, aw, ax, ay, k, az, aA, G, l, e, aB, f, aC int32
	var H, I, aD, aE, t, aF, n, J, aG, aH, o, p, aI, aJ, K, aK int32
	var L, q, N, O, aL, P, Q, u, aM, aN, v, aO, aP, aQ, aR, w int32
	var x, y, z, aS, aT, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, a3 int32
	var A, a4, R, B, C, S, a5, g, a6, a7, s, a8, a9, ba, bb, bc int32
	var bd, T, be, bf, bg, bh, bi int32
	_ = aP
	U = m.G1
	if U == 2 {
		goto f
	}
	c = l0
g:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto h
	}
	D = 0
i:
	if base.B2i32(ab == 0)|base.B2i32(D == 0) != 0 {
		goto j
	}
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = aa
	goto g
n:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + T
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = c
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + T
	m.StepsLeft = b
	return
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	D = ai
	goto i
j:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto o
	}
	d = c
	E = h
	F = h
	j = h
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	k = h
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	l = E
	e = F
t:
	aB = m.G1
	if aB == 0 {
		goto u
	}
	f = l
v:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(k == H) != 0 {
		goto w
	}
	t = d
x:
	aF = m.G1
	if aF == 0 {
		q = t
		N = f
		O = j
		goto y
	}
	n = t
	J = f
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	o = J
	p = j
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	L = n
D:
	q = L
	N = o
	O = p
y:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	Q = N
	u = O
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	v = Q
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
d:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = m.G1
	if a1 == 1 {
		goto n
	}
	goto k
o:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ao
	E = ar
	F = ap
	j = aq
	goto p
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = z
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	goto e
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	k = ay
	goto r
s:
	aA = m.G0
	G = aA - 16
	m.G0 = G
	l = 0
	e = G
	goto t
u:
	if l != 0 {
		n = d
		J = l
		goto z
	}
	f = e + 12
	goto v
w:
	I = 1
	m.StepsLeft = b - 1
	aD = Fn12579(m, d, f, 28757652, 28757656, I)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == I {
		w = d
		x = f
		y = j
		z = 0
		goto b
	}
	t = aD
	goto x
A:
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	o = e + 12
	p = aH
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn12606(m, n, o, 28757652, p)
	a = m.M
	b = m.StepsLeft
	K = 1
	aK = m.G1
	if aK == K {
		w = n
		x = o
		y = p
		z = K
		goto b
	}
	L = aJ
	goto D
E:
	P = -1
	Q = P
	u = base.B2i32(q != P)
	goto F
G:
	if u != 0 {
		aN = *(*int32)(unsafe.Add(a, _consts[60]))
		v = aN
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	goto d
I:
	m.StepsLeft = b - 1
	aP = Fn12570(m, q, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		w = q
		x = v
		y = u
		z = 2
		goto b
	}
	goto d
J:
	m.G0 = e + 16
	goto e
l:
	a3 = m.G0
	A = a3 - 16
	m.G0 = A
	if c == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
	if a4 != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = A + 16
	goto m
K:
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	if R == 0 {
		goto L
	}
	g = R
M:
	if g == 0 {
		s = g
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if a6 != 0 {
		s = g
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn5763(m, a7, c)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	a8 = Fn5645(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, a8, c)
	a = m.M
	b = m.StepsLeft
	goto c
L:
	m.StepsLeft = b - 1
	B = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	C = 0
	if B == C {
		s = C
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if S == 0 {
		s = C
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	g = a5
	goto M
}
func Fn4432(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn4433(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn4434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn4433(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, d, q, r, s, t, u, v, w, x int32
	var e, y, z, A, B, C, D, E, c, F, G, H, I, J, K, L int32
	var N, f, O, P, Q, R, S, T, g, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, h, ag, ah, ai, aj, ak int32
	i = m.G1
	if i == 2 {
		goto b
	}
	d = l0
c:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(q == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = p
	goto c
i:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + h
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + h
	m.StepsLeft = b
	return 0
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto e
f:
	y = m.G1
	if y == 2 {
		goto j
	}
	c = d
k:
	F = m.G1
	G = m.G1
	if G == 2 {
		goto l
	}
	f = 0
m:
	if base.B2i32(F == 0)|base.B2i32(f == 0) != 0 {
		goto n
	}
a:
	Z = m.G1
	if Z == 1 {
		goto i
	}
	goto g
j:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	c = E
	goto k
o:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = T + g
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + g
	goto a
l:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn10968(m, c, c)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto o
	}
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn4499(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn4464(m, c, e, 10)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn4507(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, i, j, d, e int32
	if l0&3 != 0 {
		goto a
	}
	c = l0
b:
	if c == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&8223 != 8194 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if j != l0 {
		goto e
	}
	d = b
f:
	e = d
g:
	return e
a:
	c = 0
	goto b
c:
	switch l0 {
	case 0:
		goto h
	default:
		e = 2
		goto g
	case 2:
		goto i
	case 6:
	}
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	return h
h:
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	return g
i:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
d:
	return 2
e:
	d = 2
	goto f
}
func Fn4538(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn4601(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4545(m, c, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn4602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, c, z, A, B, C, D, E, F, G int32
	var g, h, H, I, J, K, L, i, N, O, d, j, P, Q, R, S int32
	var T, U, V, k, W, X, e, f, Y, l, Z, aa, n, ab, ac, ad int32
	var ae, af, ag, ah, o, ai, aj, ak, p, al, q, am, an, ao, ap, aq int32
	var ar, r, as, at, au, av, aw int32
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
c:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto d
	}
	g = 0
e:
	if base.B2i32(z == 0)|base.B2i32(g == 0) != 0 {
		goto f
	}
	q = c
g:
	am = m.G1
	if am == 0 {
		goto h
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
i:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + r
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = c
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + r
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
	g = G
	goto e
f:
	h = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	d = 1
	j = h
k:
	P = m.G1
	if P == 2 {
		goto l
	}
	k = h
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	f = j
o:
	Y = m.G1
	l = 0
	if base.B2i32(Y == l)|base.B2i32(k == l) != 0 {
		goto p
	}
	n = d
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	al = m.G1
	if al == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = N
	j = O
	goto k
s:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	p = 0
	goto a
l:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto m
n:
	X = m.G0
	e = X - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	f = e
	goto o
p:
	m.StepsLeft = b - 1
	Z = Fn4028(m, 2, f)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto s
	}
	n = Z
	goto q
r:
	m.G0 = f + 16
	p = n
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn4614(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, C, D, E, F, G, H, f, I, J, K, L, N, O, P int32
	var Q, p, g, R, S, T, U, V, q, W, X, r, s, Y, Z, aa int32
	var ab, ac, ad, ae, t, af, ag, c, ah, h, u, ai, aj, i, j, d int32
	var ak, v, al, am, k, an, w, ao, ap, x, e, aq, ar, as, at, au int32
	var av, aw, y, ax, ay, az, l, aA, n, aB, aC, z, aD, aE, aF, aG int32
	var aH, A, aI, aJ, aK, aL, aM int32
	o = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	f = o
d:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto e
	}
	p = o
f:
	if base.B2i32(I == 0)|base.B2i32(p == 0) != 0 {
		goto g
	}
	n = f
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	f = H
	goto d
j:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + A
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + A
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
	p = Q
	goto f
g:
	g = 0
	R = m.G1
	if R == 2 {
		goto k
	}
	r = g
	s = g
l:
	Y = m.G1
	if Y == 2 {
		goto m
	}
	t = g
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	c = s
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	j = r
	d = c
r:
	ak = m.G1
	v = 0
	if base.B2i32(ak == v)|base.B2i32(t == v) != 0 {
		goto s
	}
	k = j
t:
	an = m.G1
	if an == 0 {
		goto u
	}
	x = d
v:
	e = x
a:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = m.G1
	if aA == 1 {
		goto j
	}
	n = l
	goto h
k:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = X
	s = W
	goto l
x:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	l = 0
	goto b
m:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = ae
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, _consts[62]))
	c = ag
	goto p
q:
	if c != 0 {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	if !(0 <= h) {
		j = h
		d = 0
		goto r
	}
	u = h & 16777215
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	if u < ai {
		goto y
	}
	i = 0
z:
	*(*int32)(unsafe.Add(a, _consts[62])) = i
	l = i
	goto b
y:
	aj = *(*int32)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[65])))
	i = aj
	goto z
s:
	m.StepsLeft = b - 1
	al = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto x
	}
	k = al
	goto t
u:
	if k < 0 {
		e = d
		goto a
	}
	w = k & 16777215
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	if ao <= w {
		e = 0
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[65])))
	x = ap
	goto v
w:
	l = e
	goto b
i:
	if n == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n+68)))
	z = aC & 16777215
B:
	m.StepsLeft = b
	return z
A:
	z = 0
	goto B
}
func Fn4645(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, d, z, A, B, C, D, E, F, G int32
	var k, f, H, I, J, K, L, g, N, O, P, e, h, l, Q, R int32
	var S, T, U, V, W, n, X, Y, c, Z, o, aa, ab, i, ac, ad int32
	var ae, af, ag, ah, ai, j, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
	s = m.G1
	if s == 2 {
		goto c
	}
	d = l0
d:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto e
	}
	k = 0
f:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto g
	}
	q = d
h:
	an = m.G1
	if an == 0 {
		goto i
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
	d = y
	goto d
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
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
	k = G
	goto f
g:
	f = 0
	H = m.G1
	if H == 2 {
		goto k
	}
	e = d
	h = f
	l = f
l:
	Q = m.G1
	if Q == 2 {
		goto m
	}
	n = f
n:
	X = m.G1
	if X == 0 {
		goto o
	}
	c = l
p:
	Z = m.G1
	o = 0
	if base.B2i32(Z == o)|base.B2i32(n == o) != 0 {
		goto q
	}
	i = h
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto j
	}
	q = p
	goto h
k:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = N
	h = P
	l = O
	goto l
t:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	p = 0
	goto a
m:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W
	goto n
o:
	m.StepsLeft = b - 1
	Y = Fn12754(m, e)
	a = m.M
	b = m.StepsLeft
	c = Y + 1
	goto p
q:
	m.StepsLeft = b - 1
	aa = Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto t
	}
	i = aa
	goto r
s:
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, i, e, c)
b:
	p = i
	goto a
i:
	m.StepsLeft = b
	return q
}
func Fn4647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn4686(m *base.Module) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	if b != 0 {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[67]))
		if e < 0 {
			d = b
		} else {
			f = e & 16777215
			g = *(*int32)(unsafe.Add(a, _consts[64]))
			if f < g {
				h = *(*int32)(unsafe.Add(a, uint32(f<<4)+uint32(_consts[65])))
				c = h
			} else {
				c = 0
			}
			*(*int32)(unsafe.Add(a, _consts[66])) = c
			d = c
		}
	}
	return d
}
func Fn4688(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn4685(m, 28484192, c, 25242003)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn4690(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, c, x, y, z, A, B, C, D, E int32
	var h, i, F, G, H, I, J, j, K, L, d, k, N, O, P, Q int32
	var R, S, T, l, U, V, e, W, f, g, X, n, Y, Z, aa, ab int32
	var ac, ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, p int32
	var aq, ar, as, at, au int32
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
b:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(x == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	goto b
h:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + p
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + p
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	h = E
	goto d
e:
	i = 0
	F = m.G1
	if F == 2 {
		goto i
	}
	d = c
	k = i
j:
	N = m.G1
	if N == 2 {
		goto k
	}
	l = i
l:
	U = m.G1
	if U == 0 {
		goto m
	}
	f = d
	g = k
n:
	X = m.G1
	n = 0
	if base.B2i32(X == n)|base.B2i32(l == n) != 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
r:
	aj = m.G1
	if aj == 1 {
		goto h
	}
	goto f
i:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = K
	k = L
	goto j
s:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
	goto r
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	l = T
	goto l
m:
	V = m.G0
	e = V - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	f = W
	g = e
	goto n
o:
	m.StepsLeft = b - 1
	Fn5099(m, f, 25386572, g)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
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
func Fn4702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah, ai, aj int32
	var A, f, ak, al, am, an, ao, o, ap, aq, ar, B, C, D, as, at int32
	var au, av, aw, ax, ay, p, az, E, F, aA, g, q, c, aB, G, r int32
	var h, aC, s, aD, aE, t, d, aF, H, aG, aH, i, aI, u, aJ, aK int32
	var I, J, j, v, aL, k, w, aM, aN, l, K, aO, x, L, y, N int32
	var aP, O, aQ, aR, e, aS, P, Q, R, aT, aU, aV, aW, aX, aY, z int32
	var aZ, a0, a1, S, a2, T, a3, a4, a5, a6, a7, a8, U, a9, ba, bb int32
	var bc, bd int32
	V = m.G1
	if V == 2 {
		goto e
	}
	n = l0
f:
	ac = m.G1
	ad = m.G1
	if ad == 2 {
		goto g
	}
	A = 0
h:
	if base.B2i32(ac == 0)|base.B2i32(A == 0) != 0 {
		goto i
	}
	T = n
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto f
l:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + U
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + U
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
	A = aj
	goto h
i:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto m
	}
	B = f
	C = f
	D = f
n:
	as = m.G1
	if as == 2 {
		goto o
	}
	p = f
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	g = B
	q = C
	c = D
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	r = g
	h = q
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	d = r
v:
	aF = m.G1
	H = 0
	if base.B2i32(aF == H)|base.B2i32(p == H) != 0 {
		goto w
	}
	i = h
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	I = d
	J = i
z:
	j = I
	v = J
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	k = j
	w = v
b:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	y = k
	N = w
D:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	e = y
a:
	aS = m.G1
	if aS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = m.G1
	if a2 == 1 {
		goto l
	}
	T = S
	goto j
m:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = ap
	C = ar
	D = aq
	goto n
d:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	S = 0
	goto c
o:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto p
q:
	E = m.G0
	F = E - 16
	m.G0 = F
	aA = *(*int32)(unsafe.Add(a, _consts[62]))
	g = aA
	q = E
	c = F
	goto r
s:
	if g != 0 {
		k = g
		w = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	r = base.B2i32(G < 0)
	h = G
	goto t
u:
	if r != 0 {
		d = 2
		goto v
	}
	s = h & 16777215
	aD = *(*int32)(unsafe.Add(a, _consts[64]))
	if s < aD {
		goto I
	}
	t = 0
J:
	*(*int32)(unsafe.Add(a, _consts[62])) = t
	j = t
	v = s
	goto A
I:
	aE = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[65])))
	t = aE
	goto J
w:
	m.StepsLeft = b - 1
	aG = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		P = d
		Q = h
		R = 0
		goto d
	}
	i = aG
	goto x
y:
	if i < 0 {
		e = d
		goto a
	}
	u = i & 16777215
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	if aJ <= u {
		e = d
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[65])))
	I = aK
	J = u
	goto z
B:
	if j != 0 {
		k = j
		w = v
		goto b
	}
	e = 2
	goto a
C:
	aN = *(*int32)(unsafe.Add(a, uint32(k+68)))
	l = aN & 16777215
	K = base.B2i32(255 < uint32(l))
	if K == 0 {
		goto K
	}
	L = K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	y = L
	N = l
	goto D
K:
	aO = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	x = Fn4056(m, aO, l)
	a = m.M
	b = m.StepsLeft
	if x != 2 {
		e = x
		goto a
	}
	L = x
	goto L
E:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aQ = m.G1
	if aQ == O {
		P = y
		Q = N
		R = O
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = c + 16
	S = e
	goto c
k:
	m.StepsLeft = b
	return T
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, L, N, p, O, P, Q, R, S, T, U, V int32
	var w, j, W, X, Y, Z, aa, q, ab, ac, ad, c, x, y, ae, af int32
	var ag, ah, ai, aj, ak, f, al, z, am, an, g, d, A, ao, B, ap int32
	var C, aq, ar, e, as, r, at, s, t, h, au, av, D, aw, k, ax int32
	var ay, az, i, aA, u, E, aB, aC, aD, aE, l, n, o, aF, aG, aH int32
	var aI, aJ, aK, v, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F, aV int32
	var aW, aX, aY, aZ int32
	G = m.G1
	if G == 2 {
		goto d
	}
	p = l1
e:
	O = m.G1
	P = m.G1
	if P == 2 {
		goto f
	}
	w = 0
g:
	if base.B2i32(O == 0)|base.B2i32(w == 0) != 0 {
		goto h
	}
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
k:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + F
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + F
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
	w = V
	goto g
h:
	j = 0
	W = m.G1
	if W == 2 {
		goto l
	}
	c = p
	x = j
	y = j
m:
	ae = m.G1
	if ae == 2 {
		goto n
	}
	f = j
o:
	al = m.G1
	if al != 0 {
		goto p
	}
	z = c + 12
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = am
	d = z
	A = base.B2i32(an&4 == 0)
q:
	ao = m.G1
	B = 0
	if A&base.B2i32(ao == B) == B {
		goto r
	}
	r = g
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	t = r
	h = d
u:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	k = t
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	i = k
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
A:
	u = i
	E = h
B:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
a:
	aD = m.G1
	if aD == 0 {
		goto D
	}
c:
	aO = m.G1
	if aO == 1 {
		goto k
	}
	goto i
l:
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
	x = ac
	y = ad
	goto m
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = o
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	goto c
n:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto o
p:
	g = x
	d = y
	A = j
	goto q
r:
	ap = m.G1
	C = 0
	if base.B2i32(ap == C)|base.B2i32(f == C) != 0 {
		goto E
	}
	e = g
F:
	as = m.G1
	if as == 0 {
		goto G
	}
	r = e
	goto s
E:
	m.StepsLeft = b - 1
	aq = Fn7519(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		l = g
		n = d
		o = 0
		goto b
	}
	e = aq
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto a
	}
	if e&3 == 0 {
		u = e
		E = d
		goto B
	}
	goto a
t:
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	t = s
	h = c + 12
	goto u
v:
	m.StepsLeft = b - 1
	av = Fn4256(m, -1)
	a = m.M
	b = m.StepsLeft
	D = 1
	aw = m.G1
	if aw == D {
		l = t
		n = h
		o = D
		goto b
	}
	k = av
	goto w
x:
	m.StepsLeft = b - 1
	ay = Fn7519(m, k)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		l = k
		n = h
		o = 2
		goto b
	}
	i = ay
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i == 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	goto A
C:
	m.StepsLeft = b - 1
	Fn5669(m, c, u)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		l = u
		n = E
		o = 3
		goto b
	}
	goto a
D:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE | 262144
	goto c
j:
	m.StepsLeft = b
	return 2
}
func Fn4948(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, ab, ac, p, ad, ae, af, ag, ah, ai, aj, ak int32
	var I, f, al, am, an, ao, ap, g, aq, ar, as, at, au, c, q, r int32
	var J, s, av, aw, ax, ay, az, aA, aB, d, aC, t, aD, aE, u, aF int32
	var B, aG, K, aH, v, w, aI, L, aJ, aK, C, aL, D, N, h, aM int32
	var x, i, aN, E, y, aO, aP, O, aQ, P, z, e, aR, Q, aS, aT int32
	var A, aU, aV, aW, F, aX, G, R, S, aY, T, aZ, a0, j, k, l int32
	var n, a1, a2, a3, a4, a5, a6, o, a7, a8, a9, H, ba, U, bb, bc int32
	var bd, be, bf, bg, V, bh, bi, bj, bk, bl int32
	W = m.G1
	if W == 2 {
		goto d
	}
	p = l0
e:
	ad = m.G1
	ae = m.G1
	if ae == 2 {
		goto f
	}
	I = 0
g:
	if base.B2i32(ad == 0)|base.B2i32(I == 0) != 0 {
		goto h
	}
	U = p
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto e
k:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + V
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = p
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + V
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
	I = ak
	goto g
h:
	f = 0
	al = m.G1
	if al == 2 {
		goto l
	}
	c = f
	q = f
	r = p
	J = f
	s = f
m:
	av = m.G1
	if av == 2 {
		goto n
	}
	d = f
o:
	aC = m.G1
	if aC != 0 {
		goto p
	}
	t = base.B2i32(2 <= uint32(c))
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	u = t
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	v = u
	w = s
u:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(d == L) != 0 {
		goto v
	}
	C = c
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	D = C
	N = v
	h = w
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	x = D
	i = N
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	y = x
C:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
	P = i
E:
	z = y
	e = P
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	A = z
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	F = A
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	G = F
	R = e
	S = h
K:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		goto k
	}
	U = H
	goto i
l:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aq
	q = au
	r = ar
	J = as
	s = at
	goto m
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = n
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	H = 0
	goto b
n:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	d = aB
	goto o
p:
	t = J
	goto q
r:
	if t != 0 {
		G = c
		R = t
		S = s
		goto K
	}
	m.StepsLeft = b - 1
	aE = Fn5309(m)
	a = m.M
	b = m.StepsLeft
	u = aE
	goto s
t:
	if u != 0 {
		D = c
		N = u
		h = s
		goto y
	}
	m.StepsLeft = b - 1
	B = Fn5318(m)
	a = m.M
	b = m.StepsLeft
	if B&1 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aG = Fn10035(m, B)
	a = m.M
	b = m.StepsLeft
	K = aG
P:
	m.StepsLeft = b - 1
	aH = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	v = K
	w = aH
	goto u
O:
	K = B<<8 | 14
	goto P
v:
	m.StepsLeft = b - 1
	aJ = Fn4933(m, r, v, c, q, 2478, w)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		j = c
		k = v
		l = w
		n = 0
		goto a
	}
	C = aJ
	goto w
x:
	H = C
	goto b
z:
	x = base.B2i32(D == 0)
	i = 1
	goto A
B:
	if x != 0 {
		z = x
		e = i
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E == 2 {
		z = E
		e = i
		goto c
	}
	y = E
	goto C
D:
	m.StepsLeft = b - 1
	aP = Fn7704(m, y)
	a = m.M
	b = m.StepsLeft
	O = 1
	aQ = m.G1
	if aQ == O {
		j = y
		k = i
		l = h
		n = O
		goto a
	}
	P = aP
	goto E
F:
	Q = 0
	m.StepsLeft = b - 1
	aS = Fn6258(m, e, Q, Q)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		j = z
		k = e
		l = h
		n = 2
		goto a
	}
	A = aS
	goto G
H:
	m.StepsLeft = b - 1
	aV = Fn5021(m, r, 2480, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		j = A
		k = e
		l = h
		n = 3
		goto a
	}
	F = aV
	goto I
J:
	H = F
	goto b
L:
	T = 1
	m.StepsLeft = b - 1
	Fn10880(m, G, 0, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == T {
		j = G
		k = R
		l = S
		n = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b
	return U
}
func Fn5022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4958(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5001(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5008(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5089(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn5739(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5092(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn5739(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5094(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn5739(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5170(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, e, N, O, P, Q, R, S, T, U int32
	var l, g, V, W, X, Y, Z, n, aa, ab, c, o, ac, ad, ae, af int32
	var ag, ah, ai, h, aj, ak, p, al, d, q, r, am, s, an, ao, i int32
	var ap, f, aq, t, u, v, w, j, ar, as, x, at, y, au, z, A int32
	var B, av, aw, ax, ay, az, aA, C, aB, aC, aD, k, aE, D, aF, aG int32
	var aH, aI, aJ, aK, E, aL, aM, aN, aO, aP int32
	F = m.G1
	if F == 2 {
		goto c
	}
	e = l0
d:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto e
	}
	l = 0
f:
	if base.B2i32(N == 0)|base.B2i32(l == 0) != 0 {
		goto g
	}
	D = e
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	e = L
	goto d
j:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + E
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = e
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + E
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
	g = 0
	V = m.G1
	if V == 2 {
		goto k
	}
	c = e
	o = g
l:
	ac = m.G1
	if ac == 2 {
		goto m
	}
	h = g
n:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto o
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+90))))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	d = p
	q = base.B2i32(uint32(p) <= uint32(al))
p:
	if q != 0 {
		goto q
	}
	r = 1
r:
	if r != 0 {
		goto s
	}
	f = c
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	j = d
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	y = f
x:
	au = m.G1
	if au == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aE = m.G1
	if aE == 1 {
		goto j
	}
	D = k
	goto h
k:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aa
	o = ab
	goto l
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = B
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	k = 0
	goto a
m:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	h = ai
	goto n
o:
	d = o
	q = g
	goto p
q:
	r = aj
	goto r
s:
	am = m.G1
	s = 0
	if base.B2i32(am == s)|base.B2i32(h == s) != 0 {
		goto z
	}
	i = c
A:
	ap = m.G1
	if ap == 0 {
		goto B
	}
	f = i
	goto t
z:
	m.StepsLeft = b - 1
	an = Fn5667(m, c, d)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = c
		A = d
		B = 0
		goto b
	}
	i = an
	goto A
B:
	k = i
	goto a
u:
	t = 4
	u = d << 2
	if uint32(u) <= uint32(t) {
		goto C
	}
	v = u
D:
	if 126 <= uint32(d) {
		goto E
	}
	w = v + 12
F:
	j = w
	goto v
C:
	v = t
	goto D
E:
	w = 16
	goto F
w:
	m.StepsLeft = b - 1
	as = Fn5668(m, f, 0, j)
	a = m.M
	b = m.StepsLeft
	x = 1
	at = m.G1
	if at == x {
		z = f
		A = j
		B = x
		goto b
	}
	y = as
	goto x
y:
	k = y
	goto a
i:
	m.StepsLeft = b
	return D
}
func Fn5173(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, f, L, N, O, P, Q, R, S, T int32
	var p, c, U, V, W, X, Y, g, Z, aa, ab, q, h, i, ac, d int32
	var ad, ae, af, ag, ah, ai, aj, j, ak, r, al, am, k, an, s, l int32
	var n, ao, ap, aq, ar, as, e, at, au, t, av, u, v, aw, w, x int32
	var y, z, ax, ay, az, aA, aB, aC, o, aD, aE, aF, A, aG, B, aH int32
	var C, aI, aJ, aK, aL, aM, D, aN, aO, aP, aQ, aR int32
	E = m.G1
	if E == 2 {
		goto c
	}
	f = l0
d:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto e
	}
	p = 0
f:
	if base.B2i32(L == 0)|base.B2i32(p == 0) != 0 {
		goto g
	}
	B = f
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = K
	goto d
j:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = f
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + D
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
	p = T
	goto f
g:
	c = 0
	U = m.G1
	if U == 2 {
		goto k
	}
	q = c
	h = c
	i = c
l:
	ac = m.G1
	if ac != 0 {
		goto m
	}
	d = 0
n:
	ad = m.G1
	if ad == 2 {
		goto o
	}
	j = c
p:
	ak = m.G1
	r = 0
	if base.B2i32(ak == r)|base.B2i32(j == r) != 0 {
		goto q
	}
	k = h
r:
	an = m.G1
	if an == 0 {
		goto s
	}
	l = k
	n = i
t:
	ao = m.G1
	if ao == 0 {
		goto u
	}
	e = d
v:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	u = e
x:
	v = u
y:
	aw = m.G1
	if aw == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = m.G1
	if aG == 1 {
		goto j
	}
	B = A
	goto h
k:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = Z
	h = ab
	i = aa
	goto l
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
	A = 0
	goto a
m:
	d = q
	goto n
o:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = aj
	goto p
q:
	m.StepsLeft = b - 1
	al = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		w = d
		x = h
		y = i
		z = 0
		goto b
	}
	k = al
	goto r
s:
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	l = base.B2i32(k == s)
	n = s
	goto t
u:
	if l == 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	as = Fn12703(m, ar)
	a = m.M
	b = m.StepsLeft
	e = as
	goto v
A:
	ap = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if 0 <= aq {
		v = d
		goto y
	}
	goto B
w:
	m.StepsLeft = b - 1
	au = Fn12585(m, e)
	a = m.M
	b = m.StepsLeft
	t = 1
	av = m.G1
	if av == t {
		w = e
		x = l
		y = n
		z = t
		goto b
	}
	u = au
	goto x
z:
	A = v
	goto a
i:
	if B != 0 {
		goto C
	}
	C = 0
D:
	m.StepsLeft = b
	return C
C:
	C = 6
	goto D
}
func Fn5192(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, C int32
	var f, D, E, F, G, H, g, I, J, d, e, K, L, N, O, P int32
	var Q, R, S, h, T, U, i, V, W, X, Y, Z, aa, ab, j, ac int32
	var ad, ae, k, af, l, ag, ah, ai, aj, ak, al, n, am, an, ao, ap int32
	var aq int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
c:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(v == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
	l = c
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = u
	goto c
i:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + n
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + n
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
	f = C
	goto e
f:
	D = m.G1
	if D == 2 {
		goto j
	}
	d = c
	e = 3761
k:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto l
	}
	h = 0
m:
	if base.B2i32(K == 0)|base.B2i32(h == 0) != 0 {
		goto n
	}
	i = d
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = m.G1
	if af == 1 {
		goto i
	}
	l = k
	goto g
j:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = I
	e = J
	goto k
q:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	k = 0
	goto a
l:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = S
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn10723(m, d, e, 2)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto q
	}
	i = T
	goto o
p:
	k = i
	goto a
h:
	m.StepsLeft = b
	return l
}
func Fn5199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn5198(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5273(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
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
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5297(m, c, 6, 10)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5299(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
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
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5297(m, c, 8, 2)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5320(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var u, g, d, v, h, i, w, j, k, x, y, l, z, p, e, f int32
	var A, n, B, q, c, o, C, r, s, D, E, t int32
	u = m.G0
	g = u - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = v
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w&2 == 0 {
		goto d
	}
	p = i
e:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if f == e {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(A)>>12)&31 - 2 {
	case 0:
		goto f
	default:
		c = e
	case 4:
		goto g
	}
a:
	o = c
h:
	if o != 0 {
		goto i
	}
b:
	s = h + 28
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(s) < uint32(D+E<<2) {
		h = s
		goto c
	}
	t = 0
j:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
d:
	j = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if k != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(j-4)))
	l = y & -4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z&2 == 0 {
		j = l
		goto k
	}
	p = l
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x&126976 == 24576 {
		c = k
		goto a
	}
	goto m
f:
	n = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if n == 0 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B&126976 == 24576 {
		goto n
	}
	q = 0
o:
	c = q
	goto a
g:
	o = f
	goto h
n:
	q = n
	goto o
i:
	C = *(*int32)(unsafe.Add(a, uint32(o+8)))
	r = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if r != 0 {
		t = r
		goto j
	}
	goto b
	goto b
}
func Fn5337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn10694(m)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5338(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, e, f, r, s, w, x, k, y, l, n, z, A, o, B int32
	var t, g, h, C, p, D, u, d, q, E, i, F, c int32
	v = m.G0
	j = v - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	f = 2
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = r + 28
	if s == 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if w+x<<2 == s {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r+44)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y&2 == 0 {
		goto c
	}
	t = k
d:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if h == g {
		d = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(uint32(C)>>12)&31 - 2 {
	case 0:
		goto e
	default:
		d = g
	case 4:
		goto f
	}
b:
	q = d
g:
	if q == 0 {
		c = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(q+8)))
	i = *(*int32)(unsafe.Add(a, uint32(E+32)))
	if i == 0 {
		c = f
		goto a
	}
	if i&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn10035(m, i)
	a = m.M
	b = m.StepsLeft
	c = F
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
c:
	l = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if n != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l-4)))
	o = A & -4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B&2 == 0 {
		l = o
		goto i
	}
	t = o
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z&126976 == 24576 {
		d = n
		goto b
	}
	goto k
e:
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p == 0 {
		d = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D&126976 == 24576 {
		goto l
	}
	u = 0
m:
	d = u
	goto b
f:
	q = h
	goto g
l:
	u = p
	goto m
h:
	c = i<<8 | 14
	goto a
}
func Fn5339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, e, f, r, s, w, x, k, y, l, n, z, A, o, B int32
	var t, g, h, C, p, D, u, d, q, i, E, c int32
	v = m.G0
	j = v - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	f = 2
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = r + 28
	if s == 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if w+x<<2 == s {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r+44)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y&2 == 0 {
		goto c
	}
	t = k
d:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if h == g {
		d = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	switch int32(uint32(C)>>12)&31 - 2 {
	case 0:
		goto e
	default:
		d = g
	case 4:
		goto f
	}
b:
	q = d
g:
	if q == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if i == 0 {
		c = f
		goto a
	}
	if i&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn10035(m, i)
	a = m.M
	b = m.StepsLeft
	c = E
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
c:
	l = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if n != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l-4)))
	o = A & -4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B&2 == 0 {
		l = o
		goto i
	}
	t = o
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z&126976 == 24576 {
		d = n
		goto b
	}
	goto k
e:
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p == 0 {
		d = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D&126976 == 24576 {
		goto l
	}
	u = 0
m:
	d = u
	goto b
f:
	q = h
	goto g
l:
	u = p
	goto m
h:
	c = i<<8 | 14
	goto a
}
func Fn5370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, d, L, N, O, P, Q, R, S, T int32
	var r, e, U, V, W, X, Y, f, Z, aa, ab, ac, g, j, k, l int32
	var ad, ae, af, ag, ah, ai, aj, n, ak, al, h, am, s, t, an, ao int32
	var c, ap, aq, ar, as, o, p, q, at, au, u, av, v, aw, w, x int32
	var y, z, A, ax, ay, az, aA, aB, aC, i, aD, aE, aF, B, aG, C int32
	var aH, aI, aJ, aK, aL, aM, D, aN, aO, aP, aQ, aR int32
	E = m.G1
	if E == 2 {
		goto c
	}
	d = l0
d:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto e
	}
	r = 0
f:
	if base.B2i32(L == 0)|base.B2i32(r == 0) != 0 {
		goto g
	}
	C = d
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	d = K
	goto d
j:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + D
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + D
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
	e = 0
	U = m.G1
	if U == 2 {
		goto k
	}
	g = d
	j = e
	k = e
	l = e
l:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	n = e
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	h = g
p:
	am = m.G1
	s = 0
	if base.B2i32(am == s)|base.B2i32(n == s) != 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	c = h
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	o = j
	p = k
	q = l
v:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	v = c
x:
	aw = m.G1
	if aw == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = m.G1
	if aG == 1 {
		goto j
	}
	C = B
	goto h
k:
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
	j = ac
	k = aa
	l = ab
	goto l
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 16
	B = 0
	goto a
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = aj
	goto n
o:
	if g != 0 {
		c = g
		goto t
	}
	al = *(*int32)(unsafe.Add(a, _consts[43]))
	h = al
	goto p
q:
	t = 0
	m.StepsLeft = b - 1
	Fn5099(m, h, 25235615, t)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		w = h
		x = j
		y = k
		z = l
		A = t
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	ar = Fn12754(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	as = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	o = ar
	p = as
	q = aq
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn9554(m, q, c, o, p)
	a = m.M
	b = m.StepsLeft
	u = 1
	av = m.G1
	if av == u {
		w = c
		x = o
		y = p
		z = q
		A = u
		goto b
	}
	v = au
	goto x
y:
	B = v
	goto a
i:
	m.StepsLeft = b
	return C
}
func Fn5404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q, R int32
	var q, e, S, T, U, V, W, f, X, Y, Z, aa, g, r, s, t int32
	var ab, ac, ad, ae, af, ag, ah, u, ai, v, w, l, c, n, aj, o int32
	var h, p, ak, x, al, am, i, an, ao, y, z, ap, aq, ar, as, at int32
	var au, av, j, aw, ax, ay, k, az, A, aA, aB, aC, aD, aE, aF, B int32
	var aG, aH, aI, aJ, aK int32
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
c:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto d
	}
	q = 0
e:
	if base.B2i32(J == 0)|base.B2i32(q == 0) != 0 {
		goto f
	}
	A = d
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto c
i:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + B
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = d
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + B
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
	e = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	g = d
	r = e
	s = e
	t = e
k:
	ab = m.G1
	if ab == 2 {
		goto l
	}
	u = e
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	l = r
	c = s
	n = t
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	h = l
	p = n
q:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(u == x) != 0 {
		goto r
	}
	i = h
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	y = i
u:
	z = y
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	az = m.G1
	if az == 1 {
		goto i
	}
	A = k
	goto g
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = X
	r = Z
	s = Y
	t = aa
	goto k
x:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	k = 0
	goto a
l:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = ah
	goto m
n:
	m.StepsLeft = b - 1
	v = Fn12767(m, 40)
	a = m.M
	b = m.StepsLeft
	w = 0
	l = w
	c = v
	n = base.B2i32(v == w)
	goto o
p:
	if n != 0 {
		z = l
		goto v
	}
	m.StepsLeft = b - 1
	o = Fn12767(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if o != 0 {
		h = o
		p = c + 28
		goto q
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto a
r:
	m.StepsLeft = b - 1
	al = Fn12539(m, g, h, 4096, 0, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto x
	}
	i = al
	goto s
t:
	if i == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		y = c
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12770(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = i
	k = 0
	goto a
w:
	k = z
	goto a
h:
	m.StepsLeft = b
	return A
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l2
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn5397(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn5422(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad int32
	var y, h, ae, af, ag, ah, ai, i, aj, ak, al, am, c, z, A, j int32
	var an, ao, ap, aq, ar, as, at, k, au, av, B, l, d, aw, e, ax int32
	var C, D, ay, az, r, aA, n, E, aB, aC, o, p, aD, aE, F, aF int32
	var G, f, H, I, aG, s, aH, aI, t, aJ, aK, aL, J, K, aM, u int32
	var v, w, x, aN, aO, aP, aQ, aR, aS, q, aT, aU, aV, L, aW, N int32
	var aX, aY, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7 int32
	P = m.G1
	if P == 2 {
		goto c
	}
	g = l0
d:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto e
	}
	y = 0
f:
	if base.B2i32(W == 0)|base.B2i32(y == 0) != 0 {
		goto g
	}
	N = g
h:
	aX = m.G1
	if aX == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
	goto d
j:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + O
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = g
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + O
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
	y = ad
	goto f
g:
	h = 0
	ae = m.G1
	if ae == 2 {
		goto k
	}
	c = g
	z = h
	A = h
	j = h
l:
	an = m.G1
	if an == 2 {
		goto m
	}
	k = h
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	l = z
	d = A
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	e = l
r:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(k == C) != 0 {
		goto s
	}
	r = c
t:
	aA = m.G1
	if aA == 0 {
		f = r
		H = e
		I = j
		goto u
	}
	n = r
	E = e
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	o = E
	p = j
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	G = n
z:
	f = G
	H = o
	I = p
u:
	aG = m.G1
	if aG != 0 {
		goto A
	}
	s = base.B2i32(f != -1)
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	t = s
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	J = f
F:
	K = J
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		goto j
	}
	N = L
	goto h
k:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aj
	z = am
	A = ak
	j = al
	goto l
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	L = 0
	goto b
m:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto n
o:
	av = m.G0
	B = av - 16
	m.G0 = B
	l = 0
	d = B
	goto p
q:
	if l != 0 {
		n = c
		E = l
		goto v
	}
	e = d + 12
	goto r
s:
	D = 1
	m.StepsLeft = b - 1
	ay = Fn12579(m, c, e, 28757652, 28757656, D)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == D {
		u = c
		v = e
		w = j
		x = 0
		goto a
	}
	r = ay
	goto t
w:
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	o = d + 12
	p = aC
	goto x
y:
	m.StepsLeft = b - 1
	aE = Fn12606(m, n, o, 28757652, p)
	a = m.M
	b = m.StepsLeft
	F = 1
	aF = m.G1
	if aF == F {
		u = n
		v = o
		w = p
		x = F
		goto a
	}
	G = aE
	goto z
A:
	s = H
	goto B
C:
	if s != 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[60]))
		t = aI
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	K = 0
	goto G
E:
	m.StepsLeft = b - 1
	aK = Fn12564(m, f, t)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		u = f
		v = t
		w = I
		x = 2
		goto a
	}
	J = aK
	goto F
H:
	m.G0 = d + 16
	L = K
	goto b
i:
	m.StepsLeft = b
	return N
}
func Fn5433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, f, Y, Z, aa, ab, ac, ad, ae, af int32
	var z, g, ag, ah, ai, aj, ak, h, al, am, an, ao, c, A, B, i int32
	var ap, aq, ar, as, at, au, av, j, aw, ax, C, k, d, ay, e, az int32
	var D, E, aA, aB, s, aC, l, F, aD, aE, n, o, aF, aG, G, aH int32
	var H, p, I, J, aI, K, t, u, aJ, aK, q, aL, aM, aN, L, N int32
	var aO, v, w, x, y, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, O int32
	var aY, P, aZ, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9 int32
	R = m.G1
	if R == 2 {
		goto c
	}
	f = l0
d:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto e
	}
	z = 0
f:
	if base.B2i32(Y == 0)|base.B2i32(z == 0) != 0 {
		goto g
	}
	P = f
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto d
j:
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
	*(*int32)(unsafe.Add(a, uint32(a6))) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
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
	z = af
	goto f
g:
	g = 0
	ag = m.G1
	if ag == 2 {
		goto k
	}
	c = f
	A = g
	B = g
	i = g
l:
	ap = m.G1
	if ap == 2 {
		goto m
	}
	j = g
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	k = A
	d = B
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	e = k
r:
	az = m.G1
	D = 0
	if base.B2i32(az == D)|base.B2i32(j == D) != 0 {
		goto s
	}
	s = c
t:
	aC = m.G1
	if aC == 0 {
		p = s
		I = e
		J = i
		goto u
	}
	l = s
	F = e
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	n = F
	o = i
x:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	H = l
z:
	p = H
	I = n
	J = o
u:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	t = I
	u = J
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	q = t
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	L = q
F:
	N = L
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
		goto j
	}
	P = O
	goto h
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = al
	A = ao
	B = am
	i = an
	goto l
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	O = 0
	goto b
m:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto n
o:
	ax = m.G0
	C = ax - 16
	m.G0 = C
	k = 0
	d = C
	goto p
q:
	if k != 0 {
		l = c
		F = k
		goto v
	}
	e = d + 12
	goto r
s:
	E = 1
	m.StepsLeft = b - 1
	aA = Fn12579(m, c, e, 28757652, 28757656, E)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == E {
		v = c
		w = e
		x = i
		y = 0
		goto a
	}
	s = aA
	goto t
w:
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	n = d + 12
	o = aE
	goto x
y:
	m.StepsLeft = b - 1
	aG = Fn12606(m, l, n, 28757652, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	aH = m.G1
	if aH == G {
		v = l
		w = n
		x = o
		y = G
		goto a
	}
	H = aG
	goto z
A:
	K = -1
	t = K
	u = base.B2i32(p != K)
	goto B
C:
	if u != 0 {
		aK = *(*int32)(unsafe.Add(a, _consts[60]))
		q = aK
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	N = t
	goto G
E:
	m.StepsLeft = b - 1
	aM = Fn12571(m, p, q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		v = p
		w = q
		x = u
		y = 2
		goto a
	}
	L = aM
	goto F
H:
	m.G0 = d + 16
	O = N
	goto b
i:
	m.StepsLeft = b
	return P
}
func Fn5451(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, c, v, w, x, y, z, A, B, g int32
	var C, h, d, D, i, E, F, G, H, I, J, K, e, L, N, O int32
	var P, Q, R, S, j, T, U, f, V, k, W, X, Y, Z, aa, ab int32
	var ac, ad, l, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar, as, at int32
	_ = W
	o = m.G1
	if o == 2 {
		goto c
	}
	c = l0
d:
	v = m.G1
	if v == 2 {
		goto e
	}
	g = 0
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	d = c
h:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(g == i) != 0 {
		goto i
	}
b:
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
	c = u
	goto d
j:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + n
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + n
	m.StepsLeft = b
	return
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	g = B
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto b
	}
	d = h
	goto h
i:
	E = m.G1
	if E == 2 {
		goto k
	}
	e = d
l:
	L = m.G1
	if L == 2 {
		goto m
	}
	j = 0
n:
	T = m.G1
	if T == 0 {
		goto o
	}
	f = e
p:
	V = m.G1
	k = 0
	if base.B2i32(V == k)|base.B2i32(j == k) != 0 {
		goto q
	}
r:
	Y = m.G1
	if Y == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aj = m.G1
	if aj == 1 {
		goto j
	}
	goto b
k:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = K
	goto l
s:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + l
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + l
	goto a
m:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	j = S
	goto n
o:
	m.StepsLeft = b - 1
	U = Fn12487(m, e)
	a = m.M
	b = m.StepsLeft
	f = U
	goto p
q:
	m.StepsLeft = b - 1
	W = Fn12522(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto s
	}
	goto r
	goto a
}
func Fn5456(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn12578(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn5494(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn5495(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn5623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, f, Y, Z, aa, ab, ac, ad, ae, af int32
	var z, g, ag, ah, ai, aj, ak, h, al, am, an, ao, c, A, B, i int32
	var ap, aq, ar, as, at, au, av, j, aw, ax, C, k, d, ay, e, az int32
	var D, E, aA, aB, s, aC, l, F, aD, aE, n, o, aF, aG, G, aH int32
	var H, p, I, J, aI, K, t, u, aJ, aK, q, aL, aM, aN, L, N int32
	var aO, v, w, x, y, aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, O int32
	var aY, P, aZ, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9 int32
	R = m.G1
	if R == 2 {
		goto c
	}
	f = l0
d:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto e
	}
	z = 0
f:
	if base.B2i32(Y == 0)|base.B2i32(z == 0) != 0 {
		goto g
	}
	P = f
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto d
j:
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
	*(*int32)(unsafe.Add(a, uint32(a6))) = f
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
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
	z = af
	goto f
g:
	g = 0
	ag = m.G1
	if ag == 2 {
		goto k
	}
	c = f
	A = g
	B = g
	i = g
l:
	ap = m.G1
	if ap == 2 {
		goto m
	}
	j = g
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	k = A
	d = B
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	e = k
r:
	az = m.G1
	D = 0
	if base.B2i32(az == D)|base.B2i32(j == D) != 0 {
		goto s
	}
	s = c
t:
	aC = m.G1
	if aC == 0 {
		p = s
		I = e
		J = i
		goto u
	}
	l = s
	F = e
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	n = F
	o = i
x:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	H = l
z:
	p = H
	I = n
	J = o
u:
	aI = m.G1
	if aI == 0 {
		goto A
	}
	t = I
	u = J
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	q = t
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	L = q
F:
	N = L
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
		goto j
	}
	P = O
	goto h
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = al
	A = ao
	B = am
	i = an
	goto l
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	O = 0
	goto b
m:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto n
o:
	ax = m.G0
	C = ax - 16
	m.G0 = C
	k = 0
	d = C
	goto p
q:
	if k != 0 {
		l = c
		F = k
		goto v
	}
	e = d + 12
	goto r
s:
	E = 1
	m.StepsLeft = b - 1
	aA = Fn12579(m, c, e, 28757652, 28757656, E)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == E {
		v = c
		w = e
		x = i
		y = 0
		goto a
	}
	s = aA
	goto t
w:
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
	n = d + 12
	o = aE
	goto x
y:
	m.StepsLeft = b - 1
	aG = Fn12606(m, l, n, 28757652, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	aH = m.G1
	if aH == G {
		v = l
		w = n
		x = o
		y = G
		goto a
	}
	H = aG
	goto z
A:
	K = -1
	t = K
	u = base.B2i32(p != K)
	goto B
C:
	if u != 0 {
		aK = *(*int32)(unsafe.Add(a, _consts[60]))
		q = aK
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	N = t
	goto G
E:
	m.StepsLeft = b - 1
	aM = Fn12570(m, p, q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		v = p
		w = q
		x = u
		y = 2
		goto a
	}
	L = aM
	goto F
H:
	m.G0 = d + 16
	O = N
	goto b
i:
	m.StepsLeft = b
	return P
}
func Fn5644(m *base.Module) {
	a := m.M
	var d, n, e, g, f, h, o, b, p, c, q, r, i, s, t, u int32
	var v, j, w, k, x, l, y, z, A int32
	_ = z
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if q == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w
j:
	l = k
k:
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(y+616))) = l
	z = 28513800
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = A + 1
	m.G0 = e + 16
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = x
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	i = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		j = i
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	k = v
	goto j
}
func Fn5646(m *base.Module) int32 {
	a := m.M
	var d, n, e, g, f, h, o, b, p, c, q, r, i, s, t, u int32
	var v, j, w, k, x, l int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if q == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w
j:
	l = k
k:
	m.G0 = e + 16
	return l
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = x
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	i = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		j = i
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	k = v
	goto j
}
func Fn5648(m *base.Module) int32 {
	a := m.M
	var d, o, e, p, g, f, h, q, b, r, c, s, t, i, u, v int32
	var w, x, j, y, k, z, l, A, n int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	if p != 0 {
		goto b
	}
	n = d
c:
	m.G0 = e + 16
	return n
b:
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == 0 {
		goto d
	}
	b = g
e:
	if b != 0 {
		goto f
	}
g:
	c = b
a:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if s == 1 {
		goto h
	}
i:
	if c == 0 {
		goto j
	}
	j = c + 328
k:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y
l:
	l = k
m:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l+16))))
	n = int32(uint32(A)>>6) & 1
	goto c
n:
	z = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = z
	goto m
d:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = q
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	if r == 0 {
		goto n
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	i = t + 616
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		j = i
		goto k
	}
	goto i
j:
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, uint32(v+32)))
	x = *(*int32)(unsafe.Add(a, uint32(w+328)))
	k = x
	goto l
}
func Fn5684(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, e, d, f, g, i, b int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e != 0 {
		b = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if l0 != 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if g == f {
		b = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g+12)))
	b = i
	goto a
}
func Fn5685(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, F, G, H, I, J, K, i, L, N, O, P, Q, R, S, T int32
	var r, j, U, V, W, X, Y, k, Z, aa, ab, ac, b, s, t, u int32
	var ad, ae, af, ag, ah, ai, aj, v, ak, al, w, x, l, g, e, am int32
	var f, an, ao, y, ap, aq, ar, o, as, at, au, av, aw, ax, p, ay int32
	var az, z, q, aA, aB, h, aC, A, d, aD, aE, aF, aG, aH, aI, aJ int32
	var n, aK, aL, aM, B, aN, C, aO, aP, aQ, aR, aS, aT, D, aU, aV int32
	var aW, aX, aY int32
	E = m.G1
	if E == 2 {
		goto d
	}
	i = l0
e:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto f
	}
	r = 0
g:
	if base.B2i32(L == 0)|base.B2i32(r == 0) != 0 {
		goto h
	}
	C = i
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
	goto e
k:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + D
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + D
	m.StepsLeft = c
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	r = T
	goto g
h:
	j = 0
	U = m.G1
	if U == 2 {
		goto l
	}
	b = i
	s = j
	t = j
	u = j
m:
	ad = m.G1
	if ad == 2 {
		goto n
	}
	v = j
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	l = s
	g = t
	e = u
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	f = l
s:
	an = m.G1
	if an == 0 {
		goto t
	}
u:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(v == y) != 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
A:
	ax = m.G1
	if ax == 0 {
		goto B
	}
	z = f
C:
	q = z
D:
	aA = m.G1
	if aA == 0 {
		goto E
	}
	h = q
b:
	aC = m.G1
	if aC != 0 {
		goto F
	}
	A = 1
G:
	d = A
a:
	aD = m.G1
	if aD == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G1
	if aN == 1 {
		goto k
	}
	C = B
	goto i
l:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = Z
	s = aa
	t = ac
	u = ab
	goto m
I:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	B = 0
	goto c
n:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto o
p:
	al = m.G0
	w = al - 16
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	l = base.B2i32(x == 0)
	g = x
	e = w
	goto q
r:
	if l != 0 {
		h = l
		goto b
	}
	f = g & 31
	goto s
t:
	switch f {
	case 0, 26, 28, 29, 30:
		h = f
		goto b
	case 1:
		goto A
	case 2:
		goto y
	default:
		q = f
		goto D
	case 27:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = 27
	goto u
v:
	m.StepsLeft = c - 1
	Fn5129(m, 25170590, e)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto I
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	o = 1
	as = *(*int32)(unsafe.Add(a, _consts[76]))
	if as == b {
		d = o
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if at == 0 {
		h = o
		goto b
	}
	if g&8223 != 8194 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+68)))
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	if au == av {
		d = o
		goto a
	}
	m.StepsLeft = c - 1
	aw = Fn4445(m, b)
	a = m.M
	c = m.StepsLeft
	d = aw
	goto a
J:
	d = 0
	goto a
B:
	p = 1
	ay = *(*int32)(unsafe.Add(a, _consts[78]))
	if ay == b {
		d = p
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[77]))
	if az == b {
		d = p
		goto a
	}
	z = p
	goto C
E:
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aB == 0 {
		h = q
		goto b
	}
	d = 0
	goto a
F:
	A = h
	goto G
H:
	m.G0 = e + 16
	B = d
	goto c
j:
	m.StepsLeft = c
	return C
}
func Fn5703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, k, l, e, n, d int32
	var o int64
	b = 0
	f = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if f == b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	h = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if h == l0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if i&128 == 0 {
		d = b
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0+1340)))
	if j == 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if k&1 == 0 {
		d = b
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(c+8)))
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = base.I32_wrap_i64(int64(uint64(o*base.I64_extend_i32_u(l1-l)) >> 48))
	n = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(e)>>3)&8188+316)))
	d = base.B2i32(int32(uint32(n)>>(uint(e)%32))&1 == 0)
a:
	return d
}
func Fn5713(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+4))))
	if d == 1 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = e + 16
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		g = f & 65503
		*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(g)
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn12771(m, h)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	m.StepsLeft = a - 1
	Fn12771(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn12771(m, j)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	Fn12771(m, k)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn12771(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn5720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, h, b, f, i, c, j, k, d, l, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		b = h<<3 + 16
	} else {
		b = 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(f)))
		c = i<<3 + 16 + b
	} else {
		c = b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if j == 1 {
		k = int32(*(*uint16)(unsafe.Add(a, uint32(l0+72))))
		d = c + k<<2 + 4
	} else {
		d = c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l1 != 0 {
		g = d
	} else {
		g = d + 80
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + g
	return
}
func Fn5724(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, c, e, f, g int32
	d = l0 + 104
	h = m.G0
	*(*int32)(unsafe.Add(a, uint32(d))) = h - 4
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if uint32(b) < uint32(c) {
		e = (c - b) >> 2
	} else {
		e = (b-c)>>2 + 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	g = int32(uint32(f) >> 2)
	if g == 0 {
		return 0
	}
	if uint32(f) < 8196 {
		return 1
	}
	return base.B2i32(uint32(g-2048) < uint32(e))
}
func Fn5725(m *base.Module) int32 {
	a := m.M
	var l, c, b, g, n, d, e, h, i, j, k, f int32
	l = m.G0
	c = l - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = b + 104
	n = m.G0
	*(*int32)(unsafe.Add(a, uint32(g))) = n - 4
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if uint32(d) < uint32(e) {
		h = (e - d) >> 2
	} else {
		h = (d-e)>>2 + 1
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(b+108)))
	k = int32(uint32(j) >> 2)
	if k == i {
		f = i
	} else {
		if uint32(j) < 8196 {
			f = 1
		} else {
			f = base.B2i32(uint32(k-2048) < uint32(h))
		}
	}
	m.G0 = c + 16
	return f
}
func Fn5738(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, c, d, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, g, E, F, G int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 8
	l = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = n
	d = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C + 4
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 8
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
	m.StepsLeft = b - 1
	Fn5736(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, h, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if c == g {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if h&128 == 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&31 != 30 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	return
}
func Fn5766(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, z, aW, V, A, B, W, aX, i, aY, d, k, e, f, X, aZ int32
	var Y, a0, Z, l, aa, ab, C, ac, D, n, ad, ae, E, a1, af, ag int32
	var a2, ah, a3, ai, o, aj, ak, F, al, G, p, am, an, H, ao, q int32
	var ap, aq, I, ar, J, r, as, at, K, au, j, a4, a5, av, a6, a7 int32
	var a8, a9, aw, ba, c, s, g, h, ax, bb, ay, bc, az, t, aA, aB int32
	var L, aC, N, u, aD, aE, O, bd, aF, aG, be, aH, bf, aI, v, aJ int32
	var aK, P, aL, Q, w, aM, aN, R, aO, x, aP, aQ, S, aR, T, y int32
	var aS, aT, U, aU int32
	aV = m.G0
	z = aV - 16
	m.G0 = z
	if l0 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	if aW != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12771(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = z + 16
	m.StepsLeft = b
	return
g:
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	if V == 0 {
		goto h
	}
	i = V
i:
	if i == 0 {
		j = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	if aY != 0 {
		j = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i+328)))
	m.StepsLeft = b - 1
	k = Fn12777(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, l0)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(k) <= 8191 {
		goto j
	}
	if e == 0 {
		goto c
	}
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ag
	if ag < e {
		goto k
	}
	ai = 0 - e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = o - ai
	if uint32(aj) <= uint32(o) {
		goto m
	}
	ak = 0
n:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == F {
		goto o
	}
	al = F
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if o != F {
		goto l
	}
	G = d + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	am = p - ai
	if uint32(am) <= uint32(p) {
		goto r
	}
	an = 0
s:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if p == H {
		goto t
	}
	ao = H
u:
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	if p != H {
		goto q
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = q - k
	if uint32(ap) <= uint32(q) {
		goto v
	}
	aq = 0
w:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == I {
		goto x
	}
	ar = I
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if q != I {
		goto c
	}
	J = d + 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	as = r - k
	if uint32(as) <= uint32(r) {
		goto A
	}
	at = 0
B:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if r == K {
		goto C
	}
	au = K
D:
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	if r != K {
		goto z
	}
d:
	goto b
a:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if a4 == 1 {
		goto E
	}
F:
	if j == 0 {
		goto G
	}
	aw = j + 328
H:
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	c = ba
I:
	m.StepsLeft = b - 1
	s = Fn12777(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, l0)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(s) <= 8191 {
		goto J
	}
	if g == 0 {
		goto e
	}
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = aG
	if aG < g {
		goto K
	}
	aI = 0 - g
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = v - aI
	if uint32(aJ) <= uint32(v) {
		goto M
	}
	aK = 0
N:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == P {
		goto O
	}
	aL = P
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if v != P {
		goto L
	}
	Q = c + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	aM = w - aI
	if uint32(aM) <= uint32(w) {
		goto R
	}
	aN = 0
S:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if w == R {
		goto T
	}
	aO = R
U:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO
	if w != R {
		goto Q
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = x - s
	if uint32(aP) <= uint32(x) {
		goto V
	}
	aQ = 0
W:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == S {
		goto X
	}
	aR = S
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if x != S {
		goto e
	}
	T = c + 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = y - s
	if uint32(aS) <= uint32(y) {
		goto aa
	}
	aT = 0
ab:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if y == U {
		goto ac
	}
	aU = U
ad:
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if y != U {
		goto Z
	}
f:
	goto b
h:
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	B = 0
	if A == B {
		j = B
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if W == 0 {
		j = B
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W+12)))
	i = aX
	goto i
j:
	f = e - k
	*(*int32)(unsafe.Add(a, _consts[79])) = f
	if 4294950912 < uint32(f+-8192) {
		goto d
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = X
	if X < f {
		goto ae
	}
	Z = 0 - f
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = l - Z
	if uint32(aa) <= uint32(l) {
		goto ag
	}
	ab = 0
ah:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == C {
		goto ai
	}
	ac = C
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if l != C {
		goto af
	}
	D = d + 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = n - Z
	if uint32(ad) <= uint32(n) {
		goto al
	}
	ae = 0
am:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	a1 = base.B2i32(n == E)
	if n == E {
		goto an
	}
	af = E
ao:
	*(*int32)(unsafe.Add(a, uint32(D))) = af
	if a1 == 0 {
		goto ak
	}
	goto d
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + f
	Y = d + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0 + f
	goto d
ag:
	ab = aa
	goto ah
ai:
	ac = ab
	goto aj
al:
	ae = ad
	goto am
an:
	af = ae
	goto ao
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + e
	ah = d + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + e
	goto c
m:
	ak = aj
	goto n
o:
	al = ak
	goto p
r:
	an = am
	goto s
t:
	ao = an
	goto u
v:
	aq = ap
	goto w
x:
	ar = aq
	goto y
A:
	at = as
	goto B
C:
	au = at
	goto D
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
	av = a5 + 616
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if a6 != 0 {
		aw = av
		goto H
	}
	goto F
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[21]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	c = a9
	goto I
J:
	h = g - s
	*(*int32)(unsafe.Add(a, _consts[79])) = h
	if 4294950912 < uint32(h+-8192) {
		goto f
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = ax
	if ax < h {
		goto ap
	}
	az = 0 - h
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = t - az
	if uint32(aA) <= uint32(t) {
		goto ar
	}
	aB = 0
as:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == L {
		goto at
	}
	aC = L
au:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if t != L {
		goto aq
	}
	N = c + 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = u - az
	if uint32(aD) <= uint32(u) {
		goto aw
	}
	aE = 0
ax:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bd = base.B2i32(u == O)
	if u == O {
		goto ay
	}
	aF = O
az:
	*(*int32)(unsafe.Add(a, uint32(N))) = aF
	if bd == 0 {
		goto av
	}
	goto f
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + h
	ay = c + 4
	bc = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bc + h
	goto f
ar:
	aB = aA
	goto as
at:
	aC = aB
	goto au
aw:
	aE = aD
	goto ax
ay:
	aF = aE
	goto az
K:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = be + g
	aH = c + 4
	bf = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bf + g
	goto e
M:
	aK = aJ
	goto N
O:
	aL = aK
	goto P
R:
	aN = aM
	goto S
T:
	aO = aN
	goto U
V:
	aQ = aP
	goto W
X:
	aR = aQ
	goto Y
aa:
	aT = aS
	goto ab
ac:
	aU = aT
	goto ad
}
func Fn5769(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var r, ay, s, A, t, B, az, i, aA, j, aB, aC, C, aD, aE, aF int32
	var aG, D, aH, E, aI, F, k, b, G, l, e, n, aJ, aK, aL, H int32
	var I, J, K, aM, u, L, N, O, aN, P, aO, Q, aP, f, R, o int32
	var aQ, S, v, T, U, V, W, X, Y, aR, Z, aS, aa, aT, g, ab int32
	var p, aU, ac, ad, d, ae, af, ag, ah, aV, aW, ai, aX, aj, w, ak int32
	var al, am, an, aY, ao, aZ, ap, a0, x, a1, aq, ar, a2, as, a3, at int32
	var a4, h, a5, au, av, a6 int32
	var y, aw, a7, z, ax, q int64
	r = 0
	ay = m.G0
	s = ay - 16
	m.G0 = s
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	if A == r {
		goto e
	}
	i = A
f:
	if i != 0 {
		goto g
	}
h:
	j = i
b:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aB == 1 {
		goto i
	}
j:
	if j == 0 {
		goto k
	}
	D = j + 328
l:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aH
m:
	F = E
n:
	k = l0 & -65536
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int64)(unsafe.Add(a, uint32(b+8)))
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = base.I32_wrap_i64(int64(uint64(y*base.I64_extend_i32_u(l0-G)) >> 48))
	e = int32(1) << (uint(l) % 32)
	n = int32(uint32(l) >> 5)
	aJ = *(*int32)(unsafe.Add(a, uint32(b+n<<2+60)))
	if e&aJ == 0 {
		goto o
	}
p:
	m.G0 = s + 16
	m.StepsLeft = c
	return
q:
	aI = *(*int32)(unsafe.Add(a, uint32(i+328)))
	F = aI
	goto n
e:
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	if t == 0 {
		j = r
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if B == 0 {
		j = r
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(B+12)))
	i = az
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, _consts[23]))
	if aA == 0 {
		goto q
	}
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	C = aC + 616
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != 0 {
		D = C
		goto l
	}
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, _consts[21]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	E = aG
	goto m
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aK&32 != 0 {
		goto r
	}
	V = b + 2108
	W = int32(uint32(l) >> 2)
	X = V + W&16376
	Y = int32(int64(e) ^ int64(int32(-1)))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y & aR
	Z = V + (W|4)&16380
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS & Y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa&256 == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aT
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = g & -33
	if g != ab {
		goto u
	}
v:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int64)(unsafe.Add(a, uint32(ad+8)))
	h = ad
	q = a7
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = base.I32_wrap_i64(int64(uint64(q*base.I64_extend_i32_u(l0-a5)) >> 48))
	av = h + int32(uint32(au)>>3)&8188 + 60
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = int32(int64(a6) | int64(int32(1)<<(uint(au)%32)))
	goto p
c:
	ah = d + 316
	aV = *(*int32)(unsafe.Add(a, uint32(ah+af<<2)))
	if aV&ae != 0 {
		goto w
	}
x:
	aj = base.I32_wrap_i64(int64(uint64(z*base.I64_extend_i32_u(l0-ag)) >> 48))
	w = int32(1) << (uint(aj) % 32)
	ak = int32(uint32(aj) >> 5)
	al = ah + ak<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if w&am == 0 {
		goto y
	}
z:
	an = d + 572
	aY = *(*int32)(unsafe.Add(a, uint32(an+ak<<2)))
	if w&aY != 0 {
		goto A
	}
	ao = d + 28
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = 4
	a0 = aZ | ap
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a0)
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int64)(unsafe.Add(a, uint32(x+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x+ap)))
	aq = base.I32_wrap_i64(int64(uint64(ax*base.I64_extend_i32_u(l0-a1)) >> 48))
	ar = an + int32(uint32(aq)>>3)&8188
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(int64(a2) | int64(as<<(uint(aq)%32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	at = a3 + 792
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + as
	h = x
	q = ax
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa & -289
	h = b
	q = y
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q & -289
	d = b
	ae = e
	af = n
	ag = G
	z = y
	goto c
r:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(F+1400))))
	if aL != 0 {
		goto d
	}
	H = b + n<<2 + 1084
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I&e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I & int32(int64(e)^int64(int32(-1)))
d:
	J = 2
	K = b + n<<(uint(J)%32) + 572
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	u = int32(int64(e) ^ int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM & u
	L = b + 2108
	N = int32(uint32(l) >> (uint(J) % 32))
	O = L + N&16376
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aN & u
	P = L + (N|4)&16380
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aO & u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q&256 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aP
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = f & -33
	if f != R {
		goto D
	}
E:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int64)(unsafe.Add(a, uint32(v+8)))
	T = *(*int32)(unsafe.Add(a, uint32(v+4)))
	U = base.I32_wrap_i64(int64(uint64(aw*base.I64_extend_i32_u(l0-T)) >> 48))
	d = v
	ae = int32(1) << (uint(U) % 32)
	af = int32(uint32(U) >> 5)
	ag = T
	z = aw
	goto c
D:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = base.B2i32(o == f)
	if o == f {
		goto F
	}
	S = o
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	if aQ == 0 {
		f = o
		goto C
	}
	goto E
F:
	S = R
	goto G
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = base.B2i32(p == g)
	if p == g {
		goto H
	}
	ac = p
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	if aU == 0 {
		g = p
		goto t
	}
	goto v
H:
	ac = ab
	goto I
w:
	aW = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ai = aW + 804
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX - 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(w) | int64(am))
	goto z
A:
	h = d
	q = z
	goto a
}
func Fn5783(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, d, e, c, f, j, g, h, k, l int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+152))))
	if i == 1 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	c = e
	f = d
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != j {
		goto e
	}
	h = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0+600))) = h
	k = *(*int32)(unsafe.Add(a, uint32(e+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
a:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+152))) = uint8(l)
	goto c
e:
	g = f - 1
	if g != 0 {
		c = c + 4
		f = g
		goto d
	}
	goto a
	goto a
}
func Fn5784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, k, h, d, i, l, n, o, p, q, j, r, e int32
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	g = f + 584
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == c {
		e = c
		goto a
	}
	h = 0
	d = h
	i = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+580)))
	o = *(*int32)(unsafe.Add(a, uint32(n+d)))
	p = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	q = *(*int32)(unsafe.Add(a, uint32(p+36)))
	if o == q {
		goto b
	}
	j = i + 1
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(j) < uint32(r) {
		d = d + 12
		i = j
		goto c
	}
	e = c
a:
	m.StepsLeft = b
	return e
d:
	e = 1
	goto a
b:
	goto d
}
func Fn5799(m *base.Module) int32 {
	a := m.M
	var c, d, f, g, h, i, j, e, k, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	if f == c {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(d+584)))
	if h != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[80]))
	if i != 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if j&1 != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if e == 0 {
		b = 1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+332)))
	b = base.B2i32(k == 0)
a:
	return b
c:
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if g != 1 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn5823(m *base.Module) int32 {
	a := m.M
	var d, n, e, g, f, h, o, b, p, c, q, r, i, s, t, u int32
	var v, j, w, k, x, l, y int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if q == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w
j:
	l = k
k:
	y = *(*int32)(unsafe.Add(a, uint32(l+712)))
	m.G0 = e + 16
	return y
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = x
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	i = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		j = i
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	k = v
	goto j
}
func Fn5827(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+304)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+216)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+400)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+312)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+396)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+308)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	return b + (c + (d + (e + f))) - (g + (h + (i + (j + (k + (l + (n + (o + (p + q)))))))))
}
func Fn5828(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+396)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+308)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+460)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+372)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+284)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+304)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+216)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	return b + (c + (d + (e + (f + (g + (h + (i + (j + k))) - (l + (n + (o + (p + q)))))))))
}
func Fn5831(m *base.Module) int32 {
	a := m.M
	var d, q, e, g, f, h, r, b, s, c, t, u, i, v, w, x int32
	var y, j, z, k, A, l, n, o, p, B int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if t == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = z
j:
	l = k
k:
	n = 16
	o = l + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	B = p & 65527
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(B)
	m.G0 = e + n
	return p << 28 >> 31 & 6
l:
	A = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = A
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = r
	goto c
d:
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	if s == 0 {
		goto l
	}
	goto e
f:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	i = u + 616
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		j = i
		goto i
	}
	goto g
h:
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(w+32)))
	y = *(*int32)(unsafe.Add(a, uint32(x+328)))
	k = y
	goto j
}
func Fn5874(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, C, D, E, F, g, G, H, I, J, K, L, N, O int32
	var r, h, P, Q, R, S, T, d, U, V, W, X, Y, Z, f, i int32
	var j, k, s, t, aa, ab, ac, ad, ae, af, ag, l, ah, ai, n, c int32
	var o, aj, u, ak, al, p, am, an, q, ao, ap, v, aq, ar, w, x int32
	var as, at, au, av, aw, ax, e, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var y, aH, aI, aJ, aK, aL int32
	_ = ap
	z = m.G1
	if z == 2 {
		goto c
	}
	g = l0
d:
	G = m.G1
	H = m.G1
	if H == 2 {
		goto e
	}
	r = 0
f:
	if base.B2i32(G == 0)|base.B2i32(r == 0) != 0 {
		goto g
	}
h:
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
	g = F
	goto d
i:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + y
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = g
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + y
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
	r = O
	goto f
g:
	h = 0
	P = m.G1
	if P == 2 {
		goto j
	}
	f = g
	i = 25299641
	j = 7091
	k = 25222320
	s = h
	t = h
k:
	aa = m.G1
	if aa == 2 {
		goto l
	}
	l = h
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	c = s
	o = t
o:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(l == u) != 0 {
		goto p
	}
	p = f
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	q = p
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
a:
	aB = m.G1
	if aB == 1 {
		goto i
	}
	goto h
j:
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
	i = Z
	j = V
	k = W
	s = X
	t = Y
	goto k
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 24
	goto a
l:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	l = ag
	goto m
n:
	ai = m.G0
	n = ai - 272
	m.G0 = n
	c = n
	o = n + 16
	goto o
p:
	m.StepsLeft = b - 1
	ak = Fn5851(m, o, 256, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		w = f
		x = 0
		goto b
	}
	p = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	an = *(*int32)(unsafe.Add(a, _consts[72]))
	q = an
	goto s
t:
	m.StepsLeft = b - 1
	ap = Fn12706(m, q, 25391271, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	aq = m.G1
	if aq == v {
		w = q
		x = v
		goto b
	}
	goto u
v:
	m.G0 = c + 272
	goto a
}
func Fn5882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, T, U, h, V, W, X, Y, Z, aa, ab, ac int32
	var r, c, ad, ae, af, ag, ah, s, ai, aj, t, u, ak, al, am, an int32
	var ao, ap, aq, v, ar, as, i, w, j, x, at, d, au, k, av, aw int32
	var y, l, z, A, ax, n, B, e, ay, o, az, C, aA, D, p, E int32
	var aB, f, aC, q, aD, aE, F, g, aF, G, aG, aH, H, I, aI, aJ int32
	var aK, aL, aM, aN, aO, J, aP, aQ, aR, K, aS, L, aT, aU, aV, aW int32
	var aX, aY, N, aZ, a0, a1, a2, a3 int32
	O = m.G1
	if O == 2 {
		goto d
	}
	h = l0
e:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto f
	}
	r = 0
g:
	if base.B2i32(V == 0)|base.B2i32(r == 0) != 0 {
		goto h
	}
	L = h
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
k:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + N
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = h
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + N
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
	r = ac
	goto g
h:
	c = 0
	ad = m.G1
	if ad == 2 {
		goto l
	}
	t = c
	u = c
m:
	ak = m.G1
	if ak == 2 {
		goto n
	}
	v = c
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	n = t
	B = c
	e = u
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	g = n
s:
	aF = m.G1
	G = 0
	if base.B2i32(aF == G)|base.B2i32(v == G) != 0 {
		goto t
	}
u:
	aH = m.G1
	if aH != 0 {
		goto v
	}
	H = 0
w:
	I = H
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aS = m.G1
	if aS == 1 {
		goto k
	}
	L = K
	goto i
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ai
	u = aj
	goto m
z:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	K = 0
	goto a
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto o
p:
	as = m.G0
	i = as - 16
	m.G0 = i
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if w == 0 {
		goto A
	}
	d = w
B:
	if d != 0 {
		goto C
	}
D:
	k = d
b:
	m.StepsLeft = b - 1
	av = Fn5645(m, k)
	a = m.M
	b = m.StepsLeft
	y = av
E:
	l = 16
	z = y + l
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ax = A | l
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ax)
	n = 6
	B = A & l
	e = i
	goto q
F:
	aw = *(*int32)(unsafe.Add(a, uint32(d+328)))
	y = aw
	goto E
A:
	m.StepsLeft = b - 1
	j = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	if j == 0 {
		k = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if x == 0 {
		k = c
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(x+12)))
	d = at
	goto B
C:
	au = *(*int32)(unsafe.Add(a, _consts[23]))
	if au == 0 {
		goto F
	}
	goto D
r:
	if B != 0 {
		I = n
		goto x
	}
	o = 0
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	C = az + 608
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
	D = *(*int32)(unsafe.Add(a, _consts[22]))
	if D == o {
		goto G
	}
	f = D
H:
	if f != 0 {
		goto I
	}
J:
	q = f
c:
	m.StepsLeft = b - 1
	aD = Fn5645(m, q)
	a = m.M
	b = m.StepsLeft
	F = aD
K:
	g = F
	goto s
L:
	aE = *(*int32)(unsafe.Add(a, uint32(f+328)))
	F = aE
	goto K
G:
	m.StepsLeft = b - 1
	p = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		q = o
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if E == 0 {
		q = o
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E+12)))
	f = aB
	goto H
I:
	aC = *(*int32)(unsafe.Add(a, _consts[23]))
	if aC == 0 {
		goto L
	}
	goto J
t:
	m.StepsLeft = b - 1
	Fn5711(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto z
	}
	goto u
v:
	H = g
	goto w
y:
	m.G0 = e + 16
	K = I
	goto a
j:
	m.StepsLeft = b
	return L
}
func Fn5896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, e, g, f, h, o, b, p, c, q, r, i, s, t, u int32
	var v, j, w, k, x, l, y int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if q == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w
j:
	l = k
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l+17))))
	m.G0 = e + 16
	return y << 25 >> 31 & 6
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = x
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	i = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		j = i
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	k = v
	goto j
}
func Fn5909(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, e, g, f, h, p, b, q, c, r, s, i, t, u, v int32
	var w, j, x, k, y, l, z, n int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if r == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	k = x
j:
	l = k
k:
	z = *(*int32)(unsafe.Add(a, uint32(l+560)))
	m.G0 = e + 16
	if z != 0 {
		goto l
	}
	n = 0
m:
	return n
n:
	y = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = y
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = p
	goto c
d:
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	if q == 0 {
		goto n
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	i = s + 616
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t != 0 {
		j = i
		goto i
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, uint32(u+32)))
	w = *(*int32)(unsafe.Add(a, uint32(v+328)))
	k = w
	goto j
l:
	n = 6
	goto m
}
func Fn5910(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, e, h, f, i, o, b, p, c, q, r, j, s, t, u int32
	var v, k, w, l, x, g int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if h == d {
		goto b
	}
	b = h
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if q == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	k = c + 328
i:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	l = w
j:
	g = l
k:
	*(*int32)(unsafe.Add(a, uint32(g+572))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+560))) = 1
	m.G0 = e + 16
	return 2
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+328)))
	g = x
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if i == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	j = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s != 0 {
		k = j
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	l = v
	goto j
}
func Fn5912(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, e, h, f, i, p, b, q, c, r, s, j, t, u, v int32
	var w, k, x, l, y, g, n int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if h == d {
		goto b
	}
	b = h
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if r == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	k = c + 328
i:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = x
j:
	g = l
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g+572))) = n
	*(*int32)(unsafe.Add(a, uint32(g+560))) = n
	m.G0 = e + 16
	return 2
l:
	y = *(*int32)(unsafe.Add(a, uint32(b+328)))
	g = y
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if i == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b = p
	goto c
d:
	q = *(*int32)(unsafe.Add(a, _consts[23]))
	if q == 0 {
		goto l
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	j = s + 616
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != 0 {
		k = j
		goto i
	}
	goto g
h:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = *(*int32)(unsafe.Add(a, uint32(u+32)))
	w = *(*int32)(unsafe.Add(a, uint32(v+328)))
	l = w
	goto j
}
func Fn5927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, i, c, d, j, e, k, f, l int32
	var n int64
	b = l0 + 28
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = g | 16
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	n = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = base.I32_wrap_i64(int64(uint64(n*base.I64_extend_i32_u(l1-i)) >> 48))
	d = l0 + int32(uint32(c)>>3)&8188 + 1340
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(j) | int64(e<<(uint(c)%32)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = k + 512
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + e
	return
}
func Fn5950(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, d, h, e, i, f, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	k = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = base.I32_wrap_i64(int64(uint64(k*base.I64_extend_i32_u(l0-g)) >> 48))
	d = b + int32(uint32(c)>>3)&8188 + 572
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(h) | int64(e<<(uint(c)%32)))
	i = *(*int32)(unsafe.Add(a, uint32(b+36)))
	f = i + 804
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j + e
	return
}
func Fn5968(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, y int32
	var e, z, A, B, C, D, E, F, c, G, H, I, J, K, L, N int32
	var f, O, P, g, Q, R, S, T, U, V, W, h, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
c:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(r == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto c
h:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + i
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + i
	m.StepsLeft = b
	return
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto e
f:
	z = m.G1
	if z == 2 {
		goto i
	}
	c = d
j:
	G = m.G1
	if G == 2 {
		goto k
	}
	f = 0
l:
	O = m.G1
	if O|c == 0 {
		goto a
	}
	P = m.G1
	g = 0
	if base.B2i32(P == g)|base.B2i32(f == g) != 0 {
		goto m
	}
n:
	R = m.G1
	if R == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = m.G1
	if ac == 1 {
		goto h
	}
	goto g
i:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto j
p:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(U))) = W + h
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + h
	goto a
k:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto l
m:
	m.StepsLeft = b - 1
	Fn6380(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto p
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5766(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var k, e, l, c, d, f, g, h, n, i, o, p, j, q int32
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k&128 | 29
	e = l0 + 552
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	c = l
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
		d = *(*int32)(unsafe.Add(a, uint32(e)))
		if d == c {
			f = l1
		} else {
			f = d
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = f
		if d != c {
			c = d
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	h = g + 22
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	i = 1
	o = n + i
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g+32)))
	j = p + 24
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + i
	m.StepsLeft = b
	return
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&31 != 30 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if g == l1 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if h&128 == 0 {
		c = b
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
a:
	return 0
}
func Fn5984(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn6009(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6011(m, c, 2934)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6023(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, Y, Z, A, aa, ab, ac, ad, ae, af, ag, ah int32
	var C, e, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, g, D, E int32
	var F, n, as, at, au, av, aw, ax, ay, h, az, G, H, o, i, d int32
	var aA, aB, p, aC, I, J, aD, aE, c, aF, aG, q, aH, aI, K, aJ int32
	var j, aK, L, aL, k, r, s, aM, t, aN, aO, aP, B, aQ, aR, aS int32
	var N, aT, aU, O, P, Q, R, aV, u, v, w, x, y, z, aW, aX int32
	var aY, aZ, a0, a1, l, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, S int32
	var bc, bd, be, bf, bg int32
	T = m.G1
	if T == 2 {
		goto c
	}
	A = l0
d:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto e
	}
	C = 0
f:
	if base.B2i32(aa == 0)|base.B2i32(C == 0) != 0 {
		goto g
	}
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = Z
	goto d
j:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + S
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + S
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
	C = ah
	goto f
g:
	e = 0
	ai = m.G1
	if ai == 2 {
		goto k
	}
	g = A
	D = e
	E = e
	F = e
	n = e
l:
	as = m.G1
	if as == 2 {
		goto m
	}
	h = e
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	o = D
	i = E
	d = F
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	p = g
r:
	aC = m.G1
	I = 0
	if base.B2i32(aC == I)|base.B2i32(h == I) != 0 {
		goto s
	}
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	c = p
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	q = o
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	j = q
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	k = i
	r = d
	s = n
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	t = j
D:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	aP = m.G1
	if aP == 0 {
		goto b
	}
	B = t
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	N = B
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	O = N
K:
	P = c
	Q = O
	R = r
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
b:
	a5 = m.G1
	if a5 == 1 {
		goto j
	}
	goto h
k:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = an
	D = ar
	E = ao
	F = ap
	n = aq
	goto l
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	goto b
m:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	h = ay
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(uint32(G) >> 25)
	o = G
	i = base.B2i32(H == 127)
	d = H
	goto p
q:
	if i != 0 {
		c = g
		goto v
	}
	if d != 0 {
		P = g
		Q = o
		R = d
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	p = aB
	goto r
s:
	J = 0
	m.StepsLeft = b - 1
	Fn5099(m, p, 25172258, J)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = p
		v = o
		w = i
		x = d
		y = n
		z = J
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = *(*int32)(unsafe.Add(a, _consts[82]))
	q = aG
	goto x
y:
	m.StepsLeft = b - 1
	aI = Fn10726(m, c, q)
	a = m.M
	b = m.StepsLeft
	K = 1
	aJ = m.G1
	if aJ == K {
		u = c
		v = q
		w = i
		x = d
		y = n
		z = K
		goto a
	}
	j = aI
	goto z
A:
	L = j >> 1
	aL = *(*int32)(unsafe.Add(a, _consts[82]))
	k = aL
	r = L
	s = base.B2i32(uint32(L) < 128)
	goto B
C:
	if s != 0 {
		B = j
		goto G
	}
	t = j | 1 - 2
	goto D
E:
	m.StepsLeft = b - 1
	Fn10747(m, c, k, t)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		u = c
		v = t
		w = k
		x = r
		y = s
		z = 2
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	aR = Fn10728(m, c, k)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		u = c
		v = B
		w = k
		x = r
		y = s
		z = 3
		goto a
	}
	N = aR
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aU
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q&33554431 | R<<25 - 33554432
	goto b
i:
	m.StepsLeft = b
	return 0
}
func Fn6036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6037(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6104(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, k, l, n, o, c, p, q, r, s, t, u, v int32
	var w, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	d = 0
	h = m.G1
	if h == 2 {
		goto a
	}
	c = d
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	e = d
d:
	if base.B2i32(p == 0)|base.B2i32(e == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	e = w
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn6105(m)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn6187(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn6101(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn6188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6231(m)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6192(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6105(m)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l1
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn6270(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
g:
	x = m.G1
	if x == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
i:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 0
	m.StepsLeft = b - 1
	Fn10074(m, c, 3112, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto i
	}
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn5766(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5766(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
	goto a
}
func Fn6317(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5732(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn6327(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, e, E, F, G, H, I, J, K, L int32
	var q, r, N, O, P, Q, R, h, S, T, U, d, f, i, V, W int32
	var X, Y, Z, aa, ab, g, ac, s, ad, ae, c, af, t, ag, ah, u int32
	var ai, j, aj, ak, al, am, k, l, n, an, ao, ap, aq, ar, as, o int32
	var at, au, av, p, aw, v, ax, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	_ = ak
	x = m.G1
	if x == 2 {
		goto c
	}
	e = l0
d:
	E = m.G1
	F = m.G1
	if F == 2 {
		goto e
	}
	q = 0
f:
	if base.B2i32(E == 0)|base.B2i32(q == 0) != 0 {
		goto g
	}
	v = e
h:
	ax = m.G1
	if ax == 0 {
		goto i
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
	e = D
	goto d
j:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = e
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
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
	r = 0
	N = m.G1
	if N == 2 {
		goto k
	}
	d = e
	f = 3
	i = r
l:
	V = m.G1
	if V == 2 {
		goto m
	}
	g = r
n:
	ac = m.G1
	s = 0
	if base.B2i32(ac == s)|base.B2i32(g == s) != 0 {
		goto o
	}
	c = i
p:
	af = m.G1
	if af == 0 {
		goto q
	}
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	j = d
t:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(g == 2) != 0 {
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
a:
	aw = m.G1
	if aw == 1 {
		goto j
	}
	v = p
	goto h
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = S
	f = U
	i = T
	goto l
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = n
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	p = 0
	goto a
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = ab
	goto n
o:
	m.StepsLeft = b - 1
	ad = Fn80(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		k = d
		l = i
		n = 0
		goto b
	}
	c = ad
	goto p
q:
	t = 0
	if base.B2i32(c < f)&base.B2i32(t <= c) != t {
		goto r
	}
	p = c
	goto a
s:
	m.StepsLeft = b - 1
	ah = Fn6328(m, d, f)
	a = m.M
	b = m.StepsLeft
	u = 1
	ai = m.G1
	if ai == u {
		k = d
		l = c
		n = u
		goto b
	}
	j = ah
	goto t
u:
	m.StepsLeft = b - 1
	ak = Fn12522(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		k = j
		l = c
		n = 2
		goto b
	}
	goto v
w:
	p = j
	goto a
i:
	m.StepsLeft = b
	return v
}
func Fn6355(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6354(m, c, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6373(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn6367(m, c, -1)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6383(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var Z, aa, ab, p, c, ac, ad, g, q, ae, r, e, s, t, af, h int32
	var u, v, w, x, y, z, A, B, ag, i, C, D, ah, ai, aj, j int32
	var d, ak, al, k, E, am, F, f, G, H, an, l, I, J, K, L int32
	var N, O, P, Q, ao, n, R, S, ap, aq, ar, o, as, T, U, V int32
	var W, X, Y int32
	var at, au int64
	Z = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Z + (aa + ab) + 160
	c = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if c != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(c+52)))
		if ac != 0 {
			ad = *(*int32)(unsafe.Add(a, uint32(c+20)))
			g = ad + 108
		} else {
			g = 108
		}
		q = *(*int32)(unsafe.Add(a, uint32(c+60)))
		if 0 < q {
			ae = *(*int32)(unsafe.Add(a, uint32(c+48)))
			r = g
			e = ae
			s = q
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				t = 72
				af = *(*int32)(unsafe.Add(a, uint32(e)))
				h = *(*int32)(unsafe.Add(a, uint32(af)))
				u = *(*int32)(unsafe.Add(a, uint32(h+48)))
				if uint32(u) <= 8 {
					v = t
				} else {
					v = u + t
				}
				w = *(*int32)(unsafe.Add(a, uint32(h+36)))
				if 8 < w {
					x = w
				} else {
					x = 0
				}
				y = *(*int32)(unsafe.Add(a, uint32(h+40)))
				if 8 < y {
					z = y
				} else {
					z = 0
				}
				A = v + r + x + z
				B = *(*int32)(unsafe.Add(a, uint32(e+4)))
				if B != 0 {
					ag = *(*int32)(unsafe.Add(a, uint32(e+16)))
					i = ag + (A - B)
				} else {
					i = A
				}
				C = s - 1
				if C != 0 {
					r = i
					e = e + 24
					s = C
					continue
				}
				break
				break
			}
			D = i
		} else {
			D = g
		}
		ah = *(*int32)(unsafe.Add(a, uint32(c+44)))
		ai = *(*int32)(unsafe.Add(a, uint32(c+32)))
		aj = *(*int32)(unsafe.Add(a, uint32(c+56)))
		j = D + ah - ai + aj*24 + p
	} else {
		j = p
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if d != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(d+52)))
		if ak != 0 {
			al = *(*int32)(unsafe.Add(a, uint32(d+20)))
			k = al + 108
		} else {
			k = 108
		}
		E = *(*int32)(unsafe.Add(a, uint32(d+60)))
		if 0 < E {
			am = *(*int32)(unsafe.Add(a, uint32(d+48)))
			F = k
			f = am
			G = E
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				H = 72
				an = *(*int32)(unsafe.Add(a, uint32(f)))
				l = *(*int32)(unsafe.Add(a, uint32(an)))
				I = *(*int32)(unsafe.Add(a, uint32(l+48)))
				if uint32(I) <= 8 {
					J = H
				} else {
					J = I + H
				}
				K = *(*int32)(unsafe.Add(a, uint32(l+36)))
				if 8 < K {
					L = K
				} else {
					L = 0
				}
				N = *(*int32)(unsafe.Add(a, uint32(l+40)))
				if 8 < N {
					O = N
				} else {
					O = 0
				}
				P = J + F + L + O
				Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
				if Q != 0 {
					ao = *(*int32)(unsafe.Add(a, uint32(f+16)))
					n = ao + (P - Q)
				} else {
					n = P
				}
				R = G - 1
				if R != 0 {
					F = n
					f = f + 24
					G = R
					continue
				}
				break
				break
			}
			S = n
		} else {
			S = k
		}
		ap = *(*int32)(unsafe.Add(a, uint32(d+44)))
		aq = *(*int32)(unsafe.Add(a, uint32(d+32)))
		ar = *(*int32)(unsafe.Add(a, uint32(d+56)))
		o = S + ap - aq + ar*24 + j
	} else {
		o = j
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0+152)))
	as = *(*int32)(unsafe.Add(a, _consts[21]))
	au = *(*int64)(unsafe.Add(a, uint32(as+192)))
	if at == au {
		T = l0 + 132
		U = T
		V = o - 20
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			W = V + 20
			X = *(*int32)(unsafe.Add(a, uint32(U)))
			if X != T {
				U = X
				V = W
				continue
			}
			break
			break
		}
		Y = W
	} else {
		Y = o
	}
	m.StepsLeft = b
	return Y
}
func Fn6471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, G, H, i, I, J, K, L, N, O, P, Q int32
	var r, e, R, S, T, U, V, f, W, X, Y, Z, j, s, t, u int32
	var aa, ab, ac, ad, ae, af, ag, v, ah, ai, k, d, aj, c, ak, al int32
	var am, an, ao, ap, w, aq, ar, l, as, x, at, n, au, g, o, p int32
	var q, av, y, z, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, A, aN, aO, aP, aQ, aR int32
	B = m.G1
	if B == 2 {
		goto c
	}
	i = l0
d:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto e
	}
	r = 0
f:
	if base.B2i32(I == 0)|base.B2i32(r == 0) != 0 {
		goto g
	}
h:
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
	i = H
	goto d
i:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + A
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = i
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + A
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
	r = Q
	goto f
g:
	e = 0
	R = m.G1
	if R == 2 {
		goto j
	}
	j = i
	s = e
	t = e
	u = e
k:
	aa = m.G1
	if aa == 2 {
		goto l
	}
	v = e
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	o = s
	p = t
	q = u
o:
	av = m.G1
	y = 0
	if base.B2i32(av == y)|base.B2i32(v == y) != 0 {
		goto p
	}
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
b:
	aH = m.G1
	if aH == 1 {
		goto i
	}
	goto h
j:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = W
	s = X
	t = Z
	u = Y
	goto k
s:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = z
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	goto b
l:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	v = ag
	goto m
n:
	ai = m.G0
	k = ai - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = aj
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto u
	}
v:
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an&2147418113 == 1717960705 {
		goto w
	}
	w = c + 28
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(w) < uint32(aq+ar<<2) {
		c = w
		goto t
	}
	g = 0
a:
	o = g
	p = d
	q = k
	goto o
x:
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if as&2 != 0 {
		g = l
		goto a
	}
	x = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(x-4)))
	n = at & -4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if au&2 == 0 {
		x = n
		goto y
	}
	g = n
	goto a
u:
	al = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if al != 0 {
		goto x
	}
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	g = ap
	goto a
p:
	z = 0
	m.StepsLeft = b - 1
	Fn10956(m, p, o, z, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto s
	}
	goto q
r:
	m.G0 = q + 16
	goto b
}
func Fn6526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, h, N, O, P, Q, R, S, T, U int32
	var o, d, V, W, X, Y, Z, i, aa, ab, ac, p, q, r, ad, ae int32
	var af, ag, ah, ai, aj, s, ak, al, t, am, e, j, c, an, u, v int32
	var ao, ap, aq, w, x, ar, as, y, k, z, f, l, at, A, au, av int32
	var B, aw, g, ax, ay, az, aA, aB, aC, aD, aE, n, aF, aG, aH, C int32
	var aI, D, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT int32
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
d:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(N == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
	D = h
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	h = L
	goto d
j:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + E
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + E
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
	d = 0
	V = m.G1
	if V == 2 {
		goto k
	}
	p = d
	q = d
	r = d
l:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	s = d
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	e = p
	j = q
	c = r
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	f = e
	l = j
r:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(s == A) != 0 {
		goto s
	}
	B = l
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
v:
	g = f
a:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		goto j
	}
	D = C
	goto h
k:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = aa
	q = ac
	r = ab
	goto l
x:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	C = 0
	goto b
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = aj
	goto n
o:
	al = m.G0
	t = al - 16
	m.G0 = t
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	e = 28514988
	j = am
	c = t
	goto p
q:
	if j != 0 {
		g = e
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(v+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	if ao == aq {
		g = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if w != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x+28)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	y = as
z:
	k = y + 300
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		g = k
		goto a
	}
	f = k
	l = z
	goto r
y:
	y = w
	goto z
s:
	m.StepsLeft = b - 1
	au = Fn6425(m)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto x
	}
	B = au
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	m.G0 = c + 16
	C = ay
	goto b
i:
	m.StepsLeft = b
	return D
}
func Fn6528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, h, N, O, P, Q, R, S, T, U int32
	var o, d, V, W, X, Y, Z, i, aa, ab, ac, p, q, r, ad, ae int32
	var af, ag, ah, ai, aj, s, ak, al, t, am, e, j, c, an, u, v int32
	var ao, ap, aq, w, x, ar, as, y, k, z, f, l, at, A, au, av int32
	var B, aw, g, ax, ay, az, aA, aB, aC, aD, aE, n, aF, aG, aH, C int32
	var aI, D, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT int32
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
d:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(N == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
	D = h
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	h = L
	goto d
j:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + E
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + E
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
	d = 0
	V = m.G1
	if V == 2 {
		goto k
	}
	p = d
	q = d
	r = d
l:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	s = d
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	e = p
	j = q
	c = r
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	f = e
	l = j
r:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(s == A) != 0 {
		goto s
	}
	B = l
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
v:
	g = f
a:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		goto j
	}
	D = C
	goto h
k:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = aa
	q = ac
	r = ab
	goto l
x:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	C = 0
	goto b
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = aj
	goto n
o:
	al = m.G0
	t = al - 16
	m.G0 = t
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	e = 28514992
	j = am
	c = t
	goto p
q:
	if j != 0 {
		g = e
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(v+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	if ao == aq {
		g = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if w != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x+28)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	y = as
z:
	k = y + 304
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		g = k
		goto a
	}
	f = k
	l = z
	goto r
y:
	y = w
	goto z
s:
	m.StepsLeft = b - 1
	au = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto x
	}
	B = au
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	m.G0 = c + 16
	C = ay
	goto b
i:
	m.StepsLeft = b
	return D
}
func Fn6530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, K, L, h, N, O, P, Q, R, S, T, U int32
	var o, d, V, W, X, Y, Z, i, aa, ab, ac, p, q, r, ad, ae int32
	var af, ag, ah, ai, aj, s, ak, al, t, am, e, j, c, an, u, v int32
	var ao, ap, aq, w, x, ar, as, y, k, z, f, l, at, A, au, av int32
	var B, aw, g, ax, ay, az, aA, aB, aC, aD, aE, n, aF, aG, aH, C int32
	var aI, D, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT int32
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
d:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto e
	}
	o = 0
f:
	if base.B2i32(N == 0)|base.B2i32(o == 0) != 0 {
		goto g
	}
	D = h
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	h = L
	goto d
j:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + E
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + E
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
	d = 0
	V = m.G1
	if V == 2 {
		goto k
	}
	p = d
	q = d
	r = d
l:
	ad = m.G1
	if ad == 2 {
		goto m
	}
	s = d
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	e = p
	j = q
	c = r
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	f = e
	l = j
r:
	at = m.G1
	A = 0
	if base.B2i32(at == A)|base.B2i32(s == A) != 0 {
		goto s
	}
	B = l
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
v:
	g = f
a:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		goto j
	}
	D = C
	goto h
k:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = aa
	q = ac
	r = ab
	goto l
x:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	C = 0
	goto b
m:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	s = aj
	goto n
o:
	al = m.G0
	t = al - 16
	m.G0 = t
	am = *(*int32)(unsafe.Add(a, _consts[22]))
	e = 28514996
	j = am
	c = t
	goto p
q:
	if j != 0 {
		g = e
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(v+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	if ao == aq {
		g = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if w != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x+28)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	y = as
z:
	k = y + 308
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z != 0 {
		g = k
		goto a
	}
	f = k
	l = z
	goto r
y:
	y = w
	goto z
s:
	m.StepsLeft = b - 1
	au = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto x
	}
	B = au
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto v
w:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	m.G0 = c + 16
	C = ay
	goto b
i:
	m.StepsLeft = b
	return D
}
func Fn6561(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, D, E, e, F, G, H, I int32
	var J int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + e
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b
	return z
}
func Fn6622(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, e, P, v, Q, R, w, S, T, U int32
	var V, W, x, X, Y, c, j, Z, aa, ab, ac, ad, ae, af, f, ag int32
	var y, ah, ai, g, aj, ak, z, al, k, am, an, l, n, o, ao, ap int32
	var aq, ar, as, at, A, au, av, aw, B, ax, ay, C, az, aA, aB, aC int32
	var aD, D, aE, aF, d, p, aG, aH, aI, aJ, aK, aL, aM, h, aN, E int32
	var aO, aP, i, aQ, aR, F, aS, q, aT, aU, r, s, t, aV, aW, aX int32
	var aY, aZ, a0, G, a1, a2, a3, a4, u, a5, a6, a7, a8, a9 int32
	H = m.G1
	if H == 2 {
		goto f
	}
	e = 0
g:
	P = m.G1
	v = 0
	if base.B2i32(P == v)|base.B2i32(e == v) != 0 {
		goto h
	}
i:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
k:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 2) != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = u
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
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
	e = O
	goto g
h:
	m.StepsLeft = b - 1
	Fn12444(m, 25227039, 27762496)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		u = 0
		goto a
	}
	goto i
j:
	w = 0
	S = m.G1
	if S == 2 {
		goto n
	}
	c = 25300134
	j = w
o:
	Z = m.G1
	if Z == 2 {
		goto p
	}
	f = w
q:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(f == y) != 0 {
		goto r
	}
	g = j
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	k = c
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
e:
	B = 1
	ax = m.G1
	if ax == B {
		u = B
		goto a
	}
	goto k
n:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = X
	j = Y
	goto o
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = o
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	goto e
p:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = af
	goto q
r:
	m.StepsLeft = b - 1
	ah = Fn4363(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		l = c
		n = j
		o = 0
		goto b
	}
	g = ah
	goto s
t:
	m.StepsLeft = b - 1
	ak = Fn9570(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	al = m.G1
	if al == z {
		l = c
		n = g
		o = z
		goto b
	}
	k = ak
	goto u
v:
	m.StepsLeft = b - 1
	Fn7278(m, g, k)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		l = k
		n = g
		o = 2
		goto b
	}
	goto e
l:
	C = 0
	az = m.G1
	if az == 2 {
		goto w
	}
	d = 25225041
	p = C
x:
	aG = m.G1
	if aG == 2 {
		goto y
	}
	h = C
z:
	aN = m.G1
	E = 0
	if base.B2i32(aN == E)|base.B2i32(h == E) != 0 {
		goto A
	}
	i = p
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	q = d
D:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
c:
	a4 = m.G1
	if a4 == 1 {
		u = 2
		goto a
	}
	goto m
w:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = aE
	p = aF
	goto x
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = t
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	goto c
y:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	h = aM
	goto z
A:
	m.StepsLeft = b - 1
	aO = Fn4363(m)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		r = d
		s = p
		t = 0
		goto d
	}
	i = aO
	goto B
C:
	m.StepsLeft = b - 1
	aR = Fn9570(m, d)
	a = m.M
	b = m.StepsLeft
	F = 1
	aS = m.G1
	if aS == F {
		r = d
		s = i
		t = F
		goto d
	}
	q = aR
	goto D
E:
	m.StepsLeft = b - 1
	Fn7278(m, i, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		r = q
		s = i
		t = 2
		goto d
	}
	goto c
	goto c
}
func Fn6634(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn12701(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn6647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, d, v, w, x, y, z, A, B, C int32
	var h, D, E, F, G, H, I, J, c, K, L, N, O, P, Q, R int32
	var e, S, i, T, U, f, V, g, W, X, j, k, Y, Z, aa, ab int32
	var ac, l, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar, as, at int32
	_ = W
	o = m.G1
	if o == 2 {
		goto c
	}
	d = l0
d:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto e
	}
	h = 0
f:
	if base.B2i32(v == 0)|base.B2i32(h == 0) != 0 {
		goto g
	}
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
j:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + n
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + n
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
	h = C
	goto f
g:
	D = m.G1
	if D == 2 {
		goto k
	}
	c = d
l:
	K = m.G1
	if K == 2 {
		goto m
	}
	e = 0
n:
	S = m.G1
	i = 0
	if base.B2i32(S == i)|base.B2i32(e == i) != 0 {
		goto o
	}
	f = c
p:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
a:
	ai = m.G1
	if ai == 1 {
		goto j
	}
	goto h
k:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	c = J
	goto l
b:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + l
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = j
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + l
	goto a
m:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = R
	goto n
o:
	m.StepsLeft = b - 1
	T = Fn5144(m, c, 27882368)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		j = c
		k = 0
		goto b
	}
	f = T
	goto p
q:
	g = 1
	m.StepsLeft = b - 1
	W = Fn10111(m, f, g)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == g {
		j = f
		k = g
		goto b
	}
	goto a
i:
	m.StepsLeft = b
	return 0
}
func Fn6766(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, f, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c&512 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d == 0 {
		} else {
			if c&2 != 0 {
				m.StepsLeft = b - 1
				Fn12771(m, d)
				a = m.M
				b = m.StepsLeft
				g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				e = g
			} else {
				e = c
			}
			if e&4 == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)))
				h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				i = *(*int32)(unsafe.Add(a, uint32(f-8)))
				if h != i {
					*(*int32)(unsafe.Add(a, _consts[54])) = 28
				} else {
					m.StepsLeft = b - 1
					Fn12770(m, f-24)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 8589934592
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, h, e, c, n, i, j, o, f, k, p, l, q, g int32
	d = 0
	if l1 == d {
		g = d
		goto b
	}
	h = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 4
	c = *(*int32)(unsafe.Add(b, uint32(h+e)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+84))))
	i = n & 31
	if base.B2i32(uint32(e) <= uint32(i-e))&base.B2i32(i != 2) != 0 {
		g = d
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if j == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+24)))
	f = o
	k = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if l0 != p {
		goto e
	}
	g = 1
b:
	m.StepsLeft = a
	return g
a:
	q = *(*int32)(unsafe.Add(b, uint32(c+104)))
	h = q
	goto c
e:
	l = k - 1
	if l != 0 {
		f = f + 4
		k = l
		goto d
	}
	goto a
	goto a
}
func Fn6834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, e, k, l, n, f, h, o, g, i, p, j, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+86))))
	if k&32 != 0 {
		goto b
	}
	f = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if h == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+24)))
	g = o
	i = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 != p {
		goto e
	}
	d = 1
a:
	m.StepsLeft = b
	return d
b:
	l = *(*int32)(unsafe.Add(a, uint32(e+108)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	f = n
	goto c
e:
	j = i - 1
	if j != 0 {
		g = g + 4
		i = j
		goto d
	}
	d = c
	goto a
}
func Fn6945(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, e, f, b, g, h, c, i, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	switch k - 1 {
	case 0:
		goto b
	default:
	case 2:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 61
	d = 1
a:
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(g+h))) = c
	i = 0
	if c == i {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 4
	b = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	*(*int32)(unsafe.Add(a, uint32(e+f))) = b
	if b == 0 {
		d = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	return 1
}
func Fn6953(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn6997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(d)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		b = c
		goto a
	case 4:
		goto b
	default:
	}
	b = 0
a:
	return b
b:
	if l2 != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e+100)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	return base.B2i32(g&192 == 64)
}
func Fn7045(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, o, f, p, d, q, r, g, s, h, k, i, e, l, j int32
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	switch int32(uint32(n)>>8)&127 - 43 {
	case 0:
		goto d
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto e
	case 45:
		goto f
	}
	j = 1
a:
	m.StepsLeft = a
	return j
e:
	m.StepsLeft = a
	return 0
d:
	f = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(f+24)))
	d = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	switch int32(uint32(q)>>8)&127 - 43 {
	case 0:
		goto i
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto j
	case 45:
		goto k
	}
	i = 1
b:
	e = i
l:
	if e != 0 {
		j = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(f+32)))
	if l != 0 {
		f = l
		goto g
	}
	j = e
	goto a
f:
	o = *(*int32)(unsafe.Add(b, uint32(c+24)))
	c = o
	goto c
j:
	e = 0
	goto l
i:
	g = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(g+24)))
	m.StepsLeft = a - 1
	h = Fn7045(m, s)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		i = h
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(g+32)))
	if k != 0 {
		g = k
		goto m
	}
	i = h
	goto b
k:
	r = *(*int32)(unsafe.Add(b, uint32(d+24)))
	d = r
	goto h
}
func Fn7134(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, j, h, d, i, k, e, l int32
	if l0 != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0+40)))
		if f != 0 {
			c = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(b, uint32(c)))
				j = *(*int32)(unsafe.Add(b, uint32(c+8)))
				m.StepsLeft = a - 1
				Fn5863(m, c, j+12)
				b = m.M
				a = m.StepsLeft
				if g != 0 {
					c = g
					continue
				}
				break
				break
			}
		} else {
		}
		h = *(*int32)(unsafe.Add(b, uint32(l0+48)))
		if h != 0 {
			d = h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				i = *(*int32)(unsafe.Add(b, uint32(d)))
				k = *(*int32)(unsafe.Add(b, uint32(d+8)))
				m.StepsLeft = a - 1
				Fn5863(m, d, k+12)
				b = m.M
				a = m.StepsLeft
				if i != 0 {
					d = i
					continue
				}
				break
				break
			}
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(l0+104)))
		if e != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(e+12)))
			m.StepsLeft = a - 1
			Fn5766(m, l)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn5766(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn5863(m, l0, 120)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7143(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	switch d & 31 {
	case 0, 3:
		goto c
	default:
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & -33554433
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if c != 0 {
		goto d
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g | 33554432
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f != 2 {
		goto a
	}
	goto b
	goto b
}
func Fn7187(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, e, h, f, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+84))))
	if g&64 != 0 {
		c = 2
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(d+28)))
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto b
	}
	if a&3 != 0 {
		goto b
	}
	if e&31 == 5 {
		c = a
		goto a
	}
b:
	if e&8192 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a+20)))
	f = h
d:
	i = *(*int32)(unsafe.Add(b, uint32(f+4)))
	c = i
a:
	return c
c:
	f = a + 12
	goto d
}
func Fn7188(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, e, h, f, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+84))))
	if g&64 != 0 {
		c = 2
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(d+28)))
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto b
	}
	if a&3 != 0 {
		goto b
	}
	if e&31 == 5 {
		c = a
		goto a
	}
b:
	if e&8192 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a+20)))
	f = h
d:
	i = *(*int32)(unsafe.Add(b, uint32(f+4)))
	c = i
a:
	return base.B2i32(c == 2)
c:
	f = a + 12
	goto d
}
func Fn7197(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, C, D, E, F, G, H, g, I, J, K, L, N, O, P, Q int32
	var s, o, R, S, T, U, V, p, W, X, Y, d, t, q, Z, aa int32
	var ab, ac, ad, ae, af, e, ag, ah, h, ai, u, aj, ak, b, al, v int32
	var am, an, w, f, ao, ap, x, aq, ar, i, as, at, au, av, aw, ax int32
	var ay, az, j, k, l, n, aA, aB, aC, aD, aE, aF, r, aG, aH, aI int32
	var y, aJ, z, aK, aL, aM, aN, aO, aP, A, aQ, aR, aS, aT, aU int32
	_ = ax
	B = m.G1
	if B == 2 {
		goto e
	}
	g = l0
f:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto g
	}
	s = 0
h:
	if base.B2i32(I == 0)|base.B2i32(s == 0) != 0 {
		goto i
	}
	z = g
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	g = H
	goto f
l:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + A
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = g
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + A
	m.StepsLeft = c
	return 0
g:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	s = Q
	goto h
i:
	o = 0
	R = m.G1
	if R == 2 {
		goto m
	}
	d = g
	t = o
	q = o
n:
	Z = m.G1
	if Z == 2 {
		goto o
	}
	e = o
p:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	h = t
r:
	ai = m.G1
	u = 0
	if base.B2i32(ai == u)|base.B2i32(e == u) != 0 {
		goto s
	}
	b = h
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	f = q
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
x:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
c:
	ar = m.G1
	if ar != 0 {
		goto z
	}
	i = base.B2i32(b == 0)
A:
	as = m.G1
	if as == 0 {
		goto B
	}
C:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
a:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	az = m.G1
	if az == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G1
	if aJ == 1 {
		goto l
	}
	z = y
	goto j
m:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = W
	t = Y
	q = X
	goto n
b:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = n
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	y = 0
	goto d
o:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto p
q:
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	h = ah
	goto r
s:
	m.StepsLeft = c - 1
	aj = Fn5675(m, h, 4, 27768804)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		j = d
		k = h
		l = q
		n = 0
		goto b
	}
	b = aj
	goto t
u:
	v = b + 20
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if am&1 != 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	w = an
I:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	f = base.B2i32(d == 0)
	goto v
H:
	w = v
	goto I
w:
	if f != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto x
y:
	m.StepsLeft = c - 1
	Fn5669(m, b, d)
	a = m.M
	c = m.StepsLeft
	x = 1
	aq = m.G1
	if aq == x {
		j = d
		k = b
		l = f
		n = x
		goto b
	}
	goto c
z:
	i = d
	goto A
B:
	if i != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if at&8 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn10641(m, b)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		j = i
		k = b
		l = f
		n = 2
		goto b
	}
	goto a
E:
	m.StepsLeft = c - 1
	ax = Fn8396(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		j = i
		k = b
		l = f
		n = 3
		goto b
	}
	goto F
G:
	y = b
	goto d
k:
	m.StepsLeft = c
	return z
}
func Fn7198(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn7180(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn7261(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn5739(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn7284(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, i, x, y, z, A, B, C, D, E int32
	var j, F, G, H, I, J, k, K, L, e, f, N, O, P, Q, R int32
	var S, T, d, U, l, V, W, c, X, n, Y, Z, aa, ab, ac, ad int32
	var ae, g, h, af, ag, ah, ai, aj, ak, o, al, am, an, ao, ap, aq int32
	var ar, as, at, au, p, av, aw, ax, ay, az int32
	_ = aa
	q = m.G1
	if q == 2 {
		goto b
	}
	i = l0
c:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto d
	}
	j = 0
e:
	if base.B2i32(x == 0)|base.B2i32(j == 0) != 0 {
		goto f
	}
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	m.StepsLeft = b
	return
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	i = w
	goto c
i:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + p
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = i
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + p
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	j = E
	goto e
f:
	F = m.G1
	if F == 2 {
		goto j
	}
	e = i
	f = 25269855
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	d = 0
m:
	U = m.G1
	l = 0
	if base.B2i32(U == l)|base.B2i32(d == l) != 0 {
		goto n
	}
	c = f
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
s:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	ae = m.G1
	if ae == 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 1 {
		goto i
	}
	goto g
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = K
	f = L
	goto k
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 8
	goto w
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	d = T
	goto m
n:
	m.StepsLeft = b - 1
	V = Fn9618(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		g = f
		h = 0
		goto a
	}
	c = V
	goto o
p:
	m.StepsLeft = b - 1
	Fn5100(m, c, 25385013)
	a = m.M
	b = m.StepsLeft
	n = 1
	Y = m.G1
	if Y == n {
		g = c
		h = n
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	aa = Fn9690(m, c, e)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		g = c
		h = 2
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn5222(m, e, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		g = c
		h = 3
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, f, D, E, F, G, H, I, J, K int32
	var i, g, L, N, O, P, Q, j, R, S, k, l, T, U, V, W int32
	var X, Y, Z, n, aa, ab, o, ac, c, d, ad, ae, p, e, af, q int32
	var ag, ah, r, h, ai, aj, ak, al, am, an, ao, s, ap, aq, ar, t int32
	var as, u, at, au, av, aw, ax, ay, az, v, aA, aB, aC, aD, aE int32
	w = m.G1
	if w == 2 {
		goto c
	}
	f = l0
d:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto e
	}
	i = 0
f:
	if base.B2i32(D == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
	u = f
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto d
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + v
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = f
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + v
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
	i = K
	goto f
g:
	g = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	k = g
	l = g
l:
	T = m.G1
	if T == 2 {
		goto m
	}
	n = g
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	c = k
	d = l
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	e = c
r:
	af = m.G1
	q = 0
	if base.B2i32(af == q)|base.B2i32(n == q) != 0 {
		goto s
	}
	r = e
t:
	h = r
a:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G1
	if as == 1 {
		goto j
	}
	u = t
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = R
	l = S
	goto l
v:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	t = 0
	goto b
m:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto n
o:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	ac = *(*int32)(unsafe.Add(a, _consts[84]))
	c = ac
	d = o
	goto p
q:
	if c == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	if ae == 0 {
		h = c
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	e = p
	goto r
w:
	h = 28502544
	goto a
s:
	m.StepsLeft = b - 1
	ag = Fn11230(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto v
	}
	r = ag
	goto t
u:
	m.G0 = d + 16
	t = h
	goto b
i:
	au = *(*int32)(unsafe.Add(a, uint32(u+12)))
	m.StepsLeft = b
	return au
}
func Fn7310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, B, C, f, D, E, F, G, H, I, J, K int32
	var i, g, L, N, O, P, Q, j, R, S, k, l, T, U, V, W int32
	var X, Y, Z, n, aa, ab, o, ac, c, d, ad, ae, p, e, af, q int32
	var ag, ah, r, h, ai, aj, ak, al, am, an, ao, s, ap, aq, ar, t int32
	var as, u, at, au, av, aw, ax, ay, az, v, aA, aB, aC, aD, aE int32
	w = m.G1
	if w == 2 {
		goto c
	}
	f = l0
d:
	D = m.G1
	E = m.G1
	if E == 2 {
		goto e
	}
	i = 0
f:
	if base.B2i32(D == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
	u = f
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto d
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + v
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = f
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + v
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
	i = K
	goto f
g:
	g = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	k = g
	l = g
l:
	T = m.G1
	if T == 2 {
		goto m
	}
	n = g
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	c = k
	d = l
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	e = c
r:
	af = m.G1
	q = 0
	if base.B2i32(af == q)|base.B2i32(n == q) != 0 {
		goto s
	}
	r = e
t:
	h = r
a:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G1
	if as == 1 {
		goto j
	}
	u = t
	goto h
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = R
	l = S
	goto l
v:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	t = 0
	goto b
m:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z
	goto n
o:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	ac = *(*int32)(unsafe.Add(a, _consts[84]))
	c = ac
	d = o
	goto p
q:
	if c == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	if ae == 0 {
		h = c
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	e = p
	goto r
w:
	h = 28502544
	goto a
s:
	m.StepsLeft = b - 1
	ag = Fn11230(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto v
	}
	r = ag
	goto t
u:
	m.G0 = d + 16
	t = h
	goto b
i:
	au = *(*int32)(unsafe.Add(a, uint32(u+32)))
	m.StepsLeft = b
	return au
}
func Fn7325(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, g, L, N, O, P, Q, R, S, T int32
	var p, h, U, V, W, X, Y, i, Z, aa, ab, c, q, r, ac, ad int32
	var ae, af, ag, ah, ai, j, aj, ak, al, am, an, ao, ap, s, aq, t int32
	var ar, u, d, e, as, at, f, au, v, av, w, aw, x, k, l, ax int32
	var ay, n, az, y, aA, z, A, B, C, aB, aC, aD, aE, aF, aG, o int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, D, aR, aS, aT, aU, aV int32
	E = m.G1
	if E == 2 {
		goto d
	}
	g = l0
e:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto f
	}
	p = 0
g:
	if base.B2i32(L == 0)|base.B2i32(p == 0) != 0 {
		goto h
	}
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	goto e
k:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + D
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = g
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + D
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
	p = T
	goto g
h:
	h = 0
	U = m.G1
	if U == 2 {
		goto l
	}
	c = g
	q = h
	r = h
m:
	ac = m.G1
	if ac == 2 {
		goto n
	}
	j = h
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	d = q
	e = r
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	f = e
s:
	au = m.G1
	v = 0
	if base.B2i32(au == v)|base.B2i32(j == v) != 0 {
		goto t
	}
u:
	w = f
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	k = d
	l = w
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	n = c
z:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
a:
	aK = m.G1
	if aK == 1 {
		goto k
	}
	goto i
l:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = Z
	q = ab
	r = aa
	goto m
b:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = C
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto o
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if ak != 1 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+116)))
	am = *(*int32)(unsafe.Add(a, uint32(c+72)))
	m.StepsLeft = b - 1
	an = Fn11973(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, al, an<<2)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if ao != 1 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+120)))
	m.StepsLeft = b - 1
	Fn5766(m, ap)
	a = m.M
	b = m.StepsLeft
c:
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if s != 0 {
		goto B
	}
C:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn11649(m, aq)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if t != 0 {
		goto D
	}
E:
	ar = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn11905(m, ar)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d = u
	e = base.B2i32(u == 0)
	goto q
B:
	m.StepsLeft = b - 1
	Fn12015(m, s)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn12307(m, t)
	a = m.M
	b = m.StepsLeft
	goto E
r:
	if e != 0 {
		w = e
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+24)))
	f = at
	goto s
t:
	m.StepsLeft = b - 1
	Fn9614(m, f, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		z = c
		A = d
		B = f
		C = 0
		goto b
	}
	goto u
w:
	x = *(*int32)(unsafe.Add(a, uint32(c+20)))
	k = x
	l = base.B2i32(x == 0)
	goto x
y:
	if l != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = ay
	goto z
A:
	m.StepsLeft = b - 1
	Fn9614(m, n, k)
	a = m.M
	b = m.StepsLeft
	y = 1
	aA = m.G1
	if aA == y {
		z = n
		A = k
		B = l
		C = y
		goto b
	}
	goto a
j:
	m.StepsLeft = b
	return 2
}
func Fn7339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn7333(m, c, 2, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn7344(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, d, C, o, D, E, F, G, H, I int32
	var J, K, p, q, g, L, N, O, P, Q, e, R, S, T, U, h int32
	var i, j, r, V, W, X, Y, Z, aa, ab, s, ac, ad, c, k, l int32
	var ae, t, n, af, ag, ah, ai, aj, ak, al, am, an, f, ao, ap, aq int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	_ = af
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
c:
	C = m.G1
	o = 0
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	p = 0
e:
	if base.B2i32(D == o)|base.B2i32(p == 0) != 0 {
		goto f
	}
	q = o
g:
	if q != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
j:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = B
	goto c
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = K
	goto e
f:
	q = C | d
	goto g
h:
	g = 0
	L = m.G1
	if L == 2 {
		goto k
	}
	h = d
	i = 3562
	j = g
	r = g
l:
	V = m.G1
	if V == 2 {
		goto m
	}
	s = g
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	k = i
	l = r
p:
	ae = m.G1
	t = 0
	if base.B2i32(ae == t)|base.B2i32(s == t) != 0 {
		goto q
	}
r:
	ah = m.G1
	if ah == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ar = m.G1
	if ar == 1 {
		goto j
	}
	goto i
k:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = R
	i = S
	j = T
	r = U
	goto l
t:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 16
	goto a
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = ab
	goto n
o:
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	k = c + 8
	l = c
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	af = Fn9484(m, h, 4482, n, k, n)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
}
func Fn7346(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, A, B, c, C, D, E, F, G, H, I, J int32
	var p, g, K, L, N, O, P, e, Q, R, S, T, h, i, j, q int32
	var U, V, W, X, Y, Z, aa, r, ab, ac, d, k, l, ad, s, n int32
	var ae, af, ag, ah, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as int32
	var o, at, t, au, av, aw, ax, ay, u, az, aA, aB, aC, aD int32
	_ = ae
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
c:
	C = m.G1
	D = m.G1
	if D == 2 {
		goto d
	}
	p = 0
e:
	if base.B2i32(C == 0)|base.B2i32(p == 0) != 0 {
		goto f
	}
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	c = B
	goto c
j:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + u
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = c
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + u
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
	p = J
	goto e
f:
	g = 0
	K = m.G1
	if K == 2 {
		goto k
	}
	h = c
	i = 3563
	j = g
	q = g
l:
	U = m.G1
	if U == 2 {
		goto m
	}
	r = g
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	k = i
	l = q
p:
	ad = m.G1
	s = 0
	if base.B2i32(ad == s)|base.B2i32(r == s) != 0 {
		goto q
	}
r:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aq = m.G1
	if aq == 1 {
		goto j
	}
	goto g
k:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = Q
	i = R
	j = S
	q = T
	goto l
t:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	goto a
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	r = aa
	goto n
o:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = d + 8
	l = d
	goto p
q:
	n = 0
	m.StepsLeft = b - 1
	ae = Fn9484(m, h, 4482, n, k, n)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto t
	}
	goto r
s:
	m.G0 = l + 16
	goto a
h:
	as = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(o) {
		goto u
	}
	t = 0
v:
	m.StepsLeft = b - 1
	Fn5863(m, as, int32(int64(t)+int64(int32(12)<<(uint(o)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 24)
	a = m.M
	b = m.StepsLeft
	goto i
u:
	at = *(*int32)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[86])))
	t = at << 2
	goto v
}
func Fn7358(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn7370(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, k, c, t, d, u, l, e, v, f, w, n, g, x int32
	var h, y, o, i, z, j, A, p, q int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+128))))
	if r == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
		if 5 <= uint32(b) {
			s = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[86])))
			k = s << 2
		} else {
			k = 0
		}
		c = int32(int64(k) + int64(int32(12)<<(uint(b)%32)))
	} else {
		c = 0
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+129))))
	if t == 1 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
		if 5 <= uint32(d) {
			u = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[86])))
			l = u << 2
		} else {
			l = 0
		}
		e = int32(int64(l)+int64(int32(12)<<(uint(d)%32))) + c
	} else {
		e = c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+132))))
	if v == 1 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+104))))
		if 5 <= uint32(f) {
			w = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[86])))
			n = w << 2
		} else {
			n = 0
		}
		g = int32(int64(n)+int64(int32(12)<<(uint(f)%32))) + e
	} else {
		g = e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+130))))
	if x == 1 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
		if 5 <= uint32(h) {
			y = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[86])))
			o = y << 2
		} else {
			o = 0
		}
		i = int32(int64(o)+int64(int32(12)<<(uint(h)%32))) + g
	} else {
		i = g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+131))))
	if z == 1 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+80))))
		if 5 <= uint32(j) {
			A = *(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[86])))
			p = A << 2
		} else {
			p = 0
		}
		q = int32(int64(p)+int64(int32(12)<<(uint(j)%32))) + i
	} else {
		q = i
	}
	return q
}
func Fn7377(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, i, c, q, d, r, j, e, s, f, t, k, g, u int32
	var h, v, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+124))))
	if o == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
		if 5 <= uint32(b) {
			p = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[86])))
			i = p << 2
		} else {
			i = 0
		}
		c = int32(int64(i) + int64(int32(12)<<(uint(b)%32)))
	} else {
		c = 0
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+125))))
	if q == 1 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
		if 5 <= uint32(d) {
			r = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[86])))
			j = r << 2
		} else {
			j = 0
		}
		e = int32(int64(j)+int64(int32(12)<<(uint(d)%32))) + c
	} else {
		e = c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+126))))
	if s == 1 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72))))
		if 5 <= uint32(f) {
			t = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[86])))
			k = t << 2
		} else {
			k = 0
		}
		g = int32(int64(k)+int64(int32(12)<<(uint(f)%32))) + e
	} else {
		g = e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+127))))
	if u == 1 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+100))))
		if 5 <= uint32(h) {
			v = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[86])))
			l = v << 2
		} else {
			l = 0
		}
		n = int32(int64(l)+int64(int32(12)<<(uint(h)%32))) + g
	} else {
		n = g
	}
	return n
}
func Fn7435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn7509(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn7510(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn7553(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	var b, f, g, h, d int32
	var e, i, j, k, c, l int64
	if 9007199254740992 <= uint64(l0) {
		b = 1
		f = base.I32_wrap_i64(base.I64_clz(l0))
		g = int32(int64(b<<(uint(int32(uint32(f)>>(uint(b)%32))^31)%32)) | int64(base.I32_wrap_i64(int64(uint64(l0)>>(uint(base.I64_extend_i32_u(int32(uint32(64-f)>>(uint(b)%32))+b))%64)))))
		e = base.I64_extend_i32_u(g)
		i = base.I64_div_u_s(l0, e)
		if uint64(i) < uint64(e) {
			j = e
			k = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = int64(uint64(j+k) >> 1)
				l = base.I64_div_u_s(l0, c)
				if uint64(l) < uint64(c) {
					j = c
					k = l
					continue
				}
				break
				break
			}
			h = base.I32_wrap_i64(c)
		} else {
			h = g
		}
		m.StepsLeft = a
		return h
	}
	d = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i64_u(l0)))
	m.StepsLeft = a
	return d - base.B2i32(uint64(l0) < uint64(base.I64_extend_i32_u(d*d)))
}
func Fn7557(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, y, c, z, A, B, C, D, E, F, G int32
	var i, j, H, I, J, K, L, e, N, O, P, d, f, k, Q, R int32
	var S, T, U, V, W, l, X, Y, g, Z, n, aa, ab, o, ac, ad int32
	var ae, af, ag, ah, ai, h, aj, ak, al, p, am, q, an, ao, ap, aq int32
	var ar, as, r, at, au, av, aw, ax int32
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
c:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto d
	}
	i = 0
e:
	if base.B2i32(z == 0)|base.B2i32(i == 0) != 0 {
		goto f
	}
	q = c
g:
	an = m.G1
	if an == 0 {
		goto h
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
i:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + r
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = c
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + r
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
	i = G
	goto e
f:
	j = 0
	H = m.G1
	if H == 2 {
		goto j
	}
	d = 1
	f = c
	k = j
k:
	Q = m.G1
	if Q == 2 {
		goto l
	}
	l = j
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	g = k
o:
	Z = m.G1
	n = 0
	if base.B2i32(Z == n)|base.B2i32(l == n) != 0 {
		goto p
	}
	o = d
q:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = m.G1
	if am == 1 {
		goto i
	}
	q = p
	goto g
j:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = N
	f = O
	k = P
	goto k
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
	p = 0
	goto a
l:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	l = W
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, _consts[87]))
	g = Y
	goto o
p:
	m.StepsLeft = b - 1
	aa = Fn4531(m, g, d, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto s
	}
	o = aa
	goto q
r:
	p = o
	goto a
h:
	m.StepsLeft = b
	return q
}
func Fn7656(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var f, b, c, i, g, e, j, h int32
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	b = l0 + 4
a:
	c = *(*int32)(unsafe.Add(d, uint32(b)))
	if c == 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(d, uint32(c))))
	if i&8220 != 0 {
		goto d
	}
	h = c
e:
	m.StepsLeft = a
	return h
b:
	switch l0 {
	case 0:
		b = 28518452
		goto a
	default:
	case 2:
		goto f
	case 6:
		goto g
	}
	if l0&1 != 0 {
		goto h
	}
	f = 28520028
i:
	b = f
	goto a
g:
	b = 28518448
	goto a
f:
	b = 28518444
	goto a
h:
	f = 28518380
	goto i
c:
	m.StepsLeft = a
	return 0
d:
	g = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(d, uint32(g+20)))
	j = int32(*(*uint16)(unsafe.Add(d, uint32(e))))
	if j&8220 != 0 {
		g = e
		goto j
	}
	h = e
	goto e
}
func Fn7657(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn7706(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, q, r, s, t, u, v, w, x int32
	var d, e, f, y, z, g, A, B, C, D, E, F, h, G, H, I int32
	var J, K int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(q == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + h
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + h
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto d
e:
	e = 0
	f = 1
	m.StepsLeft = b - 1
	y = Fn7707(m, c, e, f)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == f {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn7717(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn7718(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn7735(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, B int32
	var e, C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q int32
	var R, f, g, S, T, h, U, V, W, X, Y, Z, i, aa, ab, ac int32
	var ad, ae, j, af, k, ag, ah, ai, aj, ak, al, l, am, an, ao, ap int32
	var aq int32
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
c:
	u = m.G1
	v = m.G1
	if v == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(u == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	k = c
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	c = t
	goto c
i:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + l
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + l
	m.StepsLeft = b
	return 0
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto e
f:
	C = m.G1
	if C == 2 {
		goto j
	}
	d = c
k:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto l
	}
	f = 0
m:
	if base.B2i32(J == 0)|base.B2i32(f == 0) != 0 {
		goto n
	}
	h = d
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = m.G1
	if af == 1 {
		goto i
	}
	k = j
	goto g
j:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto k
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + i
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + i
	j = 0
	goto a
l:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
	goto m
n:
	g = 1
	m.StepsLeft = b - 1
	S = Fn4464(m, d, g, 10)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == g {
		goto q
	}
	h = S
	goto o
p:
	j = h
	goto a
h:
	m.StepsLeft = b
	return k
}
func Fn7747(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, x, d, y, z, A, B, C, D, E, F int32
	var g, e, G, H, I, J, K, h, L, N, c, i, O, P, Q, R int32
	var S, T, U, j, V, W, f, X, k, Y, Z, l, aa, ab, ac, ad int32
	var ae, af, ag, n, ah, ai, aj, o, ak, p, al, am, an, ao, ap, aq int32
	var q, ar, as, at, au, av int32
	r = m.G1
	if r == 2 {
		goto b
	}
	d = l0
c:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto d
	}
	g = 0
e:
	if base.B2i32(y == 0)|base.B2i32(g == 0) != 0 {
		goto f
	}
	p = d
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto c
i:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + q
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + q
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
	g = F
	goto e
f:
	e = 0
	G = m.G1
	if G == 2 {
		goto j
	}
	c = e
	i = e
k:
	O = m.G1
	if O == 2 {
		goto l
	}
	j = e
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	f = i
o:
	X = m.G1
	k = 0
	if base.B2i32(X == k)|base.B2i32(j == k) != 0 {
		goto p
	}
	l = c
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = m.G1
	if ak == 1 {
		goto i
	}
	p = o
	goto g
j:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = L
	i = N
	goto k
s:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 8
	o = 0
	goto a
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto m
n:
	W = *(*int32)(unsafe.Add(a, _consts[88]))
	f = W
	goto o
p:
	m.StepsLeft = b - 1
	Y = Fn4026(m, f, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	l = Y
	goto q
r:
	o = l
	goto a
h:
	m.StepsLeft = b
	return p
}
func Fn7748(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, T, U, V, W, X, Y, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var y, e, ah, ai, aj, ak, al, g, am, an, ao, ap, b, z, r, f int32
	var aq, ar, as, at, au, av, aw, h, ax, i, ay, az, A, j, k, aA int32
	var B, aB, aC, d, aD, l, aE, aF, C, n, o, aG, aH, D, aI, E int32
	var aJ, aK, F, G, H, I, J, aL, K, L, N, O, aM, aN, s, aO int32
	var aP, aQ, t, u, v, w, x, aR, aS, aT, aU, aV, aW, p, aX, aY int32
	var aZ, P, a0, Q, a1, a2, a3, a4, a5, a6, R, a7, a8, a9, ba, bb int32
	S = m.G1
	if S == 2 {
		goto d
	}
	q = l0
e:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto f
	}
	y = 0
g:
	if base.B2i32(Z == 0)|base.B2i32(y == 0) != 0 {
		goto h
	}
	Q = q
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	q = Y
	goto e
k:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + R
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = q
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + R
	m.StepsLeft = c
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	y = ag
	goto g
h:
	e = 0
	ah = m.G1
	if ah == 2 {
		goto l
	}
	b = e
	z = e
	r = e
	f = e
m:
	aq = m.G1
	if aq == 2 {
		goto n
	}
	h = e
o:
	ax = m.G1
	if ax != 0 {
		goto p
	}
	i = base.B2i32(b < 0)
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	j = i
	k = r
s:
	aA = m.G1
	B = 0
	if base.B2i32(aA == B)|base.B2i32(h == B) != 0 {
		goto t
	}
	d = j
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	l = k
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	n = l
	o = f
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	E = b
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	G = E
C:
	H = G
	I = n
	J = o
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	K = H
	L = d
	N = I
	O = J
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	s = K
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = m.G1
	if a0 == 1 {
		goto k
	}
	Q = P
	goto i
l:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = am
	z = ap
	r = an
	f = ao
	goto m
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = x
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	P = 0
	goto b
n:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	h = aw
	goto o
p:
	i = z
	goto q
r:
	if i != 0 {
		K = b
		L = i
		N = r
		O = f
		goto F
	}
	az = *(*int32)(unsafe.Add(a, _consts[89]))
	if 4 < uint32(b) {
		goto c
	}
	if uint32(b) <= 2 {
		goto c
	}
	A = b<<3 + 20
L:
	j = az
	k = A
	goto s
c:
	A = 40
	goto L
t:
	m.StepsLeft = c - 1
	aB = Fn5665(m, j, 8, k)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		t = b
		u = j
		v = k
		w = f
		x = 0
		goto a
	}
	d = aB
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	l = base.B2i32(uint32(b) < 5)
	goto w
x:
	if l != 0 {
		H = b
		I = l
		J = f
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&16777216 != 0 {
		goto M
	}
	C = 27761744
N:
	n = d + 16
	o = C
	goto y
M:
	C = 27761632
	goto N
z:
	m.StepsLeft = c - 1
	aH = Fn9448(m, n, o, b)
	a = m.M
	c = m.StepsLeft
	D = 1
	aI = m.G1
	if aI == D {
		t = b
		u = d
		v = n
		w = o
		x = D
		goto a
	}
	E = aH
	goto A
B:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aK | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = F
	goto C
E:
	P = d
	goto b
G:
	aN = *(*int32)(unsafe.Add(a, _consts[43]))
	s = aN
	goto H
I:
	m.StepsLeft = c - 1
	Fn5099(m, s, 25357537, 0)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		t = s
		u = L
		v = N
		w = O
		x = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = c
	return Q
}
func Fn7779(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn9737(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn7781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, a, d, i, g, e, j, h int32
	if l1 == 0 {
		goto b
	}
	if l1&3 != 0 {
		goto b
	}
	a = l1 + 4
a:
	d = *(*int32)(unsafe.Add(c, uint32(a)))
	i = int32(*(*uint16)(unsafe.Add(c, uint32(d))))
	if i&8220 != 0 {
		goto c
	}
	h = d
d:
	m.StepsLeft = b
	return h
b:
	switch l1 {
	case 0:
		a = 28518452
		goto a
	default:
	case 2:
		goto e
	case 6:
		goto f
	}
	if l1&1 != 0 {
		goto g
	}
	f = 28520028
h:
	a = f
	goto a
f:
	a = 28518448
	goto a
e:
	a = 28518444
	goto a
g:
	f = 28518380
	goto h
c:
	g = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(c, uint32(g+20)))
	j = int32(*(*uint16)(unsafe.Add(c, uint32(e))))
	if j&8220 != 0 {
		g = e
		goto i
	}
	h = e
	goto d
}
func Fn7949(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var j, k, e, f, b, p, q, g, h, l, c, n, o, d int32
	j = *(*int32)(unsafe.Add(i, uint32(l0+40)))
	k = *(*int32)(unsafe.Add(i, uint32(l0+44)))
	if uint32(k) <= uint32(j) {
		d = 1
		goto a
	}
	e = 0
	f = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(i, uint32(f))))
	p = base.B2i32(b == 10)
	q = base.B2i32(b == 35)
	g = p | q
	if b == 10 {
		d = g
		goto a
	}
	if b == 35 {
		d = g
		goto a
	}
	h = b - 9
	if uint32(h&255) < 5 {
		goto c
	}
	l = g
d:
	if b == 32 {
		goto e
	}
	c = l
f:
	if 23 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&8388637 == 0 {
		goto h
	}
	n = 1
	o = f + n
	if o != k {
		e = c
		f = o
		goto b
	}
	d = n
a:
	m.StepsLeft = a
	return d
c:
	l = e
	goto d
e:
	c = e
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn7955(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ag, c, ah, s, L, t, u, N, O, P, v, k, w, l, Q int32
	var ai, x, aj, ak, e, n, f, R, al, y, S, am, T, U, V, an int32
	var o, W, ao, X, z, ap, g, p, d, A, B, C, aq, ar, h, q int32
	var i, Y, as, D, Z, at, aa, ab, au, r, ac, av, ad, E, F, aw int32
	var G, ax, ae, af, ay, az, H, aA, j, I, J, aB int32
	K = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if l1 == K {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(ah)>>8)&127 - 25 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB | -2147483648
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	A = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if 2 <= uint32(C) {
		goto o
	}
	ae = C
p:
	af = 0
	if ae != 1 {
		j = af
		goto b
	}
	if uint32(d) < 3904 {
		goto g
	}
	if d&14 != 0 {
		goto g
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		j = af
		goto b
	}
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	az = Fn6833(m, d, ay)
	a = m.M
	b = m.StepsLeft
	I = az
h:
	if I == 0 {
		goto a
	}
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	L = c + 12
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(u+8)))
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if P == t {
		goto q
	}
	v = N
	k = O
	w = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if 2 <= uint32(l) {
		goto s
	}
	if l != 1 {
		e = v
		n = k
		f = w
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	ak = Fn6834(m, s, aj)
	a = m.M
	b = m.StepsLeft
	p = ak
e:
	if p != 0 {
		goto f
	}
	goto a
d:
	if uint32(e) < 2 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if R <= 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	y = al
	S = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if s == am {
		goto u
	}
	T = S - 1
	if T != 0 {
		y = y + 4
		S = T
		goto t
	}
i:
	U = 0
	if uint32(f) < 2 {
		g = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if V <= 0 {
		g = U
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	W = V
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+an)))
	if ao == s {
		goto w
	}
	X = W - 1
	if X != 0 {
		o = o + 4
		W = X
		goto v
	}
	p = 0
	goto e
q:
	e = N
	n = O
	f = t
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if k != 0 {
		goto x
	}
	x = 0
y:
	if l != 0 {
		v = Q
		k = x
		w = l
		goto r
	}
	e = Q
	n = x
	f = t
	goto d
x:
	ai = *(*int32)(unsafe.Add(a, uint32(k+12)))
	x = ai
	goto y
u:
	p = 1
	goto e
c:
	p = g
	goto e
w:
	z = 1
	if L == 0 {
		g = z
		goto c
	}
	if n == 0 {
		g = z
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + o
	g = z
	goto c
b:
	I = j
	goto h
z:
	H = 1
	if A == 0 {
		j = H
		goto b
	}
	if h == 0 {
		j = H
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + r
	j = H
	goto b
o:
	aq = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	h = aq
	q = C
	i = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Y <= 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = as
	Z = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == at {
		goto C
	}
	aa = Z - 1
	if aa != 0 {
		D = D + 4
		Z = aa
		goto B
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < ab {
		goto D
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(q+12)))
	F = 0
	if A == F {
		G = F
		goto l
	}
	if h == 0 {
		G = F
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+12)))
	G = aw
l:
	ax = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(E) {
		h = G
		q = E
		i = ax
		goto A
	}
	ae = E
	goto p
C:
	I = 1
	goto h
D:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ac = ab
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av == d {
		goto z
	}
	ad = ac - 1
	if ad != 0 {
		r = r + 4
		ac = ad
		goto E
	}
	goto k
	goto k
}
func Fn7977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, d, e, k, l, f, g, n, h, o, i int32
	var p int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b+28)))
		c = j
	} else {
		c = l0
	}
	d = 28
	e = l0 + d
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + l
	f = 32
	*(*int32)(unsafe.Add(a, uint32(c+f))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	if g != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(g+28)))
		h = n
	} else {
		h = l1
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(o+28))) = h
	i = 12
	p = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = p
	return l0
}
func Fn8001(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, g, h, i, f, d, e int32
	if l0 != 0 {
		goto c
	}
d:
	e = 0
a:
	m.StepsLeft = b
	return e
c:
	a = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(c, uint32(a)))
	switch int32(uint32(g)>>8)&127 - 1 {
	case 0:
		goto f
	default:
		e = a
		goto a
	case 17:
		goto g
	}
h:
	goto d
b:
	if d != 0 {
		a = d
		goto e
	}
	goto h
g:
	f = *(*int32)(unsafe.Add(c, uint32(a+24)))
	if f == 0 {
		e = a
		goto a
	}
	d = f
	goto b
f:
	h = *(*int32)(unsafe.Add(c, uint32(a+28)))
	i = *(*int32)(unsafe.Add(c, uint32(h+24)))
	d = i
	goto b
}
func Fn8012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, o, d, i, p, j, e, k, q, f, l, r, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(c) < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if h <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	d = o
	i = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 == p {
		goto d
	}
	j = i - 1
	if j != 0 {
		d = d + 4
		i = j
		goto c
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if uint32(e) < 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(e+4)))
	if k <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	f = q
	l = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	if l1 == r {
		goto f
	}
	n = l - 1
	if n != 0 {
		f = f + 4
		l = n
		goto e
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
}
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, h, e, f, g, i int32
	b = 8
	c = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	*(*int32)(unsafe.Add(a, uint32(l2+b))) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = 12
	h = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	e = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	*(*int32)(unsafe.Add(a, uint32(l2+d))) = h + (f + g)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+17))))
	*(*int32)(unsafe.Add(a, uint32(l2+e))) = f - (g + int32(uint32(i)>>5)&1) - 2
	return l2
}
func Fn8063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, e, b, i, j, f, k int32
	if l1 == -1 {
	} else {
		c = l0 + 240
		g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		h = g & 65471
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
		d = l0 + 40
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		b = e - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		if uint32(b) <= uint32(i) {
		} else {
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if j != 10 {
			} else {
				f = e - 2
				k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				if k != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+40))) = f
				}
			}
		}
	}
	return
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, h, n, o, i, b, j, c, p, k, q, r, e, f, s, t int32
	var x, u, v, w, y, z, g int32
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l2 == l {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n == 0 {
		goto d
	}
	o = 1
	i = h + o
	b = l1
	j = l2 - o
	c = n
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != p {
		e = b
		f = c
		goto a
	}
	if p == 0 {
		e = b
		f = c
		goto a
	}
	if j == 0 {
		e = b
		f = c
		goto a
	}
	k = 1
	q = b + k
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + k
		b = q
		j = j - k
		c = r
		goto e
	}
	e = q
	f = 0
a:
	s = e
	t = f
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = t - x
g:
	if u != 0 {
		g = l
		goto b
	}
	v = 1
	w = l2 + h
	y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(y) <= uint32(w) {
		g = v
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch z {
	case 0, 4, 9, 10, 11, 12, 13, 26, 32:
		g = v
		goto b
	default:
	}
	g = 0
b:
	m.StepsLeft = d
	return g
c:
	u = 0
	goto g
d:
	s = l1
	t = 0
	goto f
}
func Fn8083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, w, H, d, e, f, I, J, g, K, L, x, y, h, z, N int32
	var A, i, j, k, O, P, l, Q, R, B, C, n, o, p, S, T int32
	var q, U, V, D, E, r, s, t, W, X, u, Y, Z, F, G, c int32
	if 6 <= l2 {
		goto d
	}
	if l2 != 5 {
		goto b
	}
c:
	h = l2 - 4
	z = l1 + h
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if N != 45 {
		goto b
	}
	A = z + 1
	i = A
	j = 25194863
	k = 3
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	l = 1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[24]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[24]))))
	B = Q - R
	if B == 0 {
		i = i + l
		j = j + l
		k = k - l
		goto e
	}
	C = B
g:
	if C == 0 {
		c = h
		goto a
	}
	n = A
	o = 25299148
	p = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	q = 1
	U = int32(*(*int8)(unsafe.Add(a, uint32(T)+uint32(_consts[24]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[24]))))
	D = U - V
	if D == 0 {
		n = n + q
		o = o + q
		p = p - q
		goto h
	}
	E = D
j:
	if E != 0 {
		goto b
	}
	if l2 != 8 {
		c = h
		goto a
	}
	r = l1
	s = 25299143
	t = 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	u = 1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(X)+uint32(_consts[24]))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[24]))))
	F = Y - Z
	if F == 0 {
		r = r + u
		s = s + u
		t = t - u
		goto k
	}
	G = F
m:
	if G != 0 {
		c = 4
		goto a
	}
b:
	c = l2
a:
	m.StepsLeft = b
	return c
d:
	v = l2 - 5
	w = l1 + v
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if H != 45 {
		goto c
	}
	d = w + 1
	e = 25170880
	f = 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[24]))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[24]))))
	x = K - L
	if x == 0 {
		d = d + g
		e = e + g
		f = f - g
		goto n
	}
	y = x
p:
	if y != 0 {
		goto c
	}
	c = v
	goto a
o:
	y = 0
	goto p
f:
	C = 0
	goto g
i:
	E = 0
	goto j
l:
	G = 0
	goto m
}
func Fn8108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var d, e, b, c, h, i, j, k, f, g, l int32
	d = l0
	e = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
	c = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	if c != 0 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	k = 1
	if uint32((b-65)&255) < 26 {
		goto e
	}
	f = b
f:
	if uint32((c-65)&255) < 26 {
		goto g
	}
	g = c
h:
	if f == g&255 {
		d = d + k
		e = e + k
		goto a
	}
	if base.I32_extend8_s(g) < base.I32_extend8_s(f) {
		goto i
	}
	l = -1
j:
	m.StepsLeft = a
	return l
b:
	h = b
	goto c
d:
	if c&255 != 0 {
		goto k
	}
	i = 0
l:
	if b != 0 {
		goto m
	}
	j = i
n:
	m.StepsLeft = a
	return j
k:
	i = -1
	goto l
m:
	j = 1
	goto n
e:
	f = b | 32
	goto f
g:
	g = c | 32
	goto h
i:
	l = 1
	goto j
}
func Fn8109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	r := m.M
	var d, e, f, k, b, c, l, n, o, g, h, i, p, q, j int32
	d = 0
	if l2 == d {
		j = d
		goto a
	}
	e = l0
	f = l1
	k = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(r, uint32(e))))
	c = int32(*(*uint8)(unsafe.Add(r, uint32(f))))
	if c != 0 {
		goto c
	}
	l = 0
d:
	if l == 0 {
		goto e
	}
	if uint32((b-65)&255) < 26 {
		goto f
	}
	g = b
g:
	if uint32((c-65)&255) < 26 {
		goto h
	}
	h = c
i:
	if g == h&255 {
		goto j
	}
	if base.I32_extend8_s(h) < base.I32_extend8_s(g) {
		goto k
	}
	q = -1
l:
	j = q
a:
	m.StepsLeft = a
	return j
c:
	l = b
	goto d
e:
	if c&255 != 0 {
		goto m
	}
	n = 0
n:
	if b != 0 {
		goto o
	}
	o = n
p:
	m.StepsLeft = a
	return o
m:
	n = -1
	goto n
o:
	o = 1
	goto p
f:
	g = b | 32
	goto g
h:
	h = c | 32
	goto i
j:
	i = 1
	p = k - i
	if p == 0 {
		j = d
		goto a
	}
	e = e + i
	f = f + i
	k = p
	goto b
k:
	q = 1
	goto l
}
func Fn8280(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, d, t, u, v, w, x, y int32
	var z, A, f, B, C, D, E, F, G, H, e, I, J, K, L, N int32
	var O, P, Q, g, h, R, S, T, U, V, W, X, Y, i, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao int32
	_ = R
	k = m.G1
	if k == 2 {
		goto b
	}
	c = l0
c:
	s = m.G1
	d = 0
	t = m.G1
	u = m.G1
	if u == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(base.B2i32(s == d)&(c&1) == d)&(base.B2i32(t == d)|base.B2i32(f == 0)) != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
h:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + j
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = c
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + j
	m.StepsLeft = b
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto c
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	f = A
	goto e
f:
	B = m.G1
	if B == 2 {
		goto i
	}
	e = c
j:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto k
	}
	g = 0
l:
	if base.B2i32(I == 0)|base.B2i32(g == 0) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ae = m.G1
	if ae == 1 {
		goto h
	}
	goto g
i:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	e = H
	goto j
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + i
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + i
	goto a
k:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto l
m:
	h = 0
	m.StepsLeft = b - 1
	R = Fn7510(m, e, h)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	goto n
	goto a
}
func Fn8291(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	_ = v
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	v = Fn8295(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn8359(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, g, w, x, h, c, y, z, A, B int32
	var C, i, D, E, j, k, F, G, H, I, J, K, L, l, N, O int32
	var d, P, Q, R, e, f, S, n, T, U, V, W, X, Y, Z, aa int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	p = m.G1
	if p == 2 {
		goto a
	}
	g = 0
b:
	w = m.G1
	if w != 0 {
	}
	x = m.G1
	h = 0
	if base.B2i32(x == h)|base.B2i32(g == h) != 0 {
		goto c
	}
d:
	af = m.G1
	if af == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = v
	goto b
c:
	c = 0
	y = m.G1
	if y == 2 {
		goto g
	}
	j = c
	k = c
h:
	F = m.G1
	if F == 2 {
		goto i
	}
	l = c
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	e = j
	f = k
l:
	S = m.G1
	n = 0
	if base.B2i32(S == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	U = m.G1
	if U == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 1 {
		goto f
	}
	goto d
g:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = E
	k = D
	goto h
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	goto p
i:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto j
k:
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Q = Fn5318(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn10014(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e = P
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn5099(m, e, 25267237, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8360(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, g, w, x, h, c, y, z, A, B int32
	var C, i, D, E, j, k, F, G, H, I, J, K, L, l, N, O int32
	var d, P, Q, R, e, f, S, n, T, U, V, W, X, Y, Z, aa int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	p = m.G1
	if p == 2 {
		goto a
	}
	g = 0
b:
	w = m.G1
	if w != 0 {
	}
	x = m.G1
	h = 0
	if base.B2i32(x == h)|base.B2i32(g == h) != 0 {
		goto c
	}
d:
	af = m.G1
	if af == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = v
	goto b
c:
	c = 0
	y = m.G1
	if y == 2 {
		goto g
	}
	j = c
	k = c
h:
	F = m.G1
	if F == 2 {
		goto i
	}
	l = c
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	e = j
	f = k
l:
	S = m.G1
	n = 0
	if base.B2i32(S == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	U = m.G1
	if U == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 1 {
		goto f
	}
	goto d
g:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = E
	k = D
	goto h
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	goto p
i:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto j
k:
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Q = Fn5318(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn10014(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e = P
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn5099(m, e, 25267237, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn8396(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn8395(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return c
}
func Fn8428(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[91])) = l0
c:
	m.G0 = b + 16
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e == 0 {
		goto e
	}
	g = e
f:
	*(*int32)(unsafe.Add(a, uint32(g+300))) = l0
	goto c
a:
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	j = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if j != l {
		goto d
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(f+28)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = o
	goto f
}
func Fn8429(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[92])) = l0
c:
	m.G0 = b + 16
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e == 0 {
		goto e
	}
	g = e
f:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = l0
	goto c
a:
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	j = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if j != l {
		goto d
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(f+28)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = o
	goto f
}
func Fn8430(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, c, d, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[93])) = l0
c:
	m.G0 = b + 16
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e == 0 {
		goto e
	}
	g = e
f:
	*(*int32)(unsafe.Add(a, uint32(g+308))) = l0
	goto c
a:
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	j = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if j != l {
		goto d
	}
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(f+28)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	g = o
	goto f
}
func Fn8433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & -131078
	return
a:
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d&1677197312 | l1&-1677197313
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 131072
	return
}
func Fn8486(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn8491(m, c, 4055)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn8493(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn8491(m, c, 4063)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn8494(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn8491(m, c, 4064)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn8510(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn8491(m, c, 4069)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn8524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, h, i, j, d, k, l, n, o, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c+28)))
		h = *(*int32)(unsafe.Add(a, uint32(g+12)))
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(h+320))) = uint8(i)
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+120)))
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	if d != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(d+28)))
		l = *(*int32)(unsafe.Add(a, uint32(k+12)))
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l+320))) = uint8(n)
	} else {
	}
	if j == 10 {
		o = *(*int32)(unsafe.Add(a, uint32(b+264)))
		if o != 3 {
			e = 6
		} else {
			e = 0
		}
		f = e
	} else {
		f = 0
	}
	return f
}
func Fn8554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, x, e, y, z, A, B, C, D, E, F int32
	var g, h, G, H, I, J, K, L, N, c, O, P, Q, R, S, T int32
	var U, i, V, W, j, d, X, k, Y, Z, l, n, f, aa, o, ab int32
	var ac, ad, ae, af, ag, p, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, q, at, au, av, aw, ax int32
	r = m.G1
	if r == 2 {
		goto b
	}
	e = l1
c:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto d
	}
	g = 0
e:
	if base.B2i32(y == 0)|base.B2i32(g == 0) != 0 {
		goto f
	}
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto c
i:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + q
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = e
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + q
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
	g = F
	goto e
f:
	h = 0
	G = m.G1
	if G == 2 {
		goto j
	}
	c = e
k:
	O = m.G1
	if O == 2 {
		goto l
	}
	i = h
m:
	V = m.G1
	W = m.G1
	if W != 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto o
	}
p:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = Z
q:
	if l != 0 {
		goto r
	}
	n = 1
s:
	f = 0
	aa = m.G1
	if base.B2i32(aa == f)|base.B2i32(i == f) != 0 {
		goto t
	}
	o = f
u:
	if o != 0 {
		goto v
	}
a:
	am = m.G1
	if am == 1 {
		goto i
	}
	goto g
j:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	c = N
	goto k
w:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + p
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + p
	goto a
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i = U
	goto m
n:
	l = h
	goto q
o:
	d = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X | 2
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if k != 0 {
		d = k
		goto x
	}
	goto p
r:
	n = V
	goto s
t:
	o = n
	goto u
v:
	m.StepsLeft = b - 1
	Fn11529(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto w
	}
	goto a
h:
	m.StepsLeft = b
	return 2
}
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn8569(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn8586(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5732(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn8612(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, E, f, F, G, H, I int32
	var J int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + f
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn8582(m)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b
	return z
}
func Fn8627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var g, t, I, J, u, aC, K, aD, aE, h, L, c, aF, N, i, O int32
	var P, v, e, aG, Q, R, S, w, j, T, U, V, aH, k, x, W int32
	var aI, X, Y, aJ, Z, y, aa, z, ab, ac, ad, ae, af, ag, A, l int32
	var n, o, ah, B, aK, ai, aL, aM, p, aj, d, aN, ak, q, al, am int32
	var C, f, aO, an, ao, ap, D, r, aq, ar, as, aP, s, E, at, aQ int32
	var au, av, aR, aw, F, ax, G, ay, az, aA, aB, H, aS, aT int32
	if 4 <= uint32(l2) {
		g = l0 + 4
		t = l1
		I = l2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = 0
			u = l0 + 2504
			aC = *(*int32)(unsafe.Add(a, uint32(u)))
			K = aC - 1
			*(*int32)(unsafe.Add(a, uint32(u))) = K
			if J < K {
				aD = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
				z = aD
			} else {
				*(*int32)(unsafe.Add(a, uint32(u))) = 624
				aE = *(*int32)(unsafe.Add(a, uint32(g)))
				h = J
				L = aE
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					c = g + h
					aF = *(*int32)(unsafe.Add(a, uint32(c+1588)))
					N = c + 4
					i = *(*int32)(unsafe.Add(a, uint32(N)))
					O = 1
					*(*int32)(unsafe.Add(a, uint32(c))) = aF ^ (0-i&O)&-1727483681 ^ int32(uint32(i&2147483646|L&-2147483648)>>(uint(O)%32))
					if h == 904 {
						break
					}
					aJ = *(*int32)(unsafe.Add(a, uint32(c+1592)))
					Z = 8
					y = *(*int32)(unsafe.Add(a, uint32(c+Z)))
					aa = 1
					*(*int32)(unsafe.Add(a, uint32(N))) = aJ ^ (0-y&aa)&-1727483681 ^ int32(uint32(y&2147483646|i&-2147483648)>>(uint(aa)%32))
					h = h + Z
					L = y
					continue
					break
				}
				P = i
				v = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					e = c + v
					aG = *(*int32)(unsafe.Add(a, uint32(e-904)))
					Q = 0
					R = 8
					S = e + R
					w = *(*int32)(unsafe.Add(a, uint32(S)))
					j = 1
					T = -1727483681
					U = 2147483646
					V = -2147483648
					*(*int32)(unsafe.Add(a, uint32(e+4))) = aG ^ (Q-w&j)&T ^ int32(uint32(w&U|P&V)>>(uint(j)%32))
					aH = *(*int32)(unsafe.Add(a, uint32(e-900)))
					k = *(*int32)(unsafe.Add(a, uint32(e+12)))
					*(*int32)(unsafe.Add(a, uint32(S))) = aH ^ (Q-k&j)&T ^ int32(uint32(k&U|w&V)>>(uint(j)%32))
					x = v + R
					if x != 1584 {
						P = k
						v = x
						continue
					}
					break
					break
				}
				W = c + x
				aI = *(*int32)(unsafe.Add(a, uint32(W-904)))
				X = *(*int32)(unsafe.Add(a, uint32(g)))
				Y = 1
				*(*int32)(unsafe.Add(a, uint32(W+4))) = aI ^ (0-X&Y)&-1727483681 ^ int32(uint32(X&2147483646|k&-2147483648)>>(uint(Y)%32))
				z = g
			}
			*(*int32)(unsafe.Add(a, uint32(l0+2500))) = z + 4
			ab = *(*int32)(unsafe.Add(a, uint32(z)))
			ac = int32(uint32(ab)>>11) ^ ab
			ad = ac<<7&-1658038656 ^ ac
			ae = ad<<15&-272236544 ^ ad
			*(*int32)(unsafe.Add(a, uint32(t))) = int32(uint32(ae)>>18) ^ ae
			af = 4
			ag = t + af
			A = I - af
			if 3 < uint32(A) {
				t = ag
				I = A
				continue
			}
			break
			break
		}
		l = ag
		n = A
	} else {
		l = l1
		n = l2
	}
	if n == 0 {
	} else {
		o = l0 + 4
		ah = 0
		B = l0 + 2504
		aK = *(*int32)(unsafe.Add(a, uint32(B)))
		ai = aK - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = ai
		if ah < ai {
			aL = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
			G = aL
		} else {
			*(*int32)(unsafe.Add(a, uint32(B))) = 624
			aM = *(*int32)(unsafe.Add(a, uint32(o)))
			p = ah
			aj = aM
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = o + p
				aN = *(*int32)(unsafe.Add(a, uint32(d+1588)))
				ak = d + 4
				q = *(*int32)(unsafe.Add(a, uint32(ak)))
				al = 1
				*(*int32)(unsafe.Add(a, uint32(d))) = aN ^ (0-q&al)&-1727483681 ^ int32(uint32(q&2147483646|aj&-2147483648)>>(uint(al)%32))
				if p == 904 {
					break
				}
				aR = *(*int32)(unsafe.Add(a, uint32(d+1592)))
				aw = 8
				F = *(*int32)(unsafe.Add(a, uint32(d+aw)))
				ax = 1
				*(*int32)(unsafe.Add(a, uint32(ak))) = aR ^ (0-F&ax)&-1727483681 ^ int32(uint32(F&2147483646|q&-2147483648)>>(uint(ax)%32))
				p = p + aw
				aj = F
				continue
				break
			}
			am = q
			C = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = d + C
				aO = *(*int32)(unsafe.Add(a, uint32(f-904)))
				an = 0
				ao = 8
				ap = f + ao
				D = *(*int32)(unsafe.Add(a, uint32(ap)))
				r = 1
				aq = -1727483681
				ar = 2147483646
				as = -2147483648
				*(*int32)(unsafe.Add(a, uint32(f+4))) = aO ^ (an-D&r)&aq ^ int32(uint32(D&ar|am&as)>>(uint(r)%32))
				aP = *(*int32)(unsafe.Add(a, uint32(f-900)))
				s = *(*int32)(unsafe.Add(a, uint32(f+12)))
				*(*int32)(unsafe.Add(a, uint32(ap))) = aP ^ (an-s&r)&aq ^ int32(uint32(s&ar|D&as)>>(uint(r)%32))
				E = C + ao
				if E != 1584 {
					am = s
					C = E
					continue
				}
				break
				break
			}
			at = d + E
			aQ = *(*int32)(unsafe.Add(a, uint32(at-904)))
			au = *(*int32)(unsafe.Add(a, uint32(o)))
			av = 1
			*(*int32)(unsafe.Add(a, uint32(at+4))) = aQ ^ (0-au&av)&-1727483681 ^ int32(uint32(au&2147483646|s&-2147483648)>>(uint(av)%32))
			G = o
		}
		*(*int32)(unsafe.Add(a, uint32(l0+2500))) = G + 4
		ay = *(*int32)(unsafe.Add(a, uint32(G)))
		az = int32(uint32(ay)>>11) ^ ay
		aA = az<<7&-1658038656 ^ az
		aB = aA<<15&-272236544 ^ aA
		H = int32(uint32(aB)>>18) ^ aB
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
		if n == 1 {
		} else {
			aS = int32(uint32(H) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(aS)
			if n == 2 {
			} else {
				aT = int32(uint32(H) >> 16)
				*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aT)
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn8632(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5732(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn8639(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, A int32
	var e, B, C, D, E, F, G, H, d, I, J, K, L, N, O, P int32
	var Q, f, R, S, g, T, U, V, W, X, Y, h, Z, aa, ab, ac int32
	var ad, i, ae, j, af, ag, ah, ai, aj, ak, k, al, am, an, ao, ap int32
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
c:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(t == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	j = c
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto c
i:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + k
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + k
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto e
f:
	B = m.G1
	if B == 2 {
		goto j
	}
	d = c
k:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto l
	}
	f = 0
m:
	if base.B2i32(I == 0)|base.B2i32(f == 0) != 0 {
		goto n
	}
	g = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ae = m.G1
	if ae == 1 {
		goto i
	}
	j = i
	goto g
j:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	d = H
	goto k
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + h
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + h
	i = 0
	goto a
l:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Q
	goto m
n:
	m.StepsLeft = b - 1
	R = Fn9952(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	g = R
	goto o
p:
	i = g
	goto a
h:
	m.StepsLeft = b
	return j
}
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn8658(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn8676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn8687(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn8699(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn8789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, j, k, s, b, d, t, e, f, l, u, v, n, g, o int32
	var p, q, r int32
	h = 0
	i = l3 - l1
	if h <= i {
		goto b
	}
c:
	m.StepsLeft = a
	return -1
b:
	j = 1
	k = l1 - j
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	b = l2
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if s != t {
		goto e
	}
	if k != 0 {
		goto f
	}
a:
	p = 0
g:
	if p == 0 {
		m.StepsLeft = a
		return 0 - d
	}
e:
	q = 2
	r = d - q
	if 1 < i+2+r {
		b = b + q
		d = r
		goto d
	}
	goto c
f:
	e = l0 + j
	f = b + 1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	n = u - v
	if n != 0 {
		p = n
		goto g
	}
	g = 1
	o = l - g
	if o != 0 {
		e = e + g
		f = f + g
		l = o
		goto h
	}
	goto a
	goto a
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, j, k, s, b, d, t, e, f, l, u, v, n, g, o int32
	var p, q, r int32
	h = 0
	i = l3 - l1
	if h <= i {
		goto b
	}
c:
	m.StepsLeft = a
	return -1
b:
	j = 1
	k = l1 - j
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	b = l2
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if s != t {
		goto e
	}
	if k != 0 {
		goto f
	}
a:
	p = 0
g:
	if p == 0 {
		m.StepsLeft = a
		return 0 - d
	}
e:
	q = 4
	r = d - q
	if 3 < i+4+r {
		b = b + q
		d = r
		goto d
	}
	goto c
f:
	e = l0 + j
	f = b + 1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	n = u - v
	if n != 0 {
		p = n
		goto g
	}
	g = 1
	o = l - g
	if o != 0 {
		e = e + g
		f = f + g
		l = o
		goto h
	}
	goto a
	goto a
}
func Fn8870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, E, F, G, H, I, J, K, L, y, g, N, O, P, Q, R int32
	var d, S, T, U, V, W, X, c, h, l, z, A, u, Y, Z, aa int32
	var ab, ac, ad, ae, i, af, ag, B, ah, ai, v, e, aj, ak, n, al int32
	var C, am, an, j, ao, ap, k, aq, ar, D, as, o, at, au, av, w int32
	var aw, ax, ay, p, q, r, s, t, az, aA, aB, aC, aD, aE, f, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	x = 0
	E = m.G1
	F = m.G1
	if F == 2 {
		goto d
	}
	y = x
e:
	if base.B2i32(E == x)|base.B2i32(y == 0) != 0 {
		goto f
	}
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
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
	y = L
	goto e
f:
	g = 0
	N = m.G1
	if N == 2 {
		goto j
	}
	c = 1
	h = 25256329
	l = g
	z = g
	A = g
	u = g
k:
	Y = m.G1
	if Y == 2 {
		goto l
	}
	i = g
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	v = z
	e = A
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	n = v
q:
	al = m.G1
	C = 0
	if base.B2i32(al == C)|base.B2i32(i == C) != 0 {
		goto r
	}
	j = n
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	k = u
u:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	o = h
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	w = c
y:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
b:
	ay = m.G1
	if ay == 0 {
		goto A
	}
c:
	aI = m.G1
	if aI == 1 {
		goto i
	}
	goto g
j:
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
	c = S
	h = X
	l = T
	z = U
	A = V
	u = W
	goto k
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	goto c
l:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	goto m
n:
	ag = m.G0
	B = ag - 16
	m.G0 = B
	m.StepsLeft = b - 1
	ah = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = base.B2i32(ai == 2)
	e = B
	goto o
p:
	if v != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[94]))
	if int32(uint32(ak)>>(uint(c)%32))&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	n = e + 12
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn11179(m, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = c
		q = h
		r = n
		s = u
		t = 0
		goto a
	}
	j = am
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = ap
	goto u
v:
	m.StepsLeft = b - 1
	ar = Fn5107(m, 0, j, k, h, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	as = m.G1
	if as == D {
		p = c
		q = h
		r = j
		s = k
		t = D
		goto a
	}
	o = ar
	goto w
x:
	m.StepsLeft = b - 1
	au = Fn5113(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		p = c
		q = o
		r = j
		s = k
		t = 2
		goto a
	}
	w = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn5112(m, o, w)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = w
		q = o
		r = j
		s = k
		t = 3
		goto a
	}
	goto b
A:
	m.G0 = e + 16
	goto c
h:
	m.StepsLeft = b
	return 0
}
func Fn8881(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn8919(m, c, 47)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn8904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn8923(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn8906(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 1
	m.StepsLeft = b - 1
	x = Fn8923(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn8939(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, A, d, B, C, D, E, F, G, H, h int32
	var I, J, i, f, K, L, N, O, P, j, Q, R, c, k, S, T int32
	var U, V, W, X, Y, g, Z, aa, ab, ac, l, e, n, ad, o, ae int32
	var p, af, ag, ah, ai, q, aj, r, ak, al, am, an, ao, ap, s, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, t, aA, aB, aC, aD, aE int32
	_ = ai
	u = m.G1
	if u == 2 {
		goto d
	}
	d = l0
e:
	B = m.G1
	if B == 2 {
		goto f
	}
	h = 0
g:
	I = m.G1
	if I|d != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	d = A
	goto e
j:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + t
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = d
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + t
	m.StepsLeft = b
	return
f:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	h = H
	goto g
h:
	J = m.G1
	i = 0
	if base.B2i32(J == i)|base.B2i32(h == i) != 0 {
		goto k
	}
l:
	au = m.G1
	if au == 0 {
		goto m
	}
b:
	goto i
k:
	f = 0
	K = m.G1
	if K == 2 {
		goto n
	}
	c = d
	k = f
o:
	S = m.G1
	if S == 2 {
		goto p
	}
	g = f
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	e = k
	n = f
s:
	ad = m.G1
	o = 0
	if n&base.B2i32(ad == o) == o {
		goto t
	}
u:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
a:
	at = m.G1
	if at == 1 {
		goto j
	}
	goto l
n:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = Q
	k = R
	goto o
c:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = r
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 8
	goto a
p:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Y
	goto q
r:
	if c == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12770(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn12770(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn12770(m, ac)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c+392)))
	e = l
	n = base.B2i32(l == 0)
	goto s
t:
	ae = m.G1
	p = 0
	if base.B2i32(ae == p)|base.B2i32(g == p) != 0 {
		goto w
	}
x:
	ag = m.G1
	if ag == 0 {
		goto y
	}
z:
	goto u
w:
	m.StepsLeft = b - 1
	Fn8938(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		r = 0
		goto c
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
	goto z
v:
	m.StepsLeft = b - 1
	ai = Fn9054(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	aj = m.G1
	if aj == q {
		r = q
		goto c
	}
	goto a
m:
	m.StepsLeft = b - 1
	Fn12771(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
	goto b
}
func Fn8941(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var h, a, d, k, l, e, i, n, f, o, p, g, j int32
	h = 0
	if l0 == h {
		m.StepsLeft = c
		return 0
	}
	a = l0
	d = h
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		k = *(*int32)(unsafe.Add(b, uint32(a)))
		if k != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(a+8)))
			e = l + 400
		} else {
			e = 400
		}
		i = *(*int32)(unsafe.Add(b, uint32(a+100)))
		if i != 0 {
			n = *(*int32)(unsafe.Add(b, uint32(a+104)))
			f = n + (e - i)
		} else {
			f = e
		}
		o = *(*int32)(unsafe.Add(b, uint32(a+56)))
		if o != 0 {
			p = *(*int32)(unsafe.Add(b, uint32(a+48)))
			g = p<<3 + f
		} else {
			g = f
		}
		j = *(*int32)(unsafe.Add(b, uint32(a+392)))
		if j != 0 {
			a = j
			d = g + d
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return g + d
}
func Fn8946(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, v, f, w, k, d, x, g, y, l, n, o, z, A, p int32
	var q, h, e, r, s, B, C, t, u, i int32
	j = 0
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	switch v - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		s = 24
		goto b
	case 3:
		goto j
	case 4, 5:
		goto k
	default:
		i = j
	}
c:
	m.StepsLeft = a
	return i
j:
	u = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if u != 0 {
		c = u
		goto a
	}
	i = j
	goto c
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c+5))))
	if C&8 != 0 {
		goto l
	}
	t = -209
m:
	m.StepsLeft = a
	return t
b:
	B = *(*int32)(unsafe.Add(b, uint32(c+s)))
	c = B
	goto a
i:
	s = 8
	goto b
k:
	f = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(f+4)))
	k = 0
	d = w
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	switch x - 4 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		o = 24
		goto e
	case 3:
		goto q
	case 4, 5:
		goto r
	default:
		h = k
	}
f:
	e = h
g:
	if e != 0 {
		i = e
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f+8)))
	if r != 0 {
		f = r
		goto n
	}
	m.StepsLeft = a
	return 0
q:
	q = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if q != 0 {
		d = q
		goto d
	}
	h = k
	goto f
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+5))))
	if A&8 != 0 {
		goto s
	}
	p = -209
t:
	e = p
	goto g
e:
	z = *(*int32)(unsafe.Add(b, uint32(d+o)))
	d = z
	goto d
p:
	o = 8
	goto e
r:
	g = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g+4)))
	m.StepsLeft = a - 1
	l = Fn8946(m, y)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		h = l
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(g+8)))
	if n != 0 {
		g = n
		goto u
	}
	e = 0
	goto g
s:
	p = 0
	goto t
l:
	t = 0
	goto m
}
func Fn8980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var c, k, d, e, f, l, n, o, g, q, b, h, i, r, p int32
	_ = q
	c = 0
	k = l0 + 4
	d = *(*int32)(unsafe.Add(j, uint32(l0)))
	if d != 0 {
		e = d
		f = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = e + f
			n = 1
			o = int32(uint32(l) >> (uint(n) % 32))
			g = *(*int32)(unsafe.Add(j, uint32(k+(l<<2|4))))
			q = base.B2i32(uint32(g) < uint32(l1))
			if uint32(g) < uint32(l1) {
				b = o + n
			} else {
				b = f
			}
			if uint32(g) < uint32(l1) {
				h = e
			} else {
				h = o
			}
			if uint32(b) < uint32(h) {
				e = h
				f = b
				continue
			}
			break
			break
		}
		i = b
	} else {
		i = c
	}
	if uint32(i) < uint32(d) {
		r = *(*int32)(unsafe.Add(j, uint32(k+i<<3)))
		p = base.B2i32(uint32(r) <= uint32(l1))
	} else {
		p = c
	}
	m.StepsLeft = a
	return p
}
func Fn9052(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, c, d, n, i, e, f, o, p, j, k, l, g int32
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c-d != n-i {
		g = 1
		goto a
	}
	if uint32(d) < uint32(c) {
		goto c
	}
b:
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	e = d
	f = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = o - p
	if j != 0 {
		g = j
		goto a
	}
	k = 1
	l = e + k
	if l != c {
		e = l
		f = f + k
		goto d
	}
	goto b
	goto b
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, i, c, f, j, k, g, l, h, n, o int32
	d = l1 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= e {
		i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		c = i
		f = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(l2+j<<2)))
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			g = f + 1
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if g < l {
				c = c + 4
				f = g
				continue
			}
			break
			break
		}
	} else {
		if e != 1 {
		} else {
			h = l1 + 16
			n = *(*int32)(unsafe.Add(a, uint32(h)))
			o = *(*int32)(unsafe.Add(a, uint32(l2+n<<2)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn9107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, k, r, e, B, g, f, i, s, t, u, v, C, h, D int32
	var w, E, F, l, x, G, j, y, H, I, n, d, z, J, o, K int32
	var A, p, L, N, O, P, Q, R int32
	m.StepsLeft = b - 1
	c = Fn12768(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	k = c + 12
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	r = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	e = l1 - l0
	if q < e {
		goto g
	}
h:
	n = 0
c:
	if n != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R | 1
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = B - g
	i = f + e
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = 0
	if base.B2i32(i < 24)&base.B2i32(s <= t) == t {
		goto j
	}
	x = g + f
	if e != 0 {
		goto k
	}
l:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
d:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = I + f + e
	goto h
b:
	y = j + f
	if e != 0 {
		goto m
	}
n:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+y))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	goto d
j:
	u = i + 16
	if u <= s {
		goto o
	}
	if c+20 == g {
		goto p
	}
	w = i + 17
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	F = Fn12767(m, w)
	a = m.M
	b = m.StepsLeft
	l = F
r:
	if l != 0 {
		j = l
		goto b
	}
	n = -5
	goto c
o:
	v = g + f
	if e != 0 {
		goto s
	}
t:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(C)
	goto d
s:
	base.MemoryCopy(m, v, l0, e)
	goto t
p:
	m.StepsLeft = b - 1
	h = Fn12767(m, i+17)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto u
	}
	if f <= 0 {
		j = h
		goto b
	}
	if f != 0 {
		goto v
	}
w:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(D)
	j = h
	goto b
u:
	n = -5
	goto c
v:
	base.MemoryCopy(m, h, g, f)
	goto w
q:
	m.StepsLeft = b - 1
	E = Fn12773(m, g, w)
	a = m.M
	b = m.StepsLeft
	l = E
	goto r
k:
	base.MemoryCopy(m, x, l0, e)
	goto l
m:
	base.MemoryCopy(m, y, l0, e)
	goto n
i:
	if c == 0 {
		goto e
	}
	d = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(z-8) {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn9066(m, K)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		d = A
		goto x
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9066(m, Q)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	P = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12770(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn9066(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9066(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	p = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if p == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn12770(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, p)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	switch z {
	case 0:
	case 1:
		goto D
	default:
		goto a
	case 4:
		goto A
	case 5:
		goto C
	case 6:
		goto B
	case 7:
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if J == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		goto a
	}
	if o == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12770(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn9267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn9268(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn9280(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn9281(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn9346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9359(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5728(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9362(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, e, w, x, y, z, A, B, C, D int32
	var j, k, E, F, G, H, I, c, J, K, L, N, f, g, h, i int32
	var O, P, Q, R, S, T, U, V, l, n, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an, o, ao, ap int32
	var aq, ar, as int32
	_ = W
	p = m.G1
	if p == 2 {
		goto b
	}
	e = l0
c:
	w = m.G1
	x = m.G1
	if x == 2 {
		goto d
	}
	j = 0
e:
	if base.B2i32(w == 0)|base.B2i32(j == 0) != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto c
h:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = an + o
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = e
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + o
	m.StepsLeft = b
	return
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
	k = 0
	E = m.G1
	if E == 2 {
		goto i
	}
	f = e
	g = 4456
	h = 4457
	i = k
j:
	O = m.G1
	P = m.G1
	if P == 2 {
		goto k
	}
	l = k
l:
	if base.B2i32(O == 0)|base.B2i32(l == 0) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ai = m.G1
	if ai == 1 {
		goto h
	}
	goto g
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = J
	g = K
	h = L
	i = N
	goto j
o:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 16
	goto a
k:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = V
	goto l
m:
	n = 1
	m.StepsLeft = b - 1
	W = Fn9519(m, f, g, h, i, n)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == n {
		goto o
	}
	goto n
	goto a
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5739(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9403(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, d int32
	var v, w, e, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	_ = x
	g = m.G1
	if g == 2 {
		goto c
	}
	c = l0
d:
	o = m.G1
	if o == 2 {
		goto e
	}
	d = 0
f:
	v = m.G1
	if v == 0 {
		goto g
	}
h:
	w = m.G1
	e = 0
	if base.B2i32(w == e)|base.B2i32(d == e) != 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto d
j:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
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
	d = u
	goto f
g:
	if 65 <= uint32(c) {
		goto k
	}
	switch c - 9 {
	case 0, 10:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[95]))) = 0
b:
	goto h
k:
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[54])) = 28
	goto b
i:
	m.StepsLeft = b - 1
	x = Fn12460(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto j
	}
	goto a
	goto a
}
func Fn9459(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, e, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 5 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		c = int32(int64(f) + int64(int32(12)<<(uint(b)%32)))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[86])))
			d = g << 2
			if d == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), d)
			}
		}
	}
	e = l0 + 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = h + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	return
}
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, g, j, l, d, h, e, n, k, o, b, f int32
	i = l2 << 2
	if i == 0 {
		f = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(j) <= uint32(g) {
		f = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = l + g*12
	h = g + 1
	e = l1
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != -1 {
		goto c
	}
	b = e
d:
	if uint32(j) <= uint32(h) {
		f = b
		goto a
	}
	if b != i+l1 {
		d = d + 12
		h = h + 1
		e = b
		goto b
	}
	f = b
a:
	m.StepsLeft = c
	return (f - l1) >> 2
c:
	k = 4
	o = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	b = e + k
	goto d
}
func Fn9489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, g, j, k, d, h, e, l, n, b, f int32
	i = l2 << 2
	if i == 0 {
		f = l1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(j) <= uint32(g) {
		f = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = k + g*12
	h = g + 1
	e = l1
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != -1 {
		goto c
	}
	b = e
d:
	if uint32(j) <= uint32(h) {
		f = b
		goto a
	}
	if b != i+l1 {
		d = d + 12
		h = h + 1
		e = b
		goto b
	}
	f = b
a:
	m.StepsLeft = c
	return (f - l1) >> 2
c:
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	b = e + 4
	goto d
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	r := m.M
	var d, e, f, k, b, c, l, n, o, g, h, i, p, q, j int32
	d = 0
	if l2 == d {
		j = d
		goto a
	}
	e = l0
	f = l1
	k = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(r, uint32(e))))
	c = int32(*(*uint8)(unsafe.Add(r, uint32(f))))
	if c != 0 {
		goto c
	}
	l = 0
d:
	if l == 0 {
		goto e
	}
	if uint32((b-65)&255) < 26 {
		goto f
	}
	g = b
g:
	if uint32((c-65)&255) < 26 {
		goto h
	}
	h = c
i:
	if g == h&255 {
		goto j
	}
	if base.I32_extend8_s(h) < base.I32_extend8_s(g) {
		goto k
	}
	q = -1
l:
	j = q
a:
	m.StepsLeft = a
	return j
c:
	l = b
	goto d
e:
	if c&255 != 0 {
		goto m
	}
	n = 0
n:
	if b != 0 {
		goto o
	}
	o = n
p:
	m.StepsLeft = a
	return o
m:
	n = -1
	goto n
o:
	o = 1
	goto p
f:
	g = b | 32
	goto g
h:
	h = c | 32
	goto i
j:
	i = 1
	p = k - i
	if p == 0 {
		j = d
		goto a
	}
	e = e + i
	f = f + i
	k = p
	goto b
k:
	q = 1
	goto l
}
func Fn9507(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, e, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 5 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		c = int32(int64(f) + int64(int32(8)<<(uint(b)%32)))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[86])))
			d = g << 2
			if d == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), d)
			}
		}
	}
	e = l0 + 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = h + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	return
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, i, j, l, d, h, e, n, k, o, b, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(i) <= uint32(g) {
		f = l1
		goto a
	}
	j = l2 << 2
	if j == 0 {
		f = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = l + g<<3
	h = g + 1
	e = l1
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != -1 {
		goto c
	}
	b = e
d:
	if uint32(i) <= uint32(h) {
		f = b
		goto a
	}
	if b != j+l1 {
		d = d + 8
		h = h + 1
		e = b
		goto b
	}
	f = b
a:
	m.StepsLeft = c
	return (f - l1) >> 2
c:
	k = 4
	o = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	b = e + k
	goto d
}
func Fn9527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var d, e, b, c, h, i, j, k, f, g, l int32
	d = l0
	e = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
	c = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	if c != 0 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	k = 1
	if uint32((b-65)&255) < 26 {
		goto e
	}
	f = b
f:
	if uint32((c-65)&255) < 26 {
		goto g
	}
	g = c
h:
	if f == g&255 {
		d = d + k
		e = e + k
		goto a
	}
	if base.I32_extend8_s(g) < base.I32_extend8_s(f) {
		goto i
	}
	l = -1
j:
	m.StepsLeft = a
	return l
b:
	h = b
	goto c
d:
	if c&255 != 0 {
		goto k
	}
	i = 0
l:
	if b != 0 {
		goto m
	}
	j = i
n:
	m.StepsLeft = a
	return j
k:
	i = -1
	goto l
m:
	j = 1
	goto n
e:
	f = b | 32
	goto f
g:
	g = c | 32
	goto h
i:
	l = 1
	goto j
}
func Fn9613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, c, d, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, g, E, F, G int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 8
	l = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = n
	d = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C + 4
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 8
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
	m.StepsLeft = b - 1
	Fn9614(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn9720(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 {
	case 0:
		a = 25341363
		goto a
	case 1, 2, 3, 4, 5, 6, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto b
	case 7:
		goto c
	case 8:
		goto d
	case 9:
		goto e
	case 10:
		goto f
	case 11:
		goto g
	case 12:
		goto h
	case 13:
		goto i
	case 27:
		goto j
	default:
	}
	if l0 == 127 {
		goto k
	}
b:
	a = 0
a:
	return a
k:
	return 25331406
j:
	return 25281496
c:
	return 25301491
d:
	return 25300505
g:
	return 25172760
h:
	return 25254193
e:
	return 25188727
i:
	return 25221442
f:
	return 25237277
}
func Fn9742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn9553(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn9806(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af int32
	var E, g, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, B, e int32
	var k, F, l, n, ar, as, at, au, av, aw, ax, h, ay, az, o, p int32
	var c, aA, G, aB, aC, H, aD, aE, q, aF, I, aG, aH, C, J, aI int32
	var aJ, K, L, aK, r, s, t, aL, aM, aN, i, aO, D, aP, aQ, u int32
	var aR, aS, aT, v, aU, N, w, x, y, z, A, aV, aW, aX, aY, aZ int32
	var a0, f, a1, a2, a3, O, a4, P, a5, a6, a7, a8, a9, ba, Q, bb int32
	var bc, bd, be, bf int32
	R = m.G1
	if R == 2 {
		goto d
	}
	j = l0
e:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto f
	}
	E = 0
g:
	if base.B2i32(Y == 0)|base.B2i32(E == 0) != 0 {
		goto h
	}
	P = j
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	j = X
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Q
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Q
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
	g = 0
	ag = m.G1
	if ag == 2 {
		goto l
	}
	B = j
	e = 16
	k = g
	F = g
	l = g
	n = g
m:
	ar = m.G1
	if ar == 2 {
		goto n
	}
	h = g
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	p = B
	c = F
q:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)|base.B2i32(h == G) != 0 {
		goto r
	}
	H = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	q = H
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	r = q
	s = l
	t = n
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	i = r
A:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	D = base.B2i32(k == 0)
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	u = i
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	v = u
b:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto k
	}
	P = O
	goto i
l:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = al
	e = aq
	k = am
	F = an
	l = ao
	n = ap
	goto m
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = A
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	O = 0
	goto c
n:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto o
p:
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	p = o + 12
	c = o
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn9649(m, p)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = p
		x = e
		y = l
		z = n
		A = 0
		goto a
	}
	H = aB
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aE
	goto u
v:
	m.StepsLeft = b - 1
	Fn9654(m, q)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		w = q
		x = e
		y = l
		z = n
		A = I
		goto a
	}
	goto w
x:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = C + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if aI&32 != 0 {
		goto J
	}
	K = J
K:
	if k != 0 {
		goto L
	}
	L = c + 8
M:
	aK = *(*int32)(unsafe.Add(a, uint32(C+12)))
	r = aK
	s = K
	t = L
	goto y
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto K
L:
	L = 0
	goto M
z:
	m.StepsLeft = b - 1
	aM = Fn4270(m, s, r, t, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = r
		x = e
		y = s
		z = t
		A = 2
		goto a
	}
	i = aM
	goto A
B:
	D = e
	goto C
D:
	if D != 0 {
		v = i
		goto b
	}
	if i != 2 {
		v = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = aQ
	goto E
F:
	m.StepsLeft = b - 1
	Fn4277(m, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = u
		x = D
		y = s
		z = t
		A = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 16
	if v == 2 {
		goto N
	}
	N = v
O:
	O = N
	goto c
N:
	N = 1
	goto O
j:
	m.StepsLeft = b
	return P
}
func Fn9807(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, W, X, j, Y, Z, aa, ab, ac, ad, ae, af int32
	var E, g, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, B, e int32
	var k, F, l, n, ar, as, at, au, av, aw, ax, h, ay, az, o, p int32
	var c, aA, G, aB, aC, H, aD, aE, q, aF, I, aG, aH, C, J, aI int32
	var aJ, K, L, aK, r, s, t, aL, aM, aN, i, aO, D, aP, aQ, u int32
	var aR, aS, aT, v, aU, N, w, x, y, z, A, aV, aW, aX, aY, aZ int32
	var a0, f, a1, a2, a3, O, a4, P, a5, a6, a7, a8, a9, ba, Q, bb int32
	var bc, bd, be, bf int32
	R = m.G1
	if R == 2 {
		goto d
	}
	j = l0
e:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto f
	}
	E = 0
g:
	if base.B2i32(Y == 0)|base.B2i32(E == 0) != 0 {
		goto h
	}
	P = j
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	j = X
	goto e
k:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + Q
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + Q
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
	g = 0
	ag = m.G1
	if ag == 2 {
		goto l
	}
	B = j
	e = -8
	k = g
	F = g
	l = g
	n = g
m:
	ar = m.G1
	if ar == 2 {
		goto n
	}
	h = g
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	p = B
	c = F
q:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)|base.B2i32(h == G) != 0 {
		goto r
	}
	H = p
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	q = H
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	r = q
	s = l
	t = n
y:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	i = r
A:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	D = base.B2i32(k == 0)
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	u = i
E:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	aT = m.G1
	if aT == 0 {
		goto H
	}
	v = u
b:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto k
	}
	P = O
	goto i
l:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = al
	e = aq
	k = am
	F = an
	l = ao
	n = ap
	goto m
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = A
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	O = 0
	goto c
n:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto o
p:
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	p = o + 12
	c = o
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn9649(m, p)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		w = p
		x = e
		y = l
		z = n
		A = 0
		goto a
	}
	H = aB
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aE
	goto u
v:
	m.StepsLeft = b - 1
	Fn9654(m, q)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		w = q
		x = e
		y = l
		z = n
		A = I
		goto a
	}
	goto w
x:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = C + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if aI&32 != 0 {
		goto J
	}
	K = J
K:
	if k != 0 {
		goto L
	}
	L = c + 8
M:
	aK = *(*int32)(unsafe.Add(a, uint32(C+12)))
	r = aK
	s = K
	t = L
	goto y
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto K
L:
	L = 0
	goto M
z:
	m.StepsLeft = b - 1
	aM = Fn4270(m, s, r, t, 0, e, 7)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		w = r
		x = e
		y = s
		z = t
		A = 2
		goto a
	}
	i = aM
	goto A
B:
	D = e
	goto C
D:
	if D != 0 {
		v = i
		goto b
	}
	if i != 2 {
		v = i
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = aQ
	goto E
F:
	m.StepsLeft = b - 1
	Fn4277(m, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = u
		x = D
		y = s
		z = t
		A = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 16
	if v == 2 {
		goto N
	}
	N = v
O:
	O = N
	goto c
N:
	N = 1
	goto O
j:
	m.StepsLeft = b
	return P
}
func Fn9867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, H, I, k, J, K, L, N, O, P, Q, R int32
	var s, d, S, T, U, V, W, l, X, Y, Z, t, u, e, aa, ab int32
	var ac, ad, ae, af, ag, f, ah, ai, v, aj, g, c, ak, h, al, w int32
	var am, x, an, ao, ap, i, aq, ar, y, as, j, at, au, n, av, aw int32
	var ax, ay, o, p, q, az, aA, aB, aC, aD, aE, r, aF, aG, aH, z int32
	var aI, A, aJ, aK, aL, aM, aN, aO, B, aP, aQ, aR, aS, aT int32
	C = m.G1
	if C == 2 {
		goto c
	}
	k = l0
d:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto e
	}
	s = 0
f:
	if base.B2i32(J == 0)|base.B2i32(s == 0) != 0 {
		goto g
	}
	A = k
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = I
	goto d
j:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + B
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + B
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
	s = R
	goto f
g:
	d = 0
	S = m.G1
	if S == 2 {
		goto k
	}
	t = d
	u = d
	e = d
l:
	aa = m.G1
	if aa == 2 {
		goto m
	}
	f = d
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	g = t
	c = u
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	h = g
r:
	al = m.G1
	w = 0
	if base.B2i32(al == w)|base.B2i32(f == w) != 0 {
		goto s
	}
t:
	x = h
u:
	an = m.G1
	if an == 0 {
		goto v
	}
	i = x
w:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	j = i
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	n = e
A:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	ax = m.G1
	if ax == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		goto j
	}
	A = z
	goto h
k:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = X
	u = Z
	e = Y
	goto l
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = q
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	z = 0
	goto b
m:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto n
o:
	ai = m.G0
	v = ai - 16
	m.G0 = v
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	g = aj
	c = v
	goto p
q:
	if g != 0 {
		x = g
		goto u
	}
	h = c + 12
	goto r
s:
	m.StepsLeft = b - 1
	Fn11517(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		o = h
		p = e
		q = 0
		goto a
	}
	goto t
v:
	m.StepsLeft = b - 1
	Fn11524(m)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	ap = Fn9530(m, ao)
	a = m.M
	b = m.StepsLeft
	i = ap
	goto w
x:
	m.StepsLeft = b - 1
	ar = Fn4025(m, i)
	a = m.M
	b = m.StepsLeft
	y = 1
	as = m.G1
	if as == y {
		o = i
		p = e
		q = y
		goto a
	}
	j = ar
	goto y
z:
	au = *(*int32)(unsafe.Add(a, _consts[96]))
	n = au
	goto A
B:
	m.StepsLeft = b - 1
	Fn9535(m, n, 4705, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		o = j
		p = n
		q = 2
		goto a
	}
	goto C
D:
	ay = *(*int32)(unsafe.Add(a, _consts[22]))
	if ay == 0 {
		goto E
	}
F:
	m.G0 = c + 16
	z = j
	goto b
E:
	m.StepsLeft = b - 1
	Fn11521(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto F
i:
	m.StepsLeft = b
	return A
}
func Fn9888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, C, e, D, E, F, G, H int32
	_ = v
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	x = m.G1
	if x == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = C + e
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn11114(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9935(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, d, r, s, t, u, v, w, x, y int32
	var e, z, A, B, C, D, E, F, c, G, H, I, J, K, L, N int32
	var f, O, P, g, Q, R, S, T, U, V, W, h, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, i, aj, ak, al, am, an int32
	j = m.G1
	if j == 2 {
		goto b
	}
	d = l0
c:
	r = m.G1
	s = m.G1
	if s == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(r == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = m.G2
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n - 4
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = q
	goto c
i:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + i
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + i
	m.StepsLeft = b
	return 0
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto e
f:
	z = m.G1
	if z == 2 {
		goto j
	}
	c = d
k:
	G = m.G1
	if G == 2 {
		goto l
	}
	f = 0
m:
	O = m.G1
	if O|c != 0 {
		goto n
	}
a:
	ac = m.G1
	if ac == 1 {
		goto i
	}
	goto g
j:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto k
o:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(U))) = W + h
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + h
	goto a
l:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto m
n:
	P = m.G1
	g = 0
	if base.B2i32(P == g)|base.B2i32(f == g) != 0 {
		goto p
	}
q:
	R = m.G1
	if R == 0 {
		goto r
	}
s:
	goto a
p:
	m.StepsLeft = b - 1
	Fn8938(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto o
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	goto s
h:
	m.StepsLeft = b
	return 2
}
func Fn9942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, q, r, j, e, s, k, d, t, f, l, u, n, g, o int32
	var v, w, h, x, i int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+94))))
	if p&32 == 0 {
		goto b
	}
	f = l0
c:
	l = 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if u&1 != 0 {
		goto d
	}
	n = 96
e:
	g = *(*int32)(unsafe.Add(a, uint32(f+n)))
	if g == 2 {
		i = l
		goto a
	}
	o = g + 20
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if v&1 == 0 {
		goto f
	}
	h = o
g:
	if h == 0 {
		i = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = x
a:
	m.StepsLeft = b
	return i
b:
	c = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&8223 != 8194 {
		goto i
	}
	if c == 0 {
		goto j
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if r&8220 != 0 {
		goto k
	}
	k = c
l:
	d = k
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if t&32 == 0 {
		c = d
		goto h
	}
	f = d
	goto c
i:
	m.StepsLeft = b
	return 2
j:
	d = 0
	goto m
k:
	j = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+20)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if s&8220 != 0 {
		j = e
		goto n
	}
	k = e
	goto l
d:
	n = 104
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	h = w
	goto g
}
func Fn9944(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, q, r, j, e, s, k, d, t, f, l, u, n, g, o int32
	var v, w, h, x, i int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+94))))
	if p&32 == 0 {
		goto b
	}
	f = l0
c:
	l = 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if u&1 != 0 {
		goto d
	}
	n = 96
e:
	g = *(*int32)(unsafe.Add(a, uint32(f+n)))
	if g == 2 {
		i = l
		goto a
	}
	o = g + 20
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if v&1 == 0 {
		goto f
	}
	h = o
g:
	if h == 0 {
		i = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	i = x
a:
	m.StepsLeft = b
	return i
b:
	c = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&8223 != 8194 {
		goto i
	}
	if c == 0 {
		goto j
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if r&8220 != 0 {
		goto k
	}
	k = c
l:
	d = k
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if t&32 == 0 {
		c = d
		goto h
	}
	f = d
	goto c
i:
	m.StepsLeft = b
	return 2
j:
	d = 0
	goto m
k:
	j = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+20)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if s&8220 != 0 {
		j = e
		goto n
	}
	k = e
	goto l
d:
	n = 104
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	h = w
	goto g
}
func Fn9951(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn9952(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn10010(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, d, p, q, e, r, f, s int32
	var t, u, v, w int32
	g = m.G1
	if g == 2 {
		goto c
	}
	c = 0
d:
	o = m.G1
	d = 0
	if base.B2i32(o == d)|base.B2i32(c == d) != 0 {
		goto e
	}
f:
	q = m.G1
	if base.B2i32(q == 0)|base.B2i32(c == 1) != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w + 4
	m.StepsLeft = b
	return
c:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto d
e:
	m.StepsLeft = b - 1
	Fn5739(m, 28484744)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == 1 {
		f = 0
		goto b
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn5739(m, 28484748)
	a = m.M
	b = m.StepsLeft
	e = 1
	r = m.G1
	if r == e {
		f = e
		goto b
	}
	goto a
	goto a
}
func Fn10134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, p, q, r, s, t, u, f, g, v, w, x, y, z int32
	var h, A, B, d, c, C, D, E, F, G, H, I, i, J, K, j int32
	var L, k, N, O, P, Q, R, S, T, U, l, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	e = 0
	n = m.G1
	o = m.G1
	if o == 2 {
		goto a
	}
	f = e
b:
	if base.B2i32(n == e)|base.B2i32(f == 0) != 0 {
		goto c
	}
d:
	Z = m.G1
	if Z == 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	f = u
	goto b
c:
	g = 0
	v = m.G1
	if v == 2 {
		goto g
	}
	d = 25273139
	c = g
h:
	C = m.G1
	if C == 2 {
		goto i
	}
	i = g
j:
	J = m.G1
	if J == 0 {
		goto k
	}
l:
	L = m.G1
	k = 0
	if base.B2i32(L == k)|base.B2i32(i == k) != 0 {
		goto m
	}
n:
	O = m.G1
	if O == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 1 {
		goto f
	}
	goto d
g:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = A
	c = B
	goto h
q:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	goto p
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
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	goto l
m:
	m.StepsLeft = b - 1
	Fn5127(m, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10163(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn11115(m, c, 10)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn10199(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn10203(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 2
}
func Fn10236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, f, d, e, g, c, j int32
	var h, k int64
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	h = *(*int64)(unsafe.Add(a, uint32(i+192)))
	f = l0 + 152
	k = *(*int64)(unsafe.Add(a, uint32(f)))
	if h != k {
		goto b
	}
c:
	e = l0 + 132
	g = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != c {
		goto e
	}
a:
	m.StepsLeft = b
	return base.B2i32(c != e)
b:
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	d = l0 + 132
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if j == 2 {
		g = c
		goto d
	}
	goto a
	goto a
}
func Fn10248(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, F, g, G, H, I int32
	var J, K int32
	_ = z
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + g
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+180)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	z = Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn10299(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, E, F, G, H, I, J, K, n, f, L, N, O, P, Q int32
	var o, R, S, p, q, T, U, V, W, X, Y, Z, g, aa, ab, h int32
	var r, s, t, u, ac, i, ad, j, c, ae, af, d, ag, v, w, ah int32
	var ai, e, aj, x, ak, k, al, y, am, an, z, A, B, ao, ap, aq int32
	var ar, as, at, C, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	l = 0
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	n = l
e:
	if base.B2i32(D == l)|base.B2i32(n == 0) != 0 {
		goto f
	}
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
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
	n = K
	goto e
f:
	f = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	p = f
	q = f
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	g = f
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = p
	c = q
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	d = j
q:
	ag = m.G1
	v = 0
	if base.B2i32(ag == v)|base.B2i32(g == v) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	e = d
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	k = c
w:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = m.G1
	if ax == 1 {
		goto i
	}
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = S
	q = R
	goto k
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
	goto m
n:
	ab = m.G0
	h = ab - 16
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r != 0 {
		i = r
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if u == t {
		i = t
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u+12)))
	i = ac
c:
	m.StepsLeft = b - 1
	ad = Fn8410(m, i)
	a = m.M
	b = m.StepsLeft
	j = h
	c = base.B2i32(ad != 1)
	goto o
p:
	if c != 0 {
		e = j
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	d = af
	goto q
r:
	w = 0
	m.StepsLeft = b - 1
	Fn5099(m, d, 25215369, w)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		z = d
		A = c
		B = w
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	x = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ak = *(*int32)(unsafe.Add(a, uint32(x+28)))
	k = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn10223(m, k, 3)
	a = m.M
	b = m.StepsLeft
	y = 1
	am = m.G1
	if am == y {
		z = e
		A = k
		B = y
		goto b
	}
	goto y
z:
	m.G0 = e + 16
	goto a
h:
	m.StepsLeft = b
	return 2
}
func Fn10303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an int32
	var D, c, ao, ap, aq, ar, as, d, at, au, av, aw, ax, l, E, n int32
	var o, F, ay, az, aA, aB, aC, aD, aE, p, aF, aG, q, G, H, r int32
	var e, I, aH, s, t, u, v, h, w, x, aI, J, aJ, aK, i, aL int32
	var y, K, L, z, j, aM, N, f, O, aN, aO, P, A, aP, aQ, B int32
	var aR, aS, Q, aT, aU, C, aV, aW, R, S, T, U, V, aX, aY, aZ int32
	var a0, a1, a2, g, a3, a4, a5, W, a6, X, a7, a8, a9, ba, bb, bc int32
	var Y, bd, be, bf, bg, bh int32
	_ = aS
	Z = m.G1
	if Z == 2 {
		goto e
	}
	k = l0
f:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto g
	}
	D = 0
h:
	if base.B2i32(ag == 0)|base.B2i32(D == 0) != 0 {
		goto i
	}
	X = k
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
l:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + Y
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = k
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + Y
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
	D = an
	goto h
i:
	c = 0
	ao = m.G1
	if ao == 2 {
		goto m
	}
	l = c
	E = c
	n = c
	o = c
	F = c
n:
	ay = m.G1
	if ay == 2 {
		goto o
	}
	p = c
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	v = l
	h = E
	w = o
	x = F
r:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(p == J) != 0 {
		goto s
	}
	i = v
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	L = h
	z = n
	j = w
v:
	aM = m.G1
	if z != 0 {
		goto w
	}
	N = 1
x:
	if N != 0 {
		goto y
	}
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a6 = m.G1
	if a6 == 1 {
		goto l
	}
	X = W
	goto j
m:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = ax
	E = at
	n = au
	o = av
	F = aw
	goto n
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = V
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	W = 0
	goto a
o:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	p = aE
	goto p
q:
	aG = m.G0
	q = aG - 16
	m.G0 = q
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	if G != 0 {
		s = l
		t = G
		u = o
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = H
	r = 0
	e = *(*int32)(unsafe.Add(a, uint32(H+28)))
	I = base.B2i32(e == r)
	if e == r {
		s = I
		t = r
		u = e
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	s = I
	t = aH
	u = e
c:
	v = s
	h = t
	w = u
	x = q
	goto r
s:
	m.StepsLeft = b - 1
	aJ = Fn4027(m)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		R = v
		S = h
		T = n
		U = w
		V = 0
		goto b
	}
	i = aJ
	goto t
u:
	y = h + 160
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	L = K
	z = base.B2i32(K == y)
	j = y
	goto v
w:
	N = aM
	goto x
y:
	f = L
	O = z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto C
	}
	A = O
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
	B = A
F:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
d:
	aU = m.G1
	if aU == 0 {
		goto H
	}
I:
	goto z
C:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f+160))))
	P = 3
	A = base.B2i32(aO&P == P)
	goto D
E:
	if A != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = aQ
	goto F
G:
	m.StepsLeft = b - 1
	aS = Fn4046(m, i, B)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aT = m.G1
	if aT == Q {
		R = i
		S = f
		T = B
		U = j
		V = Q
		goto b
	}
	goto d
H:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = base.B2i32(j != C)
	if j != C {
		f = C
		O = aV
		goto B
	}
	goto I
A:
	m.G0 = x + 16
	W = i
	goto a
k:
	m.StepsLeft = b
	return X
}
func Fn10384(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5728(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn10386(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, e, B, C, D, E, F int32
	f = m.G1
	if f == 2 {
		goto b
	}
	c = l0
c:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto c
g:
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(y))) = A + e
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + e
	m.StepsLeft = b
	return
d:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto e
f:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn10507(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, t, u, v, w, x, y, z int32
	var f, A, B, C, D, E, g, F, G, d, e, H, I, J, K, L int32
	var N, O, P, h, Q, R, S, T, U, V, W, X, i, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, j, ai, aj, ak, al, am int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto b
h:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + j
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + j
	m.StepsLeft = b
	return
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	A = m.G1
	if A == 2 {
		goto i
	}
	d = c
	e = 25219837
j:
	H = m.G1
	I = m.G1
	if I == 2 {
		goto k
	}
	h = 0
l:
	if base.B2i32(H == 0)|base.B2i32(h == 0) != 0 {
		goto m
	}
n:
	R = m.G1
	if R == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 1 {
		goto h
	}
	goto f
i:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = F
	e = G
	goto j
q:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
	goto p
k:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	h = P
	goto l
m:
	m.StepsLeft = b - 1
	Fn5162(m, d, e, 25176626)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var g, h, a, c, d, e, f, b, i int32
	if l0 < 0 {
		g = base.I32_rem_u_s(l0^-1, int32(400))
		a = 399 - g
	} else {
		h = base.I32_rem_u_s(l0, int32(400))
		a = h
	}
	if a&3 != 0 {
		b = 27880528
	} else {
		c = a + 1900
		d = 100
		e = base.I32_div_u_s(c, d)
		if c != e*d {
			b = 27880496
		} else {
			if e&3 != 0 {
				f = 27880528
			} else {
				f = 27880496
			}
			b = f
		}
	}
	i = int32(*(*int16)(unsafe.Add(j, uint32(b+l1<<1))))
	return l2 + i
}
func Fn10514(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, x, b, y, z, g, A, e, f, d, k, l, n, B, o, p int32
	var C, q, D, r, s int32
	var h, E, F, G, H, I, J, K, t, u, v, i, L, N, O, P int64
	var Q, R, S, w, T, U, V int64
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if y == j {
		goto a
	}
b:
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(h-67908586878892801) {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[54])) = 61
	e = 0
e:
	if e != 0 {
		goto f
	}
	s = j
g:
	m.G0 = b + 48
	m.StepsLeft = c
	return s
a:
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(z)
	goto b
c:
	g = 0
	m.StepsLeft = c - 1
	Fn12625(m, h, g, l1+32, l1+36, g, l1+40)
	a = m.M
	c = m.StepsLeft
	E = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	A = Fn12624(m, h+E, l1)
	a = m.M
	c = m.StepsLeft
	if g <= A {
		e = l1
		goto e
	}
	goto d
f:
	F = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	f = m.G0
	d = f + -64
	m.G0 = d
	m.StepsLeft = c - 1
	t = Fn12631(m, b)
	a = m.M
	c = m.StepsLeft
	k = f + -16
	l = f + -12
	n = f + -8
	m.StepsLeft = c - 1
	Fn12625(m, t, 1, k, l, f+-52, n)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)+52))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if p != C {
		goto h
	}
	u = 0
i:
	if 0 <= p {
		goto j
	}
	v = 0
k:
	i = t - (v + base.I64_extend_i32_s(o))
	q = 0
	m.StepsLeft = c - 1
	Fn12625(m, i, q, k, l, f+-52, n)
	a = m.M
	c = m.StepsLeft
	L = int64(*(*int32)(unsafe.Add(a, uint32(d)+52)))
	m.StepsLeft = c - 1
	D = Fn12624(m, i+L, f+-48)
	a = m.M
	c = m.StepsLeft
	if q <= D {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 61
	w = -1
m:
	m.G0 = d - -64
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	U = int64(*(*int32)(unsafe.Add(a, uint32(e+36))))
	V = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	if T+U == w+V {
		goto n
	}
	r = 0
o:
	s = r
	goto g
h:
	u = base.I64_extend_i32_s(B - o)
	goto i
j:
	v = u
	goto k
l:
	N = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	w = i
	goto m
n:
	r = e
	goto o
}
func Fn10548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, d, e, i, j, k, f, c, l, n, o int32
	if l2 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		if g == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			b = *(*int32)(unsafe.Add(a, uint32(h)))
			d = 36
			e = b + d
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			j = *(*int32)(unsafe.Add(a, uint32(i+d)))
			if 9 <= j {
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				f = k
			} else {
				f = e
			}
			c = b + 32
			if l2 != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				n = *(*int32)(unsafe.Add(a, uint32(b+28)))
				base.MemoryCopy(m, l1, l+(f+n)-l2, l2)
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = o - l2
		}
	}
	return
}
func Fn10572(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn10552(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn10607(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, P, Q, i, R, S, T, U, V, W, X, Y int32
	var q, d, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, c, r int32
	var j, s, t, u, ak, al, am, an, ao, ap, aq, v, ar, as, at, w int32
	var x, y, au, k, z, l, av, A, B, h, g, n, C, aw, ax, ay int32
	var o, az, D, aA, aB, aC, E, F, aD, p, G, aE, aF, aG, H, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, I, aY, aZ, a0, a1, a2 int32
	J = m.G1
	if J == 2 {
		goto c
	}
	i = l0
d:
	R = m.G1
	S = m.G1
	if S == 2 {
		goto e
	}
	q = 0
f:
	if base.B2i32(R == 0)|base.B2i32(q == 0) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = Q
	goto d
i:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + I
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + I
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
	q = Y
	goto f
g:
	d = 0
	Z = m.G1
	if Z == 2 {
		goto j
	}
	c = i
	r = d
	j = d
	s = d
	t = d
	u = d
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	v = d
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	k = r
	z = j
	l = u
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	A = k
	B = z
	h = t
q:
	g = A
	n = B
	C = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = m.G1
	if aw == 0 {
		goto s
	}
	o = C
t:
	az = m.G1
	D = 0
	if base.B2i32(az == D)|base.B2i32(v == D) != 0 {
		goto u
	}
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
a:
	aF = m.G1
	if aF == 0 {
		goto x
	}
b:
	aS = m.G1
	if aS == 1 {
		goto i
	}
	goto h
j:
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
	c = ae
	r = aj
	j = af
	s = ag
	t = ah
	u = ai
	goto k
y:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	goto b
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto m
n:
	as = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if as != 0 {
		goto z
	}
	x = j
A:
	y = c + 60
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	k = base.B2i32(au <= 0)
	z = x
	l = y
	goto o
z:
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn5863(m, at, w)
	a = m.M
	b = m.StepsLeft
	x = w
	goto A
p:
	if k != 0 {
		goto a
	}
	A = 16
	B = 0
	h = c + 48
	goto q
s:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+g-16)))
	o = ay
	goto t
u:
	m.StepsLeft = b - 1
	Fn10539(m, o)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto y
	}
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	E = aC + g
	F = *(*int32)(unsafe.Add(a, uint32(E-12)))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn5863(m, F, aD-F)
	a = m.M
	b = m.StepsLeft
	p = n + 1
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = base.B2i32(p < G)
	if p < G {
		g = g + 24
		n = p
		C = aE
		goto r
	}
	goto a
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c+44)))
	H = *(*int32)(unsafe.Add(a, uint32(c+32)))
	m.StepsLeft = b - 1
	Fn5863(m, H, aG-H)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	m.StepsLeft = b - 1
	Fn5863(m, aH, aI*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, c, 108)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn10610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var e, g, a, b, q, h, l, f, i, n, j, k, o, p int32
	e = 0
	*(*int32)(unsafe.Add(d, uint32(l4))) = e
	if l1 != 0 {
		goto c
	}
	o = e
	p = e
d:
	*(*int32)(unsafe.Add(d, uint32(l3))) = p
	m.StepsLeft = c
	return o
c:
	g = l1
	a = l0
	b = e
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	h = int32(*(*int8)(unsafe.Add(d, uint32(q)+uint32(_consts[99]))))
	if h == -1 {
		goto e
	}
	if l2 <= h {
		goto f
	}
	l = l2 * b
	f = l + h
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(b))>>32) == 0)&base.B2i32(uint32(l) <= uint32(f)) == 0 {
		goto g
	}
h:
	i = a + 1
	if g < 0 {
		a = i
		b = f
		goto a
	}
	n = g - 1
	if n != 0 {
		g = n
		a = i
		b = f
		goto a
	}
	j = f
	k = i
b:
	o = j
	p = k - l0
	goto d
e:
	j = b
	k = a
	goto b
f:
	j = b
	k = a
	goto b
g:
	*(*int32)(unsafe.Add(d, uint32(l4))) = 1
	goto h
}
func Fn10611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var k, l, e, a, c, o, f, g, h, n, i, j int32
	k = 0
	if l1 == k {
		goto c
	}
	e = l1
	a = l0
	c = k
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	f = int32(*(*int8)(unsafe.Add(d, uint32(o)+uint32(_consts[99]))))
	if f == -1 {
		i = a
		j = c
		goto b
	}
	if 15 < f {
		i = a
		j = c
		goto b
	}
	g = a + 1
	h = c<<4 + f
	if e < 0 {
		a = g
		c = h
		goto a
	}
	n = e - 1
	if n != 0 {
		e = n
		a = g
		c = h
		goto a
	}
	i = g
	j = h
b:
	*(*int32)(unsafe.Add(d, uint32(l2))) = i - l0
	m.StepsLeft = b
	return j
c:
	l = 0
	*(*int32)(unsafe.Add(d, uint32(l2))) = l
	m.StepsLeft = b
	return l
}
func Fn10628(m *base.Module, l0 int32) int32 {
	var k, d, a, l, e, b, n, f, c, o, g, h, i, j int32
	_, _, _, _ = k, l, n, o
	k = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if uint32(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	l = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	n = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	o = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if uint32(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if uint32(h) < 1073741824 {
		i = 32
	} else {
		i = g + 1
	}
	if h < 0 {
		j = g
	} else {
		j = i
	}
	return j
}
func Fn10649(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn9737(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn10663(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, d, E, F, G, H, I, J, K, L int32
	var i, j, N, O, P, Q, R, k, S, T, e, f, U, V, W, X int32
	var Y, Z, aa, g, ab, ac, c, ad, l, ae, af, h, ag, n, ah, ai int32
	var o, aj, p, q, ak, r, s, al, am, an, ao, ap, aq, t, ar, as int32
	var at, u, au, v, av, aw, ax, ay, az, aA, w, aB, aC, aD, aE, aF int32
	x = m.G1
	if x == 2 {
		goto c
	}
	d = l0
d:
	E = m.G1
	F = m.G1
	if F == 2 {
		goto e
	}
	i = 0
f:
	if base.B2i32(E == 0)|base.B2i32(i == 0) != 0 {
		goto g
	}
	v = d
h:
	av = m.G1
	if av == 0 {
		goto i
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
	d = D
	goto d
j:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + w
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = d
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + w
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
	i = L
	goto f
g:
	j = 0
	N = m.G1
	if N == 2 {
		goto k
	}
	e = d
	f = j
l:
	U = m.G1
	if U == 2 {
		goto m
	}
	g = j
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	c = e
p:
	ad = m.G1
	l = 0
	if base.B2i32(ad == l)|base.B2i32(g == l) != 0 {
		goto q
	}
	h = f
r:
	ag = m.G1
	if h != 0 {
		goto s
	}
	n = 1
t:
	if n != 0 {
		goto u
	}
	q = c
v:
	ak = m.G1
	if ak == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	au = m.G1
	if au == 1 {
		goto j
	}
	v = u
	goto h
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = S
	f = T
	goto l
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	u = 0
	goto a
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = aa
	goto n
o:
	m.StepsLeft = b - 1
	ac = Fn10014(m, e)
	a = m.M
	b = m.StepsLeft
	c = ac
	goto p
q:
	m.StepsLeft = b - 1
	ae = Fn9736(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		r = f
		s = 0
		goto b
	}
	h = ae
	goto r
s:
	n = ag
	goto t
u:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	p = c
y:
	q = p
	goto v
x:
	m.StepsLeft = b - 1
	ai = Fn9721(m, c)
	a = m.M
	b = m.StepsLeft
	o = 1
	aj = m.G1
	if aj == o {
		r = h
		s = o
		goto b
	}
	p = ai
	goto y
w:
	u = q
	goto a
i:
	m.StepsLeft = b
	return v
}
func Fn10667(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, d, q, r, s, t, u, v int32
	var w, x, e, f, y, z, A, B, C, D, g, E, F, G, H, I int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	d = 0
	q = m.G1
	r = m.G1
	if r == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(q == d)|base.B2i32(e == 0) != 0 {
		goto f
	}
	f = d
g:
	if f != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + g
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + g
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
d:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto e
f:
	f = p | c
	goto g
h:
	m.StepsLeft = b - 1
	Fn5728(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn10688(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, h, e, d, i, j, p, q, f, k, l, r, n int32
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = g
	h = l0 + 28
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		d = e
		i = c + 12
		j = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			p = *(*int32)(unsafe.Add(b, uint32(d)))
			if p == 0 {
				f = d
			} else {
				q = *(*int32)(unsafe.Add(b, uint32(d+12)))
				*(*int32)(unsafe.Add(b, uint32(i))) = q
				m.StepsLeft = a - 1
				Fn5863(m, d, 16)
				b = m.M
				a = m.StepsLeft
				f = j
			}
			k = f + 12
			l = *(*int32)(unsafe.Add(b, uint32(k)))
			if l != 0 {
				d = l
				i = k
				j = f
				continue
			}
			break
			break
		}
		r = *(*int32)(unsafe.Add(b, uint32(c)+12))
		n = r
	} else {
		n = g
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = n
	m.G0 = c + 16
	m.StepsLeft = a
	return 2
}
func Fn10709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn10710(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e
}
func Fn10713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & -131078
	return
a:
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d&1677197312 | l1&-1677197313
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 131072
	return
}
func Fn10732(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 0
	m.StepsLeft = b - 1
	Fn10734(m, c, 4997, c, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn10751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & -131078
	return
a:
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d&1677197312 | l1&-1677197313
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 131072
	return
}
func Fn10862(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, e, i, f, j, n, g, k, l, h, o, a int32
	d = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	i = *(*int32)(unsafe.Add(c, uint32(e)))
	f = i & 2147418113
	if f == 858980353 {
		a = d
	} else {
		if f == 1145307137 {
			a = d
		} else {
			if i&2 == 0 {
				j = e
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					n = *(*int32)(unsafe.Add(c, uint32(j-4)))
					g = n & -4
					k = *(*int32)(unsafe.Add(c, uint32(g)))
					if k&2 == 0 {
						j = g
						continue
					}
					break
					break
				}
				l = g
				h = k & 2147418113
			} else {
				l = e
				h = f
			}
			if h == 858980353 {
				a = d
			} else {
				if h == 1145307137 {
					a = d
				} else {
					o = *(*int32)(unsafe.Add(c, uint32(l-4)))
					a = o
				}
			}
		}
	}
	m.StepsLeft = b
	return a
}
func Fn10911(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn10970(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, L, N, i, O, P, Q, R, S, T, U, V int32
	var s, j, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, d, t, u int32
	var v, o, ag, ah, ai, aj, ak, al, am, p, an, ao, w, ap, aq, k int32
	var f, c, ar, l, as, x, at, y, au, z, av, A, aw, q, n, ax int32
	var r, ay, az, g, aA, aB, B, aC, aD, aE, aF, aG, aH, aI, C, D int32
	var E, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, F, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5 int64
	_, _, _, _, _ = ay, az, aB, aE, aG
	G = m.G1
	if G == 2 {
		goto d
	}
	i = l0
e:
	O = m.G1
	P = m.G1
	if P == 2 {
		goto f
	}
	s = 0
g:
	if base.B2i32(O == 0)|base.B2i32(s == 0) != 0 {
		goto h
	}
i:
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
	i = N
	goto e
j:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + F
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + F
	m.StepsLeft = b
	return
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	s = V
	goto g
h:
	j = 0
	W = m.G1
	if W == 2 {
		goto k
	}
	d = i
	t = i
	u = j
	v = j
	o = j
l:
	ag = m.G1
	if ag == 2 {
		goto m
	}
	p = j
n:
	an = m.G1
	if an == 0 {
		goto o
	}
	k = t
	f = u
	c = v
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	l = k
r:
	as = m.G1
	x = 0
	if base.B2i32(as == x)|base.B2i32(p == x) != 0 {
		goto s
	}
t:
	y = l
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	q = y
	n = o
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	g = q
y:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
a:
	aH = m.G1
	if aH == 0 {
		goto C
	}
b:
	aS = m.G1
	if aS == 1 {
		goto j
	}
	goto i
k:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = ab
	t = ac
	u = af
	v = ad
	o = ae
	goto l
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = E
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	goto b
m:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto n
o:
	ao = m.G0
	w = ao - 16
	m.G0 = w
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	k = aq
	f = ap
	c = w
	goto p
q:
	if k != 0 {
		y = k
		goto u
	}
	l = c + 8
	goto r
s:
	m.StepsLeft = b - 1
	Fn11517(m, l)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		C = l
		D = o
		E = 0
		goto c
	}
	goto t
v:
	z = f + 740
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = av + 1
	A = f + 720
	m.StepsLeft = b - 1
	aw = Fn10069(m, A, d, c+12)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(aw == 0)
	n = A
	goto w
x:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r&1 == 0 {
		g = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r&-2))) = 0
	ay = 28521552
	a3 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = a3 + 1
	m.StepsLeft = b - 1
	az = Fn10072(m, n, d)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	m.StepsLeft = b - 1
	aB = Fn9520(m, g, 5040, 0)
	a = m.M
	b = m.StepsLeft
	B = 1
	aC = m.G1
	if aC == B {
		C = g
		D = n
		E = B
		goto c
	}
	goto A
B:
	aE = 28521552
	a4 = *(*int64)(unsafe.Add(a, _consts[100]))
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(g+12))))
	*(*int64)(unsafe.Add(a, _consts[100])) = a4 + a5
	aF = *(*int32)(unsafe.Add(a, uint32(f+736)))
	if aF == d {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn10072(m, n, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9509(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	aI = *(*int32)(unsafe.Add(a, _consts[22]))
	if aI == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto b
D:
	m.StepsLeft = b - 1
	Fn11521(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn10973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, c, d, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, g, E, F, G int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 8
	l = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = n
	d = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C + 4
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 8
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
	m.StepsLeft = b - 1
	Fn10974(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn11011(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, x, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	f = c
f:
	z = m.G1
	if z == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
h:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return 0
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	d = w
	goto d
e:
	e = 0
	m.StepsLeft = b - 1
	x = Fn10979(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == 1 {
		goto h
	}
	f = x
	goto f
g:
	m.StepsLeft = b
	return f
}
func Fn11044(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, c, d, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, g, E, F, G int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	if base.B2i32(p == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 8
	l = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = n
	d = o
	goto c
g:
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C + 4
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 8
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
	m.StepsLeft = b - 1
	Fn11045(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn11200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, i, j, k, l, n, o, f, p, q, d, r, g, s, e, t int32
	var h int32
	c = l1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&2147418113 == 1717960705 {
		goto d
	}
	f = c + 28
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(f) < uint32(p+q<<2) {
		c = f
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r&2 == 0 {
		goto f
	}
	h = d
g:
	m.StepsLeft = b
	return h
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j != 0 {
		goto e
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	m.StepsLeft = b
	return o
f:
	g = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g-4)))
	e = s & -4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t&2 == 0 {
		g = e
		goto h
	}
	h = e
	goto g
}
func Fn11231(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aK, v, af, w, ag, aL, l, aM, x, aN, aO, y, e, aP, aQ int32
	var aR, aS, aT, ah, ai, z, aU, A, aj, B, ak, aV, n, aW, C, aX int32
	var aY, D, f, aZ, a0, a1, a2, a3, al, am, E, a4, F, an, G, ao int32
	var a5, o, a6, H, a7, a8, I, g, a9, ba, bb, bc, bd, ap, c, be int32
	var aq, bf, ar, bg, d, bh, as, bi, at, bj, J, bk, K, au, L, av int32
	var bl, p, bm, N, bn, bo, O, bp, aw, q, h, bq, br, bs, bt, bu int32
	var ax, ay, P, bv, Q, bw, R, az, S, aA, bx, r, by, T, bz, bA int32
	var U, i, bB, bC, bD, bE, bF, aB, aC, V, bG, W, aD, X, aE, bH int32
	var s, bI, Y, bJ, bK, Z, j, bL, bM, bN, bO, bP, aF, aG, aa, bQ int32
	var ab, aH, ac, aI, bR, t, bS, ad, bT, bU, ae, k, bV, bW, bX, bY int32
	var bZ, aJ int32
	if l0 == 0 {
		goto h
	}
	u = 0
	aK = m.G0
	v = aK - 16
	m.G0 = v
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	if af == u {
		goto x
	}
	l = af
y:
	if l != 0 {
		goto z
	}
A:
	x = l
i:
	m.StepsLeft = b - 1
	aN = Fn5645(m, x)
	a = m.M
	b = m.StepsLeft
	y = aN
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aP == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	if aR == y {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if aS&128 == 0 {
		goto a
	}
j:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 != 30 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
a:
	m.G0 = v + 16
	ai = l0 + 552
	z = 0
	aU = m.G0
	A = aU - 16
	m.G0 = A
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	if aj == z {
		goto C
	}
	n = aj
D:
	if n != 0 {
		goto E
	}
F:
	C = n
k:
	m.StepsLeft = b - 1
	aX = Fn5645(m, C)
	a = m.M
	b = m.StepsLeft
	D = aX
G:
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aZ == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+36)))
	if a1 == D {
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if a2&128 == 0 {
		goto b
	}
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3&31 != 30 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = al
b:
	m.G0 = A + 16
	am = l0 + 716
	E = 0
	a4 = m.G0
	F = a4 - 16
	m.G0 = F
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	if an == E {
		goto H
	}
	o = an
I:
	if o != 0 {
		goto J
	}
K:
	H = o
m:
	m.StepsLeft = b - 1
	a7 = Fn5645(m, H)
	a = m.M
	b = m.StepsLeft
	I = a7
L:
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if a9 == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+36)))
	if bb == I {
		goto n
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if bc&128 == 0 {
		goto c
	}
n:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd&31 != 30 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ap == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
c:
	m.G0 = F + 16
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
	J = 0
	bk = m.G0
	K = bk - 16
	m.G0 = K
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	if au == J {
		goto Q
	}
	p = au
R:
	if p != 0 {
		goto S
	}
T:
	N = p
o:
	m.StepsLeft = b - 1
	bn = Fn5645(m, N)
	a = m.M
	b = m.StepsLeft
	O = bn
U:
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aw = 65
	q = l0 + 260
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 != 30 {
		goto g
	}
	if bp&1 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+36)))
	if bs == O {
		goto p
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bt&128 == 0 {
		ax = h
		goto W
	}
p:
	bu = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ax = bu
W:
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
g:
	ay = aw - 1
	if ay != 0 {
		aw = ay
		q = q + 4
		goto V
	}
	m.G0 = K + 16
	P = l0 + 560
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if bv == 0 {
		goto h
	}
	Q = 0
	bw = m.G0
	R = bw - 16
	m.G0 = R
	az = *(*int32)(unsafe.Add(a, _consts[22]))
	if az == Q {
		goto X
	}
	r = az
Y:
	if r != 0 {
		goto Z
	}
aa:
	T = r
q:
	m.StepsLeft = b - 1
	bz = Fn5645(m, T)
	a = m.M
	b = m.StepsLeft
	U = bz
ab:
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bB == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+36)))
	if bD == U {
		goto r
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bE&128 == 0 {
		goto d
	}
r:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF&31 != 30 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aB == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
d:
	m.G0 = R + 16
	aC = l0 + 564
	V = 0
	bG = m.G0
	W = bG - 16
	m.G0 = W
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	if aD == V {
		goto ac
	}
	s = aD
ad:
	if s != 0 {
		goto ae
	}
af:
	Y = s
s:
	m.StepsLeft = b - 1
	bJ = Fn5645(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = bJ
ag:
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bL == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+36)))
	if bN == Z {
		goto t
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bO&128 == 0 {
		goto e
	}
t:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP&31 != 30 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aF == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
e:
	m.G0 = W + 16
	aG = l0 + 568
	aa = 0
	bQ = m.G0
	ab = bQ - 16
	m.G0 = ab
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	if aH == aa {
		goto ah
	}
	t = aH
ai:
	if t != 0 {
		goto aj
	}
u:
	ad = t
v:
	m.StepsLeft = b - 1
	bT = Fn5645(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = bT
ak:
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if bV == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+36)))
	if bX == ae {
		goto w
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bY&128 == 0 {
		goto f
	}
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if bZ&31 != 30 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aJ == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aJ
f:
	m.G0 = ab + 16
h:
	m.StepsLeft = b
	return
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l+328)))
	y = aO
	goto B
x:
	m.StepsLeft = b - 1
	w = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		x = u
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if ag == 0 {
		x = u
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	l = aL
	goto y
z:
	aM = *(*int32)(unsafe.Add(a, _consts[23]))
	if aM == 0 {
		goto al
	}
	goto A
am:
	aY = *(*int32)(unsafe.Add(a, uint32(n+328)))
	D = aY
	goto G
C:
	m.StepsLeft = b - 1
	B = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	if B == 0 {
		C = z
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if ak == 0 {
		C = z
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	n = aV
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, _consts[23]))
	if aW == 0 {
		goto am
	}
	goto F
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+328)))
	I = a8
	goto L
H:
	m.StepsLeft = b - 1
	G = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	if G == 0 {
		H = E
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if ao == 0 {
		H = E
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	o = a5
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if a6 == 0 {
		goto an
	}
	goto K
M:
	if c != 0 {
		goto ao
	}
ap:
	goto N
ao:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be != 0 {
		goto aq
	}
ar:
	aq = c + 8
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bf != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn5750(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c+16)
	a = m.M
	b = m.StepsLeft
	ar = c + 20
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bg != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn5750(m, c+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, c - -64)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5750(m, c)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5750(m, aq)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn5750(m, ar)
	a = m.M
	b = m.StepsLeft
	goto av
O:
	if d != 0 {
		goto aw
	}
ax:
	goto P
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != 0 {
		goto ay
	}
az:
	as = d + 8
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if bi != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn5750(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d+16)
	a = m.M
	b = m.StepsLeft
	at = d + 20
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if bj != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn5750(m, d+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5750(m, d - -64)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5750(m, d)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5750(m, as)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5750(m, at)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(p+328)))
	O = bo
	goto U
Q:
	m.StepsLeft = b - 1
	L = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	if L == 0 {
		N = J
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if av == 0 {
		N = J
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(av+12)))
	p = bl
	goto R
S:
	bm = *(*int32)(unsafe.Add(a, _consts[23]))
	if bm == 0 {
		goto aE
	}
	goto T
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(r+328)))
	U = bA
	goto ab
X:
	m.StepsLeft = b - 1
	S = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aA == 0 {
		T = Q
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	r = bx
	goto Y
Z:
	by = *(*int32)(unsafe.Add(a, _consts[23]))
	if by == 0 {
		goto aF
	}
	goto aa
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(s+328)))
	Z = bK
	goto ag
ac:
	m.StepsLeft = b - 1
	X = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aE == 0 {
		Y = V
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	s = bH
	goto ad
ae:
	bI = *(*int32)(unsafe.Add(a, _consts[23]))
	if bI == 0 {
		goto aG
	}
	goto af
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(t+328)))
	ae = bU
	goto ak
ah:
	m.StepsLeft = b - 1
	ac = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	if ac == 0 {
		ad = aa
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aI == 0 {
		ad = aa
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	t = bR
	goto ai
aj:
	bS = *(*int32)(unsafe.Add(a, _consts[23]))
	if bS == 0 {
		goto aH
	}
	goto u
	goto u
}
func Fn11233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5732(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn11269(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, d, x, y, z, A, B, C, D, E int32
	var e, f, F, G, H, I, J, K, L, g, N, O, P, Q, R, S int32
	var T, h, U, V, c, W, i, j, X, Y, k, Z, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, n, ak, o, al, am, an, ao, ap, aq int32
	var p, ar, as, at, au, av int32
	q = m.G1
	if q == 2 {
		goto b
	}
	d = l0
c:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(x == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	o = d
g:
	al = m.G1
	if al == 0 {
		goto h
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
	d = w
	goto c
i:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + p
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + p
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
	f = 0
	F = m.G1
	if F == 2 {
		goto j
	}
	g = f
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	h = f
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	c = g
o:
	W = m.G1
	i = 0
	if base.B2i32(W == i)|base.B2i32(h == i) != 0 {
		goto p
	}
	k = c
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = m.G1
	if ak == 1 {
		goto i
	}
	o = n
	goto g
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto k
s:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = j
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + l
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + l
	n = 0
	goto a
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto m
n:
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	c = V
	goto o
p:
	j = 0
	m.StepsLeft = b - 1
	X = Fn8130(m, c, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto s
	}
	k = X
	goto q
r:
	n = k
	goto a
h:
	m.StepsLeft = b
	return o
}
func Fn11270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, d, x, y, z, A, B, C, D, E int32
	var e, f, F, G, H, I, J, K, L, g, N, O, P, Q, R, S int32
	var T, h, U, V, c, W, i, j, X, Y, k, Z, aa, ab, ac, ad int32
	var ae, l, af, ag, ah, ai, aj, n, ak, o, al, am, an, ao, ap, aq int32
	var p, ar, as, at, au, av int32
	q = m.G1
	if q == 2 {
		goto b
	}
	d = l0
c:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(x == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	o = d
g:
	al = m.G1
	if al == 0 {
		goto h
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
	d = w
	goto c
i:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + p
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + p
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
	f = 0
	F = m.G1
	if F == 2 {
		goto j
	}
	g = f
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	h = f
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	c = g
o:
	W = m.G1
	i = 0
	if base.B2i32(W == i)|base.B2i32(h == i) != 0 {
		goto p
	}
	k = c
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ak = m.G1
	if ak == 1 {
		goto i
	}
	o = n
	goto g
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto k
s:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + l
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + l
	n = 0
	goto a
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	h = T
	goto m
n:
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	c = V
	goto o
p:
	j = 1
	m.StepsLeft = b - 1
	X = Fn8130(m, c, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == j {
		goto s
	}
	k = X
	goto q
r:
	n = k
	goto a
h:
	m.StepsLeft = b
	return o
}
func Fn11301(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, h, A, i, B, c, C, j, D, k int32
	var E, l, d, F, G, H, I, J, n, K, L, o, p, N, O, P int32
	var Q, R, S, T, q, U, V, e, W, X, Y, f, g, Z, r, aa int32
	var ab, ac, ad, ae, af, ag, ah, s, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	t = m.G1
	if t == 2 {
		goto a
	}
	h = 0
b:
	A = m.G1
	if A == 0 {
		goto c
	}
d:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(h == l) != 0 {
		goto e
	}
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	m.StepsLeft = b
	return 0
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto b
c:
	i = 8
	B = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	c = *(*int32)(unsafe.Add(a, uint32(B+i)))
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j != 0 {
		goto i
	}
j:
	k = 0
k:
	m.StepsLeft = b
	return k
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D&15 != 7 {
		k = c
		goto k
	}
	goto j
e:
	d = 0
	F = m.G1
	if F == 2 {
		goto l
	}
	o = d
	p = d
m:
	N = m.G1
	if N == 2 {
		goto n
	}
	q = d
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	f = o
	g = p
q:
	Z = m.G1
	r = 0
	if base.B2i32(Z == r)|base.B2i32(q == r) != 0 {
		goto r
	}
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
u:
	al = m.G1
	if al == 1 {
		goto h
	}
	goto f
l:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = L
	p = K
	goto m
v:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	goto u
n:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	q = T
	goto o
p:
	V = m.G0
	e = V - 16
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	X = Fn5318(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn10014(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	f = W
	g = e
	goto q
r:
	m.StepsLeft = b - 1
	Fn5099(m, f, 25267237, g)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto v
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, b, l, n, e, f, g, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	c = 8
	i = *(*int32)(unsafe.Add(a, uint32(h+c)))
	j = *(*int32)(unsafe.Add(a, uint32(i+c)))
	d = 12
	k = *(*int32)(unsafe.Add(a, uint32(j+d)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+d)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if l&4064 != 0 {
		e = b + 16
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b+20)))
		e = n
	}
	f = 4
	g = l1 + f
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o - f
	p = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	return p
}
func Fn11402(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, c, q, d, r, s, t, u, v, w int32
	var x, y, e, f, g, z, A, B, C, D, E, h, F, G, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto b
	}
	c = l0
c:
	q = m.G1
	d = 0
	r = m.G1
	s = m.G1
	if s == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(r == d)|base.B2i32(e == 0) != 0 {
		goto f
	}
	f = d
g:
	if f != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + h
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + h
	m.StepsLeft = b
	return
b:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 4
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = p
	goto c
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto e
f:
	f = q | c
	goto g
h:
	g = 0
	m.StepsLeft = b - 1
	Fn10074(m, c, 5144, g)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn11408(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, f, C, D, E, F, G int32
	g = m.G1
	if g == 2 {
		goto b
	}
	c = l0
c:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto c
g:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + f
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + f
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto e
f:
	e = 0
	m.StepsLeft = b - 1
	Fn10074(m, c, 5147, e)
	a = m.M
	b = m.StepsLeft
	w = m.G1
	if w == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn11413(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, n, u, o, v, N, h, O, p, P, Q, w, x, R, f int32
	var q, S, T, U, V, W, y, X, d, r, Y, i, j, z, Z, g int32
	var s, k, aa, ab, ac, A, ad, B, ae, af, ag, C, l, D, ah, ai int32
	var aj, E, ak, F, G, al, e, H, I, am, t, J, an, K int32
	var ao, ap int64
	c = 0
	L = m.G0
	n = L - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	if u == c {
		goto e
	}
	h = u
f:
	if h != 0 {
		goto g
	}
h:
	p = h
c:
	m.StepsLeft = b - 1
	P = Fn5645(m, p)
	a = m.M
	b = m.StepsLeft
	w = P
i:
	x = 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	m.G0 = n + x
	if int32(uint32(R)>>7) == 0 {
		goto j
	}
k:
	r = l0 + 4
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y == 0 {
		goto l
	}
	i = c
	j = c
	z = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(Z+j)))
	s = 1
	if g == 0 {
		e = s
		goto a
	}
	if g&3 != 0 {
		e = s
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aa == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k+36)))
	if ab == l1 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if ac&128 == 0 {
		e = s
		goto a
	}
d:
	A = 0
	ao = *(*int64)(unsafe.Add(a, uint32(k+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(k+4)))
	B = base.I32_wrap_i64(int64(uint64(ao*base.I64_extend_i32_u(g-ad)) >> 48))
	ae = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(B)>>3)&8188+316)))
	if int32(uint32(ae)>>(uint(B)%32))&1 == A {
		e = A
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if af != 1 {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ag&32 != 0 {
		e = 1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	l = *(*int32)(unsafe.Add(a, uint32(C&-65536)))
	D = l + 28
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = ah | 2
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ai)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(aj)
	E = 1
	ap = *(*int64)(unsafe.Add(a, uint32(l+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(l+4)))
	F = base.I32_wrap_i64(int64(uint64(ap*base.I64_extend_i32_u(C-ak)) >> 48))
	G = l + int32(uint32(F)>>3)&8188 + 1084
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(al) | int64(E<<(uint(F)%32)))
	e = E
a:
	H = e
o:
	if H != 0 {
		goto p
	}
	t = i
q:
	J = z + 1
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(J) < uint32(an) {
		i = t
		j = j + 4
		z = J
		goto m
	}
	K = t
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = K
s:
	m.StepsLeft = b
	return
t:
	Q = *(*int32)(unsafe.Add(a, uint32(h+328)))
	w = Q
	goto i
e:
	m.StepsLeft = b - 1
	o = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if v == 0 {
		p = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+12)))
	h = N
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	if O == 0 {
		goto t
	}
	goto h
j:
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	if S == f {
		goto u
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if U != 0 {
		d = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[80]))
	if V != 0 {
		d = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if W&1 != 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if y == 0 {
		d = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+332)))
	d = base.B2i32(X == 0)
b:
	if d == 0 {
		goto s
	}
	goto k
u:
	T = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if T != 1 {
		d = f
		goto b
	}
	goto v
l:
	K = c
	goto r
n:
	H = 1
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(j+I)))
	*(*int32)(unsafe.Add(a, uint32(I+i<<2))) = am
	t = i + 1
	goto q
}
func Fn11456(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, h, w, i, j, k, x, l, n, c, d, o, e, f, p int32
	var y, q, r, s, t, g int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	h = v + u
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = h + w
	j = int32(uint32(i*-862048943)>>15) | i*1520566272 ^ h
	k = int32(uint32(j*461845907)>>21) | j*967612416
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = k + x
	n = int32(uint32(l*-862048943)>>15) | l*1520566272 ^ k
	c = int32(uint32(n*461845907)>>21) | n*967612416
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 0 {
		g = c
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if o <= 0 {
			g = c
		} else {
			e = d + 8
			f = c
			p = o
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				y = *(*int32)(unsafe.Add(a, uint32(e)))
				q = f + y
				r = int32(uint32(q*-862048943)>>15) | q*1520566272 ^ f
				s = int32(uint32(r*461845907)>>21) | r*967612416
				t = p - 1
				if t != 0 {
					e = e + 4
					f = s
					p = t
					continue
				}
				break
				break
			}
			g = s
		}
	}
	m.StepsLeft = b
	return g
}
func Fn11487(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an int32
	var I, p, ao, ap, aq, ar, as, q, at, au, av, aw, b, f, J, g int32
	var ax, ay, az, aA, aB, aC, aD, h, aE, e, aF, aG, K, L, E, r int32
	var s, aH, t, F, G, aI, N, aJ, aK, O, aL, P, aM, H, Q, aN int32
	var i, j, k, aO, R, aP, aQ, S, aR, d, aS, aT, aU, aV, T, aW int32
	var U, V, u, l, aX, n, v, w, x, aY, aZ, a0, y, z, A, B int32
	var C, a1, a2, a3, a4, a5, a6, D, a7, a8, a9, W, ba, X, bb, bc int32
	var bd, be, bf, bg, Y, bh, bi, bj, bk, bl int32
	Z = m.G1
	if Z == 2 {
		goto e
	}
	o = l0
f:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto g
	}
	I = 0
h:
	if base.B2i32(ag == 0)|base.B2i32(I == 0) != 0 {
		goto i
	}
	X = o
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
l:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + Y
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = o
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + Y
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
	I = an
	goto h
i:
	p = 0
	ao = m.G1
	if ao == 2 {
		goto m
	}
	b = o
	f = p
	J = p
	g = p
n:
	ax = m.G1
	if ax == 2 {
		goto o
	}
	h = p
p:
	aE = m.G1
	if aE != 0 {
		goto q
	}
	e = base.B2i32(b == 0)
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	E = f
	r = e
	s = g
t:
	aH = m.G1
	if aH == 0 {
		goto u
	}
	G = E
v:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(h == N) != 0 {
		goto w
	}
x:
	aK = m.G1
	if aK == 0 {
		goto y
	}
	O = G
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	i = O
	j = r
	k = s
B:
	aO = m.G1
	if i != 0 {
		goto C
	}
	R = 1
D:
	if R == 0 {
		u = b
		l = i
		goto b
	}
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	d = i
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	U = b
	V = d
L:
	u = U
	l = V
b:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	n = u
	v = l
	w = j
	x = k
c:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		goto l
	}
	X = W
	goto j
m:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = at
	f = aw
	J = au
	g = av
	goto n
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = C
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(D))) = y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	W = 0
	goto d
o:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto p
q:
	e = J
	goto r
s:
	if e != 0 {
		n = b
		v = f
		w = e
		x = g
		goto c
	}
	if b&3 != 0 {
		n = b
		v = f
		w = e
		x = g
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG&31 != 12 {
		n = b
		v = f
		w = e
		x = g
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = K & -2
	E = L
	r = L
	s = K
	goto t
u:
	t = E
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t == 27884072 {
		O = t
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if F != 0 {
		t = F
		goto Q
	}
	G = F
	goto v
w:
	m.StepsLeft = c - 1
	Fn5139(m, r, 27884072)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = b
		z = G
		A = r
		B = s
		C = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	P = b + 20
	if s&1 == 0 {
		goto R
	}
	H = P
S:
	Q = H + 4
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aN
	j = H
	k = Q
	goto B
R:
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	H = aM
	goto S
C:
	R = aO
	goto D
E:
	m.StepsLeft = c - 1
	aQ = Fn11470(m, b)
	a = m.M
	c = m.StepsLeft
	S = 1
	aR = m.G1
	if aR == S {
		y = b
		z = i
		A = j
		B = k
		C = S
		goto a
	}
	d = aQ
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		u = b
		l = d
		goto b
	}
	if d&3 != 0 {
		u = b
		l = d
		goto b
	}
	goto H
I:
	m.StepsLeft = c - 1
	Fn5669(m, b, d)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		y = b
		z = d
		A = j
		B = k
		C = 2
		goto a
	}
	goto J
K:
	T = j + 4
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = aW
	goto L
M:
	W = l
	goto d
N:
	m.StepsLeft = c - 1
	Fn5140(m, n, 25281075)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		y = n
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = c
	return X
}
func Fn11506(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, e int32
	var w, x, d, y, f, z, A, B, C, D, E, g, F, G, H, I int32
	var J int32
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	if p == 2 {
		goto d
	}
	e = 0
e:
	w = m.G1
	if w == 0 {
		goto f
	}
	d = c
g:
	y = m.G1
	f = 0
	if base.B2i32(y == f)|base.B2i32(e == f) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(C))) = E + g
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + g
	m.StepsLeft = b
	return
d:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d = x
	goto g
h:
	m.StepsLeft = b - 1
	Fn5728(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn11515(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 28518452
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 28520028
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	return e
e:
	b = 28518380
	goto f
}
func Fn11516(m *base.Module) int32 {
	a := m.M
	var h, b, i, d, e, f, g, j, c, k int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	d = *(*int32)(unsafe.Add(a, _consts[22]))
	if d != 0 {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[73]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
		f = 0
		g = *(*int32)(unsafe.Add(a, uint32(e+28)))
		if g == f {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(g+12)))
			c = j
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(i+44)))
	m.G0 = b + 16
	return base.B2i32(k == c)
}
func Fn11520(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d, j int32
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	e = *(*int32)(unsafe.Add(a, uint32(b+184)))
	f = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if e != f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b+188)))
		h = *(*int32)(unsafe.Add(a, uint32(b+48)))
		if g != h {
		} else {
		}
	}
	c = b + 48
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	} else {
	}
	return
}
func Fn11521(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d, j int32
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	e = *(*int32)(unsafe.Add(a, uint32(b+184)))
	f = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if e != f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b+188)))
		h = *(*int32)(unsafe.Add(a, uint32(b+48)))
		if g != h {
		} else {
		}
	}
	c = b + 48
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	} else {
	}
	return
}
func Fn11523(m *base.Module) {
	a := m.M
	var b, e, c, g, h, i, j, d, f int32
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	e = b + 48
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(b+44)))
	h = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if g != h {
		d = c
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b+188)))
		if i != c {
			d = c
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b+48)))
			d = j
		}
	}
	f = d - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	} else {
	}
	return
}
func Fn11538(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, w int32
	var d, e, f, x, y, z, A, B, C, D, g, E, F, G, H, I int32
	_ = x
	h = m.G1
	if h == 2 {
		goto b
	}
	c = l0
c:
	p = m.G1
	q = m.G1
	if q == 2 {
		goto d
	}
	d = 0
e:
	if base.B2i32(p == 0)|base.B2i32(d == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
b:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto c
g:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + g
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + g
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
	d = w
	goto e
f:
	e = 1
	f = 0
	m.StepsLeft = b - 1
	x = Fn11535(m, c, e, f, 10)
	a = m.M
	b = m.StepsLeft
	y = m.G1
	if y == e {
		goto g
	}
	goto a
	goto a
}
func Fn11551(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var e, g, v, w, p, q, r, h, x, i, j, y, z, k, A, s int32
	var f, B, l, C, c, D, E, F, G, t, b, H, I, n, o, u int32
	e = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if v == 0 {
		goto e
	}
	u = g
f:
	m.StepsLeft = d
	return u
e:
	if g != 0 {
		b = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = 16
	q = l0 + p
	r = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(w+p)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x&2 == 0 {
		goto g
	}
	s = h
h:
	f = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(B)>>12)&31 - 2 {
	case 0:
		goto i
	default:
	case 4:
		c = f
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t != 0 {
		b = t
		goto c
	}
	n = 2
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	u = o
	goto f
c:
	if b&3 != 0 {
		o = b
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H&31 != 28 {
		o = b
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = I
	goto j
b:
	if q != 0 {
		goto k
	}
l:
	if r != 0 {
		goto m
	}
n:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto a
g:
	i = h
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if j != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(i-4)))
	k = z & -4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A&2 == 0 {
		i = k
		goto o
	}
	s = k
	goto h
p:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y&126976 == 24576 {
		c = j
		goto b
	}
	goto q
i:
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C&126976 != 24576 {
		goto a
	}
	c = l
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	E = *(*int32)(unsafe.Add(a, uint32(D+32)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	goto n
}
func Fn11559(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, i, b, e, h, j, p, k, q, f, g, l, n, o int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == c {
		n = c
		o = c
	} else {
		b = i
		e = c
		h = c
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			p = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if l1 == p {
				k = 1
				*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(k)
				*(*int32)(unsafe.Add(a, uint32(b))) = j | 2
				f = e
				g = k
			} else {
				if j&2 != 0 {
					f = e
					g = h
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(b+4)))
					f = q | e
					g = h
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(b+16)))
			if l != 0 {
				b = l
				e = f
				h = g
				continue
			}
			break
			break
		}
		n = f
		o = g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = n
	m.StepsLeft = d
	return o
}
func Fn11593(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, l, d, c, n, e, o, p, f, g, h, i, q int32
	_ = k
	j = m.G0
	b = j - 16
	m.G0 = b
	k = 28526916
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = int32(int64(l) | int64(int32(1)<<(uint(l0)%32)))
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	c = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d+32)))
		e = *(*int32)(unsafe.Add(a, uint32(n+228)))
		if e == 0 {
			o = *(*int32)(unsafe.Add(a, uint32(d+36)))
			p = *(*int32)(unsafe.Add(a, uint32(o+24)))
			f = p
		} else {
			f = e
		}
		g = f
	} else {
		g = c
	}
	h = 16
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q | 4
	m.G0 = b + h
	return
}
func Fn11594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, i, d, e, f, g, h, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = b + 244
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(i) | int64(int32(1)<<(uint(l0)%32)))
	d = *(*int32)(unsafe.Add(a, uint32(b+228)))
	if d == 0 {
		goto b
	}
	g = d
c:
	h = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j | 4
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+232)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if f == 0 {
		goto a
	}
	g = f
	goto c
}
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l1
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
	m.StepsLeft = b
	return 0
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn5728(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn11643(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, u, v, w, x, y, z, A int32
	var e, B, C, D, E, F, G, H, d, I, J, K, L, N, O, P int32
	var Q, f, R, S, g, T, U, V, W, X, Y, h, Z, aa, ab, ac int32
	var ad, i, ae, j, af, ag, ah, ai, aj, ak, k, al, am, an, ao, ap int32
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
c:
	t = m.G1
	u = m.G1
	if u == 2 {
		goto d
	}
	e = 0
e:
	if base.B2i32(t == 0)|base.B2i32(e == 0) != 0 {
		goto f
	}
	j = c
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto c
i:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + k
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + k
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto e
f:
	B = m.G1
	if B == 2 {
		goto j
	}
	d = c
k:
	I = m.G1
	J = m.G1
	if J == 2 {
		goto l
	}
	f = 0
m:
	if base.B2i32(I == 0)|base.B2i32(f == 0) != 0 {
		goto n
	}
	g = d
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ae = m.G1
	if ae == 1 {
		goto i
	}
	j = i
	goto g
j:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	d = H
	goto k
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	h = 4
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + h
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + h
	i = 0
	goto a
l:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Q
	goto m
n:
	m.StepsLeft = b - 1
	R = Fn6011(m, d, 2934)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	g = R
	goto o
p:
	i = g
	goto a
h:
	m.StepsLeft = b
	return j
}
func Fn11648(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, i, g, d, h, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			i = *(*int32)(unsafe.Add(b, uint32(c+4)))
			m.StepsLeft = a - 1
			Fn5863(m, c, i+12)
			b = m.M
			a = m.StepsLeft
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if g != 0 {
		d = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(d)))
			j = *(*int32)(unsafe.Add(b, uint32(d+4)))
			m.StepsLeft = a - 1
			Fn5863(m, d, j+12)
			b = m.M
			a = m.StepsLeft
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
}
func Fn11649(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, i, g, d, h, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			i = *(*int32)(unsafe.Add(b, uint32(c+4)))
			m.StepsLeft = a - 1
			Fn5863(m, c, i+12)
			b = m.M
			a = m.StepsLeft
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if g != 0 {
		d = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(d)))
			j = *(*int32)(unsafe.Add(b, uint32(d+4)))
			m.StepsLeft = a - 1
			Fn5863(m, d, j+12)
			b = m.M
			a = m.StepsLeft
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a - 1
	Fn5863(m, l0, 12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var f, b, c, d, g, j, e, k, h int32
	f = l0 >> 31
	b = l0 ^ f - f
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = 10
		g = base.I32_div_u_s(b, d)
		j = b - g*d | 48
		*(*uint8)(unsafe.Add(i, uint32(l1-c&255+d))) = uint8(j)
		e = c + 1
		if 9 < uint32(b) {
			b = g
			c = e
			continue
		}
		break
		break
	}
	if l0 < 0 {
		k = 45
		*(*uint8)(unsafe.Add(i, uint32(l1-e&255+10))) = uint8(k)
		h = c + 2
	} else {
		h = e
	}
	m.StepsLeft = a
	return h & 255
}
func Fn11681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[104]))))
	if n&2 == 0 {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn11682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[104]))))
	if n&8 == 0 {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn11684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[104]))))
	if n&32 == 0 {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn11686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*int8)(unsafe.Add(c, uint32(h)+uint32(_consts[104]))))
	if 0 <= n {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn11742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var j, k, b, f, c, d, l, e, g, i int32
	_ = l
	j = *(*int32)(unsafe.Add(h, uint32(l0)))
	k = *(*int32)(unsafe.Add(h, uint32(l0+8)))
	b = 0
	f = j - 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(uint32(f-b)>>1) + b
	d = *(*int32)(unsafe.Add(h, uint32(k+c<<2)))
	if d == l1 {
		i = c
		goto b
	}
	l = base.B2i32(uint32(d) < uint32(l1))
	if uint32(d) < uint32(l1) {
		goto c
	}
	e = b
d:
	if uint32(d) < uint32(l1) {
		goto e
	}
	g = c - 1
f:
	if uint32(e) <= uint32(g) {
		b = e
		f = g
		goto a
	}
	i = e - 1
b:
	m.StepsLeft = a
	return l2 + i
c:
	e = c + 1
	goto d
e:
	g = f
	goto f
}
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var k, i, c, g, d, e, l, f, h, j, n int32
	_ = l
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = 0
	g = k - 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(uint32(g-c)>>1) + c
	e = *(*int32)(unsafe.Add(a, uint32(i+d<<2)))
	if l2 == e {
		goto b
	}
	l = base.B2i32(uint32(e) < uint32(l2))
	if uint32(e) < uint32(l2) {
		goto c
	}
	f = c
d:
	if uint32(e) < uint32(l2) {
		goto e
	}
	h = d - 1
f:
	if uint32(f) <= uint32(h) {
		c = f
		g = h
		goto a
	}
	j = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + l3
	n = *(*int32)(unsafe.Add(a, uint32(i+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2 - n
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3 + d
	m.StepsLeft = b
	return
c:
	f = d + 1
	goto d
e:
	h = g
	goto f
}
func Fn11905(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, c, f, l, g, n, o, h, i, j, p int32
	d = 0
	e = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	if k != 0 {
		c = d
		f = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
			g = l + c
			n = *(*int32)(unsafe.Add(b, uint32(g+4)))
			o = *(*int32)(unsafe.Add(b, uint32(g)))
			m.StepsLeft = a - 1
			Fn5863(m, n, o<<3)
			b = m.M
			a = m.StepsLeft
			h = f + 1
			i = *(*int32)(unsafe.Add(b, uint32(e)))
			if uint32(h) < uint32(i) {
				c = c + 12
				f = h
				continue
			}
			break
			break
		}
		j = i * 12
	} else {
		j = 0
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn5863(m, p, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5863(m, l0, 52)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12043(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, d, c, f, g, h, i, a int32
	e = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0+200)))
	c = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	if d == c {
		a = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d-1))))
	if f == 10 {
		a = e
		goto a
	}
	if f == 191 {
		goto b
	}
	a = 0
a:
	return a
b:
	g = 0
	if d-c != 3 {
		a = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 239 {
		a = g
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	return base.B2i32(i == 187)
}
func Fn12146(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[105])))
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
func Fn12323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var c, d, e, b, h, f, i, j, g, k int32
	if l2 == 0 {
		goto a
	}
	c = l0
	d = l1
	e = l2 - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(l, uint32(c))))
	if uint32((b-65)&255) < 26 {
		goto c
	}
	h = b
d:
	f = int32(*(*uint8)(unsafe.Add(l, uint32(d))))
	if uint32((f-65)&255) < 26 {
		goto e
	}
	i = f
f:
	j = h - i
	if j != 0 {
		k = j
		goto g
	}
	if b == 0 {
		goto a
	}
	g = 1
	if e != 0 {
		c = c + g
		d = d + g
		e = e - g
		goto b
	}
a:
	k = 0
g:
	m.StepsLeft = a
	return k
c:
	h = b | 32
	goto d
e:
	i = f | 32
	goto f
}
func Fn12405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, p, h, q, r, i, s, j, k, t, u, v, b int32
	var c, l, n, o int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e == 10 {
		goto a
	}
	i = 1
	if d&255 == i {
		goto b
	}
	b = 0
	c = e
c:
	if c == 13 {
		n = b
		o = i
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l3+b))) = uint8(c)
	l = b + 1
e:
	n = l
	o = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	return n
a:
	f = 1
	g = l0 + f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d&255 != 0 {
		goto f
	}
	h = f
g:
	q = p | h
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
	r = 10
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(r)
	l = 1
	goto e
f:
	h = 2
	goto g
b:
	s = 10
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(s)
	j = 1
	k = l0 + j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = t | 4
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = j
	c = v
	goto c
}
func Fn12430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, i, e, j, k int32
	b = *(*int32)(unsafe.Add(a, _consts[106]))
	if b == 0 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
		return c
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = d
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	if i == d {
		e = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
		return 0
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	return b + 12
}
func Fn12431(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, i, j, k, l, n, o, p, e, q, r int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if f == 0 {
		g = 28658996
		*(*int32)(unsafe.Add(a, _consts[110])) = g
		c = 28527916
		*(*int32)(unsafe.Add(a, _consts[111])) = 28527924
		d = 1
		*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(d)
		*(*int32)(unsafe.Add(a, _consts[112])) = c
		*(*int32)(unsafe.Add(a, _consts[113])) = c
		m.G1 = d
		m.G2 = c
		h = dynamicOffset(m.G2)
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		j = m.G2
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		if uint32(k) < uint32(i) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.StepsLeft = b
			return
		}
	} else {
		m.G1 = 0
		l = dynamicOffset(m.G2)
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		o = m.G2
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		if uint32(p) < uint32(n) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, _consts[112])) = e
			*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(e)
			q = *(*int32)(unsafe.Add(a, _consts[111]))
			r = *(*int32)(unsafe.Add(a, _consts[110]))
			m.StepsLeft = b - 1
			m.T0[l0].(func(*base.Module, int32, int32))(m, q, r)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b
			return
		}
	}
}
func Fn12495(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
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
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	Fn12556(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12529(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = m.Wasi_snapshot_preview1.Fd_datasync(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e & 65535
}
func Fn12542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, w, x, e, y, z, A, B, C, D, f, E, F, G, H, I int32
	g = m.G1
	if g == 2 {
		goto a
	}
	c = l0
b:
	o = m.G1
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(o == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
	e = c
f:
	y = m.G1
	if y == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto b
h:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = D + f
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + f
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b - 1
	w = m.Wasi_snapshot_preview1.Fd_sync(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.G1
	if x == 1 {
		goto h
	}
	e = w
	goto f
g:
	m.StepsLeft = b
	return e & 65535
}
func Fn12556(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, o, p, q, r, s, t, u int32
	var d, v, w, x, y, z, A, B, e, C, D, E, F, G int32
	f = m.G1
	if f == 2 {
		goto a
	}
	c = l0
b:
	n = m.G1
	o = m.G1
	if o == 2 {
		goto c
	}
	d = 0
d:
	if base.B2i32(n == 0)|base.B2i32(d == 0) != 0 {
		goto e
	}
f:
	w = m.G1
	if w == 0 {
		goto g
	}
	m.StepsLeft = b
	return
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = l
	goto b
h:
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = B + e
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + e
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
	d = u
	goto d
e:
	m.StepsLeft = b - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.G1
	if v == 1 {
		goto h
	}
	goto f
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12580(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, I, ab, ac, ad, J, e, ae, af, ag int32
	var ah, ai, l, aj, ak, al, am, K, L, N, f, an, ao, ap, aq, ar int32
	var as, at, g, au, av, n, o, h, i, aw, O, ax, ay, p, az, P int32
	var Q, j, q, aA, aB, c, w, x, y, z, A, B, C, D, aC, R int32
	var aD, aE, d, k, E, aF, aG, aH, F, aI, G, S, T, aJ, aK, aL int32
	var H, aM, r, s, t, u, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1 int32
	U = m.G1
	if U == 2 {
		goto f
	}
	I = 0
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	J = 0
	if base.B2i32(ad == J)|base.B2i32(I == J) != 0 {
		goto j
	}
b:
	m.StepsLeft = b
	return
k:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	I = aa
	goto g
h:
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	if ac != -1 {
		goto b
	}
	goto i
j:
	e = 0
	ae = m.G1
	if ae == 2 {
		goto l
	}
	K = e
	L = e
	N = e
	f = e
m:
	an = m.G1
	if an == 2 {
		goto n
	}
	g = e
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	o = K
	h = L
	i = N
q:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(g == O) != 0 {
		goto r
	}
	p = o
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	j = p
	q = h
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	B = j
	C = q
	D = f
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	d = B
	k = C
	E = D
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	F = E
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
E:
	G = d
	S = k
	T = F
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	H = G
c:
	aM = m.G1
	if aM == 0 {
		goto J
	}
d:
	aW = m.G1
	if aW == 1 {
		goto k
	}
	goto b
l:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = aj
	L = am
	N = ak
	f = al
	goto m
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = u
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	goto d
n:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	g = at
	goto o
p:
	av = m.G0
	n = av - 16
	m.G0 = n
	o = n + 12
	h = n + 8
	i = n
	goto q
r:
	m.StepsLeft = b - 1
	ax = Fn12524(m, o, h)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		r = o
		s = h
		t = f
		u = 0
		goto a
	}
	p = ax
	goto s
t:
	if p != 0 {
		G = p
		S = h
		T = f
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P != 0 {
		Q = P + 1
		j = Q
		q = base.B2i32(Q == 0)
		goto u
	}
	H = 28757644
	goto c
v:
	if q != 0 {
		y = j
		z = q
		A = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn12767(m, aB)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(c == 0)
	if c == 0 {
		y = j
		z = c
		A = w
		goto e
	}
	m.StepsLeft = b - 1
	x = Fn12772(m, j, 4)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		d = x
		k = c
		E = w
		goto A
	}
	m.StepsLeft = b - 1
	Fn12770(m, c)
	a = m.M
	b = m.StepsLeft
	y = x
	z = c
	A = w
e:
	B = y
	C = z
	D = A
	goto w
x:
	m.StepsLeft = b - 1
	Fn12495(m, 70)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		r = B
		s = C
		t = D
		u = R
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	aG = Fn12523(m, d, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		r = d
		s = k
		t = E
		u = 2
		goto a
	}
	F = aG
	goto C
D:
	if F == 0 {
		H = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn12770(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12770(m, d)
	a = m.M
	b = m.StepsLeft
	goto E
G:
	m.StepsLeft = b - 1
	Fn12495(m, 71)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		r = G
		s = S
		t = T
		u = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[114])) = H
	m.G0 = i + 16
	goto d
}
func Fn12609(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 28757728
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	c = 25165824
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	d = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[122])) = d
	*(*int32)(unsafe.Add(a, _consts[123])) = 8388608
	return
}
func Fn12628(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, ac, u, v, w, x, j, y, k, z, A, l, B, C int64
	var D, E, F, G, H, d, I, ad, e, n, J, ae, f, o, K, af int32
	var g, L, b, N, p, O, P, Q, q, R, h, S, ag, r, T, U int32
	var V, W, X, i, ah, Y, Z, ai, aa, s, ab int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(t-67908586878892801) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[54])) = 61
	ab = 0
d:
	m.StepsLeft = c
	return ab
b:
	D = l1 + 32
	E = l1 + 36
	F = l1 + 40
	if D != 0 {
		goto e
	}
f:
	if E != 0 {
		goto g
	}
h:
	if F != 0 {
		goto i
	}
j:
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	u = t + ac
	G = -1
	if uint64(u-67908586878892801) < 18310926899920143615 {
		s = G
		goto a
	}
	v = u - 951868800
	w = 86400
	x = base.I64_div_s(v, w)
	j = v - x*w
	y = 63
	k = j>>(uint(y)%64) + x
	z = 146097
	A = base.I64_div_s(k, z)
	l = k - A*z
	H = base.I32_wrap_i64(l)
	if l < 0 {
		goto k
	}
	d = H
l:
	I = 36524
	ad = base.I32_div_u_s(d, I)
	if uint32(d-146096) < uint32(I) {
		goto m
	}
	e = ad
n:
	n = e*-36524 + d
	J = 1461
	ae = base.I32_div_s(n, J)
	if uint32(n-36525) < uint32(J) {
		goto o
	}
	f = ae
p:
	o = f*-1461 + n
	K = 365
	af = base.I32_div_s(o, K)
	if uint32(o-1460) < uint32(K) {
		goto q
	}
	g = af
r:
	L = 31
	B = base.I64_rem_s(k+3, int64(7))
	b = g*-365 + o
	N = 0
	if L <= b {
		goto s
	}
	h = N
	S = b
t:
	ag = base.B2i32(9 < uint32(h))
	C = (l>>(uint(y)%64)+A)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ag)
	if uint64(C-2147483548) < 18446744069414584320 {
		s = G
		goto a
	}
	r = 0
	T = 306
	if b < T {
		goto u
	}
	U = b - T
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	V = base.I32_wrap_i64(B)
	if B < 0 {
		goto w
	}
	W = V
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + 1
	X = base.I32_wrap_i64(j)
	if j < 0 {
		goto y
	}
	i = X
z:
	ah = base.I32_div_u_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(C) + 100
	Y = 60
	Z = base.I32_div_u_s(i, Y)
	ai = base.I32_rem_u_s(Z, Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	if 9 < uint32(h) {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - Z*60
	s = 0
a:
	if 0 <= s {
		ab = l1
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = 28459638
	goto j
k:
	d = H + 146097
	goto l
m:
	e = 3
	goto n
o:
	f = 24
	goto p
q:
	g = 3
	goto r
s:
	p = N
	O = b
	P = L
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = p + 1
	q = O - P
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[124]))))
	if R <= q {
		p = Q
		O = q
		P = R
		goto C
	}
	h = Q
	S = q
	goto t
u:
	U = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
	goto v
w:
	W = V + 7
	goto x
y:
	i = X + 86400
	goto z
A:
	aa = -10
	goto B
}
func Fn12633(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[54])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[125]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn12640(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var n, g int32
	var e, a, j, h, o, p, q, c, r, s, k, t, l, d, u, i float64
	var v, x, y float64
	var f, w int64
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52)) & 2047
	if uint32(n) <= 1023 {
		goto e
	}
	if uint32(n) <= 1048 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn12671(m, l0)
	b = m.StepsLeft
	m.StepsLeft = b
	return base.F64_add(y, float64(0.6931471805599453))
e:
	e = base.F64_add(l0, float64(-1))
	a = base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(e, e), base.F64_add(e, e))))
	j = float64(0)
	f = base.I64_reinterpret_f64(a)
	if f <= 4601133429810003967 {
		goto g
	}
	if uint64(f) <= 9218868437227405311 {
		goto b
	}
	i = a
a:
	m.StepsLeft = b
	return i
c:
	i = u
	goto a
d:
	k = base.F64_div(c, base.F64_add(c, float64(2)))
	t = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	l = base.F64_mul(k, k)
	d = base.F64_mul(l, l)
	u = base.F64_add(base.F64_mul(r, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(k, base.F64_add(t, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(l, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), s), t)))
	goto c
b:
	h = base.F64_add(a, float64(1))
	w = base.I64_reinterpret_f64(h)
	g = base.I32_wrap_i64(int64(uint64(w)>>32)) + 614242
	if uint32(g) <= 1129316351 {
		goto h
	}
	p = j
i:
	q = base.F64_convert_i32_s(int32(uint32(g)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(w&4294967295|base.I64_extend_i32_u(g&1048575+1072079006)<<32), float64(-1))
	r = q
	s = base.F64_add(base.F64_mul(q, float64(1.9082149292705877e-10)), p)
	goto d
g:
	if 13830554455654793216 <= uint64(f) {
		goto j
	}
	if uint32(base.I32_wrap_i64(int64(uint64(f)>>31))) < 2034237440 {
		goto k
	}
	if 13822319959671308288 <= uint64(f) {
		goto b
	}
	c = a
	r = j
	s = j
	goto d
j:
	if base.F64_eq(a, float64(-1)) != 0 {
		u = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	i = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
k:
	i = a
	goto a
h:
	if 1074790399 < uint32(g) {
		goto l
	}
	o = base.F64_sub(a, base.F64_add(h, float64(-1)))
m:
	p = base.F64_div(o, h)
	goto i
l:
	o = base.F64_add(base.F64_sub(a, h), float64(1))
	goto m
f:
	v = float64(-1)
	m.StepsLeft = b - 1
	x = Fn12671(m, base.F64_add(base.F64_add(l0, l0), base.F64_div(v, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), v))))))
	b = m.StepsLeft
	m.StepsLeft = b
	return x
}
func Fn12645(m *base.Module, l0 float64) float64 {
	var b, n, o, a, i, f, p, q, r, c, s, t, j, u, k, d float64
	var v, g, l, w float64
	var x, e, y int64
	var z, h int32
	b = base.F64_abs(l0)
	x = base.I64_reinterpret_f64(l0)
	z = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(z) <= 1021 {
		goto e
	}
	o = base.F64_div(b, base.F64_sub(float64(1), b))
	a = base.F64_add(o, o)
f:
	i = float64(0)
	e = base.I64_reinterpret_f64(a)
	if e <= 4601133429810003967 {
		goto g
	}
	if uint64(e) <= 9218868437227405311 {
		goto b
	}
	g = a
a:
	l = base.F64_mul(g, float64(0.5))
h:
	if x < 0 {
		goto i
	}
	w = l
j:
	return w
e:
	if uint32(z) < 991 {
		l = b
		goto h
	}
	n = base.F64_add(b, b)
	a = base.F64_add(n, base.F64_div(base.F64_mul(b, n), base.F64_sub(float64(1), b)))
	goto f
c:
	g = v
	goto a
d:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	u = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	v = base.F64_add(base.F64_mul(s, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(j, base.F64_add(u, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), t), u)))
	goto c
b:
	f = base.F64_add(a, float64(1))
	y = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(y)>>32)) + 614242
	if uint32(h) <= 1129316351 {
		goto k
	}
	q = i
l:
	r = base.F64_convert_i32_s(int32(uint32(h)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(y&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32), float64(-1))
	s = r
	t = base.F64_add(base.F64_mul(r, float64(1.9082149292705877e-10)), q)
	goto d
g:
	if 13830554455654793216 <= uint64(e) {
		goto m
	}
	if uint32(base.I32_wrap_i64(int64(uint64(e)>>31))) < 2034237440 {
		goto n
	}
	if 13822319959671308288 <= uint64(e) {
		goto b
	}
	c = a
	s = i
	t = i
	goto d
m:
	if base.F64_eq(a, float64(-1)) != 0 {
		v = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	g = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
n:
	g = a
	goto a
k:
	if 1074790399 < uint32(h) {
		goto o
	}
	p = base.F64_sub(a, base.F64_add(f, float64(-1)))
p:
	q = base.F64_div(p, f)
	goto l
o:
	p = base.F64_add(base.F64_sub(a, f), float64(1))
	goto p
i:
	w = base.F64_neg(l)
	goto j
}
func Fn12647(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn12650(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn12653(m *base.Module, l0 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var a, y, l, n, z, b, p, A, f, B, C, D, i, E, F, q float64
	var G, H, I, r, e, J, K, X, Y, Z, L, N, O, aa, ab, j float64
	var s, ac, ad, ae, af, ag, P, ah, Q, g, ai, R, S float64
	var t, u, v, w, aj, T int64
	var o, U, x, h, k, V, W int32
	a = base.F64_abs(l0)
	t = base.I64_reinterpret_f64(a)
	if uint64(t) <= 4604418530035630079 {
		goto g
	}
	if uint64(t) <= 4649454526309335039 {
		goto h
	}
	m.StepsLeft = c - 1
	ai = Fn12660(m, base.F64_add(a, float64(-1416.0996898839683)))
	d = m.M
	c = m.StepsLeft
	R = float64(2.247116418577895e+307)
	S = base.F64_mul(base.F64_mul(ai, R), R)
i:
	m.StepsLeft = c
	return S
g:
	if uint64(t) < 4490088828488384512 {
		S = float64(1)
		goto i
	}
	u = base.I64_reinterpret_f64(a)
	o = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if 1078159482 <= uint32(o) {
		goto j
	}
	if uint32(o) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(o) {
		goto c
	}
	if 0 <= u {
		goto l
	}
	x = -1
	l = float64(-1.9082149292705877e-10)
	n = base.F64_add(a, float64(0.6931471803691238))
d:
	z = base.F64_sub(n, l)
	b = z
	h = x
	p = base.F64_sub(base.F64_sub(n, z), l)
m:
	A = base.F64_mul(b, float64(0.5))
	f = base.F64_mul(b, A)
	B = base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	C = base.F64_sub(float64(3), base.F64_mul(B, A))
	D = base.F64_mul(f, base.F64_div(base.F64_sub(B, C), base.F64_sub(float64(6), base.F64_mul(b, C))))
	if h == 0 {
		goto n
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(D, p)), p), f)
	switch h + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	F = base.F64_reinterpret_i64(base.I64_extend_i32_u(h+1023) << 52)
	if 57 <= uint32(h) {
		goto q
	}
	H = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-h) << 52)
	if uint32(h) <= 19 {
		goto r
	}
	I = base.F64_add(base.F64_sub(b, base.F64_add(i, H)), float64(1))
s:
	r = base.F64_mul(I, F)
e:
	e = r
a:
	J = float64(1)
	K = base.F64_add(e, J)
	m.StepsLeft = c
	return base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(K, K)), J)
k:
	if uint32(o) < 1016070144 {
		r = a
		goto e
	}
	b = a
	h = 0
	p = float64(0)
	goto m
c:
	U = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	y = base.F64_convert_i32_s(U)
	x = U
	l = base.F64_mul(y, float64(1.9082149292705877e-10))
	n = base.F64_add(a, base.F64_mul(y, float64(-0.6931471803691238)))
	goto d
j:
	if base.F64_ne(a, a) != 0 {
		r = a
		goto e
	}
	if u < 0 {
		goto t
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto c
	}
	e = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
t:
	e = float64(-1)
	goto a
l:
	x = 1
	l = float64(1.9082149292705877e-10)
	n = base.F64_add(a, float64(-0.6931471803691238))
	goto d
n:
	e = base.F64_sub(b, base.F64_sub(base.F64_mul(b, D), f))
	goto a
p:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto u
	}
	E = base.F64_sub(b, i)
	e = base.F64_add(base.F64_add(E, E), float64(1))
	goto a
o:
	e = base.F64_add(base.F64_mul(base.F64_sub(b, i), float64(0.5)), float64(-0.5))
	goto a
u:
	e = base.F64_mul(base.F64_sub(i, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
q:
	q = base.F64_add(base.F64_sub(b, i), float64(1))
	if h == 1024 {
		goto v
	}
	G = base.F64_mul(q, F)
w:
	e = base.F64_add(G, float64(-1))
	goto a
v:
	G = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto w
r:
	I = base.F64_add(base.F64_sub(float64(1), H), base.F64_sub(b, i))
	goto s
h:
	v = base.I64_reinterpret_f64(a)
	k = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if uint32(k-969) < 63 {
		goto x
	}
	if uint32(k) < 969 {
		goto y
	}
	if uint32(k) < 1033 {
		V = 0
		goto f
	}
	if v == -4503599627370496 {
		goto z
	}
	if k == 2047 {
		goto A
	}
	if v < 0 {
		goto B
	}
	m.StepsLeft = c - 1
	Y = Fn12659(m, 0)
	d = m.M
	c = m.StepsLeft
	g = Y
b:
	m.StepsLeft = c
	return base.F64_mul(base.F64_add(g, base.F64_div(float64(1), g)), float64(0.5))
f:
	Z = *(*float64)(unsafe.Add(d, _consts[126]))
	L = *(*float64)(unsafe.Add(d, _consts[127]))
	N = base.F64_add(base.F64_mul(a, Z), L)
	O = base.F64_sub(N, L)
	aa = *(*float64)(unsafe.Add(d, _consts[128]))
	ab = *(*float64)(unsafe.Add(d, _consts[129]))
	j = base.F64_add(base.F64_mul(O, aa), base.F64_add(base.F64_mul(O, ab), a))
	s = base.F64_mul(j, j)
	ac = *(*float64)(unsafe.Add(d, _consts[130]))
	ad = *(*float64)(unsafe.Add(d, _consts[131]))
	ae = *(*float64)(unsafe.Add(d, _consts[132]))
	af = *(*float64)(unsafe.Add(d, _consts[133]))
	w = base.I64_reinterpret_f64(N)
	W = base.I32_wrap_i64(w) << 4 & 2032
	ag = *(*float64)(unsafe.Add(d, uint32(W)+uint32(_consts[134])))
	P = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(j, ac), ad)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(j, ae), af)), base.F64_add(ag, j)))
	aj = *(*int64)(unsafe.Add(d, uint32(W)+uint32(_consts[135])))
	T = aj + w<<45
	if V == 0 {
		goto C
	}
	Q = base.F64_reinterpret_i64(T)
	g = base.F64_add(base.F64_mul(Q, P), Q)
	goto b
x:
	V = k
	goto f
y:
	g = float64(1)
	goto b
z:
	g = float64(0)
	goto b
A:
	g = base.F64_add(a, float64(1))
	goto b
B:
	m.StepsLeft = c - 1
	X = Fn12658(m, 0)
	d = m.M
	c = m.StepsLeft
	g = X
	goto b
C:
	m.StepsLeft = c - 1
	ah = Fn12661(m, P, T, w)
	d = m.M
	c = m.StepsLeft
	g = ah
	goto b
}
func Fn12661(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var c, b, d, a, e, f, g float64
	if l2&2147483648 == 0 {
		c = base.F64_reinterpret_i64(l1 - 4544132024016830464)
		return base.F64_mul(base.F64_add(base.F64_mul(c, l0), c), float64(5.486124068793689e+303))
	}
	b = base.F64_reinterpret_i64(l1 + 4602678819172646912)
	d = base.F64_mul(b, l0)
	a = base.F64_add(d, b)
	if base.F64_lt(a, float64(1)) != 0 {
		e = float64(1)
		f = base.F64_add(a, e)
		g = base.F64_add(base.F64_add(f, base.F64_add(base.F64_add(d, base.F64_sub(b, a)), base.F64_add(a, base.F64_sub(e, f)))), float64(-1))
	} else {
		g = a
	}
	return base.F64_mul(g, float64(2.2250738585072014e-308))
}
func Fn12664(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h int64
	var i, d, j, e, n, o int32
	var c, p, k, f, l float64
	g = base.I64_reinterpret_f64(l0)
	i = 2047
	d = base.I32_wrap_i64(int64(uint64(g)>>52)) & i
	if d != i {
		goto b
	}
	l = l0
c:
	m.StepsLeft = b
	return l
b:
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d - 1022
		l = base.F64_reinterpret_i64(g&-9218868437227405313 | 4602678819172646912)
		goto c
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		goto d
	}
	c = base.F64_mul(l0, float64(1.8446744073709552e+19))
	h = base.I64_reinterpret_f64(c)
	j = 2047
	e = base.I32_wrap_i64(int64(uint64(h)>>52)) & j
	if e != j {
		goto e
	}
	k = c
f:
	f = k
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + -64
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return l0
e:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e - 1022
		k = base.F64_reinterpret_i64(h&-9218868437227405313 | 4602678819172646912)
		goto f
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		p = Fn12664(m, base.F64_mul(c, float64(1.8446744073709552e+19)), l1)
		a = m.M
		b = m.StepsLeft
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = n + -64
		f = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = c
	goto a
}
func Fn12676(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a != b {
		goto b
	}
	g = l1
c:
	return g
a:
	return base.F64_add(l0, l1)
b:
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e == 0 {
		goto d
	}
	if base.B2i32(0 <= a^b)&base.B2i32(uint64(e) <= uint64(d)) == 0 {
		goto e
	}
	g = base.F64_reinterpret_i64(a + 1)
	goto c
d:
	if d == 0 {
		goto f
	}
	f = base.F64_copysign(float64(5e-324), l1)
g:
	return f
f:
	f = l1
	goto g
e:
	return base.F64_reinterpret_i64(a - 1)
}
func Fn12683(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	var h, a, s, i, j, t, c, l, u, d, v, w, x, g, y, z float64
	var n, A, B, C, o, b, G, D, E float64
	var p, q int64
	var k, F, r, e int32
	h = base.F64_copysign(float64(0.5), l0)
	a = base.F64_abs(l0)
	p = base.I64_reinterpret_f64(a)
	if uint64(p) <= 4649454526309335039 {
		goto e
	}
	m.StepsLeft = f - 1
	G = Fn12660(m, base.F64_add(a, float64(-1416.0996898839683)))
	f = m.StepsLeft
	D = float64(2.247116418577895e+307)
	E = base.F64_mul(base.F64_add(h, h), base.F64_mul(base.F64_mul(G, D), D))
f:
	m.StepsLeft = f
	return E
e:
	q = base.I64_reinterpret_f64(a)
	k = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if 1078159482 <= uint32(k) {
		goto g
	}
	if uint32(k) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(k) {
		goto b
	}
	if 0 <= q {
		goto i
	}
	r = -1
	i = float64(-1.9082149292705877e-10)
	j = base.F64_add(a, float64(0.6931471803691238))
c:
	t = base.F64_sub(j, i)
	c = t
	e = r
	l = base.F64_sub(base.F64_sub(j, t), i)
j:
	u = base.F64_mul(c, float64(0.5))
	d = base.F64_mul(c, u)
	v = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	w = base.F64_sub(float64(3), base.F64_mul(v, u))
	x = base.F64_mul(d, base.F64_div(base.F64_sub(v, w), base.F64_sub(float64(6), base.F64_mul(c, w))))
	if e == 0 {
		goto k
	}
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(x, l)), l), d)
	switch e + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	z = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if 57 <= uint32(e) {
		goto n
	}
	B = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if uint32(e) <= 19 {
		goto o
	}
	C = base.F64_add(base.F64_sub(c, base.F64_add(g, B)), float64(1))
p:
	o = base.F64_mul(C, z)
d:
	b = o
a:
	if uint64(p) <= 4607182418800017407 {
		goto q
	}
	m.StepsLeft = f
	return base.F64_mul(h, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
h:
	if uint32(k) < 1016070144 {
		o = a
		goto d
	}
	c = a
	e = 0
	l = float64(0)
	goto j
b:
	F = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	s = base.F64_convert_i32_s(F)
	r = F
	i = base.F64_mul(s, float64(1.9082149292705877e-10))
	j = base.F64_add(a, base.F64_mul(s, float64(-0.6931471803691238)))
	goto c
g:
	if base.F64_ne(a, a) != 0 {
		o = a
		goto d
	}
	if q < 0 {
		goto r
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto b
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
r:
	b = float64(-1)
	goto a
i:
	r = 1
	i = float64(1.9082149292705877e-10)
	j = base.F64_add(a, float64(-0.6931471803691238))
	goto c
k:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, x), d))
	goto a
m:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto s
	}
	y = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(y, y), float64(1))
	goto a
l:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
s:
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
n:
	n = base.F64_add(base.F64_sub(c, g), float64(1))
	if e == 1024 {
		goto t
	}
	A = base.F64_mul(n, z)
u:
	b = base.F64_add(A, float64(-1))
	goto a
t:
	A = base.F64_mul(base.F64_add(n, n), float64(8.98846567431158e+307))
	goto u
o:
	C = base.F64_add(base.F64_sub(float64(1), B), base.F64_sub(c, g))
	goto p
q:
	if uint64(p) < 4490088828488384512 {
		E = l0
		goto f
	}
	m.StepsLeft = f
	return base.F64_mul(h, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
}
func Fn12685(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	w := m.M
	var Z, g, l, x, y, aa, z, ab, A, B, C, ac, D, E int32
	var n, F, d, o, h, G, a, H, j, I, J, K, L, N, p, q float64
	var O, c, r, i, P, b, s, e, Q, R, S, T, U, t, V, W float64
	var X, k float64
	var u, v, Y int64
	Z = m.G0
	g = Z - 16
	m.G0 = g
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044381696 {
			k = l0
		} else {
			n = float64(0)
			x = 0
			u = base.I64_reinterpret_f64(l0)
			y = base.B2i32(uint64(u&9223372002495037440) < 4604249089280835585)
			if y == x {
				aa = base.B2i32(0 <= u)
				if 0 <= u {
					F = n
				} else {
					F = base.F64_neg(n)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), F))
				o = float64(0)
				z = aa
			} else {
				d = l0
				o = n
				z = x
			}
			h = base.F64_mul(d, d)
			G = base.F64_mul(d, h)
			a = base.F64_mul(h, h)
			H = base.F64_add(base.F64_mul(G, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), o)), o))
			j = base.F64_add(d, H)
			if y == 0 {
				I = base.F64_convert_i32_s(int32(1))
				J = base.F64_add(d, base.F64_sub(H, base.F64_div(base.F64_mul(j, j), base.F64_add(j, I))))
				K = base.F64_sub(I, base.F64_add(J, J))
				if z != 0 {
					L = K
				} else {
					L = base.F64_neg(K)
				}
				N = L
			} else {
				N = j
			}
			k = N
		}
	} else {
		if 2146435072 <= uint32(l) {
			k = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = f - 1
			ab = Fn12649(m, l0, g)
			w = m.M
			f = m.StepsLeft
			p = *(*float64)(unsafe.Add(w, uint32(g)))
			q = *(*float64)(unsafe.Add(w, uint32(g)+8))
			A = ab & 1
			B = 0
			v = base.I64_reinterpret_f64(p)
			C = base.B2i32(uint64(v&9223372002495037440) < 4604249089280835585)
			if C == B {
				ac = base.B2i32(0 <= v)
				if 0 <= v {
					O = q
				} else {
					O = base.F64_neg(q)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), O))
				r = float64(0)
				D = ac
			} else {
				c = p
				r = q
				D = B
			}
			i = base.F64_mul(c, c)
			P = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			s = base.F64_add(base.F64_mul(P, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), r)), r))
			e = base.F64_add(c, s)
			if C == 0 {
				E = 1
				Q = base.F64_convert_i32_s(E - A<<(uint(E)%32))
				R = base.F64_add(c, base.F64_sub(s, base.F64_div(base.F64_mul(e, e), base.F64_add(e, Q))))
				S = base.F64_sub(Q, base.F64_add(R, R))
				if D != 0 {
					T = S
				} else {
					T = base.F64_neg(S)
				}
				X = T
			} else {
				if A != 0 {
					U = base.F64_div(float64(-1), e)
					Y = -4294967296
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(U) & Y)
					V = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & Y)
					W = base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(t, base.F64_sub(s, base.F64_sub(V, c))), base.F64_add(base.F64_mul(t, V), float64(1)))), t)
				} else {
					W = e
				}
				X = W
			}
			k = X
		}
	}
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn12704(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, p, g, h, i, q, j, d, k, l, r, n, e, f, o int32
	_ = p
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	p = base.B2i32(b == 114)
	if b == 114 {
		g = 67108864
	} else {
		g = 268435456
	}
	h = 43
	m.StepsLeft = a - 1
	i = Fn12746(m, l0, h)
	c = m.M
	a = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if q == h {
		j = i
	} else {
		j = 0
	}
	if j != 0 {
		d = 335544320
	} else {
		d = g
	}
	k = 120
	m.StepsLeft = a - 1
	l = Fn12746(m, l0, k)
	c = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if r == k {
		n = l
	} else {
		n = 0
	}
	if n != 0 {
		e = d | 16384
	} else {
		e = d
	}
	if b == 114 {
		f = e
	} else {
		f = e | 4096
	}
	if b == 119 {
		o = f | 32768
	} else {
		o = f
	}
	m.StepsLeft = a
	return o | base.B2i32(b == 97)
}
func Fn12719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l2 == 2 {
		goto c
	}
	if 1 < uint32(l2) {
		d = b
		goto d
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l3) < 8 {
		goto b
	}
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3 - c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + c
b:
	if l2 != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f | 64
	d = 0
d:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
}
func Fn12737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, h, I, aQ, J, k, K, L, l, aR, N, n, O, P, o, aS int32
	var A, p, Q, R, q, aT, S, T, d, e, f, aU, r, B, aV, U int32
	var V, W, X, C, D, s, i, j, t, Y, aW, Z, aa, c, g, ab int32
	var u, ac, ad, ae, af, v, E, ag, ah, aX, ai, aj, ak, al, am, an int32
	var ao, aY, ap, aZ, aq, a0, ar, as, a1, a2, a3, at, au, w, F, av int32
	var a4, aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, y int32
	var G, aJ, a5, aK, aL, aM, aN, aO, aP, a6, H int32
	z = 0
	if l3 == z {
		goto g
	}
	if uint32(l1) < uint32(l3) {
		H = z
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	I = 0
	if l0&3 == I {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aQ == h&255 {
		goto h
	}
	J = 1
	k = l1 - J
	K = 0
	L = base.B2i32(k != K)
	l = l0 + J
	if l&3 == K {
		d = l
		e = k
		f = L
		goto a
	}
	if k == 0 {
		d = l
		e = k
		f = L
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aR == h&255 {
		i = l
		j = k
		goto b
	}
	N = 2
	n = l1 - N
	O = 0
	P = base.B2i32(n != O)
	o = l0 + N
	if o&3 == O {
		d = o
		e = n
		f = P
		goto a
	}
	if n == 0 {
		d = o
		e = n
		f = P
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aS == h&255 {
		i = o
		j = n
		goto b
	}
	A = 3
	p = l1 - A
	Q = 0
	R = base.B2i32(p != Q)
	q = l0 + A
	if q&A == Q {
		d = q
		e = p
		f = R
		goto a
	}
	if p == 0 {
		d = q
		e = p
		f = R
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aT == h&255 {
		i = q
		j = p
		goto b
	}
	S = 4
	T = l1 - S
	d = l0 + S
	e = T
	f = base.B2i32(T != 0)
a:
	if f == 0 {
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aU == h&255 {
		D = d
		s = e
		goto f
	}
	if uint32(e) < 4 {
		D = d
		s = e
		goto f
	}
	r = d
	B = e
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = *(*int32)(unsafe.Add(b, uint32(r)))
	U = aV ^ h&255*16843009
	V = -2139062144
	if (16843008-U|U)&V != V {
		i = r
		j = B
		goto b
	}
	W = 4
	X = r + W
	C = B - W
	if 3 < uint32(C) {
		r = X
		B = C
		goto i
	}
	D = X
	s = C
f:
	if s == 0 {
		goto e
	}
	i = D
	j = s
b:
	t = i
	Y = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if h&255 == aW {
		goto k
	}
	Z = 1
	aa = Y - Z
	if aa != 0 {
		t = t + Z
		Y = aa
		goto j
	}
e:
	c = 0
l:
	if l3 == 1 {
		goto m
	}
	if c == 0 {
		goto n
	}
	g = l0 - c + l1
	if uint32(g) < uint32(l3) {
		H = z
		goto c
	}
	switch l3 - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = a - 1
	a6 = Fn12741(m, c, g+c, l2, l3)
	b = m.M
	a = m.StepsLeft
	H = a6
c:
	m.StepsLeft = a
	return H
g:
	m.StepsLeft = a
	return l0
d:
	d = l0
	e = l1
	f = base.B2i32(l1 != I)
	goto a
h:
	i = l0
	j = l1
	goto b
k:
	c = t
	goto l
m:
	m.StepsLeft = a
	return c
n:
	m.StepsLeft = a
	return c
q:
	aC = *(*int32)(unsafe.Add(b, uint32(c)))
	x = 16711935
	aD = 8
	aE = 24
	aF = base.I32_rotr(aC&x, aD) | base.I32_rotr(aC, aE)&x
	aG = *(*int32)(unsafe.Add(b, uint32(l2)))
	aH = base.I32_rotr(aG&x, aD) | base.I32_rotr(aG, aE)&x
	aI = g - 4
	if aI != 0 {
		goto r
	}
	aN = aF
s:
	if aN == aH {
		goto t
	}
	aO = 0
u:
	aP = aO
v:
	m.StepsLeft = a
	return aP
p:
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	ap = 16
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aq = 24
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	ar = 8
	as = aY<<(uint(ap)%32) | aZ<<(uint(aq)%32) | a0<<(uint(ar)%32)
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	at = a1<<(uint(ap)%32) | a2<<(uint(aq)%32) | a3<<(uint(ar)%32)
	au = g - 3
	if au != 0 {
		goto w
	}
	az = as
x:
	if az == at {
		goto y
	}
	aA = 0
z:
	aB = aA
A:
	m.StepsLeft = a
	return aB
o:
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	u = 8
	ac = ab<<(uint(u)%32) | int32(uint32(ab)>>(uint(u)%32))
	ad = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	ae = ad<<(uint(u)%32) | int32(uint32(ad)>>(uint(u)%32))
	af = g - 2
	if af != 0 {
		goto B
	}
	al = ac
C:
	am = 65535
	if al&am == ae&am {
		goto D
	}
	an = 0
E:
	ao = an
F:
	m.StepsLeft = a
	return ao
B:
	v = c
	E = ac
	ag = af
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = 65535
	if E&ah == ae&ah {
		ao = v
		goto F
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(v+2))))
	ai = aX | E<<8
	aj = 1
	ak = ag - aj
	if ak != 0 {
		v = v + aj
		E = ai
		ag = ak
		goto G
	}
	al = ai
	goto C
D:
	an = c + g - 2
	goto E
w:
	w = c
	F = as
	av = au
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == at {
		aB = w
		goto A
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(w+3))))
	aw = (F | a4) << 8
	ax = 1
	ay = av - ax
	if ay != 0 {
		w = w + ax
		F = aw
		av = ay
		goto H
	}
	az = aw
	goto x
y:
	aA = c + g - 3
	goto z
r:
	y = c
	G = aF
	aJ = aI
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == aH {
		aP = y
		goto v
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(y+4))))
	aK = a5 | G<<8
	aL = 1
	aM = aJ - aL
	if aM != 0 {
		y = y + aL
		G = aK
		aJ = aM
		goto I
	}
	aN = aK
	goto s
t:
	aO = c + g - 4
	goto u
}
func Fn12738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var f, b, g, h, i, j, c, d, k, l, u, n, o, p, q, r int32
	var s, t int32
	f = int32(*(*uint16)(unsafe.Add(e, uint32(l0))))
	b = 8
	g = f<<(uint(b)%32) | int32(uint32(f)>>(uint(b)%32))
	h = int32(*(*uint16)(unsafe.Add(e, uint32(l2))))
	i = h<<(uint(b)%32) | int32(uint32(h)>>(uint(b)%32))
	j = l1 - 2
	if j != 0 {
		goto a
	}
	q = g
b:
	r = 65535
	if q&r == i&r {
		goto c
	}
	s = 0
d:
	t = s
e:
	m.StepsLeft = a
	return t
a:
	c = l0
	d = g
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 65535
	if d&l == i&l {
		t = c
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(e, uint32(c+2))))
	n = u | d<<8
	o = 1
	p = k - o
	if p != 0 {
		c = c + o
		d = n
		k = p
		goto f
	}
	q = n
	goto b
c:
	s = l0 + l1 - 2
	goto d
}
func Fn12739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, e, t, f, u, g, h, v, w, x, i, j, c, d, k, y int32
	var l, n, o, p, q, r int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = 16
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = 8
	h = s<<(uint(e)%32) | t<<(uint(f)%32) | u<<(uint(g)%32)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	i = v<<(uint(e)%32) | w<<(uint(f)%32) | x<<(uint(g)%32)
	j = l1 - 3
	if j != 0 {
		goto a
	}
	p = h
b:
	if p == i {
		goto c
	}
	q = 0
d:
	r = q
e:
	m.StepsLeft = b
	return r
a:
	c = l0
	d = h
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == i {
		r = c
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	l = (d | y) << 8
	n = 1
	o = k - n
	if o != 0 {
		c = c + n
		d = l
		k = o
		goto f
	}
	p = l
	goto b
c:
	q = l0 + l1 - 3
	goto d
}
func Fn12740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var f, b, g, h, i, j, k, l, c, d, n, u, o, p, q, r int32
	var s, t int32
	f = *(*int32)(unsafe.Add(e, uint32(l0)))
	b = 16711935
	g = 8
	h = 24
	i = base.I32_rotr(f&b, g) | base.I32_rotr(f, h)&b
	j = *(*int32)(unsafe.Add(e, uint32(l2)))
	k = base.I32_rotr(j&b, g) | base.I32_rotr(j, h)&b
	l = l1 - 4
	if l != 0 {
		goto a
	}
	r = i
b:
	if r == k {
		goto c
	}
	s = 0
d:
	t = s
e:
	m.StepsLeft = a
	return t
a:
	c = l0
	d = i
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == k {
		t = c
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(e, uint32(c+4))))
	o = u | d<<8
	p = 1
	q = n - p
	if q != 0 {
		c = c + p
		d = o
		n = q
		goto f
	}
	r = o
	goto b
c:
	s = l0 + l1 - 4
	goto d
}
func Fn12744(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	g := m.M
	var h, k, i, c, a, d, l, n, o, p, q, f, b, r, j, s int32
	h = 0
	k = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if k == h {
		f = l1
		b = h
		goto a
	}
	i = l0 + 1
	c = l1
	a = k
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d = int32(*(*uint8)(unsafe.Add(g, uint32(c))))
	if d == 0 {
		goto d
	}
	if a == d {
		goto b
	}
	if uint32(a-65) < 26 {
		goto e
	}
	l = a
f:
	if uint32(d-65) < 26 {
		goto g
	}
	n = d
h:
	if l == n {
		goto b
	}
	f = c
	b = a
a:
	if uint32(b-65) < 26 {
		goto i
	}
	r = b
j:
	j = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(j-65) < 26 {
		goto k
	}
	s = j
l:
	m.StepsLeft = e
	return r - s
m:
	f = p
	b = h
	goto a
d:
	f = c
	b = a
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if q != 0 {
		i = i + o
		c = p
		a = q
		goto c
	}
	goto m
e:
	l = a | 32
	goto f
g:
	n = d | 32
	goto h
i:
	r = b | 32
	goto j
k:
	s = j | 32
	goto l
}
func Fn12755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	g := m.M
	var l, n, h, b, i, a, e, o, p, j, q, r, s, f, c, t int32
	var k, u int32
	if l2 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if l != 0 {
		goto c
	}
	s = l1
d:
	f = s
	c = 0
a:
	if uint32(c-65) < 26 {
		goto e
	}
	t = c
f:
	k = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(k-65) < 26 {
		goto g
	}
	u = k
h:
	m.StepsLeft = d
	return t - u
b:
	m.StepsLeft = d
	return 0
c:
	n = 1
	h = l0 + n
	b = l1
	i = l2 - n
	a = l
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if e == 0 {
		f = b
		c = a
		goto a
	}
	if i == 0 {
		f = b
		c = a
		goto a
	}
	if a != e {
		goto j
	}
k:
	j = 1
	q = b + j
	r = int32(*(*uint8)(unsafe.Add(g, uint32(h))))
	if r != 0 {
		h = h + j
		b = q
		i = i - j
		a = r
		goto i
	}
	s = q
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	o = a
m:
	if uint32(e-65) < 26 {
		goto n
	}
	p = e
o:
	if o != p {
		f = b
		c = a
		goto a
	}
	goto k
l:
	o = a | 32
	goto m
n:
	p = e | 32
	goto o
e:
	t = c | 32
	goto f
g:
	u = k | 32
	goto h
}
func Fn12756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var j, k, g, a, h, c, l, i, n, o, d, e, p, q, r int32
	if l2 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if j == 0 {
		goto c
	}
	k = 1
	g = l0 + k
	a = l1
	h = l2 - k
	c = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if c != l {
		d = a
		e = c
		goto a
	}
	if l == 0 {
		d = a
		e = c
		goto a
	}
	if h == 0 {
		d = a
		e = c
		goto a
	}
	i = 1
	n = a + i
	o = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if o != 0 {
		g = g + i
		a = n
		h = h - i
		c = o
		goto d
	}
	d = n
	e = 0
a:
	p = d
	q = e
e:
	r = int32(*(*uint8)(unsafe.Add(f, uint32(p))))
	m.StepsLeft = b
	return q - r
b:
	m.StepsLeft = b
	return 0
c:
	p = l1
	q = 0
	goto e
}
func Fn12764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, f, g, j, x, y, k, z, l, n, o, p, q, r, s, c int32
	var h, t, u, v, d, e, w int32
	i = 0
	f = l0 + 3
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	j = base.B2i32(g != i)
	if g == i {
		d = f
		e = j
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = 24
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	l = 8
	n = x<<16 | y<<(uint(k)%32) | z<<(uint(l)%32) | g
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = 16711935
	q = base.I32_rotr(o&p, l) | base.I32_rotr(o, k)&p
	if n == q {
		d = f
		e = j
		goto a
	}
	r = n
	s = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = s + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = 0
	u = base.B2i32(h != t)
	if h == t {
		d = c
		e = u
		goto a
	}
	v = r<<8 | h
	if v != q {
		r = v
		s = c
		goto b
	}
	d = c
	e = u
a:
	if e != 0 {
		goto c
	}
	w = 0
d:
	m.StepsLeft = b
	return w
c:
	w = d - 3
	goto d
}
func Fn12775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, o, w, x, p, y, h, k, d, f, i, g, q, z, A, B int32
	var C, c, j, r, L, N, l, D, E, O, P, F, Q, e, s, t int32
	var G, H, I, J, R, u, v, n int32
	if l1 == 16 {
		goto e
	}
	o = 28
	if l1&3 != 0 {
		n = o
		goto a
	}
	w = int32(uint32(l1) >> 2)
	if w == 0 {
		n = o
		goto a
	}
	if 1 < uint32(base.I32_popcnt(w)) {
		n = o
		goto a
	}
	if uint32(-64-l1) < uint32(l2) {
		goto f
	}
	x = 16
	if uint32(l1) <= uint32(x) {
		goto g
	}
	p = l1
h:
	y = 16
	if uint32(p) <= uint32(y) {
		goto i
	}
	h = p
j:
	if h&(h-1) == 0 {
		goto k
	}
	k = 32
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(h) {
		k = k << 1
		goto l
	}
	d = k
m:
	if uint32(-64-d) <= uint32(l2) {
		goto n
	}
	if uint32(l2) < 11 {
		goto o
	}
	f = (l2 + 19) & -16
p:
	m.StepsLeft = b - 1
	i = Fn12768(m, d+f+12)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto q
	}
	g = i - 8
	if (d-1)&i == 0 {
		goto r
	}
	q = i - 4
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = 0
	B = (d+i-1)&(A-d) - 8
	if uint32(B-g) <= 15 {
		goto s
	}
	C = A
t:
	c = B + C
	j = c - g
	r = z&-8 - j
	if z&3 == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r | N&l | D
	E = c + r
	O = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = O | l
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j | P&l | D
	F = j + g
	Q = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q | l
	m.StepsLeft = b - 1
	Fn12774(m, g, j)
	a = m.M
	b = m.StepsLeft
	e = c
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&3 == 0 {
		goto c
	}
	t = s & -8
	if uint32(t) <= uint32(f+16) {
		goto c
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f | s&G | 2
	H = e + f
	I = t - f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I | 3
	J = e + t
	R = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = R | G
	m.StepsLeft = b - 1
	Fn12774(m, H, I)
	a = m.M
	b = m.StepsLeft
c:
	u = e + 8
d:
	v = u
v:
	if v == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	n = 0
a:
	m.StepsLeft = b
	return n
e:
	m.StepsLeft = b - 1
	K = Fn12768(m, l2)
	a = m.M
	b = m.StepsLeft
	v = K
	goto v
f:
	m.StepsLeft = b
	return 48
g:
	p = x
	goto h
i:
	h = y
	goto j
k:
	d = h
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[54])) = 48
	u = 0
	goto d
o:
	f = 16
	goto p
q:
	u = 0
	goto d
r:
	e = g
	goto b
s:
	C = d
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + j
	e = c
	goto b
w:
	m.StepsLeft = b
	return 48
}
func Fn12782(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var l, a, d, b, i, j, e int32
	var c, k, f, g int64
	l = m.G0
	a = l - 16
	m.G0 = a
	d = base.I32_wrap_i64(int64(uint64(l1)>>48)) & 32767
	if uint32(d) < 16383 {
		e = 0
	} else {
		if uint32(d-16415) <= 4294967263 {
			e = base.I32_wrap_i64(l1>>63) ^ 2147483647
		} else {
			c = l1&281474976710655 | 281474976710656
			b = 16495 - d
			if b&64 != 0 {
				f = int64(uint64(c) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
				g = 0
			} else {
				if b == 0 {
					f = l0
					g = c
				} else {
					k = base.I64_extend_i32_u(b)
					f = c<<(uint(base.I64_extend_i32_u(64-b))%64) | int64(uint64(l0)>>(uint(k)%64))
					g = int64(uint64(c) >> (uint(k) % 64))
				}
			}
			*(*int64)(unsafe.Add(h, uint32(a))) = f
			*(*int64)(unsafe.Add(h, uint32(a)+8)) = g
			i = *(*int32)(unsafe.Add(h, uint32(a)))
			if 0 <= l1 {
				j = i
			} else {
				j = 0 - i
			}
			e = j
		}
	}
	m.G0 = a + 16
	return e
}
func Fn12783(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var i, k, a, e, b, l, c int32
	var d, j, f, g int64
	i = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	if l1 < 0 {
		c = i
	} else {
		e = base.I32_wrap_i64(int64(uint64(l1)>>48)) & 32767
		if uint32(e) < 16383 {
			c = i
		} else {
			if uint32(e-16415) < 4294967264 {
				c = -1
			} else {
				d = l1&281474976710655 | 281474976710656
				b = 16495 - e
				if b&64 != 0 {
					f = int64(uint64(d) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
					g = 0
				} else {
					if b == 0 {
						f = l0
						g = d
					} else {
						j = base.I64_extend_i32_u(b)
						f = d<<(uint(base.I64_extend_i32_u(64-b))%64) | int64(uint64(l0)>>(uint(j)%64))
						g = int64(uint64(d) >> (uint(j) % 64))
					}
				}
				*(*int64)(unsafe.Add(h, uint32(a))) = f
				*(*int64)(unsafe.Add(h, uint32(a)+8)) = g
				l = *(*int32)(unsafe.Add(h, uint32(a)))
				c = l
			}
		}
	}
	m.G0 = a + 16
	return c
}
func Fn12784(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, h, i, e, c int32
	var d, j, k, f, g, q, l, r, n, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	if l1 == 0 {
		n = 0
		o = 0
	} else {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		j = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 != 0 {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		} else {
			if c == 0 {
				f = d
				g = j
			} else {
				k = base.I64_extend_i32_u(c)
				f = d << (uint(k) % 64)
				g = j<<(uint(k)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		q = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			l = int64(-9223372036854775807 - 1)
		} else {
			l = 0
		}
		r = *(*int64)(unsafe.Add(b, uint32(a)))
		n = q ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | l
		o = r
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	m.G0 = a + 16
	return
}
func Fn12785(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, g, c int32
	var d, h, i, e, f, n, o, j, k int64
	l = m.G0
	a = l - 16
	m.G0 = a
	if l1 == 0 {
		j = 0
		k = 0
	} else {
		d = base.I64_extend_i32_u(l1)
		h = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 != 0 {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		} else {
			if c == 0 {
				e = d
				f = h
			} else {
				i = base.I64_extend_i32_u(c)
				e = d << (uint(i) % 64)
				f = h<<(uint(i)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		n = *(*int64)(unsafe.Add(b, uint32(a)+8))
		o = *(*int64)(unsafe.Add(b, uint32(a)))
		j = n ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
		k = o
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	m.G0 = a + 16
	return
}
func Fn12792(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = f*c + h&b
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l1*l4 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = g&b | i<<(uint(a)%64)
	return
}

//go:noinline
func dynamicOffset(i int32) int32 { return i }
