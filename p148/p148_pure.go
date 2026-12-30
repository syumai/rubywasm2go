package p148

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p138"
	"unsafe"
)

func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, h, W, X, Y, Z, g, p, f, y, aa int32
	var ab, ac, ad, ae, af, ag, q, ah, z, ai, aj, i, ak, A, r, al int32
	var am, an, ao, ap, j, aq, ar, as, at, d, k, B, s, au, av, aw int32
	var ax, ay, az, aA, t, aB, aC, l, aD, C, aE, aF, c, aG, u, aH int32
	var aI, D, aJ, aK, E, aL, F, G, H, aM, aN, aO, aP, aQ, aR, n int32
	var aS, aT, aU, v, aV, e, aW, I, aX, J, aY, w, K, aZ, a0, a1 int32
	var L, a2, a3, N, O, P, Q, a4, a5, a6, a7, a8, a9, o, ba, bb int32
	var bc int32
	x = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	g = l0
	p = l1
	f = l2
	y = x
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	q = x
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	i = y
k:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(q == A) != 0 {
		goto l
	}
	e = i
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	w = g
	K = f
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
a:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = W
	p = Z
	f = X
	y = Y
	goto g
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = b
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = (ai-f)<<2 + aj
	goto k
l:
	r = 0
	al = m.G1
	if al == 2 {
		goto t
	}
	d = f
	k = i
	B = r
	s = r
u:
	au = m.G1
	if au == 2 {
		goto v
	}
	t = r
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	l = B
y:
	aD = m.G1
	C = 0
	if base.B2i32(aD == C)|base.B2i32(t == C) != 0 {
		goto z
	}
	c = l
A:
	aG = m.G1
	if aG != 0 {
		goto B
	}
	u = base.B2i32(d <= 0)
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
E:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		N = g
		O = f
		P = i
		Q = 0
		goto d
	}
	e = v
	goto m
t:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = aq
	k = at
	B = ar
	s = as
	goto u
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	v = 0
	goto c
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	t = aA
	goto w
x:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aC
	goto y
z:
	m.StepsLeft = b - 1
	aE = Fn3063(m, l, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		F = l
		G = s
		H = 0
		goto e
	}
	c = aE
	goto A
B:
	u = s
	goto C
D:
	if u != 0 {
		goto b
	}
	if k == 0 {
		goto b
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, k, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	aJ = m.G1
	if aJ == D {
		F = c
		G = u
		H = D
		goto e
	}
	goto G
H:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E&-4161537 | d<<15
	v = c
	goto c
I:
	v = c
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = aX - f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = J
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	w = base.B2i32(aY != 1)
	K = J
	goto o
p:
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a0&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	a2 = m.G1
	if a2 == L {
		N = w
		O = K
		P = e
		Q = L
		goto d
	}
	goto a
s:
	m.StepsLeft = b
	return e
}
func Fn187(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, g, s, t, c, d, u, v, w, x, y, z int32
	var A, f, B, C, h, D, e, E, i, F, G, H, j, I, J, k int32
	var K, L, N, O, P, Q, l, R, S, T int32
	n = m.G1
	if n == 2 {
		goto e
	}
	c = l0
	d = 8
f:
	u = m.G1
	if u == 2 {
		goto g
	}
	f = 0
h:
	B = m.G1
	C = m.G1
	if C != 0 {
		goto i
	}
	h = base.B2i32(d == 12)
j:
	if B|h == 0 {
		goto k
	}
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(f == i) != 0 {
		goto l
	}
m:
	G = m.G1
	if G == 0 {
		goto n
	}
b:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	J = m.G1
	if J == 0 {
		goto q
	}
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = s
	d = t
	goto f
c:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
g:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	f = A
	goto h
i:
	h = 0
	goto j
k:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	e = D & 31
a:
	if e != d {
		goto b
	}
	m.StepsLeft = b
	return
d:
	switch base.I32_rotl(c, int32(31)) {
	case 0:
		e = 19
		goto a
	case 1:
		goto r
	default:
	case 3:
		goto s
	case 5:
		goto b
	}
	e = c&1 | 20
	goto a
s:
	e = 18
	goto a
r:
	e = 17
	goto a
l:
	m.StepsLeft = b - 1
	Fn4017(m, 16858287, 428, 16875427, 16937939)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = 0
		goto c
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn3996(m, c, d)
	a = m.M
	b = m.StepsLeft
	j = 1
	I = m.G1
	if I == j {
		k = j
		goto c
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, z, A, B, C, j, D, E, F, c, k, q, G, H, I int32
	var J, K, L, N, e, O, P, r, d, s, Q, R, t, f, S, u int32
	var v, T, U, g, V, W, w, X, l, Y, h, Z, x, aa, ab, n int32
	var o, ac, ad, ae, af, ag, ah, p, ai, aj, ak int32
	i = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	k = l2
	q = i
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	e = i
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	d = q
	s = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	f = c
j:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(e == u) != 0 {
		goto k
	}
	g = f
l:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	l = g
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
	h = l
b:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = D
	k = E
	q = F
	goto d
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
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
	e = N
	goto f
g:
	P = m.G0
	r = P - 16
	m.G0 = r
	d = r
	s = base.B2i32(c < 0)
	goto h
i:
	if s != 0 {
		h = c
		goto b
	}
	if c != 0 {
		goto s
	}
	t = 3
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	f = t
	goto j
s:
	if c != 1 {
		h = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = R
	goto t
k:
	v = 1
	m.StepsLeft = b - 1
	T = Fn8625(m, f, 42, v, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == v {
		n = f
		o = 0
		goto a
	}
	g = T
	goto l
m:
	m.StepsLeft = b - 1
	W = Fn290(m, k, g)
	a = m.M
	b = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		n = g
		o = w
		goto a
	}
	l = W
	goto n
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return l
p:
	x = 1
	m.StepsLeft = b - 1
	Fn8601(m, h, 0, x)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == x {
		n = h
		o = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aw, ax, ay, az, aA, x, aB, aC, aD, q, y, z, aE, aF, aG int32
	var aH, aI, aJ, aK, r, aL, V, A, aM, aN, aO, aP, aQ, s, aR, aS int32
	var aT, aU, f, c, W, X, aV, aW, aX, aY, aZ, a0, a1, B, a2, Y int32
	var i, g, a3, a4, C, D, j, a5, Z, aa, E, ab, a6, F, a7, G int32
	var H, a8, a9, t, u, I, v, ba, ac, bb, bc, ad, k, l, h, n int32
	var bd, ae, af, ag, ah, be, bf, J, bg, ai, bh, bi, aj, ak, al, am int32
	var an, bj, bk, bl, bm, bn, bo, w, bp, bq, br, ao, bs, o, bt, bu int32
	var p, bv, ap, bw, bx, aq, by, K, bz, L, bA, bB, d, bC, bD, bE int32
	var bF, bG, bH, bI, ar, bJ, as, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, at, bW, au, N, e, av, O, P, bX, bY, bZ, b0, Q int32
	var R, S, b1, b2, b3, b4, b5, b6, T, b7, b8, b9 int32
	_ = bY
	U = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	q = l0
	y = l1
	z = U
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	r = U
k:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(r == V) != 0 {
		goto l
	}
	o = z
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	p = q
o:
	bv = m.G1
	if p != 0 {
		goto p
	}
	ap = 1
q:
	if ap != 0 {
		goto r
	}
	L = p
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	O = L
	P = o
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 2) != 0 {
		goto v
	}
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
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
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = aB
	y = aD
	z = aC
	goto i
c:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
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
	r = aK
	goto k
l:
	A = 0
	aM = m.G1
	if aM == 2 {
		goto y
	}
	f = 1
	c = q
	W = A
	X = A
z:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	B = A
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	i = W
	g = X
D:
	a3 = m.G1
	if a3 == 0 {
		goto E
	}
	t = f
	u = c
	I = i
	v = g
F:
	ba = m.G1
	ac = 0
	if base.B2i32(ba == ac)|base.B2i32(B == ac) != 0 {
		goto G
	}
	ad = I
H:
	k = t
	l = u
	h = ad
	n = v
b:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	ae = k
	af = l
	ag = h
	ah = n
J:
	be = m.G1
	if be == 0 {
		goto K
	}
	J = ae
L:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(B == 1) != 0 {
		goto M
	}
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		Q = q
		R = z
		S = 0
		goto c
	}
	o = ao
	goto m
y:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f = aR
	c = aU
	W = aS
	X = aT
	goto z
f:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = an
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = am
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ao = 0
	goto e
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	B = a1
	goto B
C:
	Y = 2
	i = Y
	g = base.B2i32(c == Y)
	goto D
E:
	if g != 0 {
		k = f
		l = c
		h = i
		n = g
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a4 == 0 {
		ae = f
		af = c
		ag = i
		ah = g
		goto J
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if C <= f {
		k = f
		l = c
		h = i
		n = g
		goto b
	}
	if f < 0 {
		goto P
	}
	j = f
Q:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a5&32 == 0 {
		goto R
	}
	ab = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	F = *(*int32)(unsafe.Add(a, uint32(a6+j<<(uint(ab)%32))))
	if F == -1 {
		k = j
		l = c
		h = ab
		n = F
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	G = F
	H = a7
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(H+j<<2)))
	t = a9 - G
	u = a8
	I = H
	v = G
	goto F
P:
	D = f + C
	if D <= 0 {
		k = D
		l = c
		h = i
		n = g
		goto b
	}
	j = D
	goto Q
R:
	Z = 2
	aa = c + 36
	E = *(*int32)(unsafe.Add(a, uint32(aa+j<<(uint(Z)%32))))
	if E == -1 {
		k = j
		l = c
		h = Z
		n = E
		goto b
	}
	G = E
	H = aa + C<<2
	goto S
G:
	m.StepsLeft = b - 1
	bb = Fn7621(m, u, v, t)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		aj = t
		ak = u
		al = I
		am = v
		an = 0
		goto f
	}
	ad = bb
	goto H
I:
	ao = h
	goto e
K:
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	J = bf
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, J, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bh = m.G1
	if bh == ai {
		aj = J
		ak = af
		al = ag
		am = ah
		an = ai
		goto f
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	p = bu
	goto o
p:
	ap = bv
	goto q
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	K = p
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
W:
	L = K
	goto s
T:
	m.StepsLeft = b - 1
	bx = Fn7939(m, 16781420, 4)
	a = m.M
	b = m.StepsLeft
	aq = 1
	by = m.G1
	if by == aq {
		Q = p
		R = o
		S = aq
		goto c
	}
	K = bx
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[1])) = K
	goto W
t:
	m.StepsLeft = b - 1
	bB = Fn7945(m, L)
	a = m.M
	b = m.StepsLeft
	d = o + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if bC&32 == 0 {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bF = Fn6399(m, 17208896, bE, 3)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto Y
	}
	e = 0
a:
	av = 1
	O = bB
	P = e<<(uint(av)%32) | av
	goto u
d:
	e = N
	goto a
g:
	m.StepsLeft = b - 1
	bW = Fn6399(m, 17208920, at, 3)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto Z
	}
	au = 6
aa:
	N = au
	goto d
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bU = Fn6399(m, 17208916, bT, 3)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto ac
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	at = bV
	goto g
ad:
	m.StepsLeft = b - 1
	bS = Fn6399(m, 17208916, d, 3)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		at = d
		goto g
	}
	e = 5
	goto a
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bP = Fn6399(m, 17208908, bO, 3)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		N = as
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bR = Fn6399(m, 17208912, bQ, 3)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto ab
	}
	e = 4
	goto a
af:
	m.StepsLeft = b - 1
	bM = Fn6399(m, 17208908, d, 3)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		N = ar
		goto d
	}
	m.StepsLeft = b - 1
	bN = Fn6399(m, 17208912, d, 3)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto ad
	}
	e = 4
	goto a
ag:
	as = 3
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bL = Fn6399(m, 17208904, bK, as)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto ae
	}
	e = 2
	goto a
ah:
	ar = 3
	m.StepsLeft = b - 1
	bJ = Fn6399(m, 17208904, d, ar)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto af
	}
	e = 2
	goto a
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	bI = Fn6399(m, 17208900, bH, 3)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto ag
	}
	e = 1
	goto a
ai:
	m.StepsLeft = b - 1
	bG = Fn6399(m, 17208900, d, 3)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto ah
	}
	e = 1
	goto a
X:
	m.StepsLeft = b - 1
	bD = Fn6399(m, 17208896, d, 3)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto ai
	}
	e = 0
	goto a
ac:
	e = 5
	goto a
Z:
	au = 7
	goto aa
v:
	m.StepsLeft = b - 1
	bY = Fn4775(m, y, O, P)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Q = O
		R = P
		S = 2
		goto c
	}
	goto w
x:
	m.StepsLeft = b
	return 1
}
func Fn424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bN, bO, bP, bQ, bR, H, bS, bT, bU, bV, i, ag, I, ah, bW int32
	var bX, bY, bZ, b0, b1, b2, F, b3, aO, ai, b4, b5, b6, b7, b8, J int32
	var b9, ca, cb, cc, f, c, aP, aQ, cd, ce, cf, cg, ch, ci, cj, aj int32
	var ck, aR, q, j, cl, cm, ak, al, r, cn, aS, aT, am, aU, co, an int32
	var cp, ao, ap, cq, cr, K, L, aq, N, cs, aV, ct, cu, aW, s, t int32
	var k, u, cv, aX, aY, aZ, a0, cw, cx, ar, cy, a1, cz, cA, a2, a3 int32
	var a4, a5, a6, cB, cC, cD, cE, cF, cG, O, cH, cI, cJ, a7, cK, G int32
	var cL, a8, as, cM, cN, cO, cP, cQ, P, cR, cS, cT, cU, g, d, a9 int32
	var ba, cV, cW, cX, cY, cZ, c0, c1, at, c2, bb, v, l, c3, c4, au int32
	var av, w, c5, bc, bd, aw, be, c6, ax, c7, ay, az, c8, c9, Q, R int32
	var aA, S, da, bf, db, dc, bg, x, y, n, z, dd, bh, bi, bj, bk int32
	var de, df, aB, dg, bl, dh, di, bm, bn, bo, bp, bq, dj, dk, dl, dm int32
	var dn, do, T, dp, dq, dr, br, bs, ds, U, dt, aC, du, dv, dw, dx int32
	var dy, V, dz, dA, dB, dC, h, e, bt, bu, dD, dE, dF, dG, dH, dI int32
	var dJ, aD, dK, bv, A, o, dL, dM, aE, aF, B, dN, bw, bx, aG, by int32
	var dO, aH, dP, aI, aJ, dQ, dR, W, X, aK, Y, dS, bz, dT, dU, bA int32
	var C, D, p, E, dV, bB, bC, bD, bE, dW, dX, aL, dY, bF, dZ, d0 int32
	var bG, bH, bI, bJ, bK, d1, d2, d3, d4, d5, d6, Z, d7, d8, d9, bL int32
	var ea, aM, eb, ec, bM, aN, ed, ee, ef, aa, ab, ac, ad, eg, eh, ei int32
	var ej, ek, el, ae, em, en, eo int32
	af = 0
	bN = m.G1
	if bN == 2 {
		goto k
	}
	i = l0
	ag = l1
	I = af
	ah = af
l:
	bW = m.G1
	if bW == 2 {
		goto m
	}
	F = af
n:
	b3 = m.G1
	aO = 0
	if base.B2i32(b3 == aO)|base.B2i32(F == aO) != 0 {
		goto o
	}
	G = ah
p:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	U = I
r:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(F == 2) != 0 {
		goto s
	}
	aM = i
t:
	eb = m.G1
	if eb == 0 {
		goto u
	}
	aN = U
v:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(F == 3) != 0 {
		goto w
	}
x:
	ef = m.G1
	if ef == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bS
	ag = bV
	I = bT
	ah = bU
	goto l
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ad
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	m.StepsLeft = b
	return 0
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	F = b2
	goto n
o:
	ai = 0
	b4 = m.G1
	if b4 == 2 {
		goto z
	}
	f = 1
	c = i
	aP = ai
	aQ = ai
A:
	cd = m.G1
	if cd == 2 {
		goto B
	}
	aj = ai
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	q = aP
	j = aQ
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	K = f
	L = c
	aq = q
	N = j
G:
	cs = m.G1
	aV = 0
	if base.B2i32(cs == aV)|base.B2i32(aj == aV) != 0 {
		goto H
	}
	aW = aq
I:
	s = K
	t = L
	k = aW
	u = N
a:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	aX = s
	aY = t
	aZ = k
	a0 = u
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	ar = aX
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(aj == 1) != 0 {
		goto N
	}
O:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		aa = i
		ab = I
		ac = ah
		ad = 0
		goto d
	}
	G = a7
	goto p
z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = b9
	c = cc
	aP = ca
	aQ = cb
	goto A
f:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = a6
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	a7 = 0
	goto e
B:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aj = cj
	goto C
D:
	aR = 2
	q = aR
	j = base.B2i32(c == aR)
	goto E
F:
	if j != 0 {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cm == 0 {
		aX = f
		aY = c
		aZ = q
		a0 = j
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ak <= f {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	if f < 0 {
		goto Q
	}
	r = f
R:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn&32 == 0 {
		goto S
	}
	aU = 2
	co = *(*int32)(unsafe.Add(a, uint32(c+44)))
	an = *(*int32)(unsafe.Add(a, uint32(co+r<<(uint(aU)%32))))
	if an == -1 {
		s = r
		t = c
		k = aU
		u = an
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ao = an
	ap = cp
T:
	cq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(ap+r<<2)))
	K = cr - ao
	L = cq
	aq = ap
	N = ao
	goto G
Q:
	al = f + ak
	if al <= 0 {
		s = al
		t = c
		k = q
		u = j
		goto a
	}
	r = al
	goto R
S:
	aS = 2
	aT = c + 36
	am = *(*int32)(unsafe.Add(a, uint32(aT+r<<(uint(aS)%32))))
	if am == -1 {
		s = r
		t = c
		k = aS
		u = am
		goto a
	}
	ao = am
	ap = aT + ak<<2
	goto T
H:
	m.StepsLeft = b - 1
	ct = Fn7621(m, L, N, K)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		a2 = K
		a3 = L
		a4 = aq
		a5 = N
		a6 = 0
		goto f
	}
	aW = ct
	goto I
J:
	a7 = k
	goto e
L:
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = cx
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cz = m.G1
	if cz == a1 {
		a2 = ar
		a3 = aY
		a4 = aZ
		a5 = a0
		a6 = a1
		goto f
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a8 = 2
	as = 0
	cM = m.G1
	if cM == a8 {
		goto U
	}
	g = a8
	d = i
	a9 = as
	ba = as
V:
	cV = m.G1
	if cV == 2 {
		goto W
	}
	at = as
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	v = a9
	l = ba
Z:
	c3 = m.G1
	if c3 == 0 {
		goto aa
	}
	Q = g
	R = d
	aA = v
	S = l
ab:
	da = m.G1
	bf = 0
	if base.B2i32(da == bf)|base.B2i32(at == bf) != 0 {
		goto ac
	}
	bg = aA
ad:
	x = Q
	y = R
	n = bg
	z = S
b:
	dd = m.G1
	if dd == 0 {
		goto ae
	}
	bh = x
	bi = y
	bj = n
	bk = z
af:
	de = m.G1
	if de == 0 {
		goto ag
	}
	aB = bh
ah:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(at == 1) != 0 {
		goto ai
	}
aj:
	di = m.G1
	if di == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	ds = m.G1
	if ds == bs {
		aa = i
		ab = I
		ac = G
		ad = bs
		goto d
	}
	U = br
	goto r
U:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = cR
	d = cU
	a9 = cS
	ba = cT
	goto V
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bq
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bp
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	br = 0
	goto g
W:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	at = c1
	goto X
Y:
	bb = 2
	v = bb
	l = base.B2i32(d == bb)
	goto Z
aa:
	if l != 0 {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c4 == 0 {
		bh = g
		bi = d
		bj = v
		bk = l
		goto af
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if au <= g {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	if g < 0 {
		goto al
	}
	w = g
am:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c5&32 == 0 {
		goto an
	}
	be = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ax = *(*int32)(unsafe.Add(a, uint32(c6+w<<(uint(be)%32))))
	if ax == -1 {
		x = w
		y = d
		n = be
		z = ax
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ay = ax
	az = c7
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(az+w<<2)))
	Q = c9 - ay
	R = c8
	aA = az
	S = ay
	goto ab
al:
	av = g + au
	if av <= 0 {
		x = av
		y = d
		n = v
		z = l
		goto b
	}
	w = av
	goto am
an:
	bc = 2
	bd = d + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bd+w<<(uint(bc)%32))))
	if aw == -1 {
		x = w
		y = d
		n = bc
		z = aw
		goto b
	}
	ay = aw
	az = bd + au<<2
	goto ao
ac:
	m.StepsLeft = b - 1
	db = Fn7621(m, R, S, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bm = Q
		bn = R
		bo = aA
		bp = S
		bq = 0
		goto h
	}
	bg = db
	goto ad
ae:
	br = n
	goto g
ag:
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = df
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dh = m.G1
	if dh == bl {
		bm = aB
		bn = bi
		bo = bj
		bp = bk
		bq = bl
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	du = m.G1
	if du == 2 {
		goto ap
	}
	h = 3
	e = i
	bt = aC
	bu = aC
aq:
	dD = m.G1
	if dD == 2 {
		goto ar
	}
	aD = aC
as:
	dK = m.G1
	if dK == 0 {
		goto at
	}
	A = bt
	o = bu
au:
	dL = m.G1
	if dL == 0 {
		goto av
	}
	W = h
	X = e
	aK = A
	Y = o
aw:
	dS = m.G1
	bz = 0
	if base.B2i32(dS == bz)|base.B2i32(aD == bz) != 0 {
		goto ax
	}
	bA = aK
ay:
	C = W
	D = X
	p = bA
	E = Y
c:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bB = C
	bC = D
	bD = p
	bE = E
aA:
	dW = m.G1
	if dW == 0 {
		goto aB
	}
	aL = bB
aC:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aD == 1) != 0 {
		goto aD
	}
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		aa = i
		ab = U
		ac = G
		ad = 2
		goto d
	}
	aM = bL
	goto t
ap:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = dz
	e = dC
	bt = dA
	bu = dB
	goto aq
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bK
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bJ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bL = 0
	goto i
ar:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aD = dJ
	goto as
at:
	bv = 2
	A = bv
	o = base.B2i32(e == bv)
	goto au
av:
	if o != 0 {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if dM == 0 {
		bB = h
		bC = e
		bD = A
		bE = o
		goto aA
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if aE <= h {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	if h < 0 {
		goto aG
	}
	B = h
aH:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dN&32 == 0 {
		goto aI
	}
	by = 2
	dO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(dO+B<<(uint(by)%32))))
	if aH == -1 {
		C = B
		D = e
		p = by
		E = aH
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aI = aH
	aJ = dP
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ+B<<2)))
	W = dR - aI
	X = dQ
	aK = aJ
	Y = aI
	goto aw
aG:
	aF = h + aE
	if aF <= 0 {
		C = aF
		D = e
		p = A
		E = o
		goto c
	}
	B = aF
	goto aH
aI:
	bw = 2
	bx = e + 36
	aG = *(*int32)(unsafe.Add(a, uint32(bx+B<<(uint(bw)%32))))
	if aG == -1 {
		C = B
		D = e
		p = bw
		E = aG
		goto c
	}
	aI = aG
	aJ = bx + aE<<2
	goto aJ
ax:
	m.StepsLeft = b - 1
	dT = Fn7621(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bG = W
		bH = X
		bI = aK
		bJ = Y
		bK = 0
		goto j
	}
	bA = dT
	goto ay
az:
	bL = p
	goto i
aB:
	dX = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = dX
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, aL, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dZ = m.G1
	if dZ == bF {
		bG = aL
		bH = bC
		bI = bD
		bJ = bE
		bK = bF
		goto j
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	ec = Fn443(m, U)
	a = m.M
	b = m.StepsLeft
	bM = 1
	aN = ec<<(uint(bM)%32) | bM
	goto v
w:
	m.StepsLeft = b - 1
	Fn446(m, ag, aM, aN, G, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aa = aM
		ab = aN
		ac = G
		ad = 3
		goto d
	}
	goto x
y:
	m.StepsLeft = b
	return 1
}
func Fn425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bN, bO, bP, bQ, bR, H, bS, bT, bU, bV, i, ag, ah, I, bW int32
	var bX, bY, bZ, b0, b1, b2, F, b3, aO, ai, b4, b5, b6, b7, b8, J int32
	var b9, ca, cb, cc, f, c, aP, aQ, cd, ce, cf, cg, ch, ci, cj, aj int32
	var ck, aR, q, j, cl, cm, ak, al, r, cn, aS, aT, am, aU, co, an int32
	var cp, ao, ap, cq, cr, K, L, aq, N, cs, aV, ct, cu, aW, s, t int32
	var k, u, cv, aX, aY, aZ, a0, cw, cx, ar, cy, a1, cz, cA, a2, a3 int32
	var a4, a5, a6, cB, cC, cD, cE, cF, cG, O, cH, cI, cJ, a7, cK, G int32
	var cL, a8, as, cM, cN, cO, cP, cQ, P, cR, cS, cT, cU, g, d, a9 int32
	var ba, cV, cW, cX, cY, cZ, c0, c1, at, c2, bb, v, l, c3, c4, au int32
	var av, w, c5, bc, bd, aw, be, c6, ax, c7, ay, az, c8, c9, Q, R int32
	var aA, S, da, bf, db, dc, bg, x, y, n, z, dd, bh, bi, bj, bk int32
	var de, df, aB, dg, bl, dh, di, bm, bn, bo, bp, bq, dj, dk, dl, dm int32
	var dn, do, T, dp, dq, dr, br, bs, ds, U, dt, aC, du, dv, dw, dx int32
	var dy, V, dz, dA, dB, dC, h, e, bt, bu, dD, dE, dF, dG, dH, dI int32
	var dJ, aD, dK, bv, A, o, dL, dM, aE, aF, B, dN, bw, bx, aG, by int32
	var dO, aH, dP, aI, aJ, dQ, dR, W, X, aK, Y, dS, bz, dT, dU, bA int32
	var C, D, p, E, dV, bB, bC, bD, bE, dW, dX, aL, dY, bF, dZ, d0 int32
	var bG, bH, bI, bJ, bK, d1, d2, d3, d4, d5, d6, Z, d7, d8, d9, bL int32
	var ea, aM, eb, ec, bM, aN, ed, ee, ef, aa, ab, ac, ad, eg, eh, ei int32
	var ej, ek, el, ae, em, en, eo int32
	af = 0
	bN = m.G1
	if bN == 2 {
		goto k
	}
	i = l0
	ag = l1
	ah = af
	I = af
l:
	bW = m.G1
	if bW == 2 {
		goto m
	}
	F = af
n:
	b3 = m.G1
	aO = 0
	if base.B2i32(b3 == aO)|base.B2i32(F == aO) != 0 {
		goto o
	}
	G = ah
p:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	U = I
r:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(F == 2) != 0 {
		goto s
	}
	aM = i
t:
	eb = m.G1
	if eb == 0 {
		goto u
	}
	aN = G
v:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(F == 3) != 0 {
		goto w
	}
x:
	ef = m.G1
	if ef == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = bS
	ag = bV
	ah = bT
	I = bU
	goto l
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ad
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	m.StepsLeft = b
	return 0
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	F = b2
	goto n
o:
	ai = 0
	b4 = m.G1
	if b4 == 2 {
		goto z
	}
	f = 1
	c = i
	aP = ai
	aQ = ai
A:
	cd = m.G1
	if cd == 2 {
		goto B
	}
	aj = ai
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	q = aP
	j = aQ
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	K = f
	L = c
	aq = q
	N = j
G:
	cs = m.G1
	aV = 0
	if base.B2i32(cs == aV)|base.B2i32(aj == aV) != 0 {
		goto H
	}
	aW = aq
I:
	s = K
	t = L
	k = aW
	u = N
a:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	aX = s
	aY = t
	aZ = k
	a0 = u
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	ar = aX
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(aj == 1) != 0 {
		goto N
	}
O:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		aa = i
		ab = ah
		ac = I
		ad = 0
		goto d
	}
	G = a7
	goto p
z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f = b9
	c = cc
	aP = ca
	aQ = cb
	goto A
f:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = a6
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a5
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	a7 = 0
	goto e
B:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aj = cj
	goto C
D:
	aR = 2
	q = aR
	j = base.B2i32(c == aR)
	goto E
F:
	if j != 0 {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cm == 0 {
		aX = f
		aY = c
		aZ = q
		a0 = j
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ak <= f {
		s = f
		t = c
		k = q
		u = j
		goto a
	}
	if f < 0 {
		goto Q
	}
	r = f
R:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cn&32 == 0 {
		goto S
	}
	aU = 2
	co = *(*int32)(unsafe.Add(a, uint32(c+44)))
	an = *(*int32)(unsafe.Add(a, uint32(co+r<<(uint(aU)%32))))
	if an == -1 {
		s = r
		t = c
		k = aU
		u = an
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ao = an
	ap = cp
T:
	cq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(ap+r<<2)))
	K = cr - ao
	L = cq
	aq = ap
	N = ao
	goto G
Q:
	al = f + ak
	if al <= 0 {
		s = al
		t = c
		k = q
		u = j
		goto a
	}
	r = al
	goto R
S:
	aS = 2
	aT = c + 36
	am = *(*int32)(unsafe.Add(a, uint32(aT+r<<(uint(aS)%32))))
	if am == -1 {
		s = r
		t = c
		k = aS
		u = am
		goto a
	}
	ao = am
	ap = aT + ak<<2
	goto T
H:
	m.StepsLeft = b - 1
	ct = Fn7621(m, L, N, K)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		a2 = K
		a3 = L
		a4 = aq
		a5 = N
		a6 = 0
		goto f
	}
	aW = ct
	goto I
J:
	a7 = k
	goto e
L:
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = cx
	goto M
N:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cz = m.G1
	if cz == a1 {
		a2 = ar
		a3 = aY
		a4 = aZ
		a5 = a0
		a6 = a1
		goto f
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a8 = 2
	as = 0
	cM = m.G1
	if cM == a8 {
		goto U
	}
	g = a8
	d = i
	a9 = as
	ba = as
V:
	cV = m.G1
	if cV == 2 {
		goto W
	}
	at = as
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	v = a9
	l = ba
Z:
	c3 = m.G1
	if c3 == 0 {
		goto aa
	}
	Q = g
	R = d
	aA = v
	S = l
ab:
	da = m.G1
	bf = 0
	if base.B2i32(da == bf)|base.B2i32(at == bf) != 0 {
		goto ac
	}
	bg = aA
ad:
	x = Q
	y = R
	n = bg
	z = S
b:
	dd = m.G1
	if dd == 0 {
		goto ae
	}
	bh = x
	bi = y
	bj = n
	bk = z
af:
	de = m.G1
	if de == 0 {
		goto ag
	}
	aB = bh
ah:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(at == 1) != 0 {
		goto ai
	}
aj:
	di = m.G1
	if di == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	ds = m.G1
	if ds == bs {
		aa = i
		ab = G
		ac = I
		ad = bs
		goto d
	}
	U = br
	goto r
U:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = cR
	d = cU
	a9 = cS
	ba = cT
	goto V
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bq
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bp
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	br = 0
	goto g
W:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	at = c1
	goto X
Y:
	bb = 2
	v = bb
	l = base.B2i32(d == bb)
	goto Z
aa:
	if l != 0 {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if c4 == 0 {
		bh = g
		bi = d
		bj = v
		bk = l
		goto af
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if au <= g {
		x = g
		y = d
		n = v
		z = l
		goto b
	}
	if g < 0 {
		goto al
	}
	w = g
am:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c5&32 == 0 {
		goto an
	}
	be = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ax = *(*int32)(unsafe.Add(a, uint32(c6+w<<(uint(be)%32))))
	if ax == -1 {
		x = w
		y = d
		n = be
		z = ax
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	ay = ax
	az = c7
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c9 = *(*int32)(unsafe.Add(a, uint32(az+w<<2)))
	Q = c9 - ay
	R = c8
	aA = az
	S = ay
	goto ab
al:
	av = g + au
	if av <= 0 {
		x = av
		y = d
		n = v
		z = l
		goto b
	}
	w = av
	goto am
an:
	bc = 2
	bd = d + 36
	aw = *(*int32)(unsafe.Add(a, uint32(bd+w<<(uint(bc)%32))))
	if aw == -1 {
		x = w
		y = d
		n = bc
		z = aw
		goto b
	}
	ay = aw
	az = bd + au<<2
	goto ao
ac:
	m.StepsLeft = b - 1
	db = Fn7621(m, R, S, Q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bm = Q
		bn = R
		bo = aA
		bp = S
		bq = 0
		goto h
	}
	bg = db
	goto ad
ae:
	br = n
	goto g
ag:
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = df
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dh = m.G1
	if dh == bl {
		bm = aB
		bn = bi
		bo = bj
		bp = bk
		bq = bl
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	du = m.G1
	if du == 2 {
		goto ap
	}
	h = 3
	e = i
	bt = aC
	bu = aC
aq:
	dD = m.G1
	if dD == 2 {
		goto ar
	}
	aD = aC
as:
	dK = m.G1
	if dK == 0 {
		goto at
	}
	A = bt
	o = bu
au:
	dL = m.G1
	if dL == 0 {
		goto av
	}
	W = h
	X = e
	aK = A
	Y = o
aw:
	dS = m.G1
	bz = 0
	if base.B2i32(dS == bz)|base.B2i32(aD == bz) != 0 {
		goto ax
	}
	bA = aK
ay:
	C = W
	D = X
	p = bA
	E = Y
c:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bB = C
	bC = D
	bD = p
	bE = E
aA:
	dW = m.G1
	if dW == 0 {
		goto aB
	}
	aL = bB
aC:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aD == 1) != 0 {
		goto aD
	}
aE:
	d0 = m.G1
	if d0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		aa = i
		ab = G
		ac = U
		ad = 2
		goto d
	}
	aM = bL
	goto t
ap:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = dz
	e = dC
	bt = dA
	bu = dB
	goto aq
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bK
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bJ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bL = 0
	goto i
ar:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aD = dJ
	goto as
at:
	bv = 2
	A = bv
	o = base.B2i32(e == bv)
	goto au
av:
	if o != 0 {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if dM == 0 {
		bB = h
		bC = e
		bD = A
		bE = o
		goto aA
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if aE <= h {
		C = h
		D = e
		p = A
		E = o
		goto c
	}
	if h < 0 {
		goto aG
	}
	B = h
aH:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dN&32 == 0 {
		goto aI
	}
	by = 2
	dO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aH = *(*int32)(unsafe.Add(a, uint32(dO+B<<(uint(by)%32))))
	if aH == -1 {
		C = B
		D = e
		p = by
		E = aH
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aI = aH
	aJ = dP
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ+B<<2)))
	W = dR - aI
	X = dQ
	aK = aJ
	Y = aI
	goto aw
aG:
	aF = h + aE
	if aF <= 0 {
		C = aF
		D = e
		p = A
		E = o
		goto c
	}
	B = aF
	goto aH
aI:
	bw = 2
	bx = e + 36
	aG = *(*int32)(unsafe.Add(a, uint32(bx+B<<(uint(bw)%32))))
	if aG == -1 {
		C = B
		D = e
		p = bw
		E = aG
		goto c
	}
	aI = aG
	aJ = bx + aE<<2
	goto aJ
ax:
	m.StepsLeft = b - 1
	dT = Fn7621(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bG = W
		bH = X
		bI = aK
		bJ = Y
		bK = 0
		goto j
	}
	bA = dT
	goto ay
az:
	bL = p
	goto i
aB:
	dX = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = dX
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, aL, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dZ = m.G1
	if dZ == bF {
		bG = aL
		bH = bC
		bI = bD
		bJ = bE
		bK = bF
		goto j
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	ec = Fn443(m, G)
	a = m.M
	b = m.StepsLeft
	bM = 1
	aN = ec<<(uint(bM)%32) | bM
	goto v
w:
	m.StepsLeft = b - 1
	Fn446(m, ag, aM, aN, U, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aa = aM
		ab = aN
		ac = U
		ad = 3
		goto d
	}
	goto x
y:
	m.StepsLeft = b
	return 1
}
func Fn431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ap, aq, ar, as, at, v, au, av, aw, n, w, x, ax, ay, az int32
	var aA, aB, aC, aD, o, aE, S, y, aF, aG, aH, aI, aJ, p, aK, aL int32
	var aM, aN, d, c, T, U, aO, aP, aQ, aR, aS, aT, aU, z, aV, V int32
	var g, e, aW, aX, A, B, h, aY, W, X, C, Y, aZ, D, a0, E int32
	var F, a1, a2, q, r, G, s, a3, Z, a4, a5, aa, i, j, f, k int32
	var a6, ab, ac, ad, ae, a7, a8, H, a9, af, ba, bb, ag, ah, ai, aj int32
	var ak, bc, bd, be, bf, bg, bh, t, bi, bj, bk, al, bl, u, bm, bn int32
	var l, bo, am, bp, bq, an, br, I, bs, J, bt, bu, bv, ao, K, L int32
	var bw, bx, by, bz, N, O, P, bA, bB, bC, bD, bE, bF, Q, bG, bH int32
	var bI int32
	_ = bx
	R = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	n = l0
	w = l1
	x = R
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	o = R
h:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(o == S) != 0 {
		goto i
	}
	u = x
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	l = n
l:
	bo = m.G1
	if l != 0 {
		goto m
	}
	am = 1
n:
	if am != 0 {
		goto o
	}
	J = l
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	K = J
	L = u
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = au
	w = aw
	x = av
	goto f
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = P
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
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
	o = aD
	goto h
i:
	y = 0
	aF = m.G1
	if aF == 2 {
		goto v
	}
	d = 1
	c = n
	T = y
	U = y
w:
	aO = m.G1
	if aO == 2 {
		goto x
	}
	z = y
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	g = T
	e = U
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	q = d
	r = c
	G = g
	s = e
C:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(z == Z) != 0 {
		goto D
	}
	aa = G
E:
	i = q
	j = r
	f = aa
	k = s
a:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	ab = i
	ac = j
	ad = f
	ae = k
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	H = ab
I:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(z == 1) != 0 {
		goto J
	}
K:
	bb = m.G1
	if bb == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		N = n
		O = x
		P = 0
		goto b
	}
	u = al
	goto j
v:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aK
	c = aN
	T = aL
	U = aM
	goto w
d:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ak
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aj
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	al = 0
	goto c
x:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	z = aU
	goto y
z:
	V = 2
	g = V
	e = base.B2i32(c == V)
	goto A
B:
	if e != 0 {
		i = d
		j = c
		f = g
		k = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aX == 0 {
		ab = d
		ac = c
		ad = g
		ae = e
		goto G
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if A <= d {
		i = d
		j = c
		f = g
		k = e
		goto a
	}
	if d < 0 {
		goto M
	}
	h = d
N:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aY&32 == 0 {
		goto O
	}
	Y = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(c+44)))
	D = *(*int32)(unsafe.Add(a, uint32(aZ+h<<(uint(Y)%32))))
	if D == -1 {
		i = h
		j = c
		f = Y
		k = D
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	E = D
	F = a0
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(F+h<<2)))
	q = a2 - E
	r = a1
	G = F
	s = E
	goto C
M:
	B = d + A
	if B <= 0 {
		i = B
		j = c
		f = g
		k = e
		goto a
	}
	h = B
	goto N
O:
	W = 2
	X = c + 36
	C = *(*int32)(unsafe.Add(a, uint32(X+h<<(uint(W)%32))))
	if C == -1 {
		i = h
		j = c
		f = W
		k = C
		goto a
	}
	E = C
	F = X + A<<2
	goto P
D:
	m.StepsLeft = b - 1
	a4 = Fn7621(m, r, s, q)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ag = q
		ah = r
		ai = G
		aj = s
		ak = 0
		goto d
	}
	aa = a4
	goto E
F:
	al = f
	goto c
H:
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	H = a8
	goto I
J:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		ag = H
		ah = ac
		ai = ad
		aj = ae
		ak = af
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	l = bn
	goto l
m:
	am = bo
	goto n
o:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	I = l
R:
	bs = m.G1
	if bs == 0 {
		goto S
	}
T:
	J = I
	goto p
Q:
	m.StepsLeft = b - 1
	bq = Fn7939(m, 16838059, 3)
	a = m.M
	b = m.StepsLeft
	an = 1
	br = m.G1
	if br == an {
		N = l
		O = u
		P = an
		goto b
	}
	I = bq
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[3])) = I
	goto T
q:
	m.StepsLeft = b - 1
	bu = Fn7945(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn443(m, u)
	a = m.M
	b = m.StepsLeft
	ao = 1
	K = bu
	L = bv<<(uint(ao)%32) | ao
	goto r
s:
	m.StepsLeft = b - 1
	bx = Fn4775(m, w, K, L)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		N = K
		O = L
		P = 2
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return 1
}
func Fn469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, y, z, A, B, C, e, D, E, F, G, f, n, c, t, H int32
	var I, J, K, L, N, O, g, P, h, Q, R, u, S, T, v, d int32
	var U, i, V, W, j, X, w, Y, Z, k, aa, ab, ac, x, ad, o int32
	var p, q, r, ae, af, ag, ah, ai, aj, l, ak, al, am int32
	s = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	n = l1
	c = l2
	t = s
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	g = s
e:
	P = m.G1
	if P != 0 {
		goto f
	}
	h = base.B2i32(c&1 == 0)
g:
	Q = m.G1
	if h|Q != 0 {
		goto h
	}
	d = c >> 1
i:
	U = m.G1
	if U != 0 {
		goto j
	}
	i = base.B2i32(0 <= d)
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	j = f
m:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	k = j
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	x = k
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = D
	n = G
	c = E
	t = F
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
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
	h = t
	goto g
h:
	R = m.G1
	u = 0
	if base.B2i32(R == u)|base.B2i32(g == u) != 0 {
		goto u
	}
	v = c
v:
	d = v
	goto i
u:
	m.StepsLeft = b - 1
	S = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		o = f
		p = c
		q = h
		r = 0
		goto a
	}
	v = S
	goto v
j:
	i = h
	goto k
l:
	if i != 0 {
		k = f
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	j = W
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16844024, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	Y = m.G1
	if Y == w {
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
	m.StepsLeft = b - 1
	ab = Fn522(m, k, n, d, -1)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		o = k
		p = d
		q = i
		r = 2
		goto a
	}
	x = ab
	goto s
t:
	m.StepsLeft = b
	return x
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, y, z, A, B, C, e, D, E, F, G, f, n, c, t, H int32
	var I, J, K, L, N, O, g, P, h, Q, R, u, S, T, v, d int32
	var U, i, V, W, j, X, w, Y, Z, k, aa, ab, ac, x, ad, o int32
	var p, q, r, ae, af, ag, ah, ai, aj, l, ak, al, am int32
	s = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	n = l1
	c = l2
	t = s
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	g = s
e:
	P = m.G1
	if P != 0 {
		goto f
	}
	h = base.B2i32(c&1 == 0)
g:
	Q = m.G1
	if h|Q != 0 {
		goto h
	}
	d = c >> 1
i:
	U = m.G1
	if U != 0 {
		goto j
	}
	i = base.B2i32(0 <= d)
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	j = f
m:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	k = j
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	x = k
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = D
	n = G
	c = E
	t = F
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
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
	h = t
	goto g
h:
	R = m.G1
	u = 0
	if base.B2i32(R == u)|base.B2i32(g == u) != 0 {
		goto u
	}
	v = c
v:
	d = v
	goto i
u:
	m.StepsLeft = b - 1
	S = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		o = f
		p = c
		q = h
		r = 0
		goto a
	}
	v = S
	goto v
j:
	i = h
	goto k
l:
	if i != 0 {
		k = f
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	j = W
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16844024, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	Y = m.G1
	if Y == w {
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
	m.StepsLeft = b - 1
	ab = Fn523(m, k, n, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		o = k
		p = d
		q = i
		r = 2
		goto a
	}
	x = ab
	goto s
t:
	m.StepsLeft = b
	return x
}
func Fn472(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aT, aU, aV, aW, aX, n, aY, aZ, a0, o, A, B, a1, a2, a3 int32
	var a4, a5, a6, a7, C, a8, a9, p, q, c, ba, D, E, F, bb, bc int32
	var g, bd, r, G, H, be, s, I, d, t, J, bf, u, v, bg, bh int32
	var bi, bj, bk, bl, w, bm, bn, bo int32
	var K, L, N, O, P, Q, x, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, y, ah, ai, aj, e, bp, ak, bq, al int64
	var br, am, bs, an, bt, ao, bu, ap, bv, z, aq, h, ar, as, i, at int64
	var f, au, av, j, aw, ax, ay, az, k, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	l = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	o = l0
	A = l
	B = l
h:
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	C = l
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	q = A
	c = B
l:
	ba = m.G1
	D = 0
	if base.B2i32(ba == D)|base.B2i32(C == D) != 0 {
		goto m
	}
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = aY
	A = a0
	B = aZ
	goto h
p:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	m.StepsLeft = b
	return 0
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	C = a7
	goto j
k:
	a9 = m.G0
	p = a9 - 16
	m.G0 = p
	q = p + 8
	c = p
	goto l
m:
	E = 0
	F = 1
	m.StepsLeft = b - 1
	Fn520(m, q, o, E, F)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == F {
		goto p
	}
	goto n
o:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	G = base.I32_extend16_s(r)
	if base.B2i32(r != 65534)&base.B2i32(r != 2) == 0 {
		goto q
	}
	u = G
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	m.G0 = c + 16
	v = 1
	m.StepsLeft = b
	return (u&1073741823|int32(uint32(u)>>(uint(v)%32))&1073741824)<<(uint(v)%32) | v
q:
	H = g + 16
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = be << 2
	K = *(*int64)(unsafe.Add(a, _consts[5]))
	L = K ^ 7816392313619706465
	N = K ^ 8317987319222330741
	I = s & -8
	d = H + I
	O = *(*int64)(unsafe.Add(a, _consts[6]))
	P = O ^ 8387220255154660723
	Q = O ^ 7237128888997146477
	if I != 0 {
		goto s
	}
	y = Q
	ah = L
	ai = N
	aj = P
t:
	e = base.I64_extend_i32_u(s) << 56
	switch s&7 - 1 {
	case 0:
		ap = e
		goto a
	case 1:
		ao = e
		goto b
	case 2:
		an = e
		goto c
	case 3:
		am = e
		goto d
	case 4:
		al = e
		goto e
	case 5:
		ak = e
		goto f
	case 6:
		goto u
	default:
		z = e
	}
v:
	aq = z ^ aj
	h = 16
	ar = ah + aq
	as = base.I64_rotl(aq, h) ^ ar
	i = 21
	at = y + ai
	f = 32
	au = as + base.I64_rotl(at, f)
	av = base.I64_rotl(as, i) ^ au
	j = 13
	aw = at ^ base.I64_rotl(y, j)
	ax = ar + aw
	ay = base.I64_rotl(ax, f) ^ 255 + av
	az = base.I64_rotl(av, h) ^ ay
	k = 17
	aA = ax ^ base.I64_rotl(aw, k)
	aB = aA + (z ^ au)
	aC = base.I64_rotl(aB, f) + az
	aD = base.I64_rotl(az, i) ^ aC
	aE = aB ^ base.I64_rotl(aA, j)
	aF = aE + ay
	aG = base.I64_rotl(aF, f) + aD
	aH = base.I64_rotl(aD, h) ^ aG
	aI = base.I64_rotl(aE, k) ^ aF
	aJ = aI + aC
	aK = base.I64_rotl(aJ, f) + aH
	aL = base.I64_rotl(aH, i) ^ aK
	aM = base.I64_rotl(aI, j) ^ aJ
	aN = aM + aG
	aO = base.I64_rotl(aN, f) + aL
	aP = base.I64_rotl(aM, k) ^ aN
	aQ = base.I64_rotl(aP, j) ^ (aP + aK)
	aR = aQ + aO
	aS = base.I64_rotl(base.I64_rotl(aL, h)^aO, i) ^ base.I64_rotl(aQ, k) ^ base.I64_rotl(aR, f) ^ aR
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = base.I32_wrap_i64(int64(uint64(aS)>>(uint(f)%64))^aS) ^ G + bf
	goto r
s:
	t = H
	x = Q
	R = L
	S = N
	T = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int64)(unsafe.Add(a, uint32(t)))
	V = U ^ T
	W = V + R
	X = x + S
	Y = X ^ base.I64_rotl(x, int64(13))
	Z = W + Y
	aa = Z ^ base.I64_rotl(Y, int64(17))
	ab = base.I64_rotl(V, int64(16)) ^ W
	ac = 32
	ad = ab + base.I64_rotl(X, ac)
	ae = base.I64_rotl(ab, int64(21)) ^ ad
	af = base.I64_rotl(Z, ac)
	ag = U ^ ad
	J = t + 8
	if J != d {
		t = J
		x = aa
		R = af
		S = ag
		T = ae
		goto w
	}
	y = aa
	ah = af
	ai = ag
	aj = ae
	goto t
a:
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	z = ap | bv
	goto v
b:
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ap = bu<<8 | ao
	goto a
c:
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ao = bt<<16 | an
	goto b
d:
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	an = bs<<24 | am
	goto c
e:
	br = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	am = br<<32 | al
	goto d
f:
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	al = bq<<40 | ak
	goto e
u:
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ak = bp<<48 | e
	goto f
}
func Fn550(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aX, aY, aZ, a0, a1, w, a2, a3, a4, a5, e, an, ao, ap, a6 int32
	var a7, a8, a9, ba, bb, bc, x, bd, aq, be, ar, aa, as, bf, bg, bh int32
	var ab, k, ac, at, bi, au, bj, av, aw, bk, bl, bm, bn, bo, ax, bp int32
	var bq, y, ay, br, bs, bt, bu, bv, bw, bx, az, by, bz, z, bA, aA int32
	var ad, bB, bC, f, bD, aB, bE, aC, bF, bG, bH, bI, bJ, bK, aD, bL int32
	var bM, bN, aE, bO, aF, A, bP, ae, bQ, bR, bS, bT, bU, l, bV, bW int32
	var bX, bY, bZ, c, n, o, aG, g, b0, b1, b2, b3, b4, b5, b6, p int32
	var b7, q, b8, b9, af, ag, ca, aH, cb, cc, h, cd, aI, ce, d, r int32
	var cf, cg, ch, aJ, ci, cj, aK, ck, ah, cl, cm, B, cn, co, cp, aL int32
	var aM, cq, s, C, D, cr, cs, ct, E, F, G, H, cu, cv, cw, cx int32
	var cy, cz, t, cA, cB, cC, aN, cD, cE, cF, ai, cG, I, cH, cI, cJ int32
	var cK, cL, J, cM, cN, cO, cP, i, aO, aP, aQ, cQ, cR, cS, cT, cU int32
	var cV, cW, u, cX, cY, cZ, v, K, L, c0, aR, N, c1, aS, c2, c3 int32
	var aT, c4, O, P, c5, c6, aU, c7, Q, c8, R, c9, da, db, S, T int32
	var dc, dd, de, aV, df, aj, aW, dg, dh, di, dj, U, V, W, X, dk int32
	var dl, dm, dn, do, dp, Y, dq, dr, ds, dt, du, ak, al, am, dv, dw int32
	var dx, dy, dz, dA, Z, dB, dC, dD int32
	_, _ = cg, dh
	j = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	e = l0
	an = j
	ao = j
	ap = j
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	x = j
k:
	bd = m.G1
	if bd != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	be = m.G0
	ar = 16
	aa = be - ar
	m.G0 = aa
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = as
	bf = *(*int32)(unsafe.Add(a, uint32(as+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.G0 = aa + ar
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = bg
	k = aq
	ac = bh
	at = base.B2i32(1073741823 < uint32(aq))
m:
	bi = m.G1
	if at|bi == 0 {
		goto n
	}
	bj = m.G1
	av = 0
	if base.B2i32(bj == av)|base.B2i32(x == av) != 0 {
		goto o
	}
	aF = k
p:
	A = aF
q:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
s:
	cE = m.G1
	if cE == 0 {
		goto t
	}
	ai = e
u:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(x == 2) != 0 {
		goto v
	}
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = a2
	an = a5
	ao = a3
	ap = a4
	goto i
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = am
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ak
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ab
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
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
	x = bc
	goto k
l:
	ab = an
	k = ao
	ac = ap
	at = j
	goto m
n:
	au = 1
	A = k<<(uint(au)%32) | au
	goto q
o:
	aw = 0
	bk = m.G1
	if bk == 2 {
		goto y
	}
	y = k
	ay = aw
z:
	br = m.G1
	if br == 2 {
		goto A
	}
	az = aw
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	z = ay
D:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(az == aA) != 0 {
		goto E
	}
	f = z
F:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bO = m.G1
	if bO == 1 {
		ak = e
		al = k
		am = 0
		goto e
	}
	aF = aE
	goto p
y:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	y = bp
	ay = bq
	goto z
H:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	aE = 0
	goto g
A:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	az = bx
	goto B
C:
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	z = bz
	goto D
E:
	ad = 1
	m.StepsLeft = b - 1
	bB = Fn3252(m, z, ad, ad)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ad {
		goto H
	}
	f = bB
	goto F
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&16384 != 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = y
	aC = 1
J:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aC
	aE = f
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = aB&-16744449 | 32768
	aC = y
	goto J
r:
	ae = 0
	bQ = m.G1
	if bQ == 2 {
		goto K
	}
	c = ab
	n = ac
	o = A
	aG = ae
	g = ae
L:
	b0 = m.G1
	if b0 == 2 {
		goto M
	}
	p = ae
N:
	b7 = m.G1
	if b7 != 0 {
		goto O
	}
	q = base.B2i32(c == 0)
P:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	ag = q
R:
	ca = m.G1
	aH = 0
	if base.B2i32(ca == aH)|base.B2i32(p == aH) != 0 {
		goto S
	}
	h = ag
T:
	cd = m.G1
	if cd == 0 {
		goto U
	}
	d = c
	r = g
V:
	cf = m.G1
	if cf|r == 0 {
		goto W
	}
	ch = m.G1
	if d != 0 {
		goto X
	}
	aJ = 1
Y:
	if aJ != 0 {
		goto Z
	}
	B = d
aa:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
	aL = B
ac:
	aM = aL
ad:
	cq = m.G1
	if cq == 0 {
		goto a
	}
	s = aM
	C = h
	D = r
f:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(p == 3) != 0 {
		goto ae
	}
af:
	ct = m.G1
	if ct == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aN = 1
	cD = m.G1
	if cD == aN {
		ak = e
		al = A
		am = aN
		goto e
	}
	goto s
K:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = bV
	n = bZ
	o = bW
	aG = bX
	g = bY
	goto L
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = H
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = G
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto a
M:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	p = b6
	goto N
O:
	q = aG
	goto P
Q:
	if q != 0 {
		s = c
		C = q
		D = g
		goto f
	}
	if c&3 != 0 {
		s = c
		C = q
		D = g
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	af = b9 & 8
	if af != 0 {
		s = c
		C = af
		D = g
		goto f
	}
	ag = af
	goto R
S:
	m.StepsLeft = b - 1
	cb = Fn4021(m, c, 18089328)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		E = c
		F = ag
		G = g
		H = 0
		goto b
	}
	h = cb
	goto T
U:
	aI = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if n != 3249 {
		ce = *(*int32)(unsafe.Add(a, uint32(aI+48)))
		d = ce
		r = base.B2i32(o != 2)
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aI+52))) = o
	goto a
W:
	if d == 0 {
		aM = d
		goto ad
	}
	m.StepsLeft = b - 1
	cg = Fn7977(m, d, n)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	aJ = ch
	goto Y
Z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(p == 1) != 0 {
		goto ah
	}
	ah = d
ai:
	cl = m.G1
	if cl == 0 {
		goto aj
	}
ak:
	B = ah
	goto aa
ah:
	m.StepsLeft = b - 1
	cj = Fn7969(m, 0)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ck = m.G1
	if ck == aK {
		E = d
		F = h
		G = r
		H = aK
		goto b
	}
	ah = cj
	goto ai
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(cm+48))) = ah
	goto ak
ab:
	m.StepsLeft = b - 1
	co = Fn7975(m, B, n, o)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		E = B
		F = h
		G = r
		H = 2
		goto b
	}
	aL = co
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn4102(m, s)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		E = s
		F = C
		G = D
		H = 3
		goto b
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ai = cF
	goto u
v:
	I = 0
	cH = m.G1
	if cH == 2 {
		goto al
	}
	i = ai
	aO = I
	aP = I
	aQ = I
am:
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	u = I
ao:
	cX = m.G1
	if cX == 0 {
		goto ap
	}
	v = aO
	K = aP
	L = aQ
aq:
	c0 = m.G1
	if c0 == 0 {
		goto ar
	}
	N = K
as:
	c1 = m.G1
	aS = 0
	if base.B2i32(c1 == aS)|base.B2i32(u == aS) != 0 {
		goto at
	}
	aT = v
au:
	c4 = m.G1
	if c4 == 0 {
		goto c
	}
	O = aT
	P = N
av:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(u == 1) != 0 {
		goto aw
	}
	Q = i
ax:
	c8 = m.G1
	if c8 != 0 {
		goto ay
	}
	R = base.B2i32(Q != 2)
az:
	c9 = m.G1
	if c9 == 0 {
		goto aA
	}
	S = Q
	T = R
aB:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(u == 2) != 0 {
		goto aC
	}
	aV = S
aD:
	df = m.G1
	if df == 0 {
		goto c
	}
	aj = aV
	aW = T
aE:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(u == 3) != 0 {
		goto aF
	}
aG:
	dj = m.G1
	if dj == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dt = m.G1
	if dt == 1 {
		ak = ai
		al = A
		am = 2
		goto e
	}
	goto w
al:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = cM
	aO = cP
	aP = cN
	aQ = cO
	goto am
d:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = X
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = L
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto c
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	u = cW
	goto ao
ap:
	m.StepsLeft = b - 1
	cY = Fn8118(m)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, _consts[9]))
	v = cY
	K = base.B2i32(uint32((i-8)&65535) < 65529)
	L = cZ
	goto aq
ar:
	if K != 0 {
		O = v
		P = K
		goto av
	}
	aR = 1
	N = (i<<(uint(aR)%32) | aR) & 65535
	goto as
at:
	m.StepsLeft = b - 1
	c2 = Fn8121(m, v, L, N)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		U = i
		V = v
		W = N
		X = 0
		goto d
	}
	aT = c2
	goto au
aw:
	m.StepsLeft = b - 1
	c6 = Fn8120(m, O, L)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c7 = m.G1
	if c7 == aU {
		U = i
		V = O
		W = P
		X = aU
		goto d
	}
	Q = c6
	goto ax
ay:
	R = O
	goto az
aA:
	if R != 0 {
		aj = Q
		aW = R
		goto aE
	}
	m.StepsLeft = b - 1
	da = Fn8118(m)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, _consts[9]))
	S = da
	T = db
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn8121(m, S, T, 7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		U = S
		V = T
		W = P
		X = 2
		goto d
	}
	aV = dd
	goto aD
aF:
	m.StepsLeft = b - 1
	dh = Fn5927(m, aj)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		U = aj
		V = aW
		W = P
		X = 3
		goto d
	}
	goto aG
x:
	m.StepsLeft = b
	return 2
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, s, t, u, v, w, d, x, y, z, A, B, C, f, j, k int32
	var g, n, l, D, E, F, G, H, I, J, o, K, L, h, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad int64
	i = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	g = l3
	n = i
	l = i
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
	h = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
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
	g = B
	n = C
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
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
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
	h = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn5868(m, h, 19, 36)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	m.StepsLeft = c
	return b
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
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
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	L = Fn5868(m, i, 46, 44)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 11776
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ad
	m.StepsLeft = c
	return b
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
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
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	L = Fn5868(m, i, 14, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 3584
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	m.StepsLeft = c
	return b
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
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
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	L = Fn5868(m, i, 15, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 3840
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	m.StepsLeft = c
	return b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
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
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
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
	i = x
	j = y
	f = z
	l = A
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
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn5868(m, h, 24, 36)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 6144
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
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
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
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
	i = x
	j = y
	f = z
	l = A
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
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn5868(m, h, 75, 32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 19200
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, u, v, w, x, y, f, z, A, B, C, d, i, e, l, D int32
	var E, F, G, H, I, J, j, K, L, g, N, n, O, P, b, Q int32
	var o, R, S, T, U, p, V, q, W, r, s, X, Y, Z, aa, ab int32
	var ac, h, ad, ae, af int32
	var t, ag, ah int64
	k = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	i = l1
	e = l2
	l = k
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = k
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	g = l
g:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(j == n) != 0 {
		goto h
	}
	b = g
i:
	Q = m.G1
	if Q == 0 {
		goto j
	}
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	q = d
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
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = z
	i = C
	e = A
	l = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
	m.StepsLeft = c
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
	L = *(*int32)(unsafe.Add(a, uint32(d)+204))
	g = L
	goto g
h:
	m.StepsLeft = c - 1
	O = Fn5868(m, g, 101, 28)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = g
		s = 0
		goto a
	}
	b = O
	goto i
j:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 25856
	ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	o = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = o + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	goto k
l:
	m.StepsLeft = c - 1
	U = Fn6202(m, d, i)
	a = m.M
	c = m.StepsLeft
	p = 1
	V = m.G1
	if V == p {
		r = b
		s = p
		goto a
	}
	q = U
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	m.StepsLeft = c
	return b
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab, ac, ad int64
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
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	L = Fn5868(m, i, 78, 44)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 19968
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ad
	m.StepsLeft = c
	return b
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, i, j, f int32
	var l, B, C, D, E, F, G, H, n, I, J, h, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var q, aa, ab int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	i = l1
	j = l2
	f = l3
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
	h = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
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
	i = x
	j = y
	f = z
	l = A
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
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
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
	h = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn5868(m, h, 76, 32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 19456
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn899(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, r, af, ag, ah, e, G, H, ai, aj, ak int32
	var al, am, an, ao, I, ap, aq, J, K, L, N, O, c, l, s, P int32
	var Q, ar, t, as, u, at, R, v, au, S, w, av, aw, ax, ay, az int32
	var f, aA, aB, aC, aD, aE, g, n, h, T, x, aF, aG, aH, aI, aJ int32
	var aK, aL, o, aM, aN, y, i, aO, U, aP, aQ, p, aR, aS, aT, j int32
	var q, aU, V, aV, aW, W, aX, z, aY, A, aZ, a0, X, a1, a2, a3 int32
	var a4, a5, B, C, D, E, a6, a7, a8, a9, ba, bb, k, bc, bd, be int32
	var bf, bg, Y, Z, bh, bi, bj, bk, bl, bm, bn, F, bo, bp, bq int32
	_ = a1
	d = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	e = l0
	G = d
	H = d
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	I = d
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	c = G
	l = d
	s = H
	P = d
	Q = d
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	v = s
j:
	au = m.G1
	S = 0
	if base.B2i32(au == S)|base.B2i32(I == S) != 0 {
		goto k
	}
l:
	bg = m.G1
	if bg != 0 {
		goto m
	}
	Y = 1
n:
	Z = Y
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = af
	G = ah
	H = ag
	goto d
q:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	I = ao
	goto f
g:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+128))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = *(*int32)(unsafe.Add(a, uint32(K)+20))
	O = 0
	c = J
	l = L
	s = O
	P = N
	Q = base.B2i32(L|N == O)
	goto h
i:
	if Q != 0 {
		Z = s
		goto o
	}
	if l != 0 {
		goto r
	}
	t = 16828553
s:
	as = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if l != 0 {
		goto t
	}
	u = P
u:
	if u != 0 {
		goto v
	}
	R = -1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	v = t
	goto j
r:
	t = 16826110
	goto s
t:
	u = l
	goto u
v:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	R = at >> 15
	goto w
k:
	w = 0
	av = m.G1
	if av == 2 {
		goto x
	}
	g = e
	n = 16874616
	h = c
	T = w
	x = w
y:
	aF = m.G1
	if aF == 2 {
		goto z
	}
	o = w
A:
	aM = m.G1
	if aM == 0 {
		goto B
	}
	i = T
C:
	aO = m.G1
	U = 0
	if base.B2i32(aO == U)|base.B2i32(o == U) != 0 {
		goto D
	}
	p = n
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	j = h
	q = x
G:
	aU = m.G1
	if j != 0 {
		goto H
	}
	V = 1
I:
	if V != 0 {
		goto J
	}
	A = j
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
M:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(o == 2) != 0 {
		goto N
	}
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
b:
	bf = m.G1
	if bf == 1 {
		goto q
	}
	goto l
x:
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
	g = aA
	n = aE
	h = aB
	T = aC
	x = aD
	goto y
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = E
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	goto b
z:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	o = aL
	goto A
B:
	aN = m.G0
	y = aN - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	i = y
	goto C
D:
	m.StepsLeft = b - 1
	aP = Fn7448(m, n, h)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		B = n
		C = h
		D = x
		E = 0
		goto a
	}
	p = aP
	goto E
F:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+256))
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	j = aT
	q = aS
	goto G
H:
	V = aU
	goto I
J:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	z = j
R:
	aY = m.G1
	if aY == 0 {
		goto S
	}
T:
	A = z
	goto K
Q:
	m.StepsLeft = b - 1
	aW = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	W = 1
	aX = m.G1
	if aX == W {
		B = p
		C = j
		D = q
		E = W
		goto a
	}
	z = aW
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[11])) = z
	goto T
L:
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	goto M
N:
	X = 1
	m.StepsLeft = b - 1
	a1 = Fn8625(m, q, A, X, i)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == X {
		B = p
		C = A
		D = q
		E = 2
		goto a
	}
	goto O
P:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+240)))
	a5 = a4 | 4096
	*(*uint16)(unsafe.Add(a, uint32(g)+240)) = uint16(a5)
	m.G0 = i + 16
	goto b
m:
	Y = v
	goto n
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn907(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ae, af, ag, ah, ai, f, aj, ak, al, am, an, d, c, E, F int32
	var G, ao, ap, aq, ar, as, at, au, s, av, aw, H, ax, k, ay, l int32
	var az, I, n, aA, t, e, J, K, L, N, u, O, P, Q, v, R int32
	var S, aB, g, T, aC, h, o, w, aD, U, V, aE, aF, aG, aH, aI int32
	var p, aJ, aK, aL, aM, q, x, y, W, aN, aO, aP, aQ, aR, aS, aT int32
	var X, aU, aV, z, aW, Y, aX, aY, Z, aZ, a0, a1, a2, a3, a4, a5 int32
	var r, a6, a7, a8, aa, a9, A, ba, bb, bc, B, C, bd, D, be, bf int32
	var bg, bh, bi, ab, ac, ad, bj, bk, bl, bm, bn, bo, i, bp, bq, br int32
	_ = be
	j = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	d = l0
	c = l1
	E = j
	F = j
	G = j
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	s = j
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	h = E
	o = F
	w = G
j:
	aD = m.G1
	U = 0
	if base.B2i32(aD == U)|base.B2i32(s == U) != 0 {
		goto k
	}
	A = c
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	B = A
	C = o
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aj
	c = an
	E = ak
	F = al
	G = am
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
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
	s = au
	goto h
i:
	aw = m.G0
	H = aw - 16
	m.G0 = H
	if c&3 == 0 {
		e = c
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax == 0 {
		goto s
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		g = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		g = l
		goto b
	}
	I = 3
	n = c + I
	if n&I == 0 {
		e = n
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aA == 0 {
		g = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		g = t
		goto b
	}
	e = t
a:
	J = e - 5
	K = e - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto t
	}
	Q = N
	v = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = Q + R
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aB != 0 {
		Q = S
		v = v + R
		goto u
	}
	g = S
b:
	T = g - c
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+156))
	h = H
	o = T
	w = aC
	goto j
s:
	T = 0
	goto v
k:
	V = 0
	aE = m.G1
	if aE == 2 {
		goto w
	}
	q = c
	x = o
	y = w
	W = V
x:
	aN = m.G1
	if aN == 2 {
		goto y
	}
	X = V
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	z = W
B:
	aW = m.G1
	Y = 0
	if base.B2i32(aW == Y)|base.B2i32(X == Y) != 0 {
		goto C
	}
	Z = q
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G1
	if a9 == 1 {
		ab = c
		ac = o
		ad = 0
		goto c
	}
	A = aa
	goto l
w:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aJ
	x = aK
	y = aL
	W = aM
	goto x
F:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	aa = 0
	goto d
y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	X = aT
	goto z
A:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	z = aV
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn7527(m, z, q, x, y)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto F
	}
	Z = aX
	goto D
E:
	aa = Z
	goto d
m:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	B = bc
	C = bb
	goto n
o:
	D = 1
	m.StepsLeft = b - 1
	be = Fn8625(m, C, B, D, h)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == D {
		ab = B
		ac = C
		ad = D
		goto c
	}
	goto p
q:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	bi = bh | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(bi)
	m.G0 = h + 16
	goto r
}
func Fn917(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, y, z, A, B, C, i, D, E, F, b, o, p, G, H, I int32
	var J, K, L, N, q, O, r, P, d, j, Q, R, s, S, e, T int32
	var t, U, V, k, W, X, u, f, v, Y, l, w, Z, aa, x, g int32
	var ab, ac, ad, ae, af, ag, ah, n, ai, aj, ak int32
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	b = l0
	o = h
	p = h
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	q = h
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	d = o
	j = p
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	e = j
j:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(q == t) != 0 {
		goto k
	}
	k = d
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	u = k
n:
	f = u
	v = e
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	x = v
q:
	g = x
a:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = D
	o = F
	p = E
	goto d
s:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	q = N
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = r
	j = base.B2i32(uint32(P) <= uint32(r))
	goto h
i:
	if j != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if R&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = base.B2i32(uint32(s) < 2)
	if uint32(s) < 2 {
		f = d
		v = S
		goto o
	}
b:
	e = -1
	goto j
k:
	m.StepsLeft = c - 1
	U = Fn905(m, b)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto s
	}
	k = U
	goto l
m:
	if k != 0 {
		g = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = X
	goto n
p:
	l = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 13 {
		g = w
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(Z) <= uint32(l) {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 10 {
		g = 13
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f + 2
	x = 10
	goto q
t:
	m.StepsLeft = c
	return 13
r:
	m.StepsLeft = c
	return g
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var q, aO, bY, aP, aQ, aR, aS, aT, aU, aV, aW, G, S, aX, T, r int64
	var U, aY, V, e, W, s, X, t, Y, f, Z, c, aZ, a0, a1, a2 int64
	var a3, a4, a5, a6, bZ, a7, a8, a9, H, aa, u, ab, ba, ac, g, ad int64
	var v, ae, h, af, w, ag, bb, ah, b0, b1, ai, aj, bc, b2, bd, be int64
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, I, ak, bo, al, x, am, bp int64
	var an, i, ao, y, ap, z, aq, j, ar, d, bq, br, bs, bt, bu, bv int64
	var bw, bx, b3, by, bz, bA, J, as, A, at, bB, au, k, av, B, aw int64
	var l, ax, C, ay, bC, az, b4, b5, aA, aB, bD, b6, bE, bF, bG, bH int64
	var b7, bI, bJ, bK, b8 int64
	var aC, bL, bM, n, K, D, aD, bN, aE, aF, o, aG, L, N, bO, bP int32
	var aH, O, bQ, aI, bR, P, E, aJ, bS, aK, aL, p, aM, Q, R, bT int32
	var bU, bV, bW, aN, bX, F int32
	if l2 == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aC = int32(uint32(base.I32_wrap_i64(q))>>3) & 127
	if aC != 0 {
		goto c
	}
	aH = l1
	O = l2
d:
	if 128 <= uint32(O) {
		goto e
	}
	bX = aH
	F = O
f:
	if F == 0 {
		goto a
	}
	if F != 0 {
		goto g
	}
h:
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	bJ = bI + base.I64_extend_i32_u(F<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bJ
	if uint64(bJ) < uint64(bI) {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b8 + 1
	goto a
i:
	if l2 != 0 {
		goto j
	}
k:
	bK = q + base.I64_extend_i32_u(l2<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bK
	if uint64(q) <= uint64(bK) {
		goto a
	}
	goto b
c:
	bL = l0 + 80
	bM = bL + aC
	n = 128 - aC
	if uint32(l2) < uint32(n) {
		goto i
	}
	if n != 0 {
		goto l
	}
m:
	aO = q + base.I64_extend_i32_u(n<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aO
	if uint64(aO) < uint64(q) {
		goto n
	}
o:
	K = l0 + 80
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	S = aR
	T = aT
	U = aV
	V = aP
	W = aQ
	X = aS
	Y = aU
	Z = aW
	aD = 0
	G = S
	aX = T
	r = U
	aY = V
	e = W
	s = X
	t = Y
	f = Z
	D = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int64)(unsafe.Add(a, uint32(bL+D)))
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	a6 = c<<(uint(aZ)%64) | c&a0<<(uint(a1)%64) | (c&a2<<(uint(a3)%64) | c&a4<<(uint(a5)%64)) | (int64(uint64(c)>>(uint(a5)%64))&a4 | int64(uint64(c)>>(uint(a3)%64))&a2 | (int64(uint64(c)>>(uint(a1)%64))&a0 | int64(uint64(c)>>(uint(aZ)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0+D+80))) = a6
	bZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	a7 = bZ + (a6 + (aX + (base.I64_rotl(e, int64(50)) ^ base.I64_rotl(e, int64(46)) ^ base.I64_rotl(e, int64(23))) + (s ^ (s^G)&e)))
	a8 = a7 + (base.I64_rotl(f, int64(36)) ^ base.I64_rotl(f, int64(30)) ^ base.I64_rotl(f, int64(25)) + (f&(r^t) ^ r&t))
	a9 = aY + a7
	bN = D + 8
	if bN != 128 {
		S = e
		T = s
		U = f
		V = t
		W = a9
		X = G
		Y = r
		Z = a8
		aD = bN
		G = S
		aX = T
		r = U
		aY = V
		e = W
		s = X
		t = Y
		f = Z
		D = aD
		goto p
	}
	aF = 17313616
	aa = e
	ab = f
	ac = s
	ad = a9
	ae = G
	af = a8
	ag = r
	ah = t
	aG = 30
	aE = aF
	H = aa
	u = ab
	ba = ac
	g = ad
	v = ae
	h = af
	w = ag
	bb = ah
	o = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 15
	N = 3
	bO = K + (o-14)&L<<(uint(N)%32)
	b0 = *(*int64)(unsafe.Add(a, uint32(bO)))
	b1 = *(*int64)(unsafe.Add(a, uint32(K+(o-5)&L<<(uint(N)%32))))
	ai = *(*int64)(unsafe.Add(a, uint32(K+(o-13)&L<<(uint(N)%32))))
	aj = *(*int64)(unsafe.Add(a, uint32(K+o&L<<(uint(N)%32))))
	bc = b0 + (b1 + (base.I64_rotl(ai, int64(63)) ^ base.I64_rotl(ai, int64(56)) ^ int64(uint64(ai)>>7)) + (base.I64_rotl(aj, int64(45)) ^ base.I64_rotl(aj, int64(3)) ^ int64(uint64(aj)>>6)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = bc
	b2 = *(*int64)(unsafe.Add(a, uint32(aE)))
	bd = bc + (b2 + (ba + (base.I64_rotl(g, int64(50)) ^ base.I64_rotl(g, int64(46)) ^ base.I64_rotl(g, int64(23))) + (v ^ (v^H)&g)))
	be = base.I64_rotl(h, int64(36)) ^ base.I64_rotl(h, int64(30)) ^ base.I64_rotl(h, int64(25)) + (h&(u^w) ^ u&w) + bd
	bf = bd + bb
	bP = o + 1
	if bP != 94 {
		aF = aE + 8
		aa = g
		ab = h
		ac = v
		ad = bf
		ae = H
		af = be
		ag = u
		ah = w
		aG = bP
		aE = aF
		H = aa
		u = ab
		ba = ac
		g = ad
		v = ae
		h = af
		w = ag
		bb = ah
		o = aG
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = v + aT
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = H + aS
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g + aR
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf + aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w + aP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u + aU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h + aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = be + aW
	aH = l1 + n
	O = l2 - n
	goto d
l:
	base.MemoryCopy(m, bM, l1, n)
	goto m
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bY + 1
	goto o
e:
	bQ = l0 + 80
	aI = aH
	bR = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, bQ, aI, int32(128))
	P = l0 + 80
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bk = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)))
	ak = bi
	al = bk
	am = bm
	an = bg
	ao = bh
	ap = bj
	aq = bl
	ar = bn
	aJ = 0
	I = ak
	bo = al
	x = am
	bp = an
	i = ao
	y = ap
	z = aq
	j = ar
	E = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int64)(unsafe.Add(a, uint32(bQ+E)))
	bq = 56
	br = 65280
	bs = 40
	bt = 16711680
	bu = 24
	bv = 4278190080
	bw = 8
	bx = d<<(uint(bq)%64) | d&br<<(uint(bs)%64) | (d&bt<<(uint(bu)%64) | d&bv<<(uint(bw)%64)) | (int64(uint64(d)>>(uint(bw)%64))&bv | int64(uint64(d)>>(uint(bu)%64))&bt | (int64(uint64(d)>>(uint(bs)%64))&br | int64(uint64(d)>>(uint(bq)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0+E+80))) = bx
	b3 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	by = b3 + (bx + (bo + (base.I64_rotl(i, int64(50)) ^ base.I64_rotl(i, int64(46)) ^ base.I64_rotl(i, int64(23))) + (y ^ (y^I)&i)))
	bz = by + (base.I64_rotl(j, int64(36)) ^ base.I64_rotl(j, int64(30)) ^ base.I64_rotl(j, int64(25)) + (j&(x^z) ^ x&z))
	bA = bp + by
	bS = E + 8
	if bS != 128 {
		ak = i
		al = y
		am = j
		an = z
		ao = bA
		ap = I
		aq = x
		ar = bz
		aJ = bS
		I = ak
		bo = al
		x = am
		bp = an
		i = ao
		y = ap
		z = aq
		j = ar
		E = aJ
		goto s
	}
	aL = 17313616
	as = i
	at = j
	au = y
	av = bA
	aw = I
	ax = bz
	ay = x
	az = z
	aM = 30
	aK = aL
	J = as
	A = at
	bB = au
	k = av
	B = aw
	l = ax
	C = ay
	bC = az
	p = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 15
	R = 3
	bT = P + (p-14)&Q<<(uint(R)%32)
	b4 = *(*int64)(unsafe.Add(a, uint32(bT)))
	b5 = *(*int64)(unsafe.Add(a, uint32(P+(p-5)&Q<<(uint(R)%32))))
	aA = *(*int64)(unsafe.Add(a, uint32(P+(p-13)&Q<<(uint(R)%32))))
	aB = *(*int64)(unsafe.Add(a, uint32(P+p&Q<<(uint(R)%32))))
	bD = b4 + (b5 + (base.I64_rotl(aA, int64(63)) ^ base.I64_rotl(aA, int64(56)) ^ int64(uint64(aA)>>7)) + (base.I64_rotl(aB, int64(45)) ^ base.I64_rotl(aB, int64(3)) ^ int64(uint64(aB)>>6)))
	*(*int64)(unsafe.Add(a, uint32(bT))) = bD
	b6 = *(*int64)(unsafe.Add(a, uint32(aK)))
	bE = bD + (b6 + (bB + (base.I64_rotl(k, int64(50)) ^ base.I64_rotl(k, int64(46)) ^ base.I64_rotl(k, int64(23))) + (B ^ (B^J)&k)))
	bF = base.I64_rotl(l, int64(36)) ^ base.I64_rotl(l, int64(30)) ^ base.I64_rotl(l, int64(25)) + (l&(A^C) ^ A&C) + bE
	bG = bE + bC
	bU = p + 1
	if bU != 94 {
		aL = aK + 8
		as = k
		at = l
		au = B
		av = bG
		aw = J
		ax = bF
		ay = A
		az = C
		aM = bU
		aK = aL
		J = as
		A = at
		bB = au
		k = av
		B = aw
		l = ax
		C = ay
		bC = az
		p = aM
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = B + bk
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = J + bj
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k + bi
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bG + bh
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C + bg
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A + bl
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l + bm
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF + bn
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bH + 1024
	if 18446744073709550592 <= uint64(bH) {
		goto u
	}
v:
	bV = 128
	bW = aI + bV
	aN = bR - bV
	if 127 < uint32(aN) {
		aI = bW
		bR = aN
		goto r
	}
	bX = bW
	F = aN
	goto f
u:
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b7 + 1
	goto v
g:
	base.MemoryCopy(m, l0+80, bX, F)
	goto h
j:
	base.MemoryCopy(m, bM, l1, l2)
	goto k
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, n, c, t, o, h, u, v, p, w, i, f, q, r, x, j int32
	var b, s, d, y, k, l, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c = n & 255
	if 0 <= n {
		goto c
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	if o < 0 {
		b = c
		goto a
	}
	h = g + 1
	if l2 != h {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
	i = 0 - w
e:
	if i < 2 {
		b = c
		goto a
	}
	if uint32(l2) <= uint32(h) {
		b = c
		goto a
	}
	f = 0
	q = c
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = f + g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	j = x | q<<8
	if i <= f+2 {
		b = j
		goto a
	}
	if uint32(r+2) < uint32(l2) {
		f = f + 1
		q = j
		goto f
	}
	b = j
a:
	if uint32(b-33376) <= 25 {
		goto g
	}
	if uint32(b-33695) <= 23 {
		goto h
	}
	if 32 < uint32(b-33856) {
		d = b
		goto b
	}
	if 33870 < uint32(b) {
		goto i
	}
	s = 48
j:
	d = s + b
b:
	if d&65280 != 0 {
		goto k
	}
	k = l3
l:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	l = k - l3 + 1
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + z
	m.StepsLeft = e
	return l
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	l = 1
	goto m
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|o<<8)+uint32(_consts[15]))))
	if v == 255 {
		goto n
	}
	p = -1
o:
	i = p
	goto e
n:
	p = 2
	goto o
g:
	d = b + 33
	goto b
h:
	d = b + 32
	goto b
i:
	s = 49
	goto j
k:
	y = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	k = l3 + 1
	goto l
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, K, L, N, O, P, g, Q, R, S, T, d, h, e, o, U int32
	var V, W, X, Y, Z, aa, i, ab, x, y, ac, ad, ae, af, ag, ah int32
	var ai, c, aj, ak, al, am, an, ao, ap, p, aq, q, ar, as, z, A int32
	var B, r, at, C, au, av, aw, D, ax, ay, E, az, aA, aB, aC, aD int32
	var F, aE, aF, aG, aH, aI, G, aJ, H, aK, j, aL, f, aM, k, aN int32
	var aO, I, aP, J, aQ, l, s, aR, aS, aT, aU, t, u, v, aV, aW int32
	var aX, aY, aZ, a0, n, a1, a2, a3 int32
	_ = aS
	w = 0
	K = m.G1
	if K == 2 {
		goto g
	}
	d = l0
	h = l1
	e = l2
	o = w
h:
	U = m.G1
	if U == 2 {
		goto i
	}
	i = w
j:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(i == x) != 0 {
		goto k
	}
	H = o
l:
	aK = m.G1
	if aK != 0 {
		goto m
	}
	j = base.B2i32(d != 1)
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	k = j
p:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	J = d
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	l = J
	s = k
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = Q
	h = T
	e = R
	o = S
	goto h
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = v
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
i:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = aa
	goto j
k:
	y = 0
	ac = m.G1
	if ac == 2 {
		goto w
	}
	c = e
x:
	aj = m.G1
	if aj == 2 {
		goto y
	}
	p = y
z:
	aq = m.G1
	if aq != 0 {
		goto A
	}
	q = base.B2i32(c == 0)
B:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto C
	}
	if q != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		goto b
	}
	A = base.B2i32(z&16415 != 16389)
D:
	if A != 0 {
		goto E
	}
	B = 1
F:
	r = 0
	at = m.G1
	if base.B2i32(at == r)|base.B2i32(p == r) != 0 {
		goto G
	}
	C = r
H:
	if C != 0 {
		goto I
	}
J:
	av = m.G1
	if av == 0 {
		goto K
	}
b:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
M:
	ay = m.G1
	if ay == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G1
	if aJ == 1 {
		t = d
		u = o
		v = 0
		goto a
	}
	H = G
	goto l
w:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	c = ai
	goto x
e:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + F
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + F
	G = 0
	goto d
y:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = ap
	goto z
A:
	q = y
	goto B
C:
	A = q
	goto D
E:
	B = ar
	goto F
G:
	C = B
	goto H
I:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		E = 0
		goto e
	}
	goto J
K:
	G = c
	goto d
L:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	ax = m.G1
	if ax == D {
		E = D
		goto e
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	j = H
	goto n
o:
	if j != 0 {
		l = d
		s = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM&31 == 5 {
		l = d
		s = f
		goto c
	}
f:
	k = f
	goto p
q:
	m.StepsLeft = b - 1
	aO = Fn1021(m, e, k)
	a = m.M
	b = m.StepsLeft
	I = 1
	aP = m.G1
	if aP == I {
		t = d
		u = k
		v = I
		goto a
	}
	J = aO
	goto r
s:
	m.StepsLeft = b
	return e
t:
	m.StepsLeft = b - 1
	aS = Fn1072(m, l, h, e)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		t = l
		u = s
		v = 2
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return e
}
func Fn1094(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ar, as, at, au, av, O, aw, ax, j, x, ay, az, aA, aB, aC int32
	var aD, aE, k, aF, P, l, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO int32
	var c, e, g, Q, aP, aQ, aR, aS, aT, aU, aV, y, aW, f, aX, aY int32
	var R, S, T, o, p, aZ, z, U, a0, V, a1, a2, a3, W, a4, X int32
	var q, r, a5, a6, A, a7, Y, a8, a9, Z, aa, ab, ac, ba, bb, bc int32
	var bd, be, bf, s, bg, bh, bi, ad, bj, h, bk, bl, t, bm, B, ae int32
	var u, bn, C, bo, bp, bq, br, bs, D, bt, bu, bv, i, af, ag, bw int32
	var bx, by, bz, bA, bB, bC, ah, bD, ai, bE, v, w, bF, aj, E, bG int32
	var bH, d, bI, F, ak, bJ, al, am, bK, bL, bM, bN, bO, bP, G, bQ int32
	var bR, bS, an, ao, bT, H, bU, ap, bV, bW, I, bX, bY, bZ, J, K int32
	var L, b0, b1, b2, b3, b4, b5, aq, b6, b7, b8 int32
	N = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	j = l0
	x = N
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	k = N
i:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(k == P) != 0 {
		goto j
	}
	h = j
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	t = x
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	u = h
o:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	H = u
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	ap = H
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	I = ap
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 8
	av = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = aw
	x = ax
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = L
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = K
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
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
	k = aE
	goto i
j:
	l = 0
	aG = m.G1
	if aG == 2 {
		goto y
	}
	c = j
	e = 17317340
	g = l
	Q = l
z:
	aP = m.G1
	if aP == 2 {
		goto A
	}
	y = l
B:
	aW = m.G1
	if aW != 0 {
		goto C
	}
	f = base.B2i32(c == 0)
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	T = l
	o = g
	p = f
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
H:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(y == V) != 0 {
		goto I
	}
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	q = o
	r = p
b:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	A = e
O:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(y == 1) != 0 {
		goto P
	}
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		J = j
		K = x
		L = 0
		goto a
	}
	h = ad
	goto k
y:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = aL
	e = aM
	g = aO
	Q = aN
	goto z
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aa
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	ad = 0
	goto c
A:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	y = aV
	goto B
C:
	f = Q
	goto D
E:
	if f != 0 {
		q = g
		r = f
		goto b
	}
	if c&3 != 0 {
		q = g
		r = f
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		q = g
		r = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = R & -2
	T = S
	o = R
	p = S
	goto F
G:
	z = T
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == z {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if U != 0 {
		z = U
		goto S
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, p, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		Z = e
		aa = o
		ab = p
		ac = 0
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	W = c + 20
	if o&1 != 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a4
U:
	ad = X
	goto c
T:
	X = W
	goto U
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	A = a6
	goto O
P:
	m.StepsLeft = b - 1
	Fn4020(m, c, A)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a8 = m.G1
	if a8 == Y {
		Z = A
		aa = q
		ab = r
		ac = Y
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = base.B2i32(bl == 2)
	goto m
n:
	if t != 0 {
		ap = h
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if !(0 <= B+1073741824) {
		u = B
		goto o
	}
	ae = 1
	m.StepsLeft = b
	return B<<(uint(ae)%32) | ae
p:
	C = 0
	bo = m.G1
	if bo == 2 {
		goto V
	}
	i = u
	af = C
	ag = C
W:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	ah = C
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	v = af
	w = ag
aa:
	bF = m.G1
	aj = 0
	if base.B2i32(bF == aj)|base.B2i32(ah == aj) != 0 {
		goto ab
	}
	d = v
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = 1
	bT = m.G1
	if bT == ao {
		J = u
		K = t
		L = ao
		goto a
	}
	H = an
	goto q
V:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	i = bt
	af = bu
	ag = bv
	goto W
ae:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	an = 0
	goto e
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = bC
	goto Y
Z:
	ai = i >> 31
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	v = bE
	w = ai ^ i - ai
	goto aa
ab:
	E = 1
	m.StepsLeft = b - 1
	bG = Fn3252(m, v, E, E)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == E {
		goto ae
	}
	d = bG
	goto ac
ad:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&16384 != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = w
	al = F
	am = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = am
	if i < 0 {
		goto ah
	}
ai:
	an = d
	goto e
af:
	ak = F&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	al = ak
	am = w
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = al & -8193
	goto ai
r:
	m.StepsLeft = b
	return H
t:
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	I = bW
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		J = I
		K = t
		L = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1115(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ab, ac, ad, ae, af, s, ag, ah, ai, g, t, C, aj, u, ak int32
	var al, am, an, ao, ap, aq, v, ar, D, h, as, at, au, av, aw, i int32
	var ax, ay, az, aA, c, d, f, E, aB, aC, aD, aE, aF, aG, aH, w int32
	var aI, e, aJ, aK, F, G, H, j, k, aL, x, I, aM, J, aN, aO int32
	var aP, K, aQ, L, l, n, aR, aS, y, aT, N, aU, aV, O, P, Q int32
	var R, aW, aX, aY, aZ, a0, a1, o, a2, a3, a4, S, a5, p, a6, q int32
	var z, a7, T, a8, a9, U, ba, V, W, bb, A, bc, X, bd, be, Y int32
	var Z, aa, bf, bg, bh, bi, bj, bk, B, bl, bm, bn int32
	r = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	g = l0
	t = r
	C = r
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	u = 2
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	v = r
j:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(v == D) != 0 {
		goto k
	}
	p = t
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	A = g
n:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = ag
	t = ai
	C = ah
	goto f
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	m.StepsLeft = b
	return 0
g:
	u = C
	goto h
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto j
k:
	h = 0
	as = m.G1
	if as == 2 {
		goto r
	}
	c = g
	d = 17317340
	f = h
	E = h
s:
	aB = m.G1
	if aB == 2 {
		goto t
	}
	w = h
u:
	aI = m.G1
	if aI != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	H = h
	j = f
	k = e
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
A:
	aM = m.G1
	J = 0
	if base.B2i32(aM == J)|base.B2i32(w == J) != 0 {
		goto B
	}
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	l = j
	n = k
a:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	y = d
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(w == 1) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		Y = g
		Z = t
		aa = 0
		goto b
	}
	p = S
	goto l
r:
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
	c = ax
	d = ay
	f = aA
	E = az
	goto s
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = R
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	S = 0
	goto c
t:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto u
v:
	e = E
	goto w
x:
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
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		l = f
		n = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	j = F
	k = G
	goto y
z:
	x = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == x {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if I != 0 {
		x = I
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, k, d)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		O = d
		P = j
		Q = k
		R = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	K = c + 20
	if j&1 != 0 {
		goto M
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aQ
N:
	S = L
	goto c
M:
	L = K
	goto N
G:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aS
	goto H
I:
	m.StepsLeft = b - 1
	Fn4020(m, c, y)
	a = m.M
	b = m.StepsLeft
	N = 1
	aU = m.G1
	if aU == N {
		O = y
		P = l
		Q = n
		R = N
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 2 {
		bb = *(*int32)(unsafe.Add(a, _consts[4]))
		A = bb
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if z <= a7 {
		goto O
	}
	W = u
P:
	m.StepsLeft = b
	return W
O:
	if z == 0 {
		goto Q
	}
	T = q + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8&8192 != 0 {
		goto R
	}
	U = T
S:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(U+z-1))))
	if ba == 10 {
		goto T
	}
	V = 0
U:
	W = V
	goto P
Q:
	m.StepsLeft = b
	return 6
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a9
	goto S
T:
	V = 6
	goto U
o:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	bd = m.G1
	if bd == X {
		Y = A
		Z = p
		aa = X
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, n, c, t, o, h, u, v, p, w, i, f, q, r, x, j int32
	var b, s, d, y, k, l, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c = n & 255
	if 0 <= n {
		goto c
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	if o < 0 {
		b = c
		goto a
	}
	h = g + 1
	if l2 != h {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[19])))
	i = 0 - w
e:
	if i < 2 {
		b = c
		goto a
	}
	if uint32(l2) <= uint32(h) {
		b = c
		goto a
	}
	f = 0
	q = c
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = f + g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	j = x | q<<8
	if i <= f+2 {
		b = j
		goto a
	}
	if uint32(r+2) < uint32(l2) {
		f = f + 1
		q = j
		goto f
	}
	b = j
a:
	if uint32(b-33376) <= 25 {
		goto g
	}
	if uint32(b-33695) <= 23 {
		goto h
	}
	if 32 < uint32(b-33856) {
		d = b
		goto b
	}
	if 33870 < uint32(b) {
		goto i
	}
	s = 48
j:
	d = s + b
b:
	if d&65280 != 0 {
		goto k
	}
	k = l3
l:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	l = k - l3 + 1
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + z
	m.StepsLeft = e
	return l
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(t)
	l = 1
	goto m
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|o<<8)+uint32(_consts[18]))))
	if v == 255 {
		goto n
	}
	p = -1
o:
	i = p
	goto e
n:
	p = 2
	goto o
g:
	d = b + 33
	goto b
h:
	d = b + 32
	goto b
i:
	s = 49
	goto j
k:
	y = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	k = l3 + 1
	goto l
}
func Fn1281(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, l, ai, aj, ak, g, n, o, al, am, an int32
	var ao, ap, aq, ar, p, as, E, q, at, au, av, aw, ax, e, ay, az int32
	var aA, aB, aC, r, s, h, F, G, aD, aE, aF, aG, aH, aI, aJ, H int32
	var aK, aL, t, I, aM, aN, aO, u, v, aP, J, aQ, aR, K, aS, aT int32
	var aU, aV, aW, aX, aY, f, aZ, a0, a1, L, a2, d, a3, N, a4, O int32
	var a5, i, b, w, a6, x, a7, a8, a9, ba, bb, P, bc, bd, Q, y int32
	var be, bf, bg, bh, bi, bj, bk, R, bl, bm, z, bn, S, bo, bp, j int32
	var bq, T, br, bs, A, B, bt, bu, bv, bw, bx, by, U, bz, bA, bB int32
	var V, W, bC, X, bD, Y, Z, aa, ab, bE, bF, bG, bH, bI, bJ, C int32
	var bK, bL, bM int32
	var ac, D int64
	k = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	g = l0
	n = k
	o = k
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	p = k
g:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(p == E) != 0 {
		goto h
	}
	d = n
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	b = g
	w = o
k:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
	X = w
m:
	bD = m.G1
	if bD == 0 {
		goto n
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
	l = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = ai
	n = ak
	o = aj
	goto e
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ab
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	m.StepsLeft = c
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto g
h:
	q = 0
	at = m.G1
	if at == 2 {
		goto o
	}
	r = g
	s = 80
	h = 17924504
	F = q
	G = q
p:
	aD = m.G1
	if aD == 2 {
		goto q
	}
	H = q
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	u = F
	v = G
t:
	aP = m.G1
	J = 0
	if base.B2i32(aP == J)|base.B2i32(H == J) != 0 {
		goto u
	}
	K = h
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = m.G1
	if a2 == 1 {
		Y = g
		Z = n
		aa = o
		ab = 0
		goto a
	}
	d = L
	goto i
o:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = ay
	s = az
	h = aA
	F = aC
	G = aB
	goto p
x:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	L = 0
	goto b
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	H = aJ
	goto r
s:
	aL = m.G0
	t = aL - 16
	m.G0 = t
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	aM = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	u = aO
	v = t
	goto t
u:
	m.StepsLeft = c - 1
	aQ = Fn4474(m, u, r, s, h)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto x
	}
	K = aQ
	goto v
w:
	m.G0 = v + 16
	L = K
	goto b
j:
	N = d + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	O = a4 & 1
	if O == 0 {
		goto y
	}
	i = N
z:
	ac = 8589934592
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	b = i
	w = O
	goto k
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	i = a5
	goto z
l:
	x = 0
	a7 = m.G1
	if a7 == 2 {
		goto A
	}
	Q = x
	y = x
B:
	be = m.G1
	if be == 2 {
		goto C
	}
	R = x
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	z = Q
F:
	bn = m.G1
	S = 0
	if base.B2i32(bn == S)|base.B2i32(R == S) != 0 {
		goto G
	}
	j = y
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = 1
	bC = m.G1
	if bC == W {
		Y = b
		Z = d
		aa = w
		ab = W
		goto a
	}
	X = V
	goto m
A:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = bc
	y = bd
	goto B
J:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = y
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	V = 0
	goto c
C:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	R = bk
	goto D
E:
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	z = bm
	goto F
G:
	m.StepsLeft = c - 1
	bo = Fn4473(m, z, 24, 18084512)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto J
	}
	j = bo
	goto H
I:
	T = j + 20
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if br&1 == 0 {
		goto K
	}
	A = T
L:
	B = A + 16
	*(*int32)(unsafe.Add(a, uint32(A+20))) = B
	*(*int32)(unsafe.Add(a, uint32(B))) = B
	V = j
	goto c
K:
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	A = bs
	goto L
n:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 919
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 920
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 17924568
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	m.StepsLeft = c
	return d
}
func Fn1318(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aF, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO, t, C, D, E int32
	var F, aP, aQ, aR, aS, aT, aU, aV, G, aW, W, u, aX, aY, aZ, a0 int32
	var a1, H, a2, a3, a4, c, k, X, a5, a6, a7, a8, a9, ba, bb, l int32
	var bc, d, bd, be, Y, Z, aa, e, f, bf, I, ab, bg, ac, bh, bi int32
	var bj, ad, bk, n, ae, o, p, bl, af, bm, bn, ag, J, K, bo, bp int32
	var v, bq, br, bs, ah, ai, aj, bt, bu, L, bv, bw, bx, w, x, y int32
	var z, by, bz, bA, bB, bC, bD, N, bE, bF, bG, ak, bH, q, bI, al int32
	var bJ, r, O, P, Q, bK, bL, bM, R, S, A, T, bN, am, bO, bP int32
	var bQ, bR, bS, an, bT, bU, g, ao, bV, bW, bX, bY, bZ, b0, b1, ap int32
	var b2, aq, b3, B, b4, ar, U, b5, b6, h, b7, as, b8, at, b9, ca int32
	var cb, cc, cd, ce, au, cf, cg, ch, V, av, ci, aw, cj, ax, ck, ay int32
	var az, aA, aB, aC, aD, aE, cl, cm, cn, co, cp, cq, s, cr, cs, ct int32
	i = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	t = l0
	C = i
	D = i
	E = i
	F = i
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	G = i
i:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(G == W) != 0 {
		goto j
	}
	q = t
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	r = C
	O = D
	P = E
	Q = F
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	A = q
	T = O
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(G == 1) != 0 {
		goto p
	}
	aw = A
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	ax = T
s:
	ck = m.G1
	if ck == 0 {
		goto t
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
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = aK
	C = aO
	D = aN
	E = aL
	F = aM
	goto g
d:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aE
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aD
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 20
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
	G = aV
	goto i
j:
	u = 0
	aX = m.G1
	if aX == 2 {
		goto u
	}
	c = t
	k = u
	X = u
v:
	a5 = m.G1
	if a5 == 2 {
		goto w
	}
	l = u
x:
	bc = m.G1
	if bc != 0 {
		goto y
	}
	d = base.B2i32(c == 0)
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	aa = u
	e = k
	f = d
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
D:
	bg = m.G1
	ac = 0
	if base.B2i32(bg == ac)|base.B2i32(l == ac) != 0 {
		goto E
	}
F:
	bi = m.G1
	if bi == 0 {
		goto G
	}
H:
	bj = m.G1
	if bj == 0 {
		goto I
	}
	o = e
	p = f
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto J
	}
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	ag = c
	J = o
	K = p
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	v = ag
O:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto P
	}
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	ah = v
	ai = J
	aj = K
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	L = ah
U:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 3) != 0 {
		goto V
	}
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		az = t
		aA = C
		aB = D
		aC = E
		aD = F
		aE = 0
		goto d
	}
	q = ak
	goto k
u:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = a2
	k = a4
	X = a3
	goto v
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = z
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = x
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	ak = 0
	goto e
w:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	l = bb
	goto x
y:
	d = X
	goto z
A:
	if d != 0 {
		o = k
		p = d
		goto b
	}
	if c&3 != 0 {
		o = k
		p = d
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&31 != 12 {
		o = k
		p = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	aa = Z
	e = Y
	f = Z
	goto B
C:
	I = aa
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 17924592 {
		goto H
	}
	ab = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if ab != 0 {
		I = ab
		goto Y
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924592)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		w = c
		x = e
		y = f
		z = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ad = c + 20
	if e&1 == 0 {
		goto Z
	}
	n = ad
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae&1 == 0 {
		ag = n
		J = e
		K = f
		goto M
	}
	if ae&64 != 0 {
		ah = n
		ai = e
		aj = f
		goto S
	}
	ak = n
	goto e
Z:
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = bk
	goto aa
J:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16879315)
	a = m.M
	b = m.StepsLeft
	af = 1
	bm = m.G1
	if bm == af {
		w = c
		x = o
		y = p
		z = af
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bp = *(*int32)(unsafe.Add(a, _consts[21]))
	v = bp
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		w = v
		x = J
		y = K
		z = 2
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	L = bu
	goto U
V:
	m.StepsLeft = b - 1
	Fn3993(m, L, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		w = L
		x = ai
		y = aj
		z = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+40))
	r = bJ
	O = 0
	P = al
	Q = base.B2i32(al == 2)
	goto m
n:
	if Q == 0 {
		goto ab
	}
	S = O
ac:
	A = r - S
	T = S
	goto o
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	R = bL - bM
	if uint32(r) < uint32(R) {
		ax = R
		goto s
	}
	S = R
	goto ac
p:
	am = 0
	bO = m.G1
	if bO == 2 {
		goto ad
	}
	g = A
	ao = am
ae:
	bV = m.G1
	if bV == 2 {
		goto af
	}
	ap = am
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	B = ao
ai:
	b4 = m.G1
	ar = 0
	if base.B2i32(b4 == ar)|base.B2i32(ap == ar) != 0 {
		goto aj
	}
	h = B
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 1
	ci = m.G1
	if ci == av {
		az = A
		aA = r
		aB = T
		aC = P
		aD = Q
		aE = av
		goto d
	}
	aw = V
	goto q
ad:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	bU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g = bT
	ao = bU
	goto ae
am:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(au))) = g
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = B
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	V = 0
	goto c
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ap = b1
	goto ag
ah:
	if !(uint32(g) <= 1073741823) {
		b3 = *(*int32)(unsafe.Add(a, _consts[10]))
		B = b3
		goto ai
	}
	aq = 1
	V = g<<(uint(aq)%32) | aq
	goto c
aj:
	U = 1
	m.StepsLeft = b - 1
	b5 = Fn3252(m, B, U, U)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == U {
		goto am
	}
	h = b5
	goto ak
al:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as&16384 != 0 {
		goto an
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = g
	at = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = at
	V = h
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(h))) = as&-16744449 | 32768
	at = g
	goto ao
r:
	m.StepsLeft = b
	return aw
t:
	ay = 1
	m.StepsLeft = b
	return (r-ax)<<(uint(ay)%32) | ay
}
func Fn1401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, I, J, K, L, N, f, O, P, Q, R, d, u, v, w, S int32
	var T, U, V, W, X, Y, n, Z, aa, ab, x, ac, y, g, h, o int32
	var p, ad, z, ae, af, ag, ah, ai, i, aj, ak, al, am, j, q, r int32
	var s, an, ao, ap, aq, ar, as, at, au, A, B, av, aw, C, ax, ay int32
	var az, aA, aB, aC, aD, k, aE, aF, aG, D, aH, c, aI, t, aJ, aK int32
	var aL, E, aM, aN, aO, F, G, H, aP, aQ, aR, aS, aT, aU, l, aV int32
	var aW, aX int32
	e = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	d = l0
	u = e
	v = e
	w = e
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	n = e
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	g = d
	h = u
	o = v
	p = w
i:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(n == z) != 0 {
		goto j
	}
	c = g
k:
	aI = m.G1
	if aI != 0 {
		goto l
	}
	t = base.B2i32(c == 0)
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
o:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	aN = m.G1
	if aN == 0 {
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
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = O
	u = R
	v = P
	w = Q
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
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
	n = Y
	goto g
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	x = 2
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == x {
		goto u
	}
	y = x
v:
	g = d + 4
	h = aa
	o = ab
	p = y
	goto i
u:
	y = 1
	goto v
j:
	ae = m.G1
	if ae == 2 {
		goto w
	}
	j = h
	q = o
	r = p
	s = g
x:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto y
	}
	A = 0
z:
	if base.B2i32(an == 0)|base.B2i32(A == 0) != 0 {
		goto A
	}
	C = j
B:
	ax = m.G1
	if ax == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		F = g
		G = h
		H = 0
		goto a
	}
	c = D
	goto k
w:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aj
	q = ak
	r = al
	s = am
	goto x
D:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	D = 0
	goto b
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto z
A:
	B = 1
	m.StepsLeft = b - 1
	av = Fn8649(m, j, q, r, s, B)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == B {
		goto D
	}
	C = av
	goto B
C:
	D = C
	goto b
l:
	t = h
	goto m
n:
	if t != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 == 5 {
		goto s
	}
c:
	goto o
p:
	m.StepsLeft = b - 1
	Fn3996(m, c, 5)
	a = m.M
	b = m.StepsLeft
	E = 1
	aM = m.G1
	if aM == E {
		F = c
		G = t
		H = E
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return c
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aB, aC, aD, aE, aF, p, aG, aH, aI, aJ, g, i, d, x, aK int32
	var aL, aM, aN, aO, aP, aQ, y, aR, aS, aT, aU, K, z, L, N, aV int32
	var O, q, aW, aX, aY, aZ, a0, j, a1, a2, a3, a4, a5, e, A, f int32
	var P, Q, a6, a7, a8, a9, ba, bb, bc, B, bd, R, be, bf, S, k int32
	var l, T, bg, U, V, W, r, bh, bi, X, n, bj, Y, bk, Z, aa int32
	var C, s, bl, ab, bm, bn, D, bo, t, ac, ad, ae, u, E, bp, bq int32
	var af, br, bs, ag, ah, bt, ai, aj, ak, bu, bv, bw, bx, by, bz, o int32
	var bA, bB, bC, al, bD, F, bE, h, bF, bG, bH, G, bI, bJ, am, an int32
	var ao, bK, ap, bL, bM, bN, bO, bP, aq, bQ, bR, c, ar, bS, bT, bU int32
	var bV, bW, bX, bY, as, bZ, b0, at, H, b1, au, b2, b3, v, I, av int32
	var b4, b5, b6, b7, b8, b9, ca, cb, aw, cc, cd, ce, ax, cf, cg, ay int32
	var az, aA, ch, ci, cj, ck, cl, cm, w, cn, co, cp int32
	_ = bq
	J = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	g = l0
	i = l1
	d = l2
	x = J
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	y = J
i:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	z = K
	L = base.B2i32(uint32(d) <= uint32(aU-K))
k:
	if L != 0 {
		goto l
	}
	N = 1
m:
	if N != 0 {
		goto n
	}
	h = g
o:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto p
	}
	if d != 0 {
		goto q
	}
r:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	G = d + bH
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	bI = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	am = G
	an = base.B2i32(uint32(G) < uint32(bJ))
s:
	if an != 0 {
		goto t
	}
	ao = 1
u:
	if ao != 0 {
		goto v
	}
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = aG
	i = aJ
	d = aH
	x = aI
	goto g
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aA
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = z
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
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
	y = aQ
	goto i
j:
	z = x
	L = x
	goto k
l:
	N = aR
	goto m
n:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(y == O) != 0 {
		goto y
	}
	F = g
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	h = F
	goto o
y:
	q = 0
	aW = m.G1
	if aW == 2 {
		goto B
	}
	e = g
	A = i
	f = d
	P = q
	Q = q
C:
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	B = q
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	k = P
	l = Q
	T = q
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	Z = k
	aa = l
I:
	C = Z
	s = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = m.G1
	ab = 0
	if base.B2i32(bl == ab)|base.B2i32(B == ab) != 0 {
		goto K
	}
	D = C
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	ad = D
	ae = s
N:
	u = ad
	E = ae
c:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
P:
	bs = m.G1
	if bs != 0 {
		goto Q
	}
	ag = 1
R:
	ah = ag
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		ay = g
		az = d
		aA = 0
		goto b
	}
	F = al
	goto z
B:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = a1
	A = a2
	f = a3
	P = a4
	Q = a5
	goto C
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aj
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	al = 0
	goto d
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	B = bc
	goto E
F:
	R = *(*int32)(unsafe.Add(a, uint32(e)+32))
	be = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	S = be - bf
	k = R
	l = S
	T = base.B2i32(uint32(f) <= uint32(S))
	goto G
H:
	if T != 0 {
		u = k
		E = l
		goto c
	}
	U = e + 8
	if k != U {
		goto U
	}
	n = l
V:
	bj = base.B2i32(uint32(f) <= uint32(n))
	if uint32(f) <= uint32(n) {
		u = bj
		E = n
		goto c
	}
	Y = 0
	bk = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bk == 2 {
		ah = Y
		goto S
	}
	Z = Y
	aa = n
	goto I
U:
	V = k
	W = l
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	X = bh - bi + W
	if r != U {
		V = r
		W = X
		goto W
	}
	n = X
	goto V
K:
	m.StepsLeft = b - 1
	bm = Fn1425(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ai = C
		aj = s
		ak = 0
		goto e
	}
	D = bm
	goto L
M:
	t = D + s
	ac = base.B2i32(uint32(t) < uint32(f))
	if uint32(t) < uint32(f) {
		C = ac
		s = t
		goto J
	}
	ad = ac
	ae = t
	goto N
O:
	m.StepsLeft = b - 1
	bq = Fn1422(m, e, A, f)
	a = m.M
	b = m.StepsLeft
	af = 1
	br = m.G1
	if br == af {
		ai = u
		aj = E
		ak = af
		goto e
	}
	goto P
Q:
	ag = u
	goto R
T:
	al = ah
	goto d
A:
	m.StepsLeft = b
	return F
p:
	am = d
	an = i
	goto s
q:
	base.MemoryCopy(m, i, z, d)
	goto r
t:
	ao = bF
	goto u
v:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(y == 1) != 0 {
		goto X
	}
Y:
	goto w
X:
	ap = 0
	bL = m.G1
	if bL == 2 {
		goto Z
	}
	c = h
	ar = ap
aa:
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	as = ap
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	H = ar
ae:
	b1 = m.G1
	au = 0
	if base.B2i32(b1 == au)|base.B2i32(as == au) != 0 {
		goto af
	}
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = 1
	cf = m.G1
	if cf == ax {
		ay = h
		az = am
		aA = ax
		goto b
	}
	goto Y
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c = bQ
	ar = bR
	goto aa
ai:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = H
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	goto a
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	as = bY
	goto ac
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b0 == at+8 {
		goto aj
	}
ak:
	H = at
	goto ae
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto ak
af:
	m.StepsLeft = b - 1
	Fn1416(m, H)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ai
	}
	goto ag
ah:
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(v != c+8) != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(v)+12))
		b4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = b4
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
		b5 = *(*int32)(unsafe.Add(a, uint32(av)))
		*(*int32)(unsafe.Add(a, uint32(c))) = b5
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	goto a
x:
	m.StepsLeft = b
	return 1
}
func Fn1566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, z, A, B, C, o, D, E, F, c, p, q, G, H, I int32
	var J, K, L, N, d, O, u, P, Q, e, R, S, T, f, g, U int32
	var v, V, W, w, X, r, Y, h, Z, x, aa, ab, s, ac, ad, ae int32
	var i, j, k, l, af, ag, ah, ai, aj, ak, t, al, am, an int32
	n = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	p = n
	q = n
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	d = n
e:
	O = m.G1
	u = 0
	if base.B2i32(O == u)|base.B2i32(d == u) != 0 {
		goto f
	}
	e = p
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	f = c
	g = q
i:
	U = m.G1
	if f != 0 {
		goto j
	}
	v = 1
k:
	if v != 0 {
		goto l
	}
	h = f
m:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 2) != 0 {
		goto n
	}
	s = h
o:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 3) != 0 {
		goto p
	}
q:
	ae = m.G1
	if ae == 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = D
	p = F
	q = E
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	d = N
	goto e
f:
	m.StepsLeft = b - 1
	P = Fn1567(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		i = c
		j = p
		k = q
		l = 0
		goto a
	}
	e = P
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	f = T
	g = S
	goto i
j:
	v = U
	goto k
l:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	r = f
t:
	Y = m.G1
	if Y == 0 {
		goto u
	}
v:
	h = r
	goto m
s:
	m.StepsLeft = b - 1
	W = Fn7939(m, 16864760, 8)
	a = m.M
	b = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		i = f
		j = e
		k = g
		l = w
		goto a
	}
	r = W
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[24])) = r
	goto v
n:
	x = 0
	m.StepsLeft = b - 1
	aa = Fn8625(m, e, h, x, x)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		i = h
		j = e
		k = g
		l = 2
		goto a
	}
	s = aa
	goto o
p:
	m.StepsLeft = b - 1
	Fn1579(m, g, s)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		i = s
		j = e
		k = g
		l = 3
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 2
}
func Fn1577(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b
	return w
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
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
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, s, t, u, v, w, d, x, y, z, A, B, g, e, j, h int32
	var l, C, D, E, F, G, H, I, n, J, K, o, b, p, L, q int32
	var k, N, r, O, P, Q, R, S, T, U, V, W, X, Y, f, Z int32
	var aa, ab int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	g = l0
	e = l1
	j = l2
	h = l3
	l = i
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	n = i
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	b = l
	p = i
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	k = g
i:
	N = m.G1
	r = 0
	if base.B2i32(N == r)|base.B2i32(n == r) != 0 {
		goto j
	}
k:
	P = m.G1
	if P == 0 {
		goto l
	}
a:
	S = m.G1
	if S == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	e = y
	j = z
	h = A
	l = B
	goto c
n:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 20
	m.StepsLeft = c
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
	o = K - 32
	m.G0 = o
	b = o
	p = base.B2i32(g <= 0)
	goto g
h:
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	k = b + 8
	goto i
j:
	m.StepsLeft = c - 1
	Fn1673(m, k, j, h)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto n
	}
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+Q))) = uint8(R)
	goto a
m:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
}
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, C, s, f, t, c, g, u, h, i, j, v, w, D, E, x int32
	var d, k, y, F, G, z, l, n, o, p, A, H, I, q, J, K int32
	var L, B, e int32
	r = 0
	if l1 == r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s <= 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = s - 1
	c = t
	g = f + t<<4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto c
	}
	h = u
	i = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j == v {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))))
	if D != E {
		goto c
	}
j:
	x = 1
	h = h + x
	i = i + x
	goto h
a:
	m.StepsLeft = b
	return e
b:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(n+l<<4)+4))
	if p == o {
		e = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	q = *(*int32)(unsafe.Add(a, uint32(I)+64))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != 17928808 {
		e = o
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if L != 0 {
		goto k
	}
	B = q
l:
	m.StepsLeft = b
	return B
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = r
	n = C
	goto b
f:
	m.StepsLeft = b
	return 0
m:
	e = z
	goto a
c:
	if c != 0 {
		goto d
	}
	d = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	if k == y {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[25]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[25]))))
	if F != G {
		goto d
	}
p:
	d = d + 1
	goto n
i:
	if j != 0 {
		goto j
	}
	w = 0
	if c < w {
		e = w
		goto a
	}
	l = c
	n = f
	goto b
d:
	z = 0
	if z < c {
		c = c - 1
		g = g - 16
		goto g
	}
	goto m
o:
	if k != 0 {
		goto p
	}
	l = 0
	n = f
	goto b
k:
	B = 0
	goto l
}
func Fn1791(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, y, z, A, B, C, g, D, E, F, b, l, n, G, H, I int32
	var J, K, L, N, o, O, p, P, Q, q, h, i, r, R, S, s int32
	var e, f, T, t, u, U, V, v, W, w, X, Y, Z, aa, ab, ac int32
	var x, j, ad, ae, af, ag, ah, ai, aj, k, ak, al, am int32
	d = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	l = d
	n = d
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	o = d
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	h = l
	i = n
	r = d
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	e = h
	f = i
i:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(o == t) != 0 {
		goto j
	}
	v = f
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	x = e
m:
	j = x
a:
	ad = m.G1
	if ad == 0 {
		goto n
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
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = D
	l = F
	n = E
	goto c
o:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	o = N
	goto e
f:
	p = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = P + Q
	h = p
	i = q
	r = base.B2i32(p < q)
	goto g
h:
	if r == 0 {
		goto p
	}
	s = i
q:
	e = 7
	f = s
	goto i
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S&16 == 0 {
		j = h
		goto a
	}
	s = 1
	goto q
j:
	u = 1
	m.StepsLeft = c - 1
	U = Fn1726(m, b, f, u)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == u {
		goto o
	}
	v = U
	goto k
l:
	if v != 0 {
		j = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto r
	}
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + aa
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ac = ab & 63999
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	x = 0
	goto m
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, X+Y, int32(0), w)
	goto s
n:
	m.StepsLeft = c
	return j
}
func Fn1807(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, y, z, A, B, l, C, D, f, n, E, F, G, H, I int32
	var J, K, g, L, h, N, c, d, O, P, e, Q, o, R, S, i int32
	var T, U, V, W, X, p, q, r, Y, Z, j, aa, s, ab, t, u int32
	var ac, ad, ae, af, ag, ah, v, ai, aj, ak int32
	var w int64
	_, _ = U, W
	k = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	f = l0
	n = k
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	g = k
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	c = f
	d = n
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	e = d
j:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(g == o) != 0 {
		goto k
	}
	i = e
l:
	T = m.G1
	if T == 0 {
		goto m
	}
	q = i
n:
	r = q
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	j = r
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = C
	n = D
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = u
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	m.StepsLeft = b
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	g = K
	goto f
g:
	h = f - 8
	w = *(*int64)(unsafe.Add(a, uint32(h)))
	if !(2 <= uint64(w)) {
		N = *(*int32)(unsafe.Add(a, _consts[27]))
		c = h
		d = base.B2i32(N == 0)
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = w - 1
	m.StepsLeft = b
	return
i:
	if d != 0 {
		r = d
		goto o
	}
	P = *(*int32)(unsafe.Add(a, _consts[29]))
	e = P
	goto j
k:
	m.StepsLeft = b - 1
	R = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		t = e
		u = 0
		goto b
	}
	i = R
	goto l
m:
	U = 18699368
	V = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = V - i
	W = 18699404
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	p = X - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = p
	q = p
	goto n
p:
	Z = *(*int32)(unsafe.Add(a, _consts[28]))
	j = Z
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	ab = m.G1
	if ab == s {
		t = j
		u = s
		goto b
	}
	goto a
	goto a
}
func Fn1841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, o, p, q, f, G, r, s, d, H, t, u, v, w, I, J int32
	var g, h, i, x, K, L, y, z, A, B, e, C, N, O, j, k int32
	var l, D, P, Q, E, F, n int32
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 0 {
		d = c
		goto b
	}
	p = o
	q = c
	f = l1 + 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[25]))))
	r = G + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s != 0 {
		p = s
		q = r
		f = f + 1
		goto e
	}
	d = r
b:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+34)))
	t = d & 255
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d&15)+64)))
	w = u + v*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if t != I {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	g = J
	h = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == x {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[25]))))
	if K != L {
		goto c
	}
h:
	y = 1
	g = g + y
	h = h + y
	goto f
a:
	m.StepsLeft = b
	return n
c:
	z = 1
	A = base.I32_extend16_s(H)
	if A <= z {
		goto i
	}
	B = A
j:
	e = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = u + e*12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	if N != t {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	j = O
	k = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == D {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[25]))))
	if P != Q {
		goto d
	}
n:
	E = 1
	j = j + E
	k = k + E
	goto l
g:
	if i != 0 {
		goto h
	}
	n = v
	goto a
i:
	B = z
	goto j
o:
	n = -1
	goto a
d:
	F = e + 1
	if F != B {
		e = F
		goto k
	}
	goto o
m:
	if l != 0 {
		goto n
	}
	n = e
	goto a
}
func Fn1858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, u, v, w, x, y, e, z, A, B, C, D, E, c, h, i int32
	var j, k, r, F, G, H, I, J, K, L, s, l, N, t, O, P int32
	var n, Q, o, R, g, S, T, d, p, U, V, W, X, Y, Z, f int32
	var aa, ab, ac int32
	q = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	h = l1
	i = l2
	j = l3
	k = l4
	r = q
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	s = q
d:
	l = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = m.G1
	t = 0
	if base.B2i32(N == t)|base.B2i32(s == t) != 0 {
		goto f
	}
	n = l
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	g = n
i:
	S = m.G1
	if S == 0 {
		goto j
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
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = z
	h = E
	i = A
	j = B
	k = C
	r = D
	goto b
k:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 24
	m.StepsLeft = b
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	s = L
	goto d
f:
	m.StepsLeft = b - 1
	O = Fn1847(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto k
	}
	n = O
	goto g
h:
	if n != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if R <= o {
		l = o
		goto e
	}
	g = o
	goto i
l:
	m.StepsLeft = b
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = T + g*20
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
func Fn1933(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, y, z, A, B, c, C, D, E, F, G, H, g, i, l int32
	var n, o, p, I, J, K, L, N, O, P, q, Q, R, r, S, T int32
	var h, f, j, k, U, s, V, W, t, X, Y, u, Z, aa, ab, ac int32
	var ad, ae, d, af, ag, ah int32
	var v, w int64
	e = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	g = l0
	i = l1
	l = e
	n = e
	o = e
	p = e
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	q = e
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	h = l
	f = n
	j = o
	k = p
f:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(q == s) != 0 {
		goto g
	}
	t = h
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = C
	i = H
	l = D
	n = E
	o = F
	p = G
	goto b
j:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 24
	m.StepsLeft = b
	return 0
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto d
e:
	R = m.G0
	r = R - 144
	m.G0 = r
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = T
	f = r
	j = 0
	k = S
	goto f
g:
	m.StepsLeft = b - 1
	V = m.T0[k].(func(*base.Module, int32, int32) int32)(m, h, f)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto j
	}
	t = V
	goto h
i:
	if t != 0 {
		goto k
	}
	v = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if v == 1 {
		goto l
	}
	w = v
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = w
	u = j
n:
	m.G0 = f + 144
	m.StepsLeft = b
	return u
k:
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	u = 1802
	goto n
l:
	w = 0
	goto m
}
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, u, v, w, x, y, d, z, A, B, C, c, e, o, p, D int32
	var E, F, G, H, I, J, q, K, L, i, j, N, O, P, Q, f int32
	var k, l, R, r, S, T, s, U, t, V, n, W, X, Y, Z, aa int32
	var ab, ac, g, ad, ae, af int32
	h = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	e = l1
	o = h
	p = h
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	q = h
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	i = o
	j = p
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	f = e
	k = i
	l = j
i:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(q == r) != 0 {
		goto j
	}
	s = f
k:
	U = m.G1
	if U == 0 {
		goto l
	}
m:
	n = k
a:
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
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = z
	e = A
	o = C
	p = B
	goto c
o:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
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
	q = J
	goto e
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	i = 0
	j = base.B2i32(L == e)
	goto g
h:
	if j != 0 {
		n = i
		goto a
	}
	if e != 1 {
		P = *(*int32)(unsafe.Add(a, _consts[34]))
		Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
		f = Q
		k = 0
		l = P
		goto i
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(O)
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	S = m.T0[l].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto o
	}
	s = S
	goto k
l:
	if !(s < 0) {
		V = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
		goto m
	}
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	if t == 44 {
		n = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	m.StepsLeft = b
	return 2058
n:
	m.StepsLeft = b
	return n
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, y, z, A, n, f, B, as, C, D, g, E, F, G, at, au int32
	var H, I, J, K, av, aw, h, i, o, j, L, p, N, k, q, O int32
	var P, r, Q, R, l, S, s, ax, t, ay, T, U, b, V, u, az int32
	var aA, W, X, aB, aC, Y, Z, aD, aE, aa, ab, aF, aG, ac, ad, aH int32
	var aI, ae, af, aJ, aK, ag, ah, aL, aM, ai, aj, aN, aO, v, ak, al int32
	var w, x, aP, am, an, aQ, ao, ap, aq, ar, d int32
	var aR, aS int64
	e = 0
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aR != aS {
		d = e
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l4)))
		z = 16711935
		A = base.I32_rotr(y&z, int32(8)) | base.I32_rotr(y, int32(24))&z
		if A == 0 {
			d = e
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if n == 0 {
				d = e
			} else {
				f = l0 + 76
				B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
				as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
				if C != 0 {
					D = *(*int32)(unsafe.Add(a, uint32(l4)))
					g = 16711935
					E = 8
					F = 24
					G = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					H = base.I32_rotr(D&g, E) | base.I32_rotr(D, F)&g
					I = base.I32_rotr(G&g, E) | base.I32_rotr(G, F)&g
				} else {
					at = *(*int32)(unsafe.Add(a, uint32(l4)))
					au = *(*int32)(unsafe.Add(a, uint32(l4)+4))
					H = at
					I = au
				}
				J = H + (B + as)
				*(*int32)(unsafe.Add(a, uint32(l0)+76)) = J
				*(*int32)(unsafe.Add(a, uint32(l0)+80)) = I + B + J
				K = 0
				if f == K {
					h = K
					i = 0
				} else {
					av = *(*int32)(unsafe.Add(a, uint32(f)+4))
					aw = *(*int32)(unsafe.Add(a, uint32(f)))
					h = av
					i = aw
				}
				o = l3 + n
				if base.B2i32(C == 0) == 0 {
					j = l3
					L = i
					p = h
					for {
						c--
						if c < 0 {
							c = base.StepsOut(m, c)
						}
						N = *(*int32)(unsafe.Add(a, uint32(j+4)))
						k = 16711935
						q = 8
						O = 24
						P = *(*int32)(unsafe.Add(a, uint32(j)))
						r = L + p + (base.I32_rotr(P&k, q) | base.I32_rotr(P, O)&k)
						Q = base.I32_rotr(N&k, q) | base.I32_rotr(N, O)&k + p + r
						R = j + q
						if uint32(R) < uint32(o) {
							j = R
							L = r
							p = Q
							continue
						}
						break
						break
					}
					w = r
					x = Q
				} else {
					if n&63 != 0 {
						l = l3
						S = i
						s = h
						for {
							c--
							if c < 0 {
								c = base.StepsOut(m, c)
							}
							ax = *(*int32)(unsafe.Add(a, uint32(l)))
							t = ax + (S + s)
							ay = *(*int32)(unsafe.Add(a, uint32(l+4)))
							T = t + (ay + s)
							U = l + 8
							if uint32(U) < uint32(o) {
								l = U
								S = t
								s = T
								continue
							}
							break
							break
						}
						w = t
						x = T
					} else {
						b = l3
						V = i
						u = h
						for {
							c--
							if c < 0 {
								c = base.StepsOut(m, c)
							}
							az = *(*int32)(unsafe.Add(a, uint32(b+4)))
							aA = *(*int32)(unsafe.Add(a, uint32(b)))
							W = aA + (V + u)
							X = az + u + W
							aB = *(*int32)(unsafe.Add(a, uint32(b+12)))
							aC = *(*int32)(unsafe.Add(a, uint32(b+8)))
							Y = W + aC + X
							Z = X + aB + Y
							aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
							aE = *(*int32)(unsafe.Add(a, uint32(b+16)))
							aa = Y + aE + Z
							ab = Z + aD + aa
							aF = *(*int32)(unsafe.Add(a, uint32(b+28)))
							aG = *(*int32)(unsafe.Add(a, uint32(b+24)))
							ac = aa + aG + ab
							ad = ab + aF + ac
							aH = *(*int32)(unsafe.Add(a, uint32(b+36)))
							aI = *(*int32)(unsafe.Add(a, uint32(b+32)))
							ae = ac + aI + ad
							af = ad + aH + ae
							aJ = *(*int32)(unsafe.Add(a, uint32(b+44)))
							aK = *(*int32)(unsafe.Add(a, uint32(b+40)))
							ag = ae + aK + af
							ah = af + aJ + ag
							aL = *(*int32)(unsafe.Add(a, uint32(b+52)))
							aM = *(*int32)(unsafe.Add(a, uint32(b+48)))
							ai = ag + aM + ah
							aj = ah + aL + ai
							aN = *(*int32)(unsafe.Add(a, uint32(b+60)))
							aO = *(*int32)(unsafe.Add(a, uint32(b+56)))
							v = ai + aO + aj
							ak = aj + aN + v
							al = b - -64
							if uint32(al) < uint32(o) {
								b = al
								V = v
								u = ak
								continue
							}
							break
							break
						}
						w = v
						x = ak
					}
				}
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				aP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
				am = *(*int32)(unsafe.Add(a, uint32(l4)+16))
				an = 16711935
				if aP != base.I32_rotr(am&an, int32(8))|base.I32_rotr(am, int32(24))&an {
					d = e
				} else {
					aQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
					ao = *(*int32)(unsafe.Add(a, uint32(l4)+20))
					ap = 16711935
					if aQ != base.I32_rotr(ao&ap, int32(8))|base.I32_rotr(ao, int32(24))&ap {
						d = e
					} else {
						*(*int32)(unsafe.Add(a, uint32(l1))) = A
						aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
						ar = 16711935
						*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_rotr(aq&ar, int32(8)) | base.I32_rotr(aq, int32(24))&ar
						d = 1
					}
				}
			}
		}
	}
	m.StepsLeft = c
	return d
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, w, x, y, z, A, e, B, C, D, E, F, c, h, i, j int32
	var l, G, H, I, J, K, L, N, q, O, P, r, Q, f, s, t int32
	var R, u, v, S, T, n, U, o, V, W, d, k, X, Y, Z, aa int32
	var ab, ac, g, ad, ae, af int32
	p = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	c = l0
	h = l1
	i = l2
	j = l3
	l = p
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	q = p
d:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	f = r
	s = base.B2i32(r < Q)
f:
	if s != 0 {
		goto g
	}
	t = 1
h:
	if t != 0 {
		goto i
	}
	o = c
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 20
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = B
	h = C
	i = D
	j = E
	l = F
	goto b
l:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 20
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
	q = N
	goto d
e:
	f = l
	s = l
	goto f
g:
	t = O
	goto h
i:
	R = m.G1
	u = 0
	if base.B2i32(R == u)|base.B2i32(q == u) != 0 {
		goto m
	}
	n = c
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	o = n
	goto j
m:
	v = 0
	m.StepsLeft = b - 1
	S = Fn1858(m, c, h, i, j, v)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto l
	}
	n = S
	goto n
o:
	m.StepsLeft = b
	return n
k:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = f + 1
	W = *(*int32)(unsafe.Add(a, uint32(o)+104))
	d = W + f*20
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(k)
	m.StepsLeft = b
	return f
}
func Fn2167(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, w, x, y, z, k, A, B, c, l, C, D, E, F, G int32
	var H, I, f, J, g, K, L, d, N, O, e, P, n, Q, R, h int32
	var S, T, U, V, W, o, p, q, X, Y, i, Z, r, aa, ab, s int32
	var t, ac, ad, ae, af, ag, ah, u, ai, aj, ak int32
	_, _ = T, V
	j = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	c = l0
	l = j
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	f = j
f:
	J = m.G1
	if J != 0 {
		goto g
	}
	g = base.B2i32(c == 0)
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	d = g
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	e = d
l:
	P = m.G1
	n = 0
	if base.B2i32(P == n)|base.B2i32(f == n) != 0 {
		goto m
	}
	h = e
n:
	S = m.G1
	if S == 0 {
		goto o
	}
	p = h
p:
	q = p
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	i = q
s:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
a:
	ab = m.G1
	if ab == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = A
	l = B
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = t
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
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
	f = I
	goto f
g:
	g = l
	goto h
i:
	if g != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	d = base.B2i32(L == 0)
	goto j
k:
	if d != 0 {
		q = d
		goto q
	}
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	e = O
	goto l
m:
	m.StepsLeft = b - 1
	Q = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = e
		t = 0
		goto b
	}
	h = Q
	goto n
o:
	T = 18699368
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = U - h
	V = 18699404
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	o = W - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = o
	p = o
	goto p
r:
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	i = Y
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = 1
	aa = m.G1
	if aa == r {
		s = i
		t = r
		goto b
	}
	goto a
u:
	m.StepsLeft = b
	return 0
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, A, B, C, D, E, g, F, G, H, I, c, e, h, d, J int32
	var K, L, N, O, P, Q, i, R, v, S, T, U, w, V, W, o int32
	var X, x, j, Y, Z, y, aa, p, ab, f, k, l, ac, ad, ae, z int32
	var af, q, r, s, t, ag, ah, ai, aj, ak, al, n, am, an, ao int32
	u = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	e = l1
	h = l2
	d = l3
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	i = u
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	v = base.B2i32(d == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(i == w) != 0 {
		goto k
	}
	o = d
l:
	X = m.G1
	if X == 0 {
		goto m
	}
	j = e
n:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	p = c
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	f = p
	k = j
	l = o
b:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
	z = f
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	c = F
	e = G
	h = H
	d = I
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = t
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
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
	i = Q
	goto f
g:
	v = u
	goto h
i:
	if v != 0 {
		f = c
		k = e
		l = d
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T != 122 {
		f = c
		k = e
		l = d
		goto b
	}
	goto j
k:
	m.StepsLeft = b - 1
	V = Fn2333(m, c, 1211, d)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		q = c
		r = e
		s = d
		t = 0
		goto a
	}
	o = V
	goto l
m:
	if e == 45 {
		goto u
	}
	x = 52
v:
	j = x
	goto n
u:
	x = 51
	goto v
o:
	m.StepsLeft = b - 1
	Z = Fn2269(m, c, j, h)
	a = m.M
	b = m.StepsLeft
	y = 1
	aa = m.G1
	if aa == y {
		q = c
		r = j
		s = o
		t = y
		goto a
	}
	p = Z
	goto p
q:
	m.StepsLeft = b
	return p
r:
	m.StepsLeft = b - 1
	ad = Fn2231(m, f, k, h, l)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		q = f
		r = k
		s = l
		t = 2
		goto a
	}
	z = ad
	goto s
t:
	m.StepsLeft = b
	return z
}
func Fn2309(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, A, B, C, g, D, E, F, G, h, c, o, p, H int32
	var I, J, K, L, N, O, q, P, Q, R, S, T, U, l, V, r int32
	var d, i, j, s, t, W, u, v, X, Y, w, Z, n, aa, x, ab int32
	var e, ac, ad, ae, af, ag, ah, k, ai, aj, ak int32
	f = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	h = l0
	c = l1
	o = f
	p = f
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	q = f
d:
	P = m.G1
	Q = m.G1
	if Q != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S+c<<4)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+112))
	r = *(*int32)(unsafe.Add(a, uint32(l)+108))
	d = l
	i = r
	j = U + 1
	s = base.B2i32(r < V)
f:
	if s != 0 {
		goto g
	}
	t = 1
h:
	if t != 0 {
		goto i
	}
	n = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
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
	h = D
	c = E
	o = G
	p = F
	goto b
m:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	q = O
	goto d
e:
	d = h
	i = o
	j = p
	s = f
	goto f
g:
	t = P
	goto h
i:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(q == u) != 0 {
		goto n
	}
	w = d
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
	n = w
	goto j
n:
	v = 1
	m.StepsLeft = b - 1
	X = Fn1858(m, d, 101, c, v, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == v {
		goto m
	}
	w = X
	goto o
p:
	m.StepsLeft = b
	return
k:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = i + x
	ab = *(*int32)(unsafe.Add(a, uint32(n)+104))
	e = ab + i*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 101
	goto l
}
func Fn2378(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn2378(m, z, -1)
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
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, af, ag, ah, ai, aj, i, ak, al, am, an, j, c, e, D, ao int32
	var ap, aq, ar, as, at, au, u, av, aw, E, f, F, G, ax, H, v int32
	var ay, az, aA, aB, aC, k, aD, aE, aF, aG, l, d, g, I, aH, aI int32
	var aJ, aK, aL, aM, aN, w, aO, aP, J, h, K, L, aQ, N, aR, aS int32
	var n, aT, O, P, aU, x, Q, aV, aW, aX, aY, aZ, y, z, a0, a1 int32
	var R, a2, S, o, a3, T, U, V, a4, a5, a6, a7, a8, a9, p, ba int32
	var bb, bc, W, bd, q, be, X, Y, bf, A, Z, bg, bh, bi, bj, bk int32
	var B, C, bl, bm, aa, bn, ab, r, bo, ac, ad, ae, bp, bq, br, bs int32
	var bt, bu, s, bv, bw, bx int32
	t = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	j = l0
	c = l1
	e = l2
	D = t
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	u = t
i:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = E
	F = base.B2i32(E == 0)
k:
	if F != 0 {
		goto l
	}
	G = 1
m:
	if G != 0 {
		goto n
	}
	Y = f
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	B = c
	C = Y
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
	ab = C
s:
	r = ab
a:
	bo = m.G1
	if bo == 0 {
		goto t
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
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = ak
	c = al
	e = am
	D = an
	goto g
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ae
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	m.StepsLeft = b
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	u = au
	goto i
j:
	f = D
	F = t
	goto k
l:
	G = av
	goto m
n:
	ax = m.G1
	H = 0
	if base.B2i32(ax == H)|base.B2i32(u == H) != 0 {
		goto u
	}
	q = f
v:
	be = m.G1
	if q != 0 {
		goto w
	}
	X = 1
x:
	if X == 0 {
		r = q
		goto a
	}
	Y = q
	goto o
u:
	v = 0
	ay = m.G1
	if ay == 2 {
		goto y
	}
	l = j
	d = f
	g = e
	I = v
z:
	aH = m.G1
	if aH == 2 {
		goto A
	}
	w = v
B:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = J
	K = base.B2i32(J == 0)
D:
	if K != 0 {
		goto E
	}
	L = 1
F:
	if L != 0 {
		goto G
	}
	P = h
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	y = d
	z = P
J:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(w == 1) != 0 {
		goto K
	}
	S = z
L:
	o = S
b:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		ac = c
		ad = f
		ae = 0
		goto c
	}
	q = W
	goto v
y:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = aD
	d = aE
	g = aF
	I = aG
	goto z
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	W = 0
	goto d
A:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = aN
	goto B
C:
	h = I
	K = v
	goto D
E:
	L = aO
	goto F
G:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(w == N) != 0 {
		goto N
	}
	n = h
O:
	aT = m.G1
	if n != 0 {
		goto P
	}
	O = 1
Q:
	if O == 0 {
		o = n
		goto b
	}
	P = n
	goto H
N:
	m.StepsLeft = b - 1
	aR = Fn2389(m, l, h, g)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		T = d
		U = h
		V = 0
		goto e
	}
	n = aR
	goto O
P:
	O = aT
	goto Q
I:
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aV <= g {
		o = x
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aW&2 != 0 {
		goto R
	}
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(Q+g<<4+8)))
	y = aZ
	z = x
	goto J
R:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		o = x
		goto b
	}
	goto S
K:
	m.StepsLeft = b - 1
	a1 = Fn1882(m, l, y)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		T = y
		U = z
		V = R
		goto e
	}
	S = a1
	goto L
M:
	W = o
	goto d
w:
	X = be
	goto x
p:
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bg <= e {
		r = A
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bh&2 != 0 {
		goto T
	}
U:
	bk = *(*int32)(unsafe.Add(a, uint32(Z+e<<4+8)))
	B = bk
	C = A
	goto q
T:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		r = A
		goto a
	}
	goto U
r:
	m.StepsLeft = b - 1
	bm = Fn1882(m, j, B)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bn = m.G1
	if bn == aa {
		ac = B
		ad = C
		ae = aa
		goto c
	}
	ab = bm
	goto s
t:
	m.StepsLeft = b
	return r
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, x, y, z, A, i, B, C, D, g, p, q, E, F, G int32
	var H, I, J, K, r, L, N, s, d, j, O, k, P, Q, e, R int32
	var S, l, f, b, T, t, n, U, u, V, W, X, Y, Z, aa, ab int32
	var ac, ad, o, ae, af, ag int32
	var v int64
	_ = V
	h = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	p = h
	q = h
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	r = h
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	l = g
	f = p
	b = q
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	n = l
j:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(r == u) != 0 {
		goto k
	}
b:
	X = m.G1
	if X == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = B
	p = D
	q = C
	goto d
m:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
	m.StepsLeft = c
	return 0
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = K
	goto f
g:
	N = m.G0
	s = N - 32
	m.G0 = s
	d = 0
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if j == d {
		e = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	if O != 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if k == 0 {
		e = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if P < j {
		e = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j<<4+k-8)))
	e = Q
a:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+388))
	l = base.B2i32(S == 0)
	f = e
	b = s
	goto h
i:
	if l != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if f == t {
		goto b
	}
	n = b + 4
	goto j
k:
	m.StepsLeft = c - 1
	V = Fn1844(m, n, f)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto m
	}
	goto b
l:
	m.G0 = b + 32
	m.StepsLeft = c
	return f
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, e, Q, R, S, f, r, s, T, U, V, W int32
	var X, Y, Z, k, aa, ab, l, g, h, ac, t, ad, ae, af, u, ag int32
	var d, v, w, ah, x, ai, aj, ak, al, am, y, an, c, ao, ap, aq int32
	var ar, as, at, au, z, av, aw, ax, A, B, n, ay, C, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, D, aI, aJ, aK, E, aL, aM, aN, aO, aP int32
	var F, G, aQ, aR, aS, aT, aU, aV, i, aW, aX, aY int32
	var aZ, o, H, p, I, j, a0, q, J int64
	K = m.G1
	if K == 2 {
		goto d
	}
	f = l0
	r = l1
	s = l2
	o = 0
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	k = 0
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	g = r
	h = s
i:
	ac = m.G1
	t = 0
	if base.B2i32(ac == t)|base.B2i32(k == t) != 0 {
		goto j
	}
k:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto l
	}
	H = 0
	p = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if p < H {
		goto m
	}
	I = p
n:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	d = u
	j = I
	v = base.B2i32(ag&144 == 0)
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
	aN = m.G1
	if aN == 0 {
		goto t
	}
a:
	aP = m.G1
	if aP == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = Q
	r = S
	s = R
	o = aZ
	goto e
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = G
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = J
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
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
	k = Z
	goto g
h:
	ab = m.G0
	l = ab - 16
	m.G0 = l
	g = l
	h = l + 8
	goto i
j:
	m.StepsLeft = b - 1
	Fn1691(m, 8, h)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		F = f
		J = o
		G = 0
		goto b
	}
	goto k
l:
	d = f
	j = o
	v = h
	goto o
m:
	I = H - p&9223372036854775807
	goto n
p:
	w = ae
	goto q
r:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
x:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	goto s
w:
	x = 0
	ai = m.G1
	if ai == 2 {
		goto y
	}
	c = d
	q = j
z:
	ao = m.G1
	if ao == 2 {
		goto A
	}
	z = x
B:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto C
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	A = base.B2i32(ax&144 == 0)
D:
	if A != 0 {
		goto E
	}
	B = 1
F:
	n = 0
	ay = m.G1
	if base.B2i32(ay == n)|base.B2i32(z == n) != 0 {
		goto G
	}
	C = n
H:
	if C != 0 {
		goto I
	}
J:
	aA = m.G1
	if aA == 0 {
		goto K
	}
c:
	E = 1
	aL = m.G1
	if aL == E {
		F = d
		J = j
		G = E
		goto b
	}
	goto x
y:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int64)(unsafe.Add(a, uint32(y)+4))
	c = an
	q = a0
	goto z
L:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = q
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	goto c
A:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto B
C:
	A = x
	goto D
E:
	B = av
	goto F
G:
	C = B
	goto H
I:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto L
	}
	goto J
K:
	aB = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	goto c
t:
	aO = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	goto a
u:
	m.G0 = g + 16
	goto v
}
func Fn2658(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aq, ar, as, at, au, t, av, aw, e, u, ax, ay, az, aA, aB int32
	var aC, aD, v, aE, aF, G, aG, j, H, I, aH, J, k, aI, aJ, aK int32
	var aL, aM, l, aN, aO, aP, aQ, n, d, K, L, aR, aS, aT, aU, aV int32
	var aW, aX, w, aY, aZ, o, b, a0, a1, p, a2, N, a3, O, a4, a5 int32
	var a6, a7, a8, P, x, a9, ba, g, bb, Q, bc, bd, R, be, S, bf int32
	var bg, T, bh, U, V, y, bi, bj, bk, bl, W, X, Y, bm, bn, bo int32
	var bp, bq, br, q, bs, bt, bu, r, bv, z, bw, A, bx, by, Z, h int32
	var bz, bA, aa, bB, i, ab, ac, bC, ad, bD, bE, bF, bG, bH, ae, bI int32
	var f, bJ, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, B, bT int32
	var ai, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aj, b3, b4, b5, ak, b6 int32
	var b7, b8, b9, al, am, an, ca, cb, cc, cd, ce, cf, C, cg, ch, ci int32
	var cj, D, ck, ao, s, cl, E, ap int64
	F = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = l0
	u = F
	D = 0
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	v = F
i:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	j = G
	H = base.B2i32(aG < 0)
k:
	if H != 0 {
		goto l
	}
	I = 1
m:
	if I != 0 {
		goto n
	}
	A = j
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	Z = A
q:
	h = Z
r:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto s
	}
	if h != 0 {
		goto t
	}
	ao = 0
u:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	i = aa
	s = ao
	ab = base.B2i32(bB&144 == 0)
v:
	if ab != 0 {
		goto w
	}
	ac = 1
x:
	if ac != 0 {
		goto y
	}
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
B:
	m.StepsLeft = c
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	cj = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = av
	u = aw
	D = cj
	goto g
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = an
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = am
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ap
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = c
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	v = aD
	goto i
j:
	j = u
	H = u
	goto k
l:
	I = aE
	goto m
n:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(v == J) != 0 {
		goto C
	}
	z = j
D:
	bw = m.G1
	if bw == 0 {
		h = z
		goto r
	}
	A = z
	goto o
C:
	k = 0
	aI = m.G1
	if aI == 2 {
		goto E
	}
	n = e
	d = k
	K = k
	L = k
F:
	aR = m.G1
	if aR == 2 {
		goto G
	}
	w = k
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	o = K
	b = L
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	p = n
L:
	a2 = m.G1
	if p != 0 {
		goto M
	}
	N = 1
N:
	if N != 0 {
		goto O
	}
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
c:
	a8 = m.G1
	if a8 == 0 {
		goto R
	}
	x = p
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	g = o
U:
	bb = m.G1
	if g != 0 {
		goto V
	}
	Q = 1
W:
	if Q != 0 {
		goto X
	}
	T = g
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	V = T
aa:
	y = V
ab:
	bi = m.G1
	if bi == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bv = m.G1
	if bv == 1 {
		al = e
		am = j
		ap = D
		an = 0
		goto b
	}
	z = r
	goto D
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aN
	d = aO
	K = aQ
	L = aP
	goto F
d:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = X
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	r = 0
	goto a
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = aX
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = base.B2i32(0 < d)
	b = aZ
	goto J
K:
	if o != 0 {
		x = n
		goto S
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	p = base.B2i32(a1&144 == 0)
	goto L
M:
	N = a2
	goto N
O:
	a3 = m.G1
	O = 0
	if base.B2i32(a3 == O)|base.B2i32(w == O) != 0 {
		goto ad
	}
ae:
	a5 = m.G1
	if a5 == 0 {
		goto c
	}
	goto P
ad:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		W = p
		X = o
		Y = 0
		goto d
	}
	goto ae
Q:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a7)
	goto c
R:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	r = P
	goto a
T:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(d <= ba)
	goto U
V:
	Q = bb
	goto W
X:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(w == 1) != 0 {
		goto af
	}
	S = g
ag:
	bf = m.G1
	if bf == 0 {
		goto ah
	}
	T = S
	goto Y
af:
	m.StepsLeft = c - 1
	bd = Fn1726(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	be = m.G1
	if be == R {
		W = x
		X = g
		Y = R
		goto d
	}
	S = bd
	goto ag
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = bg
	goto ab
Z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = U
	goto aa
ac:
	bj = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if y == 0 {
		goto ai
	}
	if d != 0 {
		goto aj
	}
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = bl
	goto a
ai:
	r = 0
	goto a
aj:
	base.MemoryFill(m, y, int32(0), d)
	goto ak
p:
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Z = by
	goto q
s:
	i = e
	s = D
	ab = h
	goto v
t:
	ck = *(*int64)(unsafe.Add(a, uint32(h)))
	ao = ck
	goto u
w:
	ac = bz
	goto x
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(v == 1) != 0 {
		goto al
	}
am:
	b7 = m.G1
	if b7 == 0 {
		goto an
	}
	goto z
al:
	ad = 0
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	f = i
	E = s
ap:
	bJ = m.G1
	if bJ == 2 {
		goto aq
	}
	af = ad
ar:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto as
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	ag = base.B2i32(bS&144 == 0)
at:
	if ag != 0 {
		goto au
	}
	ah = 1
av:
	B = 0
	bT = m.G1
	if base.B2i32(bT == B)|base.B2i32(af == B) != 0 {
		goto aw
	}
	ai = B
ax:
	if ai != 0 {
		goto ay
	}
az:
	bV = m.G1
	if bV == 0 {
		goto aA
	}
e:
	ak = 1
	b6 = m.G1
	if b6 == ak {
		al = i
		am = h
		ap = s
		an = ak
		goto b
	}
	goto am
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	cl = *(*int64)(unsafe.Add(a, uint32(ae)+4))
	f = bI
	E = cl
	goto ap
aB:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = E
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	goto e
aq:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	af = bP
	goto ar
as:
	ag = ad
	goto at
au:
	ah = bQ
	goto av
aw:
	ai = ah
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn1730(m, f)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aB
	}
	goto az
aA:
	bW = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	goto e
an:
	m.StepsLeft = c
	return
A:
	b9 = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(i))) = s
	goto B
}
func Fn2690(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aq, ar, as, at, au, s, av, aw, e, t, ax, ay, az, aA, aB int32
	var aC, aD, u, aE, aF, G, aG, j, H, I, aH, J, v, aI, aJ, aK int32
	var aL, aM, k, aN, aO, aP, aQ, l, d, K, L, aR, aS, aT, aU, aV int32
	var aW, aX, w, aY, aZ, n, b, a0, a1, o, a2, N, a3, O, a4, a5 int32
	var a6, a7, a8, P, x, a9, ba, g, bb, Q, bc, bd, R, be, S, bf int32
	var bg, T, bh, U, V, y, bi, bj, bk, bl, W, X, Y, bm, bn, bo int32
	var bp, bq, br, p, bs, bt, bu, q, bv, z, bw, A, bx, by, Z, h int32
	var bz, bA, aa, bB, i, ab, ac, bC, ad, bD, bE, bF, bG, bH, ae, bI int32
	var f, bJ, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, B, bT int32
	var ai, bU, bV, bW, bX, bY, bZ, b0, b1, b2, aj, b3, b4, b5, ak, b6 int32
	var b7, b8, b9, al, am, an, ca, cb, cc, cd, ce, cf, C, cg, ch, ci int32
	var cj, D, ck, ao, r, cl, E, ap int64
	F = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = l0
	t = F
	D = 0
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	u = F
i:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	j = G
	H = base.B2i32(aG < 0)
k:
	if H != 0 {
		goto l
	}
	I = 1
m:
	if I != 0 {
		goto n
	}
	A = j
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	Z = A
q:
	h = Z
r:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto s
	}
	if h != 0 {
		goto t
	}
	ao = 0
u:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	i = aa
	r = ao
	ab = base.B2i32(bB&144 == 0)
v:
	if ab != 0 {
		goto w
	}
	ac = 1
x:
	if ac != 0 {
		goto y
	}
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
B:
	m.StepsLeft = c
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	cj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = av
	t = aw
	D = cj
	goto g
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = an
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = am
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ap
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = c
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aD
	goto i
j:
	j = t
	H = t
	goto k
l:
	I = aE
	goto m
n:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(u == J) != 0 {
		goto C
	}
	z = j
D:
	bw = m.G1
	if bw == 0 {
		h = z
		goto r
	}
	A = z
	goto o
C:
	v = 0
	aI = m.G1
	if aI == 2 {
		goto E
	}
	l = e
	d = 8
	K = v
	L = v
F:
	aR = m.G1
	if aR == 2 {
		goto G
	}
	w = v
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	n = K
	b = L
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	o = l
L:
	a2 = m.G1
	if o != 0 {
		goto M
	}
	N = 1
N:
	if N != 0 {
		goto O
	}
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
c:
	a8 = m.G1
	if a8 == 0 {
		goto R
	}
	x = o
S:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	g = n
U:
	bb = m.G1
	if g != 0 {
		goto V
	}
	Q = 1
W:
	if Q != 0 {
		goto X
	}
	T = g
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	V = T
aa:
	y = V
ab:
	bi = m.G1
	if bi == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bv = m.G1
	if bv == 1 {
		al = e
		am = j
		ap = D
		an = 0
		goto b
	}
	z = q
	goto D
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = aN
	d = aO
	K = aQ
	L = aP
	goto F
d:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	q = 0
	goto a
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = aX
	goto H
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = base.B2i32(0 < d)
	b = aZ
	goto J
K:
	if n != 0 {
		x = l
		goto S
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	o = base.B2i32(a1&144 == 0)
	goto L
M:
	N = a2
	goto N
O:
	a3 = m.G1
	O = 0
	if base.B2i32(a3 == O)|base.B2i32(w == O) != 0 {
		goto ad
	}
ae:
	a5 = m.G1
	if a5 == 0 {
		goto c
	}
	goto P
ad:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		W = o
		X = n
		Y = 0
		goto d
	}
	goto ae
Q:
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a7)
	goto c
R:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	q = P
	goto a
T:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(d <= ba)
	goto U
V:
	Q = bb
	goto W
X:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(w == 1) != 0 {
		goto af
	}
	S = g
ag:
	bf = m.G1
	if bf == 0 {
		goto ah
	}
	T = S
	goto Y
af:
	m.StepsLeft = c - 1
	bd = Fn1726(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	be = m.G1
	if be == R {
		W = x
		X = g
		Y = R
		goto d
	}
	S = bd
	goto ag
ah:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = bg
	goto ab
Z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	V = U
	goto aa
ac:
	bj = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if y == 0 {
		goto ai
	}
	if d != 0 {
		goto aj
	}
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = bl
	goto a
ai:
	q = 0
	goto a
aj:
	base.MemoryFill(m, y, int32(0), d)
	goto ak
p:
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Z = by
	goto q
s:
	i = e
	r = D
	ab = h
	goto v
t:
	ck = *(*int64)(unsafe.Add(a, uint32(h)))
	ao = ck
	goto u
w:
	ac = bz
	goto x
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(u == 1) != 0 {
		goto al
	}
am:
	b7 = m.G1
	if b7 == 0 {
		goto an
	}
	goto z
al:
	ad = 0
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	f = i
	E = r
ap:
	bJ = m.G1
	if bJ == 2 {
		goto aq
	}
	af = ad
ar:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto as
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	ag = base.B2i32(bS&144 == 0)
at:
	if ag != 0 {
		goto au
	}
	ah = 1
av:
	B = 0
	bT = m.G1
	if base.B2i32(bT == B)|base.B2i32(af == B) != 0 {
		goto aw
	}
	ai = B
ax:
	if ai != 0 {
		goto ay
	}
az:
	bV = m.G1
	if bV == 0 {
		goto aA
	}
e:
	ak = 1
	b6 = m.G1
	if b6 == ak {
		al = i
		am = h
		ap = r
		an = ak
		goto b
	}
	goto am
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	cl = *(*int64)(unsafe.Add(a, uint32(ae)+4))
	f = bI
	E = cl
	goto ap
aB:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = f
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = E
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	goto e
aq:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	af = bP
	goto ar
as:
	ag = ad
	goto at
au:
	ah = bQ
	goto av
aw:
	ai = ah
	goto ax
ay:
	m.StepsLeft = c - 1
	Fn1730(m, f)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aB
	}
	goto az
aA:
	bW = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	goto e
an:
	m.StepsLeft = c
	return
A:
	b9 = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(i))) = r
	goto B
}
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, B, C, D, E, F, c, G, H, I, J, K, g, e, h, i int32
	var s, L, N, O, P, Q, R, S, l, T, U, j, V, W, k, X int32
	var t, u, Y, Z, f, aa, ab, n, ac, ad, v, ae, w, o, af, x int32
	var y, z, ag, ah, ai, aj, ak, al, d, am, an, ao int32
	var ap, p, aq, q, A int64
	r = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	g = l0
	e = l1
	h = l2
	i = l3
	s = r
	p = 0
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	l = r
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	j = s
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	k = j
j:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(l == t) != 0 {
		goto k
	}
	f = k
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	n = e
	q = p
n:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	w = f
p:
	o = w
a:
	af = m.G1
	if af == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int64)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = G
	e = K
	h = H
	i = I
	s = J
	p = ap
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = A
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 28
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
	l = S
	goto f
g:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	j = U
	goto h
i:
	if j != 0 {
		o = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = W
	goto j
k:
	u = 0
	m.StepsLeft = b - 1
	Y = Fn2844(m, k, u, h, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		x = e
		y = k
		A = p
		z = u
		goto b
	}
	f = Y
	goto l
m:
	if f != 0 {
		o = f
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = ab
	q = aq
	goto n
o:
	m.StepsLeft = b - 1
	ad = Fn2845(m, n, h, q)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		x = n
		y = f
		A = q
		z = v
		goto b
	}
	w = ad
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto r
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, z, A, B, C, c, D, E, F, G, H, g, e, h, q int32
	var r, I, J, K, L, N, O, P, k, Q, s, R, l, n, S, t int32
	var T, U, f, V, u, W, X, v, Y, i, Z, o, aa, w, x, ab int32
	var ac, ad, ae, af, ag, d, ah, ai, aj int32
	var ak, p int64
	j = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	g = l0
	e = l1
	h = l2
	p = l3
	q = j
	r = j
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	k = j
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	l = q
	n = r
h:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(k == t) != 0 {
		goto i
	}
	f = h
j:
	V = m.G1
	if f != 0 {
		goto k
	}
	u = 1
l:
	if u == 0 {
		o = f
		goto a
	}
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	i = f
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	o = i
a:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = D
	e = H
	h = E
	p = ak
	q = F
	r = G
	goto d
b:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 28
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
	k = P
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	l = R
	n = s
	goto h
i:
	m.StepsLeft = b - 1
	T = m.T0[l].(func(*base.Module, int32, int32, int32, int64) int32)(m, g, n, h, p)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		w = h
		x = 0
		goto b
	}
	f = T
	goto j
k:
	u = V
	goto l
m:
	m.StepsLeft = b - 1
	X = Fn2898(m, g, e)
	a = m.M
	b = m.StepsLeft
	v = 1
	Y = m.G1
	if Y == v {
		w = f
		x = v
		goto b
	}
	i = X
	goto n
o:
	if i != 0 {
		o = i
		goto a
	}
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b
	return o
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var p, am, an, ao, ap, aq, q, ar, as, at, g, b, C, au, av, aw int32
	var ax, ay, az, aA, D, aB, aC, E, F, G, h, H, aD, aE, aF, I int32
	var aG, aH, k, aI, c, aJ, aK, aL, J, K, L, r, N, aM, O, s int32
	var aN, aO, aP, l, P, t, Q, R, S, aQ, aR, u, v, w, T, U int32
	var aS, i, V, aT, aU, aV, W, d, e, x, X, Y, Z, y, aa, j int32
	var ab, n, ac, z, ad, ae, A, o, af, ag, ah, ai, aj, aW, ak, aX int32
	var al, aY, aZ, a0, a1, a2, a3, a4, a5, B, a6, a7, a8 int32
	var a9, ba, bb int64
	p = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	g = l0
	b = l1
	C = p
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	D = p
i:
	aB = m.G1
	if aB != 0 {
		goto j
	}
	aC = m.G0
	E = aC - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	G = F
	h = E
	H = base.B2i32(F <= 0)
k:
	aD = m.G1
	if H|aD == 0 {
		goto l
	}
	aX = m.G1
	al = 0
	if base.B2i32(aX == al)|base.B2i32(D == al) != 0 {
		goto m
	}
c:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
o:
	m.StepsLeft = f
	return
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = ar
	b = as
	C = at
	goto g
p:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	m.StepsLeft = f
	return
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	D = aA
	goto i
j:
	G = l2
	h = C
	H = p
	goto k
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = G - 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = int64(*(*int32)(unsafe.Add(a, uint32(aG+I<<2))))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	aH = m.G0
	k = aH - 16
	m.G0 = k
	aI = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if aI == 0 {
		goto q
	}
r:
	m.G0 = k + 16
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	if aU != 1 {
		goto s
	}
	W = V
t:
	d = W + aF
	e = h + 8
	x = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= x {
		goto u
	}
	X = 255
	Y = x & X
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	y = Z & X
	if 0 <= Z {
		goto v
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	j = (aa&127 | Y<<14) & 2080895
	if 0 <= aa {
		goto w
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	n = (y<<14 | ab&127) & 2080895
	if 0 <= ab {
		goto x
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = ac | j<<14
	ad = base.I32_extend8_s(ac)
	if 0 <= ad {
		goto y
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	A = ae&255 | n<<14
	o = n | j<<7
	if 0 <= ae {
		goto z
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ag = af&255 | z<<14
	if 0 <= af {
		goto A
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	ai = ah&255 | A<<14
	aj = ag & 2080895
	if 0 <= ah {
		goto B
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ak = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ai<<8&532709120|(aW|aj<<(uint(ak)%32))) | base.I64_extend_i32_u(int32(uint32(ad)>>3)&ak|o<<4)<<32
a:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bb = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ba - bb
	goto c
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	if aK == 1 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP + c
	P = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	t = P & 255
	if 0 <= P {
		goto D
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	R = Q & 255
	if 0 <= Q {
		goto E
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if 0 <= S {
		goto F
	}
	m.StepsLeft = f - 1
	aQ = Fn2902(m, l, k+8)
	a = m.M
	f = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = aQ
	v = aR & 2147483647
d:
	w = v
	T = u + c
G:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(w) >> (uint(U) % 32))
	aS = w & U
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aS)
	i = T
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(i)
	goto r
C:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if J < L {
		goto H
	}
	r = L
I:
	if r <= c {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N+c))))
	if aM != 0 {
		goto K
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(O)
	s = c + O
	if r <= s {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s+N))))
	if aN != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	i = c + 2
	goto b
H:
	r = J
	goto I
J:
	i = c
	goto b
K:
	i = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	i = s
	goto b
D:
	w = t
	T = c + 1
	goto G
E:
	u = 2
	v = t<<7&16256 | R
	goto d
F:
	u = 3
	v = R<<7&16256 | t<<14&2080768 | S
	goto d
s:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	W = V + aV
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(x) & 255
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Y<<7&16256 | y)
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(j | y<<7&16256)
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n | j<<7)
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(z|n<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ag&-266354561|A<<7&266354560) | base.I64_extend_i32_u(int32(uint32(o)>>11))<<32
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ai&-266354561|aj<<7) | base.I64_extend_i32_u(int32(uint32(o)>>4))<<32
	goto a
m:
	m.StepsLeft = f - 1
	Fn2905(m, g, b)
	a = m.M
	f = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto p
	}
	goto c
n:
	m.G0 = h + 16
	goto o
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, e, h, W, X, B, C, Y, Z, aa, l, f, D, s, E, ab int32
	var c, ac, n, o, t, p, ad, u, F, ae, af, G, H, i, v, q int32
	var I, ag, J, K, ah, ai, aj, L, r, N, O, w, x, P, ak, y int32
	var Q, z, g, al, am, an, ao, ap, aq, ar, as, R, at, S, au, av int32
	var T, j, aw, U int32
	var d, A, V int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	e = l1
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 1 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	l = h + (k ^ -1)
	f = aa + l<<1
	if f <= 127 {
		goto f
	}
	if 16384 <= uint32(f) {
		goto g
	}
	if l != 0 {
		goto h
	}
i:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = e + at
	au = f & 127
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(au)
	av = int32(uint32(f)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(av)
	T = 2
j:
	j = h + T - 1
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return j - aw
b:
	m.StepsLeft = b
	return 0
c:
	e = l2
	goto d
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if X == 0 {
		j = h
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(B)
	C = h + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if Y != B {
		Z = 0
		*(*uint8)(unsafe.Add(a, uint32(C+e))) = uint8(Z)
		j = h + 2
		goto a
	}
	j = C
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(f)
	j = h
	goto a
g:
	if uint32(f) < 268435456 {
		goto m
	}
	D = 5
n:
	if uint32(f) < 2097152 {
		goto o
	}
	s = D
p:
	if l != 0 {
		goto q
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e + ab
	d = base.I64_extend_i32_u(f)
	if uint64(d) <= 72057594037927935 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	z = base.I32_wrap_i64(d)
	g = 128
	al = int32(uint32(z)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(al)
	am = int32(uint32(z)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(am)
	an = int32(uint32(z)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(an)
	ao = base.I32_wrap_i64(int64(uint64(d)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ao)
	ap = base.I32_wrap_i64(int64(uint64(d)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ap)
	aq = base.I32_wrap_i64(int64(uint64(d)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aq)
	ar = base.I32_wrap_i64(int64(uint64(d)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ar)
	as = base.I32_wrap_i64(int64(uint64(d)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(as)
t:
	T = s
	goto j
m:
	D = 4
	goto n
o:
	s = 3
	goto p
q:
	E = k + e
	base.MemoryCopy(m, E+s, E+1, l)
	goto r
s:
	ac = m.G0
	n = ac - 16
	A = d
	o = 1
	t = n + 3
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = base.I32_wrap_i64(A) | 128
	*(*uint8)(unsafe.Add(a, uint32(p+(n+6)))) = uint8(ad)
	u = 1
	F = p + u
	V = int64(uint64(A) >> 7)
	if V != 0 {
		A = V
		o = o + u
		t = t + u
		p = F
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	af = ae & 127
	*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(af)
	G = o & 3
	H = 0
	if 4 <= uint32(o) {
		goto v
	}
	N = p
	O = H
w:
	w = c + O
	x = n + 6 + N
	P = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ak)
	y = 1
	Q = P - y
	if Q != 0 {
		w = w + y
		x = x - y
		P = Q
		goto x
	}
y:
	goto t
v:
	i = t
	v = H
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = c + v
	I = 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i+I))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ag)
	J = 1
	K = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+K))))
	*(*uint8)(unsafe.Add(a, uint32(q+J))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i+J))))
	*(*uint8)(unsafe.Add(a, uint32(q+K))) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(q+I))) = uint8(aj)
	L = 4
	r = v + L
	if o&-4 != r {
		i = i - L
		v = r
		goto z
	}
	if G == 0 {
		goto y
	}
	N = r ^ -1 + F
	O = r
	goto w
h:
	R = k + e
	base.MemoryCopy(m, R+2, R+1, l)
	goto i
k:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+24)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	goto l
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, x, y, z, A, B, c, C, D, E, F, G, H, d, f, j int32
	var k, l, p, I, J, K, L, N, O, P, q, Q, R, g, S, r int32
	var T, s, U, V, h, W, t, u, X, v, Y, Z, n, aa, ab, ac int32
	var w, i, ad, ae, af, ag, ah, ai, aj, e, ak, al, am int32
	o = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	d = l0
	f = l1
	j = l2
	k = l3
	l = l4
	p = o
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = o
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	g = p
g:
	S = m.G1
	if g != 0 {
		goto h
	}
	r = 1
i:
	if r != 0 {
		goto j
	}
	u = g
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	w = u
m:
	i = w
a:
	ad = m.G1
	if ad == 0 {
		goto n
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
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = C
	f = D
	j = E
	k = F
	l = G
	p = H
	goto c
o:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 24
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	g = base.B2i32(R&8 == 0)
	goto g
h:
	r = S
	goto i
j:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(q == s) != 0 {
		goto p
	}
	h = g
q:
	W = m.G1
	if h != 0 {
		goto r
	}
	t = 1
s:
	if t == 0 {
		i = h
		goto a
	}
	u = h
	goto k
p:
	m.StepsLeft = b - 1
	U = Fn2970(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto o
	}
	h = U
	goto q
r:
	t = W
	goto s
l:
	v = 25
	if f < 0 {
		i = v
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if Y <= f {
		i = v
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+116))
	n = Z + f*12
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	w = 0
	goto m
n:
	m.StepsLeft = b
	return i
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, z, A, c, B, C, D, E, F, G, H, f, g int32
	var e, h, i, q, r, I, J, K, L, N, O, P, s, Q, R, l int32
	var j, n, S, t, T, U, o, V, p, u, W, v, X, Y, Z, aa int32
	var ab, ac, d, ad, ae, af int32
	k = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	f = l0
	g = l1
	e = l2
	h = l3
	i = l4
	q = k
	r = k
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	s = k
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	j = q
	n = r
f:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(s == t) != 0 {
		goto g
	}
	o = g
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 28
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = B
	g = C
	e = D
	h = E
	i = F
	q = H
	r = G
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
	m.StepsLeft = b
	return 0
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = P
	goto d
e:
	R = m.G0
	l = R - 16
	m.G0 = l
	j = l
	n = l + 12
	goto f
g:
	m.StepsLeft = b - 1
	T = Fn2981(m, f, g, e, n)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	o = T
	goto h
i:
	if o == 0 {
		goto k
	}
l:
	m.G0 = j + 16
	m.StepsLeft = b
	return o
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if u != 0 {
		goto m
	}
	v = p
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	m.StepsLeft = b - 1
	Fn2982(m, f, e, h, i)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	v = u + W
	goto n
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, o, p, q, f, g, r, s, b, t, h, u, i, v, w, j int32
	var k, x, y, c, z, l, A, B, C, n, d int32
	if l3 < 3 {
		goto b
	}
	if l5 < 8 {
		goto b
	}
	if l1 != 1000 {
		goto e
	}
	e = 0
f:
	if e != 0 {
		goto c
	}
	o = 36
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(o)
	p = 12580
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>2))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(s)
	b = 63
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f&b)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(t)
	h = q << 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g<<16|h)>>12)&b)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(u)
	i = 6
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h|f)>>(uint(i)%32))&b)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(v)
	if uint32(l3) < uint32(i) {
		d = l4
		goto a
	}
	if uint32(l5) < 12 {
		d = l4
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>2))+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(y)
	c = 63
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j&c)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(z)
	l = w << 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k<<16|l)>>12)&c)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l|j)>>6)&c)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(B)
	return l4
a:
	return d
d:
	if l5 < 8 {
		goto g
	}
	n = 28
h:
	*(*int32)(unsafe.Add(a, _consts[33])) = n
	d = 0
	goto a
c:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(C)
	goto d
b:
	if l5 <= 0 {
		goto d
	}
	goto c
e:
	e = l1
	goto f
g:
	n = 68
	goto h
}
func Fn3068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, e, z, A, B, C, d, f, n, j, D int32
	var E, F, G, H, I, J, k, K, L, g, N, o, O, P, c, Q int32
	var l, R, S, p, T, U, q, V, r, s, t, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae int32
	i = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	d = l0
	f = l1
	n = i
	j = i
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	k = i
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	g = n
h:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(k == o) != 0 {
		goto i
	}
	c = g
j:
	Q = m.G1
	if Q != 0 {
		goto k
	}
	l = base.B2i32(d <= 0)
l:
	R = m.G1
	if R == 0 {
		goto m
	}
n:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
p:
	U = m.G1
	if U == 0 {
		goto q
	}
a:
	V = m.G1
	if V == 0 {
		goto r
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
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = z
	f = C
	n = A
	j = B
	goto d
b:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	k = J
	goto f
g:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	g = L
	goto h
i:
	m.StepsLeft = b - 1
	O = Fn3063(m, g, d)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = g
		s = j
		t = 0
		goto b
	}
	c = O
	goto j
k:
	l = j
	goto l
m:
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, f, c)
	a = m.M
	b = m.StepsLeft
	p = 1
	T = m.G1
	if T == p {
		r = c
		s = l
		t = p
		goto b
	}
	goto p
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q&-4161537 | d<<15
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b
	return c
}
func Fn3206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, x, y, z, A, B, k, C, D, E, e, c, s, F, G, H int32
	var I, J, K, L, f, N, g, O, P, t, Q, R, u, d, S, h int32
	var T, U, i, V, v, W, X, j, Y, Z, aa, w, ab, l, n, o int32
	var p, ac, ad, ae, af, ag, ah, q, ai, aj, ak int32
	r = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	e = l0
	c = l1
	s = r
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	f = r
e:
	N = m.G1
	if N != 0 {
		goto f
	}
	g = base.B2i32(c&1 == 0)
g:
	O = m.G1
	if g|O != 0 {
		goto h
	}
	d = c >> 1
i:
	S = m.G1
	if S != 0 {
		goto j
	}
	h = base.B2i32(0 <= d)
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	i = e
m:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	X = m.G1
	if X == 0 {
		goto p
	}
	j = i
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	w = j
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = C
	c = E
	s = D
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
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
	f = L
	goto e
f:
	g = s
	goto g
h:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(f == t) != 0 {
		goto u
	}
	u = c
v:
	d = u
	goto i
u:
	m.StepsLeft = b - 1
	Q = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		l = e
		n = c
		o = g
		p = 0
		goto a
	}
	u = Q
	goto v
j:
	h = g
	goto k
l:
	if h != 0 {
		j = e
		goto q
	}
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	i = U
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16864607, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	W = m.G1
	if W == v {
		l = i
		n = d
		o = h
		p = v
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Z = Fn3088(m, j, 0, d)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		l = j
		n = d
		o = h
		p = 2
		goto a
	}
	w = Z
	goto s
t:
	m.StepsLeft = b
	return w
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, j, D, E, f, c, F, G, H, I, J, K int32
	var L, i, N, k, O, l, P, Q, n, o, g, d, p, R, S, q int32
	var T, U, r, e, V, h, W, X, s, Y, t, Z, u, v, w, aa int32
	var ab, ac, ad, ae, af, x, ag, ah, ai int32
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	c = l1
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	i = 0
e:
	N = m.G1
	if N != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k&8192 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(f+12)))
	l = O
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if P&32 != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+20)))
	n = Q
j:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	g = l
	d = o
	p = base.B2i32(o&1 == 0)
k:
	R = m.G1
	if p|R == 0 {
		goto l
	}
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(i == q) != 0 {
		goto m
	}
	r = d
n:
	e = r
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	h = g
q:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	t = h
s:
	Z = m.G1
	if Z == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = D
	c = E
	goto c
a:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = w
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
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
	i = L
	goto e
f:
	g = f
	d = c
	p = l2
	goto k
g:
	l = int32(uint32(k)>>15) & 127
	goto h
i:
	n = c + 12
	goto j
l:
	e = d >> 1
	goto o
m:
	m.StepsLeft = b - 1
	T = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = g
		v = d
		w = 0
		goto a
	}
	r = T
	goto n
p:
	if e != 0 {
		h = g + e - 1
		goto q
	}
	m.StepsLeft = b
	return 3
r:
	m.StepsLeft = b - 1
	X = Fn3251(m, e, h)
	a = m.M
	b = m.StepsLeft
	s = 1
	Y = m.G1
	if Y == s {
		u = h
		v = e
		w = s
		goto a
	}
	t = X
	goto s
t:
	m.StepsLeft = b
	return t
}
func Fn3271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, w, x, y, z, h, A, B, C, c, l, n, D, E, F int32
	var G, H, I, J, o, K, p, q, L, e, f, N, r, i, O, P int32
	var d, Q, j, s, R, t, u, S, T, U, V, W, X, k, Y, Z int32
	var aa int32
	g = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	c = l0
	l = g
	n = g
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = g
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	e = l
	f = n
f:
	N = m.G1
	r = 0
	if base.B2i32(N == r)|base.B2i32(o == r) != 0 {
		goto g
	}
	d = e
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = A
	l = B
	n = C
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
	k = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 12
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
	if !(0 <= c+1073741824) {
		q = c >> 31
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		e = L
		f = q ^ c - q
		goto f
	}
	p = 1
	m.StepsLeft = b
	return c<<(uint(p)%32) | p
g:
	i = 1
	m.StepsLeft = b - 1
	O = Fn3252(m, e, i, i)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == i {
		goto j
	}
	d = O
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j&16384 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	t = j
	u = 1
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = u
	if c < 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return d
k:
	s = j&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = s
	u = f
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = t & -8193
	goto n
}
func Fn3280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, P, Q, R, S, T, c, U, V, W, X, Y, i, j, d, x int32
	var y, Z, aa, ab, ac, ad, ae, af, l, ag, ah, n, z, o, p, ai int32
	var A, B, aj, ak, e, al, q, am, an, C, ao, ap, aq, ar, as, r int32
	var at, au, av, k, D, s, aw, ax, ay, az, aA, aB, aC, t, aD, aE int32
	var E, f, aF, F, aG, aH, u, aI, aJ, v, aK, G, aL, aM, H, I int32
	var aN, aO, aP, aQ, aR, aS, w, aT, aU, aV, J, aW, aX, aY, K, L int32
	var N, O, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7 int32
	h = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	i = l0
	j = l1
	d = h
	x = h
	y = h
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	l = h
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	o = x
	p = y
i:
	ai = m.G1
	A = 0
	if base.B2i32(ai == A)|base.B2i32(l == A) != 0 {
		goto j
	}
	e = j
k:
	al = m.G1
	if al != 0 {
		goto l
	}
	q = base.B2i32(d == 0)
m:
	am = m.G1
	if am == 0 {
		goto n
	}
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
a:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = U
	j = Y
	d = V
	x = W
	y = X
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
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
	l = af
	goto g
h:
	ah = m.G0
	n = ah - 16
	m.G0 = n
	if d != 0 {
		goto t
	}
	z = n + 12
u:
	o = n
	p = z
	goto i
t:
	z = 0
	goto u
j:
	B = 0
	m.StepsLeft = b - 1
	aj = Fn3281(m, i, -1, p, B, j, 7)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		L = j
		N = d
		O = B
		goto b
	}
	e = aj
	goto k
l:
	q = d
	goto m
n:
	if q != 0 {
		goto a
	}
	if e != 2 {
		goto a
	}
	goto o
p:
	C = 0
	ao = m.G1
	if ao == 2 {
		goto v
	}
	k = i
	D = C
	s = 16974436
w:
	aw = m.G1
	if aw == 2 {
		goto x
	}
	t = C
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	f = D
A:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(t == F) != 0 {
		goto B
	}
	u = k
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	v = u
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
I:
	J = 1
	aW = m.G1
	if aW == J {
		L = e
		N = q
		O = J
		goto b
	}
	goto q
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	k = at
	D = av
	s = au
	goto w
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	goto I
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto y
z:
	aE = m.G0
	E = aE - 16
	m.G0 = E
	f = E
	goto A
B:
	m.StepsLeft = b - 1
	aG = Fn7547(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = k
		I = 0
		goto c
	}
	u = aG
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	v = aJ
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16994500, f)
	a = m.M
	b = m.StepsLeft
	G = 1
	aL = m.G1
	if aL == G {
		H = v
		I = G
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = o + 16
	if e == 2 {
		goto J
	}
	K = e
K:
	m.StepsLeft = b
	return K
J:
	K = 1
	goto K
}
func Fn3348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ad, ae, af, ag, ah, w, ai, aj, d, c, ak, al, am, an, ao int32
	var ap, aq, f, ar, as, x, at, au, y, z, av, aw, ax, ay, az, A int32
	var aA, aB, h, B, aC, aD, aE, aF, aG, aH, aI, C, aJ, aK, i, j int32
	var aL, D, aM, aN, E, aO, aP, aQ, aR, aS, aT, aU, F, aV, aW, aX int32
	var G, aY, t, aZ, e, a0, a1, a2, a3, a4, a5, a6, a7, k, a8, a9 int32
	var ba, bb, bc, bd, be, bf, H, I, bg, bh, J, bi, bj, bk, bl, bm int32
	var bn, K, bo, bp, bq, br, bs, L, N, bt, g, bu, bv, bw, bx, by int32
	var bz, bA, bB, l, bC, bD, bE, bF, bG, bH, bI, bJ, O, P, bK, bL int32
	var Q, bM, bN, bO, bP, bQ, bR, R, bS, bT, bU, bV, bW, S, bX, u int32
	var bY, T, bZ, b0, b1, b2, b3, U, b4, b5, n, V, b6, b7, b8, b9 int32
	var ca, cb, cc, W, cd, ce, o, p, cf, X, cg, ch, Y, ci, cj, ck int32
	var cl, cm, cn, co, Z, cp, cq, cr, aa, cs, ab, ct, q, r, s, cu int32
	var cv, cw, cx, cy, cz, ac, cA, cB, cC int32
	v = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	d = l0
	c = l1
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	f = v
j:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto k
	}
	x = c & 1
l:
	if ar|x == 0 {
		goto m
	}
n:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(f == y) != 0 {
		goto o
	}
	t = d
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	e = t
b:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	g = e
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	u = c
u:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
	ab = g
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = ai
	c = aj
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = s
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	m.StepsLeft = b
	return 0
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	f = aq
	goto j
k:
	x = v
	goto l
m:
	if c == 0 {
		e = d
		goto b
	}
	if c&2 != 0 {
		e = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 10 {
		e = d
		goto b
	}
	goto n
o:
	z = 0
	av = m.G1
	if av == 2 {
		goto y
	}
	h = d
	B = z
z:
	aC = m.G1
	if aC == 2 {
		goto A
	}
	C = z
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	j = B
D:
	aL = m.G1
	D = 0
	if base.B2i32(aL == D)|base.B2i32(C == D) != 0 {
		goto E
	}
	E = h
F:
	aO = m.G1
	if aO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		q = d
		r = c
		s = 0
		goto a
	}
	t = G
	goto p
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = aA
	B = aB
	goto z
H:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	G = 0
	goto c
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	C = aI
	goto B
C:
	aK = m.G0
	i = aK - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	j = i
	goto D
E:
	m.StepsLeft = b - 1
	aM = Fn3065(m, 2, j)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto H
	}
	E = aM
	goto F
G:
	m.G0 = j + 16
	G = E
	goto c
q:
	m.StepsLeft = b
	return t
r:
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	k = e
J:
	a8 = m.G1
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	H = 0
L:
	if base.B2i32(a8 == 0)|base.B2i32(H == 0) != 0 {
		goto M
	}
	J = k
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	bt = m.G1
	if bt == N {
		q = e
		r = c
		s = N
		goto a
	}
	g = L
	goto s
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto J
P:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + K
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = k
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + K
	L = 0
	goto d
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	H = bf
	goto L
M:
	I = 1
	m.StepsLeft = b - 1
	bg = Fn6111(m, k, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == I {
		goto P
	}
	J = bg
	goto N
O:
	L = J
	goto d
t:
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	l = c
R:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto S
	}
	O = 0
T:
	if base.B2i32(bC == 0)|base.B2i32(O == 0) != 0 {
		goto U
	}
	Q = l
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bX = m.G1
	if bX == 1 {
		q = g
		r = c
		s = 2
		goto a
	}
	u = S
	goto u
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	l = bB
	goto R
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + R
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = l
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + R
	S = 0
	goto e
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	O = bJ
	goto T
U:
	P = 1
	m.StepsLeft = b - 1
	bK = Fn6111(m, l, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == P {
		goto X
	}
	Q = bK
	goto V
W:
	S = Q
	goto e
v:
	T = 0
	bZ = m.G1
	if bZ == 2 {
		goto Y
	}
	n = g
	V = T
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	W = T
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	p = V
ad:
	cf = m.G1
	X = 0
	if base.B2i32(cf == X)|base.B2i32(W == X) != 0 {
		goto ae
	}
	Y = n
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		q = g
		r = u
		s = 3
		goto a
	}
	ab = aa
	goto w
Y:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = b4
	V = b5
	goto Z
ah:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = p
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	aa = 0
	goto f
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	W = cc
	goto ab
ac:
	ce = m.G0
	o = ce - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	p = o
	goto ad
ae:
	m.StepsLeft = b - 1
	cg = Fn3065(m, 2, p)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ah
	}
	Y = cg
	goto af
ag:
	m.G0 = p + 16
	aa = Y
	goto f
x:
	m.StepsLeft = b
	return ab
}
func Fn3419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, x, y, z, A, B, i, C, D, E, d, t, j, F, G, H int32
	var I, J, K, L, g, N, O, f, P, u, Q, v, R, S, k, T int32
	var e, U, h, V, W, w, X, c, Y, l, Z, aa, ab, ac, n, o int32
	var p, q, ad, ae, af, ag, ah, ai, r, aj, ak, al int32
	s = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	d = l0
	t = l1
	j = s
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	g = s
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	f = t
h:
	P = m.G1
	if f != 0 {
		goto i
	}
	u = 1
j:
	if u != 0 {
		goto k
	}
	e = d
l:
	U = m.G1
	if U != 0 {
		goto m
	}
	h = e + 4
n:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	c = f
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	l = h
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
t:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
a:
	ac = m.G1
	if ac == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = C
	t = E
	j = D
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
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
	g = L
	goto f
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	f = base.B2i32(O&31 != 2)
	goto h
i:
	u = P
	goto j
k:
	Q = m.G1
	v = 0
	if base.B2i32(Q == v)|base.B2i32(g == v) != 0 {
		goto w
	}
	k = d
x:
	T = m.G1
	if T == 0 {
		goto y
	}
	e = k
	goto l
w:
	m.StepsLeft = b - 1
	R = Fn3418(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		n = d
		o = f
		p = j
		q = 0
		goto b
	}
	k = R
	goto x
y:
	m.StepsLeft = b
	return k
m:
	h = j
	goto n
o:
	m.StepsLeft = b - 1
	W = Fn3420(m, e)
	a = m.M
	b = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		n = e
		o = f
		p = h
		q = w
		goto b
	}
	c = W
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	l = base.B2i32(c == 0)
	goto r
s:
	if l != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, e, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		n = e
		o = c
		p = l
		q = 2
		goto b
	}
	goto a
v:
	m.StepsLeft = b
	return c
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, e, H, I, J, K, c, k, r, s, L int32
	var N, O, P, Q, R, S, l, T, U, n, V, W, d, f, g, X int32
	var t, Y, u, Z, aa, o, ab, p, ac, v, h, q, ad, ae, w, af int32
	var x, ag, y, z, A, B, ah, ai, aj, ak, al, am, i, an, ao, ap int32
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	c = l0
	k = l1
	r = j
	s = j
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	l = j
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	d = k
	f = r
	g = s
g:
	X = m.G1
	if d != 0 {
		goto h
	}
	t = 1
i:
	if t != 0 {
		goto j
	}
	p = d
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	h = c
	q = f
m:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	x = h
o:
	ag = m.G1
	if ag == 0 {
		goto p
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
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = H
	k = K
	r = I
	s = J
	goto c
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	l = S
	goto e
f:
	U = m.G0
	n = U - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	V = *(*int32)(unsafe.Add(a, _consts[36]))
	W = *(*int32)(unsafe.Add(a, _consts[37]))
	d = W
	f = V
	g = n
	goto g
h:
	t = X
	goto i
j:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(l == u) != 0 {
		goto q
	}
	o = d
r:
	ab = m.G1
	if ab == 0 {
		goto s
	}
t:
	p = o
	goto k
q:
	m.StepsLeft = b - 1
	Z = Fn7939(m, 16897373, 9)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		y = c
		z = d
		A = f
		B = 0
		goto a
	}
	o = Z
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[37])) = o
	goto t
l:
	if c != 0 {
		goto u
	}
	v = f
v:
	h = v
	q = g + 12
	goto m
u:
	v = c
	goto v
n:
	m.StepsLeft = b - 1
	ae = Fn8686(m, h, p, q)
	a = m.M
	b = m.StepsLeft
	w = 1
	af = m.G1
	if af == w {
		y = h
		z = p
		A = q
		B = w
		goto a
	}
	x = ae
	goto o
p:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, g, t, u, c, d, v, w, x, y, z, A int32
	var B, C, h, D, E, F, G, H, i, I, J, e, f, K, L, N int32
	var O, P, Q, R, S, j, k, T, U, V, W, X, Y, Z, l, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, n, al, am, an int32
	o = m.G1
	if o == 2 {
		goto b
	}
	c = l0
	d = l2
c:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto d
	}
	h = 0
e:
	if base.B2i32(v == 0)|base.B2i32(h == 0) != 0 {
		goto f
	}
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = t
	d = u
	goto c
i:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 8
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
	h = C
	goto e
f:
	D = m.G1
	if D == 2 {
		goto j
	}
	e = c
	f = d
k:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto l
	}
	j = 0
m:
	if base.B2i32(K == 0)|base.B2i32(j == 0) != 0 {
		goto n
	}
a:
	ad = m.G1
	if ad == 1 {
		goto i
	}
	goto g
j:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = J
	f = I
	goto k
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto a
l:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	j = S
	goto m
n:
	k = 0
	m.StepsLeft = b - 1
	Fn8694(m, f, e, k)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto o
	}
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn3448(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, E, F, G, H, I, q, J, K, d, r, L, N, O, P, Q int32
	var R, S, k, T, U, s, V, e, t, W, c, f, X, l, u, n int32
	var v, Y, g, Z, o, aa, ab, w, x, ac, ad, ae, h, af, ag, i int32
	var ah, y, ai, aj, z, ak, al, p, am, A, an, ao, B, C, ap, aq int32
	var ar, as, at, au, D, av, aw, ax int32
	j = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	d = l0
	r = j
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	k = j
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	e = r
	t = j
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	i = d
k:
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(k == y) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	z = i
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	p = z
q:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 8
	I = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = J
	r = K
	goto e
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 8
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
	k = S
	goto g
h:
	U = m.G0
	s = U - 16
	m.G0 = s
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	e = s
	t = base.B2i32(V&8223 != 8194)
	goto i
j:
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = d
		ag = *(*int32)(unsafe.Add(a, _consts[2]))
		i = ag
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(d+68)))
	f = 0
	X = m.G0
	l = X - 16
	m.G0 = l
	if c == f {
		h = f
		goto a
	}
	if c&3 != 0 {
		h = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	if u == 0 {
		goto u
	}
	g = u
v:
	if g != 0 {
		goto w
	}
x:
	o = g
c:
	m.StepsLeft = b - 1
	aa = Fn4448(m, o)
	a = m.M
	b = m.StepsLeft
	w = aa
y:
	x = 0
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ac == x {
		h = x
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+36)))
	h = base.B2i32(w != ae)
a:
	m.G0 = l + 16
	if h != 0 {
		goto z
	}
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
B:
	ab = *(*int32)(unsafe.Add(a, uint32(g+328)))
	w = ab
	goto y
u:
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	if n == 0 {
		o = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if v == 0 {
		o = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+12)))
	g = Y
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z == 0 {
		goto B
	}
	goto x
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if af&1 == 0 {
		z = c
		goto o
	}
	goto A
l:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16803834, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		B = i
		C = 0
		goto b
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	p = al
	goto q
r:
	m.StepsLeft = b - 1
	Fn3993(m, p, 16821463, 0)
	a = m.M
	b = m.StepsLeft
	A = 1
	an = m.G1
	if an == A {
		B = p
		C = A
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, z, A, B, C, f, D, E, F, G, e, c, n, o, H int32
	var I, J, K, L, N, O, k, P, Q, p, R, g, d, S, q, T int32
	var U, h, V, r, W, l, s, X, t, Y, Z, aa, u, v, w, x int32
	var ab, ac, ad, ae, af, ag, i, ah, ai, aj int32
	j = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	c = l1
	n = j
	o = j
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	k = j
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	g = n
	d = o
g:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(k == q) != 0 {
		goto h
	}
	h = g
i:
	V = m.G1
	if V == 0 {
		goto j
	}
	l = e
	s = c
k:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
o:
	aa = m.G1
	if aa == 0 {
		goto p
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
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = D
	c = G
	n = E
	o = F
	goto c
a:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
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
	k = O
	goto e
f:
	Q = m.G0
	p = Q - 16
	m.G0 = p
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	g = R
	d = p
	goto g
h:
	m.StepsLeft = b - 1
	T = m.T0[g].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = e
		v = c
		w = g
		x = 0
		goto a
	}
	h = T
	goto i
j:
	if h != 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	l = W
	s = r
	goto k
l:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16813755, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	Y = m.G1
	if Y == t {
		u = l
		v = s
		w = h
		x = t
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn3617(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, k, z, A, l, n, B, C, D, E, F int32
	var G, H, o, I, J, c, K, g, p, L, N, h, i, d, O, q int32
	var P, Q, j, R, r, S, T, s, e, U, V, W, X, Y, Z, aa int32
	var t, ab, ac, ad int32
	f = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	l = f
	n = f
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	o = f
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	c = n
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	i = l
	d = c
i:
	O = m.G1
	q = 0
	if base.B2i32(O == q)|base.B2i32(o == q) != 0 {
		goto j
	}
	j = i
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	s = d
m:
	e = s
a:
	U = m.G1
	if U == 0 {
		goto n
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
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = A
	n = z
	goto c
o:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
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
	o = H
	goto e
f:
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	c = J
	goto g
h:
	if c != 0 {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	if !(0 <= g) {
		i = g
		d = 0
		goto i
	}
	p = g & 16777215
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	if p < L {
		goto p
	}
	h = 0
q:
	*(*int32)(unsafe.Add(a, _consts[42])) = h
	m.StepsLeft = b
	return h
p:
	N = *(*int32)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[45])))
	h = N
	goto q
j:
	m.StepsLeft = b - 1
	P = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto o
	}
	j = P
	goto k
l:
	if j < 0 {
		e = d
		goto a
	}
	r = j & 16777215
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	if S <= r {
		e = 0
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[45])))
	s = T
	goto m
n:
	m.StepsLeft = b
	return e
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, h, ae, af, ag, ah, D, d, f, g, ai, aj int32
	var ak, al, am, an, ao, r, ap, i, aq, ar, as, E, s, at, au, av int32
	var aw, ax, j, ay, az, aA, aB, e, k, F, t, aC, aD, aE, aF, aG int32
	var aH, aI, u, aJ, aK, l, aL, G, aM, aN, c, aO, v, aP, aQ, H int32
	var aR, aS, I, aT, J, K, L, aU, aV, aW, aX, aY, aZ, n, a0, a1 int32
	var a2, w, a3, N, o, a4, x, y, a5, z, O, A, P, a6, p, a7 int32
	var B, a8, a9, Q, ba, R, bb, S, C, T, bc, U, bd, be, V, W int32
	var X, Y, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	Z = m.G1
	if Z == 2 {
		goto g
	}
	D = l0
	d = l1
	f = l2
	g = l3
h:
	ai = m.G1
	if ai == 2 {
		goto i
	}
	r = 0
j:
	ap = m.G1
	if ap != 0 {
		goto k
	}
	i = 2
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
n:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(r == E) != 0 {
		goto o
	}
	N = i
p:
	o = N
c:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	C = d
	T = g
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = ae
	d = af
	f = ag
	g = ah
	goto h
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = X
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = b
	return 0
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	r = ao
	goto j
k:
	i = D
	goto l
m:
	switch f {
	case 0:
		o = i
		goto c
	case 1:
		goto v
	default:
	}
	goto n
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	o = ar
	goto c
o:
	s = 0
	at = m.G1
	if at == 2 {
		goto w
	}
	e = f
	k = g
	F = s
	t = s
x:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	u = s
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	l = F
B:
	aL = m.G1
	G = 0
	if base.B2i32(aL == G)|base.B2i32(u == G) != 0 {
		goto C
	}
	c = l
D:
	aO = m.G1
	if aO != 0 {
		goto E
	}
	v = base.B2i32(e <= 0)
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
H:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
a:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = m.G1
	if a3 == 1 {
		V = i
		W = d
		X = g
		Y = 0
		goto d
	}
	N = w
	goto p
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ay
	k = aB
	F = az
	t = aA
	goto x
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	w = 0
	goto b
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto z
A:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aK
	goto B
C:
	m.StepsLeft = b - 1
	aM = Fn3063(m, l, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		J = l
		K = t
		L = 0
		goto e
	}
	c = aM
	goto D
E:
	v = t
	goto F
G:
	if v != 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, k, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		J = c
		K = v
		L = H
		goto e
	}
	goto J
K:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-4161537 | e<<15
	w = c
	goto b
L:
	w = c
	goto b
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&2048 != 0 {
		goto M
	}
	y = 0
	a5 = m.G0
	z = a5 - 16
	m.G0 = z
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	if O == y {
		goto N
	}
	p = O
O:
	if p != 0 {
		goto P
	}
Q:
	B = p
f:
	m.StepsLeft = b - 1
	a8 = Fn4448(m, B)
	a = m.M
	b = m.StepsLeft
	Q = a8
R:
	m.StepsLeft = b - 1
	Fn4543(m, Q, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + 16
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	R = ba
S:
	if R&8192 != 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+20)))
	S = bb
U:
	C = S
	T = x
	goto r
M:
	R = x
	goto S
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(p+328)))
	Q = a9
	goto R
N:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if P == 0 {
		B = y
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	p = a6
	goto O
P:
	a7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a7 == 0 {
		goto V
	}
	goto Q
T:
	S = d + 12
	goto U
s:
	m.StepsLeft = b - 1
	Fn3649(m, o, C, f)
	a = m.M
	b = m.StepsLeft
	U = 1
	bd = m.G1
	if bd == U {
		V = o
		W = C
		X = T
		Y = U
		goto d
	}
	goto t
u:
	m.StepsLeft = b
	return 2
}
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, i, aD, aE, aF, aG, j, k, V, W, aH int32
	var aI, aJ, aK, aL, aM, aN, z, aO, aP, A, B, aQ, C, X, aR, aS int32
	var l, n, aT, aU, D, Y, aV, Z, aW, aX, o, aY, aa, p, q, aZ int32
	var ab, ac, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, r, E int32
	var F, G, H, ad, bb, bc, bd, be, bf, bg, bh, ae, bi, bj, I, bk int32
	var af, bl, bm, ag, bn, bo, bp, bq, br, bs, bt, e, bu, bv, bw, ah int32
	var bx, J, by, s, ai, bz, t, bA, bB, bC, bD, bE, f, bF, bG, bH int32
	var bI, bJ, bK, K, u, L, v, N, aj, bL, bM, bN, bO, bP, bQ, bR int32
	var O, bS, bT, c, P, w, Q, h, bU, ak, R, bV, al, am, bW, bX int32
	var S, bY, an, T, U, bZ, b0, ao, b1, b2, ap, aq, ar, as, b3, b4 int32
	var b5, b6, b7, b8, g, b9, ca, cb, at, cc, au, cd, av, aw, ax, ce int32
	var cf, cg, ch, ci, cj, x, ck, cl, cm int32
	_ = b0
	y = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	j = l0
	k = l1
	V = y
	W = y
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	z = y
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	l = V
	n = W
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	p = k
	q = l
l:
	aZ = m.G1
	ab = 0
	if base.B2i32(aZ == ab)|base.B2i32(z == ab) != 0 {
		goto m
	}
	J = p
n:
	by = m.G1
	if by == 0 {
		au = J
		goto o
	}
	s = J
	ai = q
p:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
r:
	au = s
o:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = aD
	k = aG
	V = aE
	W = aF
	goto f
a:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ax
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	z = aN
	goto h
i:
	aP = m.G0
	A = 16
	B = aP - A
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	aQ = m.G0
	C = aQ - A
	m.G0 = C
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = X
	aR = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aS = Fn8588(m, aR)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + A
	l = base.B2i32(aS != 0)
	n = B
	goto j
k:
	if l != 0 {
		s = k
		ai = l
		goto p
	}
	aU = m.G0
	D = aU - 16
	m.G0 = D
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	aV = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	m.StepsLeft = b - 1
	Z = Fn8605(m, aV)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto t
	}
	o = 0
u:
	m.G0 = D + 16
	if o&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aY = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	aa = aY
w:
	p = aa
	q = n + 12
	goto l
t:
	aW = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+32)))
	o = aX
	goto u
v:
	aa = o<<8 | 14
	goto w
m:
	ac = 0
	a0 = m.G1
	if a0 == 2 {
		goto x
	}
	r = j
	E = p
	F = 1
	G = q
	H = 1976
	ad = ac
y:
	bb = m.G1
	if bb == 2 {
		goto z
	}
	ae = ac
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
	I = ad
C:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(ae == af) != 0 {
		goto D
	}
	ag = r
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bx = m.G1
	if bx == 1 {
		av = p
		aw = q
		ax = 0
		goto a
	}
	J = ah
	goto n
x:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = a5
	E = a6
	F = a7
	G = a8
	H = a9
	ad = ba
	goto y
G:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	ah = 0
	goto b
z:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = bh
	goto A
B:
	m.StepsLeft = b - 1
	bj = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	I = bj
	goto C
D:
	m.StepsLeft = b - 1
	bl = Fn3843(m, r, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto G
	}
	ag = bl
	goto E
F:
	ah = ag
	goto b
q:
	t = 0
	bA = m.G1
	if bA == 2 {
		goto H
	}
	K = j
	u = 3169
	L = t
	v = 2026
	N = s
	aj = t
I:
	bL = m.G1
	if bL == 2 {
		goto J
	}
	O = t
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	w = K
	Q = L
	h = aj
M:
	bU = m.G1
	if w != 0 {
		goto N
	}
	ak = 1
O:
	R = 0
	bV = m.G1
	if base.B2i32(bV == R)|base.B2i32(O == R) != 0 {
		goto P
	}
	al = R
Q:
	if al != 0 {
		goto R
	}
	S = Q
S:
	bY = m.G1
	if bY == 0 {
		goto T
	}
	T = w
	U = u
U:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(O == 1) != 0 {
		goto V
	}
W:
	b2 = m.G1
	if b2 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	cc = m.G1
	if cc == at {
		av = s
		aw = ai
		ax = at
		goto a
	}
	goto r
H:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	K = bF
	u = bG
	L = bH
	v = bI
	N = bJ
	aj = bK
	goto I
d:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = as
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	goto c
J:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	O = bR
	goto K
L:
	bT = m.G0
	c = bT - 32
	m.G0 = c
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	w = base.B2i32(v == P)
	Q = P
	h = c
	goto M
N:
	ak = bU
	goto O
P:
	al = ak
	goto Q
R:
	am = 0
	m.StepsLeft = b - 1
	bW = Fn6413(m, v, N, am, -1)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ap = w
		aq = u
		ar = Q
		as = am
		goto d
	}
	S = bW
	goto S
T:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = an
	T = h + 8
	U = an
	goto U
V:
	m.StepsLeft = b - 1
	b0 = Fn8784(m, 4743, T, S, U)
	a = m.M
	b = m.StepsLeft
	ao = 1
	b1 = m.G1
	if b1 == ao {
		ap = T
		aq = U
		ar = S
		as = ao
		goto d
	}
	goto W
X:
	m.G0 = h + 32
	goto c
s:
	m.G0 = n + 16
	m.StepsLeft = b
	return au
}
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, o, au, av, aw, ax, U, p, h, q, ay, az int32
	var aA, aB, aC, aD, aE, r, aF, s, aG, aH, aI, V, F, aJ, aK, aL int32
	var aM, aN, t, aO, aP, aQ, aR, e, u, W, G, aS, aT, aU, aV, aW int32
	var aX, aY, H, aZ, a0, v, a1, X, a2, a3, c, a4, I, a5, a6, Y int32
	var a7, a8, Z, a9, aa, ab, ac, ba, bb, bc, bd, be, bf, w, bg, bh int32
	var bi, J, bj, ad, i, bk, bl, x, bm, bn, ae, bo, y, bp, bq, af int32
	var ag, br, z, bs, bt, bu, bv, bw, K, bx, by, bz, d, ah, ai, bA int32
	var bB, bC, bD, bE, bF, bG, j, bH, aj, bI, bJ, k, f, ak, bK, al int32
	var bL, am, bM, bN, g, bO, L, bP, N, O, l, bQ, bR, an, bS, A int32
	var bT, bU, bV, n, bW, P, ao, bX, bY, bZ, b0, B, C, D, b1, b2 int32
	var b3, b4, b5, b6, Q, b7, b8, b9, ca, cb, R, S, T, cc, cd, ce int32
	var cf, cg, ch, E, ci, cj, ck int32
	ap = m.G1
	if ap == 2 {
		goto i
	}
	U = l0
	p = l1
	h = l2
	q = l3
j:
	ay = m.G1
	if ay == 2 {
		goto k
	}
	r = 0
l:
	aF = m.G1
	if aF != 0 {
		goto m
	}
	s = 2
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
p:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(r == V) != 0 {
		goto q
	}
	ad = s
r:
	i = ad
g:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	x = h
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	y = i
v:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto w
	}
	af = base.B2i32(y == 0)
x:
	if af != 0 {
		goto y
	}
	ag = 1
z:
	if ag != 0 {
		goto A
	}
B:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	U = au
	p = av
	h = aw
	q = ax
	goto j
c:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(E))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	m.StepsLeft = b
	return 0
k:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = aE
	goto l
m:
	s = U
	goto n
o:
	switch h {
	case 0:
		i = s
		goto g
	case 1:
		goto D
	default:
	}
	goto p
D:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	i = aH
	goto g
q:
	F = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	e = h
	u = q
	W = F
	G = F
F:
	aS = m.G1
	if aS == 2 {
		goto G
	}
	H = F
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	v = W
J:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(H == X) != 0 {
		goto K
	}
	c = v
L:
	a4 = m.G1
	if a4 != 0 {
		goto M
	}
	I = base.B2i32(e <= 0)
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
P:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(H == 1) != 0 {
		goto Q
	}
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
d:
	a9 = m.G1
	if a9 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G1
	if bj == 1 {
		R = s
		S = h
		T = 0
		goto c
	}
	ad = J
	goto r
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = aO
	u = aR
	W = aP
	G = aQ
	goto F
h:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ac
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ab
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	J = 0
	goto e
G:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	H = aY
	goto H
I:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = a0
	goto J
K:
	m.StepsLeft = b - 1
	a2 = Fn3063(m, v, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		aa = v
		ab = G
		ac = 0
		goto h
	}
	c = a2
	goto L
M:
	I = G
	goto N
O:
	if I != 0 {
		goto d
	}
	if u == 0 {
		goto d
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, u, c)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a7 = m.G1
	if a7 == Y {
		aa = c
		ab = I
		ac = Y
		goto h
	}
	goto R
S:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z&-4161537 | e<<15
	J = c
	goto e
T:
	J = c
	goto e
s:
	bl = *(*int32)(unsafe.Add(a, uint32(p+4)))
	x = bl
	goto t
u:
	m.StepsLeft = b - 1
	bn = Fn3123(m, i, x)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bo = m.G1
	if bo == ae {
		R = i
		S = x
		T = ae
		goto c
	}
	y = bn
	goto v
w:
	af = y
	goto x
y:
	ag = bp
	goto z
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 2) != 0 {
		goto U
	}
V:
	goto B
U:
	z = 0
	bs = m.G1
	if bs == 2 {
		goto W
	}
	d = p
	ah = z
	ai = z
X:
	bA = m.G1
	if bA == 2 {
		goto Y
	}
	j = z
Z:
	bH = m.G1
	if bH != 0 {
		goto aa
	}
	aj = d + 12
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = bI
	f = aj
	ak = base.B2i32(bJ&4 == 0)
ab:
	bK = m.G1
	al = 0
	if ak&base.B2i32(bK == al) == al {
		goto ac
	}
	L = k
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	O = L
	l = f
af:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 1) != 0 {
		goto ag
	}
	A = O
ah:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 2) != 0 {
		goto ai
	}
	n = A
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
al:
	P = n
	ao = l
am:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 3) != 0 {
		goto an
	}
a:
	bZ = m.G1
	if bZ == 0 {
		goto ao
	}
f:
	ca = m.G1
	if ca == 1 {
		R = y
		S = x
		T = 2
		goto c
	}
	goto V
W:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = bx
	ah = by
	ai = bz
	goto X
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = D
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	goto f
Y:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = bG
	goto Z
aa:
	k = ah
	f = ai
	ak = z
	goto ab
ac:
	bL = m.G1
	am = 0
	if base.B2i32(bL == am)|base.B2i32(j == am) != 0 {
		goto ap
	}
	g = k
aq:
	bO = m.G1
	if bO == 0 {
		goto ar
	}
	L = g
	goto ad
ap:
	m.StepsLeft = b - 1
	bM = Fn5935(m, k)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		B = k
		C = f
		D = 0
		goto b
	}
	g = bM
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto a
	}
	if g&3 == 0 {
		P = g
		ao = f
		goto am
	}
	goto a
ae:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	O = N
	l = d + 12
	goto af
ag:
	m.StepsLeft = b - 1
	bR = Fn3268(m, -1)
	a = m.M
	b = m.StepsLeft
	an = 1
	bS = m.G1
	if bS == an {
		B = O
		C = l
		D = an
		goto b
	}
	A = bR
	goto ah
ai:
	m.StepsLeft = b - 1
	bU = Fn5935(m, A)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		B = A
		C = l
		D = 2
		goto b
	}
	n = bU
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n == 0 {
		goto a
	}
	if n&3 != 0 {
		goto a
	}
	goto al
an:
	m.StepsLeft = b - 1
	Fn4467(m, d, P)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		B = P
		C = ao
		D = 3
		goto b
	}
	goto a
ao:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 | 262144
	goto f
C:
	m.StepsLeft = b
	return 2
}
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, az, aA, aB, aC, l, aD, aE, aF, aG, y, z, g, h, aH, aI int32
	var aJ, aK, aL, aM, aN, n, aO, W, d, aP, aQ, aR, aS, aT, i, aU int32
	var aV, aW, aX, aY, A, B, X, Y, Z, aZ, a0, a1, a2, a3, a4, a5 int32
	var C, a6, a7, aa, D, E, a8, ab, ac, ad, ae, f, F, G, H, af int32
	var a9, ag, ba, I, ah, o, J, K, j, L, bb, ai, aj, bc, bd, p int32
	var be, q, bf, ak, bg, al, bh, am, an, bi, bj, bk, bl, bm, bn, k int32
	var bo, bp, bq, ao, br, N, bs, O, bt, r, bu, bv, bw, P, bx, by int32
	var bz, bA, bB, s, bC, bD, bE, bF, e, t, ap, Q, bG, bH, bI, bJ int32
	var bK, bL, bM, R, bN, bO, u, bP, aq, bQ, bR, c, bS, S, bT, bU int32
	var ar, bV, bW, as, bX, at, au, av, bY, bZ, b0, b1, b2, b3, v, b4 int32
	var b5, b6, T, aw, b7, ax, w, b8, b9, ca, cb, U, V, cc, cd, ce int32
	var cf, cg, ch, x, ci, cj, ck int32
	_ = b9
	ay = m.G1
	if ay == 2 {
		goto j
	}
	y = l0
	z = l1
	g = l2
	h = l3
k:
	aH = m.G1
	if aH == 2 {
		goto l
	}
	n = 0
m:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(n == W) != 0 {
		goto n
	}
	N = y
o:
	bs = m.G1
	if bs != 0 {
		goto p
	}
	O = base.B2i32(N&-3 == 0)
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	r = O
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	ax = r
w:
	w = ax
e:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
f:
	cb = m.G1
	if cb == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = aD
	z = aE
	g = aF
	h = aG
	goto k
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = V
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	m.StepsLeft = b
	return 0
l:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto m
n:
	d = 0
	aP = m.G1
	if aP == 2 {
		goto z
	}
	A = g
	B = h
	X = d
	Y = d
	Z = d
A:
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	C = d
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	ae = d
	f = X
	F = Y
	G = d
	H = Z
	af = d
E:
	a9 = m.G1
	if a9 == 0 {
		goto F
	}
	L = f
G:
	bb = m.G1
	ai = 0
	if base.B2i32(bb == ai)|base.B2i32(C == ai) != 0 {
		goto H
	}
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	p = L
K:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(C == 1) != 0 {
		goto L
	}
	al = p
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G1
	if br == 1 {
		U = y
		V = 0
		goto b
	}
	N = ao
	goto o
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = aU
	B = aV
	X = aW
	Y = aY
	Z = aX
	goto A
h:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = an
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	ao = 0
	goto g
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	C = a5
	goto C
D:
	a7 = m.G0
	aa = 16
	D = a7 - aa
	m.G0 = D
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	a8 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(a8+aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = ac & 2147418113
	ae = base.B2i32(ad == 858980353)
	f = ab
	F = E
	G = ad
	H = D
	af = ac
	goto E
F:
	if ae != 0 {
		j = f
		goto a
	}
	if G == 1145307137 {
		j = f
		goto a
	}
	if af&2 == 0 {
		goto O
	}
	o = f
	J = G
P:
	if J == 858980353 {
		j = o
		goto a
	}
	if J == 1145307137 {
		j = o
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if K != 0 {
		p = K
		goto K
	}
	j = K
a:
	L = j
	goto G
O:
	ag = f
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	I = ba & -4
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if ah&2 == 0 {
		ag = I
		goto Q
	}
	o = I
	J = ah & 2147418113
	goto P
H:
	aj = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, aj)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		am = L
		an = aj
		goto h
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	q = 0
	m.StepsLeft = b - 1
	bf = Fn8776(m, F, p, A, B, q, q, q, q)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bg = m.G1
	if bg == ak {
		am = p
		an = ak
		goto h
	}
	al = bf
	goto M
N:
	m.G0 = H + 16
	ao = al
	goto g
p:
	O = N
	goto q
r:
	if O != 0 {
		goto f
	}
	r = 2
	goto s
t:
	switch g {
	case 0:
		w = r
		goto e
	case 1:
		goto R
	default:
	}
	goto u
R:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	w = bv
	goto e
v:
	P = 0
	bx = m.G1
	if bx == 2 {
		goto S
	}
	e = g
	t = h
	ap = P
	Q = P
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	R = P
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	u = ap
X:
	bP = m.G1
	aq = 0
	if base.B2i32(bP == aq)|base.B2i32(R == aq) != 0 {
		goto Y
	}
	c = u
Z:
	bS = m.G1
	if bS != 0 {
		goto aa
	}
	S = base.B2i32(e <= 0)
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(R == 1) != 0 {
		goto ae
	}
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
c:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = 1
	b7 = m.G1
	if b7 == aw {
		U = r
		V = aw
		goto b
	}
	ax = T
	goto w
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bC
	t = bF
	ap = bD
	Q = bE
	goto T
i:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = av
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = au
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	T = 0
	goto d
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = bM
	goto V
W:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	u = bO
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn3063(m, u, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		at = u
		au = Q
		av = 0
		goto i
	}
	c = bQ
	goto Z
aa:
	S = Q
	goto ab
ac:
	if S != 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, t, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bV = m.G1
	if bV == ar {
		at = c
		au = S
		av = ar
		goto i
	}
	goto af
ag:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as&-4161537 | e<<15
	T = c
	goto d
ah:
	T = c
	goto d
x:
	m.StepsLeft = b - 1
	b9 = Fn3077(m, z, w)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		U = w
		V = 2
		goto b
	}
	goto f
y:
	m.StepsLeft = b
	return 2
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, E, u, l, v, a8, a9 int32
	var ba, bb, bc, bd, be, n, bf, ae, e, bg, bh, bi, bj, bk, o, bl int32
	var bm, bn, bo, bp, F, G, af, ag, ah, bq, br, bs, bt, bu, bv, bw int32
	var H, bx, by, ai, I, J, bz, aj, ak, al, am, f, K, L, N, an int32
	var bA, ao, bB, O, ap, w, P, Q, p, R, bC, aq, ar, bD, bE, x int32
	var bF, y, bG, as, bH, at, bI, au, av, bJ, bK, bL, bM, bN, bO, q int32
	var bP, bQ, bR, aw, bS, g, bT, ax, bU, bV, bW, bX, bY, bZ, b0, d int32
	var b1, b2, b3, b4, b5, b6, b7, ay, b8, az, b9, ca, cb, aA, cc, cd int32
	var aB, aC, ce, cf, cg, ch, ci, cj, aD, ck, cl, cm, cn, co, aE, aF int32
	var cp, r, cq, cr, aG, aH, cs, ct, cu, cv, cw, s, cx, cy, cz, cA int32
	var cB, h, cC, cD, cE, cF, cG, cH, i, z, aI, aJ, S, T, cI, cJ int32
	var cK, cL, cM, cN, cO, U, cP, aK, aL, V, j, cQ, aM, cR, cS, c int32
	var cT, W, aN, cU, aO, X, Y, Z, cV, aP, cW, aQ, cX, cY, aR, aS int32
	var aa, ab, ac, ad, cZ, aT, c0, c1, c2, aU, aV, aW, aX, aY, c3, c4 int32
	var c5, c6, c7, c8, k, c9, da, db, dc, dd, A, B, C, de, df, dg int32
	var dh, di, dj, D, dk, dl, dm int32
	_ = ct
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	E = l0
	u = l1
	l = l2
	v = l3
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	n = 0
m:
	bf = m.G1
	ae = 0
	if base.B2i32(bf == ae)|base.B2i32(n == ae) != 0 {
		goto n
	}
	g = v
o:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	r = l
q:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto r
	}
	aG = base.B2i32(r != 2)
s:
	if aG != 0 {
		goto t
	}
	aH = 1
u:
	if aH != 0 {
		goto v
	}
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 3) != 0 {
		goto x
	}
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	E = a4
	u = a5
	l = a6
	v = a7
	goto k
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = C
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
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
	n = be
	goto m
n:
	e = 0
	bg = m.G1
	if bg == 2 {
		goto A
	}
	F = l
	G = v
	af = e
	ag = e
	ah = e
B:
	bq = m.G1
	if bq == 2 {
		goto C
	}
	H = e
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	am = e
	f = af
	K = ag
	L = e
	N = ah
	an = e
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	R = f
H:
	bC = m.G1
	aq = 0
	if base.B2i32(bC == aq)|base.B2i32(H == aq) != 0 {
		goto I
	}
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	x = R
L:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(H == 1) != 0 {
		goto M
	}
	at = x
N:
	bI = m.G1
	if bI == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bS = m.G1
	if bS == 1 {
		A = l
		B = v
		C = 0
		goto a
	}
	g = aw
	goto o
A:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	F = bl
	G = bm
	af = bn
	ag = bp
	ah = bo
	goto B
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = av
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	aw = 0
	goto c
C:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	H = bw
	goto D
E:
	by = m.G0
	ai = 16
	I = by - ai
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	bz = *(*int32)(unsafe.Add(a, uint32(J+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(bz+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = ak & 2147418113
	am = base.B2i32(al == 858980353)
	f = aj
	K = J
	L = al
	N = I
	an = ak
	goto F
G:
	if am != 0 {
		p = f
		goto b
	}
	if L == 1145307137 {
		p = f
		goto b
	}
	if an&2 == 0 {
		goto P
	}
	w = f
	P = L
Q:
	if P == 858980353 {
		p = w
		goto b
	}
	if P == 1145307137 {
		p = w
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w-4)))
	if Q != 0 {
		x = Q
		goto L
	}
	p = Q
b:
	R = p
	goto H
P:
	ao = f
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	O = bB & -4
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if ap&2 == 0 {
		ao = O
		goto R
	}
	w = O
	P = ap & 2147418113
	goto Q
I:
	ar = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, ar)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		au = R
		av = ar
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	y = 0
	m.StepsLeft = b - 1
	bG = Fn8776(m, K, x, F, G, y, y, y, y)
	a = m.M
	b = m.StepsLeft
	as = 1
	bH = m.G1
	if bH == as {
		au = x
		av = as
		goto d
	}
	at = bG
	goto N
O:
	m.G0 = N + 16
	aw = at
	goto c
p:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto S
	}
	d = g
T:
	b1 = m.G1
	if b1 == 2 {
		goto U
	}
	ay = ax
V:
	b8 = m.G1
	if b8 != 0 {
		goto W
	}
	az = base.B2i32(d == 0)
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
Z:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(ay == aA) != 0 {
		goto aa
	}
	aB = d
ab:
	aC = aB
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	cp = m.G1
	if cp == aF {
		A = l
		B = g
		C = aF
		goto a
	}
	r = aE
	goto q
S:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d = b0
	goto T
ae:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aD
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = d
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aD
	aE = 0
	goto e
U:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ay = b7
	goto V
W:
	az = ax
	goto X
Y:
	if az != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca&31 == 7 {
		aC = d
		goto ac
	}
f:
	goto Z
aa:
	m.StepsLeft = b - 1
	cc = Fn6096(m, d, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ae
	}
	aB = cc
	goto ab
ad:
	aE = aC
	goto e
r:
	aG = E
	goto s
t:
	aH = cq
	goto u
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(n == 2) != 0 {
		goto af
	}
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	goto w
af:
	m.StepsLeft = b - 1
	ct = Fn3077(m, u, g)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		A = r
		B = g
		C = 2
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b
	return 2
x:
	s = 0
	cx = m.G1
	if cx == 2 {
		goto ai
	}
	i = u
	z = r
	aI = s
	aJ = s
	S = s
	T = s
aj:
	cI = m.G1
	if cI == 2 {
		goto ak
	}
	U = s
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
	V = aI
	j = aJ
an:
	cQ = m.G1
	aM = 0
	if base.B2i32(cQ == aM)|base.B2i32(U == aM) != 0 {
		goto ao
	}
	c = z
ap:
	cT = m.G1
	if cT == 0 {
		goto aq
	}
	X = V
	Y = S
	Z = T
ar:
	cV = m.G1
	if cV == 0 {
		goto as
	}
	aa = c
	ab = X
	ac = Y
	ad = Z
at:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(U == 1) != 0 {
		goto au
	}
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
g:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dc = m.G1
	if dc == 1 {
		A = r
		B = g
		C = 3
		goto a
	}
	goto y
ai:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 24
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = cC
	z = cH
	aI = cD
	aJ = cE
	S = cF
	T = cG
	goto aj
i:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aY
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aX
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 24
	goto h
ak:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	U = cO
	goto al
am:
	aK = m.G0
	aL = aK - 16
	m.G0 = aL
	V = aK
	j = aL
	goto an
ao:
	m.StepsLeft = b - 1
	cR = Fn6094(m, z, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aU = z
		aV = V
		aW = S
		aX = T
		aY = 0
		goto i
	}
	c = cR
	goto ap
aq:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = W & 8192
	if aN != 0 {
		goto ay
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aO = cU
az:
	X = base.B2i32(aO <= 0)
	Y = W
	Z = aN
	goto ar
ay:
	aO = int32(uint32(W)>>15) & 127
	goto az
as:
	if X != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if aP&8192 != 0 {
		goto aA
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aQ = cW
aB:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	if Z != 0 {
		goto aC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = cX
	aS = cY
aD:
	aa = base.B2i32(i == c)
	ab = aQ
	ac = aS
	ad = aR
	goto at
aA:
	aQ = int32(uint32(aP)>>15) & 127
	goto aB
aC:
	aR = c + 12
	aS = int32(uint32(Y)>>15) & 127
	goto aD
au:
	m.StepsLeft = b - 1
	Fn3129(m, i, ab, 0, ad, ac, aa)
	a = m.M
	b = m.StepsLeft
	aT = 1
	c0 = m.G1
	if c0 == aT {
		aU = aa
		aV = ab
		aW = ac
		aX = ad
		aY = aT
		goto i
	}
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	goto g
ax:
	m.G0 = j + 16
	goto h
z:
	m.StepsLeft = b
	return 2
}
func Fn3728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, h, R, S, T, U, A, g, f, i, V, W int32
	var X, Y, Z, aa, ab, j, ac, k, ad, ae, af, B, r, ag, ah, ai int32
	var aj, ak, l, al, am, an, ao, e, n, C, s, ap, aq, ar, as, at int32
	var au, av, t, aw, ax, o, ay, D, az, aA, c, aB, u, aC, aD, E int32
	var aE, aF, F, aG, G, H, I, aH, aI, aJ, aK, aL, aM, p, aN, aO int32
	var aP, v, aQ, J, d, aR, aS, K, aT, w, aU, aV, aW, aX, x, y int32
	var z, aY, aZ, a0, a1, a2, a3, q, a4, a5, a6 int32
	L = m.G1
	if L == 2 {
		goto g
	}
	A = l0
	g = l1
	f = l2
	i = l3
h:
	V = m.G1
	if V == 2 {
		goto i
	}
	j = 0
j:
	ac = m.G1
	if ac != 0 {
		goto k
	}
	k = 2
l:
	ad = m.G1
	if ad == 0 {
		goto m
	}
n:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(j == B) != 0 {
		goto o
	}
	J = k
p:
	d = J
e:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	w = f
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
t:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
a:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	A = R
	g = S
	f = T
	i = U
	goto h
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = z
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = b
	return 0
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto j
k:
	k = A
	goto l
m:
	switch f {
	case 0:
		d = k
		goto e
	case 1:
		goto w
	default:
	}
	goto n
w:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	d = ae
	goto e
o:
	r = 0
	ag = m.G1
	if ag == 2 {
		goto x
	}
	e = f
	n = i
	C = r
	s = r
y:
	ap = m.G1
	if ap == 2 {
		goto z
	}
	t = r
A:
	aw = m.G1
	if aw == 0 {
		goto B
	}
	o = C
C:
	ay = m.G1
	D = 0
	if base.B2i32(ay == D)|base.B2i32(t == D) != 0 {
		goto D
	}
	c = o
E:
	aB = m.G1
	if aB != 0 {
		goto F
	}
	u = base.B2i32(e <= 0)
G:
	aC = m.G1
	if aC == 0 {
		goto H
	}
I:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(t == 1) != 0 {
		goto J
	}
K:
	aF = m.G1
	if aF == 0 {
		goto L
	}
c:
	aG = m.G1
	if aG == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = m.G1
	if aQ == 1 {
		x = k
		y = f
		z = 0
		goto b
	}
	J = v
	goto p
x:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = al
	n = ao
	C = am
	s = an
	goto y
f:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = I
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = H
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	v = 0
	goto d
z:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	t = av
	goto A
B:
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ax
	goto C
D:
	m.StepsLeft = b - 1
	az = Fn3063(m, o, e)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		G = o
		H = s
		I = 0
		goto f
	}
	c = az
	goto E
F:
	u = s
	goto G
H:
	if u != 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, n, c)
	a = m.M
	b = m.StepsLeft
	E = 1
	aE = m.G1
	if aE == E {
		G = c
		H = u
		I = E
		goto f
	}
	goto K
L:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F&-4161537 | e<<15
	v = c
	goto d
M:
	v = c
	goto d
q:
	m.StepsLeft = b - 1
	aS = Fn4749(m, g, d, 2047, g)
	a = m.M
	b = m.StepsLeft
	K = 1
	aT = m.G1
	if aT == K {
		x = d
		y = f
		z = K
		goto b
	}
	w = aS
	goto r
s:
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn4467(m, g, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		x = d
		y = w
		z = 2
		goto b
	}
	goto a
v:
	m.StepsLeft = b
	return 2
}
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, f, aa, ab, ac, ad, o, p, e, g, ae, af int32
	var ag, ah, ai, aj, ak, q, al, am, an, z, r, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, d, i, A, s, ax, ay, az, aA, aB, aC, aD int32
	var t, aE, aF, j, aG, B, aH, aI, c, aJ, u, aK, aL, C, aM, aN int32
	var D, aO, E, F, G, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX, v int32
	var aY, H, w, aZ, I, a0, x, l, a1, a2, J, a3, a4, a5, a6, a7 int32
	var a8, a9, K, ba, bb, bc, bd, be, bf, bg, L, bh, bi, N, O, y int32
	var bj, P, bk, bl, bm, bn, bo, bp, bq, Q, br, bs, bt, bu, bv, R int32
	var bw, bx, by, bz, S, T, U, bA, bB, bC, bD, bE, bF, n, bG, bH int32
	var bI int32
	V = m.G1
	if V == 2 {
		goto f
	}
	o = l0
	p = l1
	e = l2
	g = l3
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	q = 0
i:
	al = m.G1
	if al == 0 {
		goto j
	}
k:
	an = m.G1
	z = 0
	if base.B2i32(an == z)|base.B2i32(q == z) != 0 {
		goto l
	}
	H = e
m:
	w = H
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	x = o
	l = w
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
r:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
v:
	by = m.G1
	if by == 0 {
		goto w
	}
a:
	bz = m.G1
	if bz == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = aa
	p = ab
	e = ac
	g = ad
	goto g
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = U
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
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
	q = ak
	goto i
j:
	switch e {
	case 0:
		goto a
	case 1:
		goto y
	default:
	}
	goto k
y:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	w = am
	goto n
l:
	r = 0
	ao = m.G1
	if ao == 2 {
		goto z
	}
	d = e
	i = g
	A = r
	s = r
A:
	ax = m.G1
	if ax == 2 {
		goto B
	}
	t = r
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	j = A
E:
	aG = m.G1
	B = 0
	if base.B2i32(aG == B)|base.B2i32(t == B) != 0 {
		goto F
	}
	c = j
G:
	aJ = m.G1
	if aJ != 0 {
		goto H
	}
	u = base.B2i32(d <= 0)
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
K:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(t == 1) != 0 {
		goto L
	}
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
b:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		S = o
		T = e
		U = 0
		goto d
	}
	H = v
	goto m
z:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = at
	i = aw
	A = au
	s = av
	goto A
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	v = 0
	goto c
B:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	t = aD
	goto C
D:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aF
	goto E
F:
	m.StepsLeft = b - 1
	aH = Fn3063(m, j, d)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		E = j
		F = s
		G = 0
		goto e
	}
	c = aH
	goto G
H:
	u = s
	goto I
J:
	if u != 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, i, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	aM = m.G1
	if aM == C {
		E = c
		F = u
		G = C
		goto e
	}
	goto M
N:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D&-4161537 | d<<15
	v = c
	goto c
O:
	v = c
	goto c
o:
	if w&-3 == 0 {
		goto a
	}
	I = p + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	x = a0 - 6
	l = I
	goto p
q:
	switch x {
	case 0:
	default:
		goto a
	case 4:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto r
s:
	J = 0
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	K = J
Q:
	ba = m.G1
	if ba == 2 {
		goto R
	}
	L = J
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
	y = K
U:
	bj = m.G1
	P = 0
	if base.B2i32(bj == P)|base.B2i32(L == P) != 0 {
		goto V
	}
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
Y:
	R = 1
	bw = m.G1
	if bw == R {
		S = x
		T = l
		U = R
		goto d
	}
	goto t
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	K = a9
	goto Q
Z:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + Q
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + Q
	goto Y
R:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = bg
	goto S
T:
	bi = m.G0
	N = bi - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	y = O
	goto U
V:
	m.StepsLeft = b - 1
	Fn8856(m, y, 2)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l))) = 6
	goto a
x:
	m.StepsLeft = b
	return 2
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, S, f, T, U, V, W, X, x, q, i, j, y int32
	var Y, Z, aa, ab, ac, ad, ae, r, af, ag, z, e, k, ah, ai, aj int32
	var A, s, ak, al, am, an, ao, l, ap, aq, ar, as, d, n, B, t int32
	var at, au, av, aw, ax, ay, az, u, aA, aB, o, aC, C, aD, aE, c int32
	var aF, v, aG, aH, D, aI, aJ, E, aK, F, G, H, aL, aM, aN, aO int32
	var aP, aQ, p, aR, aS, aT, w, aU, I, g, aV, aW, aX, J, aY, K int32
	var aZ, L, N, a0, a1, a2, a3, a4, a5, h, a6, a7, a8 int32
	O = m.G1
	if O == 2 {
		goto f
	}
	x = l0
	q = l1
	i = l2
	j = l3
	y = l4
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	r = 0
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	e = x
	k = y
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
m:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(r == A) != 0 {
		goto n
	}
	I = k
o:
	g = I
c:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	K = g
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	x = T
	q = U
	i = V
	j = W
	y = X
	goto g
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = N
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	r = ae
	goto i
j:
	ag = m.G0
	z = ag - 16
	m.G0 = z
	e = z
	k = 2
	goto k
l:
	switch i {
	case 0:
		g = k
		goto c
	case 1:
		goto u
	default:
	}
	goto m
u:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	g = ai
	goto c
n:
	s = 0
	ak = m.G1
	if ak == 2 {
		goto v
	}
	d = i
	n = j
	B = s
	t = s
w:
	at = m.G1
	if at == 2 {
		goto x
	}
	u = s
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	o = B
A:
	aC = m.G1
	C = 0
	if base.B2i32(aC == C)|base.B2i32(u == C) != 0 {
		goto B
	}
	c = o
C:
	aF = m.G1
	if aF != 0 {
		goto D
	}
	v = base.B2i32(d <= 0)
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
G:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
I:
	aJ = m.G1
	if aJ == 0 {
		goto J
	}
a:
	aK = m.G1
	if aK == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = m.G1
	if aU == 1 {
		L = k
		N = 0
		goto d
	}
	I = w
	goto o
v:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ap
	n = as
	B = aq
	t = ar
	goto w
e:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = H
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	w = 0
	goto b
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = az
	goto y
z:
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aB
	goto A
B:
	m.StepsLeft = b - 1
	aD = Fn3063(m, o, d)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		F = o
		G = t
		H = 0
		goto e
	}
	c = aD
	goto C
D:
	v = t
	goto E
F:
	if v != 0 {
		goto a
	}
	if n == 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, n, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	aI = m.G1
	if aI == D {
		F = c
		G = v
		H = D
		goto e
	}
	goto I
J:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E&-4161537 | d<<15
	w = c
	goto b
K:
	w = c
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	goto q
r:
	m.StepsLeft = b - 1
	aX = Fn8779(m, 2, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	aY = m.G1
	if aY == J {
		L = g
		N = J
		goto d
	}
	K = aX
	goto s
t:
	m.G0 = e + 16
	m.StepsLeft = b
	return K
}
func Fn3774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, g, ae, af, ag, ah, D, d, f, h, ai, aj int32
	var ak, al, am, an, ao, r, ap, i, aq, ar, as, E, s, at, au, av int32
	var aw, ax, j, ay, az, aA, aB, e, k, F, t, aC, aD, aE, aF, aG int32
	var aH, aI, u, aJ, aK, l, aL, G, aM, aN, c, aO, v, aP, aQ, H int32
	var aR, aS, I, aT, J, K, L, aU, aV, aW, aX, aY, aZ, n, a0, a1 int32
	var a2, w, a3, N, o, a4, x, y, a5, z, O, A, P, a6, p, a7 int32
	var B, a8, a9, Q, ba, R, bb, S, C, T, bc, U, bd, be, V, W int32
	var X, Y, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	Z = m.G1
	if Z == 2 {
		goto g
	}
	D = l0
	d = l1
	f = l2
	h = l3
h:
	ai = m.G1
	if ai == 2 {
		goto i
	}
	r = 0
j:
	ap = m.G1
	if ap != 0 {
		goto k
	}
	i = 2
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
n:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(r == E) != 0 {
		goto o
	}
	N = i
p:
	o = N
c:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	C = d
	T = f
r:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	D = ae
	d = af
	f = ag
	h = ah
	goto h
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = b
	return 0
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	r = ao
	goto j
k:
	i = D
	goto l
m:
	switch f {
	case 0:
		o = i
		goto c
	case 1:
		goto v
	default:
	}
	goto n
v:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	o = ar
	goto c
o:
	s = 0
	at = m.G1
	if at == 2 {
		goto w
	}
	e = f
	k = h
	F = s
	t = s
x:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	u = s
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	l = F
B:
	aL = m.G1
	G = 0
	if base.B2i32(aL == G)|base.B2i32(u == G) != 0 {
		goto C
	}
	c = l
D:
	aO = m.G1
	if aO != 0 {
		goto E
	}
	v = base.B2i32(e <= 0)
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
H:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
a:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = m.G1
	if a3 == 1 {
		V = i
		W = d
		X = f
		Y = 0
		goto d
	}
	N = w
	goto p
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ay
	k = aB
	F = az
	t = aA
	goto x
e:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = L
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	w = 0
	goto b
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto z
A:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aK
	goto B
C:
	m.StepsLeft = b - 1
	aM = Fn3063(m, l, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		J = l
		K = t
		L = 0
		goto e
	}
	c = aM
	goto D
E:
	v = t
	goto F
G:
	if v != 0 {
		goto a
	}
	if k == 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, k, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		J = c
		K = v
		L = H
		goto e
	}
	goto J
K:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-4161537 | e<<15
	w = c
	goto b
L:
	w = c
	goto b
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&2048 != 0 {
		goto M
	}
	y = 0
	a5 = m.G0
	z = a5 - 16
	m.G0 = z
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	if O == y {
		goto N
	}
	p = O
O:
	if p != 0 {
		goto P
	}
Q:
	B = p
f:
	m.StepsLeft = b - 1
	a8 = Fn4448(m, B)
	a = m.M
	b = m.StepsLeft
	Q = a8
R:
	m.StepsLeft = b - 1
	Fn4543(m, Q, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + 16
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	R = ba
S:
	if R&8192 != 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d+20)))
	S = bb
U:
	C = S
	T = x
	goto r
M:
	R = x
	goto S
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(p+328)))
	Q = a9
	goto R
N:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if P == 0 {
		B = y
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	p = a6
	goto O
P:
	a7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a7 == 0 {
		goto V
	}
	goto Q
T:
	S = d + 12
	goto U
s:
	m.StepsLeft = b - 1
	Fn3793(m, o, C)
	a = m.M
	b = m.StepsLeft
	U = 1
	bd = m.G1
	if bd == U {
		V = o
		W = C
		X = T
		Y = U
		goto d
	}
	goto t
u:
	m.StepsLeft = b
	return 2
}
func Fn3814(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, d, D, E, F, G, i, j, o, p, H int32
	var I, J, K, L, N, O, k, P, Q, q, R, l, c, S, T, e int32
	var U, r, s, V, W, f, X, t, Y, u, n, Z, aa, v, ab, w int32
	var x, ac, ad, ae, af, ag, ah, g, ai, aj, ak int32
	h = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	i = l0
	j = 1
	o = h
	p = h
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	k = h
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	l = o
	c = p
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	e = j
i:
	U = m.G1
	r = 0
	if base.B2i32(U == r)|base.B2i32(k == r) != 0 {
		goto j
	}
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	f = e
m:
	X = m.G1
	if X == 0 {
		goto n
	}
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	v = f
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
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = E
	j = D
	o = G
	p = F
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
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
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
	k = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	l = q + 49372
	c = R
	goto g
h:
	if c != 0 {
		f = j
		goto m
	}
	T = *(*int32)(unsafe.Add(a, _consts[48]))
	e = T
	goto i
j:
	s = 0
	m.StepsLeft = b - 1
	Fn3993(m, e, 16831253, s)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		w = e
		x = s
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = t
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	goto o
p:
	u = 0
	n = 1
	m.StepsLeft = b - 1
	Z = Fn3802(m, c, f, i, u, u, n)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == n {
		w = f
		x = n
		goto a
	}
	v = Z
	goto q
r:
	m.StepsLeft = b
	return v
}
func Fn3888(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, g, H, I, ao, ap, aq int32
	var ar, as, at, au, h, av, aw, s, J, ax, t, K, ay, az, i, e int32
	var aA, L, aB, N, u, aC, aD, aE, aF, aG, O, aH, aI, j, v, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, P, Q, aR, aS, R, aT, aU, aV, aW int32
	var aX, aY, aZ, S, a0, a1, a2, T, a3, w, a4, f, a5, k, a6, x int32
	var a7, a8, a9, ba, bb, l, bc, bd, be, bf, d, n, U, y, bg, bh int32
	var bi, bj, bk, bl, bm, z, bn, bo, o, bp, V, bq, br, c, bs, A int32
	var bt, bu, W, bv, bw, X, bx, Y, Z, aa, by, bz, bA, bB, bC, bD int32
	var p, bE, bF, bG, B, ab, bH, C, bI, ac, ad, bJ, bK, ae, af, bL int32
	var D, E, F, bM, bN, bO, bP, bQ, bR, G, bS, bT, bU int32
	q = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	g = l0
	H = q
	I = q
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	h = q
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	i = H
	e = I
k:
	aA = m.G1
	if i != 0 {
		goto l
	}
	L = 1
m:
	if L != 0 {
		goto n
	}
	f = g
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	k = i
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	C = k
s:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	ae = f
u:
	af = ae
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = al
	H = an
	I = am
	goto g
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = e
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	m.StepsLeft = b
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	h = au
	goto i
j:
	aw = m.G0
	s = 16
	J = aw - s
	m.G0 = J
	ax = m.G0
	t = ax - s
	m.G0 = t
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
	ay = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b - 1
	az = Fn8588(m, ay)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + s
	i = base.B2i32(base.B2i32(az != 0) == 0)
	e = J
	goto k
l:
	L = aA
	goto m
n:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(h == N) != 0 {
		goto x
	}
	w = g
y:
	a4 = m.G1
	if a4 == 0 {
		af = w
		goto v
	}
	f = w
	goto o
x:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto z
	}
	j = u
	v = u
A:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto B
	}
	P = u
C:
	if base.B2i32(aJ == 0)|base.B2i32(P == 0) != 0 {
		goto D
	}
	R = j
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = m.G1
	if a3 == 1 {
		D = g
		E = i
		F = 0
		goto a
	}
	w = T
	goto y
z:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = aH
	v = aI
	goto A
G:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	T = 0
	goto d
B:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = aQ
	goto C
D:
	Q = 0
	m.StepsLeft = b - 1
	aR = Fn8697(m, j, v, Q)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto G
	}
	R = aR
	goto E
F:
	T = R
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	k = e + 12
	goto q
r:
	x = 0
	a7 = m.G1
	if a7 == 2 {
		goto H
	}
	d = 1
	n = k
	U = x
	y = x
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	z = x
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	o = U
M:
	bp = m.G1
	V = 0
	if base.B2i32(bp == V)|base.B2i32(z == V) != 0 {
		goto N
	}
	c = o
O:
	bs = m.G1
	if bs != 0 {
		goto P
	}
	A = base.B2i32(d <= 0)
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
S:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(z == 1) != 0 {
		goto T
	}
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
b:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = 1
	bH = m.G1
	if bH == ab {
		D = f
		E = k
		F = ab
		goto a
	}
	C = B
	goto s
H:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bc
	n = bf
	U = bd
	y = be
	goto I
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aa
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	B = 0
	goto c
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	z = bm
	goto K
L:
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bo
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn3063(m, o, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Y = o
		Z = y
		aa = 0
		goto e
	}
	c = bq
	goto O
P:
	A = y
	goto Q
R:
	if A != 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, n, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bv = m.G1
	if bv == W {
		Y = c
		Z = A
		aa = W
		goto e
	}
	goto U
V:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X&-4161537 | d<<15
	B = c
	goto c
W:
	B = c
	goto c
t:
	ac = 0
	ad = 1
	m.StepsLeft = b - 1
	bJ = Fn3937(m, f, ac, ac, ad, C, 17966620)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == ad {
		D = f
		E = C
		F = 2
		goto a
	}
	ae = bJ
	goto u
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return af
}
func Fn3913(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, V, W, X, Y, Z, l, aa, ab, ac, c, B, n, ad, ae, af int32
	var ag, ah, ai, aj, e, ak, al, C, o, D, am, an, f, ao, ap, p int32
	var E, aq, F, ar, as, g, at, G, au, H, q, I, av, aw, h, i int32
	var ax, J, r, ay, az, s, aA, d, t, u, aB, K, aC, aD, aE, aF int32
	var aG, aH, aI, L, aJ, aK, aL, aM, aN, aO, aP, N, aQ, aR, j, aS int32
	var O, P, aT, aU, Q, aV, aW, aX, aY, aZ, a0, R, a1, a2, a3, a4 int32
	var a5, S, T, a6, v, a7, a8, a9, U, ba, w, x, y, z, bb, bc int32
	var bd, be, bf, bg, A, bh, bi, bj int32
	k = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	B = k
	n = k
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	e = k
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	f = B
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	h = f
	i = n
j:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(e == J) != 0 {
		goto k
	}
	s = c
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	d = s
	t = h
	u = i
n:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	v = t
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
	U = d
r:
	ba = m.G1
	if ba == 0 {
		goto s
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
	l = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aa
	B = ac
	n = ab
	goto d
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = z
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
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
	e = aj
	goto f
g:
	al = m.G0
	C = 16
	o = al - C
	m.G0 = o
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	am = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	an = Fn8588(m, am)
	a = m.M
	b = m.StepsLeft
	m.G0 = o + C
	f = base.B2i32(an != 0)
	goto h
i:
	if f != 0 {
		d = c
		t = f
		u = n
		goto n
	}
	ap = m.G0
	p = ap - 16
	m.G0 = p
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	F = Fn8605(m, aq)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto t
	}
	g = 0
u:
	m.G0 = p + 16
	if g&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	at = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	G = at
w:
	au = m.G0
	H = 16
	q = au - H
	m.G0 = q
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = I
	av = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	aw = Fn8587(m, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + H
	h = G
	i = aw
	goto j
t:
	ar = *(*int32)(unsafe.Add(a, uint32(F+8)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	g = as
	goto u
v:
	G = g<<8 | 14
	goto w
k:
	r = 0
	m.StepsLeft = b - 1
	ay = Fn3843(m, c, h, r, r, 2181, i)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		w = c
		x = h
		y = i
		z = r
		goto a
	}
	s = ay
	goto l
m:
	m.StepsLeft = b
	return s
o:
	K = 0
	aC = m.G1
	if aC == 2 {
		goto x
	}
	L = K
y:
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	N = K
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	j = L
C:
	aS = m.G1
	O = 0
	if base.B2i32(aS == O)|base.B2i32(N == O) != 0 {
		goto D
	}
	Q = j
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 1
	a6 = m.G1
	if a6 == T {
		w = d
		x = t
		y = u
		z = T
		goto a
	}
	v = S
	goto p
x:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = aI
	goto y
G:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	R = 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + R
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = j
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + R
	S = 0
	goto b
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	N = aP
	goto A
B:
	aR = *(*int32)(unsafe.Add(a, _consts[49]))
	j = aR
	goto C
D:
	P = 0
	m.StepsLeft = b - 1
	aT = Fn6416(m, j, P)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto G
	}
	Q = aT
	goto E
F:
	S = Q
	goto b
q:
	m.StepsLeft = b - 1
	a8 = Fn3946(m, d, v)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = d
		x = v
		y = u
		z = 2
		goto a
	}
	U = a8
	goto r
s:
	m.StepsLeft = b
	return U
}
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ay, az, aA, aB, aC, i, aD, aE, aF, aG, aH, V, s, t, u int32
	var W, aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, X, w, Y, K, aR int32
	var Z, aS, aa, L, aT, aU, aV, aW, aX, ab, aY, aZ, ac, N, a0, a1 int32
	var a2, a3, a4, a5, a6, O, a7, a8, x, a9, ad, ba, bb, j, bc, ae int32
	var bd, be, af, P, bf, bg, ag, bh, bi, ah, ai, aj, bj, bk, bl, bm int32
	var bn, bo, ak, bp, bq, br, al, bs, d, bt, bu, am, bv, y, bw, z int32
	var bx, by, bz, bA, bB, k, bC, bD, bE, bF, bG, c, e, l, an, n int32
	var bH, bI, bJ, bK, bL, bM, bN, o, bO, f, bP, bQ, ao, ap, Q, g int32
	var h, bR, A, R, S, bS, aq, bT, bU, ar, bV, as, bW, at, B, bX int32
	var bY, au, bZ, p, b0, b1, b2, b3, C, D, E, b4, b5, b6, F, G int32
	var H, I, b7, b8, b9, ca, cb, cc, q, cd, ce, cf, av, cg, aw, ch int32
	var ax, T, U, ci, cj, ck, cl, cm, cn, r, co, cp, cq int32
	_ = bg
	J = 0
	ay = m.G1
	if ay == 2 {
		goto i
	}
	V = l0
	s = l1
	t = l2
	u = l3
	W = J
j:
	aI = m.G1
	if aI == 2 {
		goto k
	}
	v = J
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	w = V
	Y = J
	K = W
n:
	aR = m.G1
	Z = 0
	if Y&base.B2i32(aR == Z) == Z {
		goto o
	}
	y = w
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(v == 2) != 0 {
		goto q
	}
	aw = y
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	V = aD
	s = aE
	t = aF
	u = aG
	W = aH
	goto j
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return 0
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(s+8)))
	m.StepsLeft = b - 1
	X = Fn3087(m, t, u)
	a = m.M
	b = m.StepsLeft
	w = X
	Y = base.B2i32(X != 2)
	K = aQ
	goto n
o:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(v == aa) != 0 {
		goto t
	}
	d = w
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(v == 1) != 0 {
		goto x
	}
y:
	y = d
	goto p
t:
	L = 0
	aT = m.G1
	if aT == 2 {
		goto z
	}
	ac = L
	N = L
A:
	a0 = m.G1
	if a0 == 2 {
		goto B
	}
	O = L
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	x = ac
E:
	a9 = m.G1
	ad = 0
	if base.B2i32(a9 == ad)|base.B2i32(O == ad) != 0 {
		goto F
	}
	j = x
G:
	bc = m.G1
	if bc == 0 {
		goto H
	}
	P = N
I:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(O == 1) != 0 {
		goto J
	}
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		T = w
		U = 0
		goto c
	}
	d = al
	goto u
z:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = aY
	N = aZ
	goto A
f:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	al = 0
	goto e
B:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	O = a6
	goto C
D:
	a8 = *(*int32)(unsafe.Add(a, _consts[50]))
	x = a8
	goto E
F:
	m.StepsLeft = b - 1
	ba = Fn4473(m, x, 24, 18081180)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		ah = x
		ai = N
		aj = 0
		goto f
	}
	j = ba
	goto G
H:
	ae = j + 20
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if bd&1 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = be
N:
	P = af
	goto I
M:
	af = ae
	goto N
J:
	m.StepsLeft = b - 1
	bg = Fn7492(m, P, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bh = m.G1
	if bh == ag {
		ah = j
		ai = P
		aj = ag
		goto f
	}
	goto K
L:
	al = j
	goto e
v:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
g:
	goto w
x:
	m.StepsLeft = b - 1
	Fn3075(m, t, u, d)
	a = m.M
	b = m.StepsLeft
	am = 1
	bv = m.G1
	if bv == am {
		T = d
		U = am
		goto c
	}
	goto y
q:
	z = 0
	bx = m.G1
	if bx == 2 {
		goto O
	}
	c = y
	e = K
	l = z
	an = z
	n = z
P:
	bH = m.G1
	if bH == 2 {
		goto Q
	}
	o = z
R:
	bO = m.G1
	if bO != 0 {
		goto S
	}
	f = base.B2i32(c == 0)
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	Q = l
	g = f
	h = n
V:
	bR = m.G1
	if bR == 0 {
		goto W
	}
	S = Q
X:
	bS = m.G1
	aq = 0
	if base.B2i32(bS == aq)|base.B2i32(o == aq) != 0 {
		goto Y
	}
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	ar = S
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	B = ar
ad:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 1) != 0 {
		goto ae
	}
	p = B
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
ah:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(o == 2) != 0 {
		goto ai
	}
a:
	b3 = m.G1
	if b3 == 0 {
		goto aj
	}
	C = p
	D = g
	E = h
d:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 3) != 0 {
		goto ak
	}
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cg = m.G1
	if cg == 1 {
		T = y
		U = 2
		goto c
	}
	aw = av
	goto r
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bC
	e = bG
	l = bD
	an = bE
	n = bF
	goto P
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = I
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	av = 0
	goto h
Q:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	o = bN
	goto R
S:
	f = an
	goto T
U:
	if f != 0 {
		C = l
		D = f
		E = n
		goto d
	}
	if c&3 != 0 {
		C = l
		D = f
		E = n
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ&31 != 12 {
		C = l
		D = f
		E = n
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ap = ao & -2
	Q = ap
	g = ap
	h = ao
	goto V
W:
	A = Q
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18081180 {
		ar = A
		goto ab
	}
	R = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if R != 0 {
		A = R
		goto an
	}
	S = R
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18081180)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		F = S
		G = g
		H = h
		I = 0
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	as = c + 20
	if h&1 != 0 {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bW
ap:
	B = at
	goto ad
ao:
	at = as
	goto ap
ae:
	m.StepsLeft = b - 1
	bY = Fn7500(m, B, e)
	a = m.M
	b = m.StepsLeft
	au = 1
	bZ = m.G1
	if bZ == au {
		F = B
		G = g
		H = h
		I = au
		goto b
	}
	p = bY
	goto af
ag:
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		F = p
		G = g
		H = h
		I = 2
		goto b
	}
	goto a
aj:
	av = base.B2i32(p == 0)
	goto h
ak:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		F = C
		G = D
		H = E
		I = 3
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if aw != 0 {
		goto aq
	}
	ax = 0
ar:
	m.StepsLeft = b
	return ax
aq:
	ax = s
	goto ar
}
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ad, ae, af, ag, ah, f, ai, aj, ak, al, c, g, h, J, am int32
	var an, ao, ap, aq, ar, as, i, at, au, q, e, av, K, r, aw, ax int32
	var ay, az, aA, j, aB, aC, aD, aE, s, t, u, v, aF, aG, aH, aI int32
	var aJ, aK, aL, w, aM, L, aN, aO, d, aP, N, aQ, aR, O, x, aS int32
	var P, aT, aU, Q, R, S, aV, aW, aX, aY, aZ, a0, k, a1, a2, a3 int32
	var T, a4, y, a5, a6, U, a7, l, n, a8, V, a9, ba, bb, bc, bd int32
	var z, be, bf, bg, o, A, B, bh, bi, bj, bk, bl, bm, bn, bo, W int32
	var X, bp, bq, Y, br, bs, bt, bu, bv, bw, bx, C, by, bz, bA, Z int32
	var aa, bB, D, bC, bD, bE, bF, bG, bH, bI, bJ, E, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, ab, bS, bT, bU, bV, bW, bX, bY, ac, bZ, b0, b1 int32
	var b2, b3, b4, b5, F, G, H, b6, b7, b8, b9, ca, cb, p, cc, cd int32
	var ce int32
	I = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	c = l0
	g = l1
	h = l2
	J = I
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	i = I
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	e = J
j:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(i == K) != 0 {
		goto k
	}
	y = g
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	l = c
	n = y
n:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	D = l
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	m.StepsLeft = b
	return
e:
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
	c = ai
	g = al
	h = aj
	J = ak
	goto f
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = H
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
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
	i = as
	goto h
i:
	au = m.G0
	q = au - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	e = q
	goto j
k:
	r = 0
	aw = m.G1
	if aw == 2 {
		goto t
	}
	s = g
	t = h
	u = r
	v = r
u:
	aF = m.G1
	if aF == 2 {
		goto v
	}
	w = r
w:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(w == L) != 0 {
		goto x
	}
	d = v
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	x = u
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto B
	}
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a4 = m.G1
	if a4 == 1 {
		F = c
		G = g
		H = 0
		goto a
	}
	y = T
	goto l
t:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = aB
	t = aE
	u = aC
	v = aD
	goto u
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = S
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	T = 0
	goto b
v:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto w
x:
	m.StepsLeft = b - 1
	aN = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		Q = u
		R = v
		S = 0
		goto c
	}
	d = aN
	goto y
z:
	N = d + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aQ&32 != 0 {
		goto E
	}
	O = N
F:
	x = O
	goto A
E:
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aR
	goto F
B:
	m.StepsLeft = b - 1
	Fn7445(m, d, x, s, t)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		Q = x
		R = d
		S = P
		goto c
	}
	goto C
D:
	T = d
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	if c&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a6 = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	U = a6
H:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	a7 = *(*int32)(unsafe.Add(a, _consts[51]))
	l = e + 8
	n = a7
	goto n
G:
	U = c<<8 | 14
	goto H
o:
	V = 2
	a9 = m.G1
	if a9 == V {
		goto I
	}
	o = V
	A = l
	B = n
J:
	bh = m.G1
	bi = m.G1
	if bi == 2 {
		goto K
	}
	W = 0
L:
	if base.B2i32(bh == 0)|base.B2i32(W == 0) != 0 {
		goto M
	}
	Y = o
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = 1
	bB = m.G1
	if bB == aa {
		F = l
		G = n
		H = aa
		goto a
	}
	D = Z
	goto p
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = be
	A = bf
	B = bg
	goto J
P:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = X
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	Z = 0
	goto d
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	W = bo
	goto L
M:
	X = 0
	m.StepsLeft = b - 1
	bp = Fn6086(m, o, A, B, X)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto P
	}
	Y = bp
	goto N
O:
	Z = Y
	goto d
q:
	bD = m.G1
	if bD == 2 {
		goto Q
	}
	E = D
R:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto S
	}
	ab = 0
T:
	if base.B2i32(bK == 0)|base.B2i32(ab == 0) != 0 {
		goto U
	}
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
X:
	b4 = m.G1
	if b4 == 1 {
		F = D
		G = n
		H = 2
		goto a
	}
	goto r
Q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	E = bJ
	goto R
Y:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ac
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = E
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + ac
	goto X
S:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ab = bR
	goto T
U:
	m.StepsLeft = b - 1
	Fn4134(m, E, 6, 10)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, Y, Z, aa, ab, ac, p, ad, ae, af, e, f, d, ag, ah, ai int32
	var aj, ak, al, am, g, an, C, ao, h, ap, D, E, q, aq, F, G int32
	var ar, as, at, au, av, aw, ax, c, ay, az, aA, aB, aC, aD, aE, H int32
	var aF, I, aG, aH, J, K, aI, L, aJ, aK, N, i, aL, aM, aN, aO int32
	var aP, aQ, O, aR, aS, aT, aU, aV, P, aW, j, aX, aY, k, aZ, a0 int32
	var a1, a2, a3, a4, r, a5, a6, a7, l, s, n, a8, a9, ba, bb, bc int32
	var bd, be, t, bf, Q, bg, bh, bi, R, bj, bk, S, bl, bm, bn, bo int32
	var bp, bq, u, br, bs, bt, T, U, bu, V, v, o, bv, w, W, bw int32
	var X, bx, by, x, y, z, bz, bA, bB, bC, bD, bE, A, bF, bG, bH int32
	_ = bi
	B = 0
	Y = m.G1
	if Y == 2 {
		goto g
	}
	e = l0
	f = l1
	d = l2
h:
	ag = m.G1
	if ag == 2 {
		goto i
	}
	g = B
j:
	an = m.G1
	if an != 0 {
		goto k
	}
	C = base.B2i32(2 <= uint32(e))
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	h = e
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	q = h
p:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(g == F) != 0 {
		goto q
	}
	j = d
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	k = q
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	V = k
v:
	v = V
	o = j
c:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	w = v
	W = o
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e = ad
	f = ae
	d = af
	goto h
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	m.StepsLeft = b
	return 0
i:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto j
k:
	C = B
	goto l
m:
	if C != 0 {
		w = e
		W = d
		goto x
	}
	h = base.B2i32(e == 0)
	goto n
o:
	if h != 0 {
		v = h
		o = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = base.B2i32(d == D)
	if d == D {
		v = E
		o = d
		goto c
	}
	q = E
	goto p
q:
	G = 0
	ar = m.G1
	if ar == 2 {
		goto B
	}
	c = d
C:
	ay = m.G1
	if ay == 2 {
		goto D
	}
	H = G
E:
	aF = m.G1
	if aF != 0 {
		goto F
	}
	I = base.B2i32(c == 0)
G:
	aG = m.G1
	if aG == 0 {
		goto H
	}
I:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(H == L) != 0 {
		goto J
	}
	N = c
K:
	i = N
b:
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
		x = q
		y = d
		z = 0
		goto a
	}
	j = P
	goto r
B:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	c = ax
	goto C
M:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + O
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = c
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + O
	P = 0
	goto d
D:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto E
F:
	I = G
	goto G
H:
	if I != 0 {
		i = c
		goto b
	}
	if c&3 != 0 {
		i = c
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aH & 31
	if int32(1)<<(uint(J)%32)&1098768 != 0 {
		goto N
	}
	K = 0
O:
	if K != 0 {
		i = c
		goto b
	}
	goto I
N:
	K = base.B2i32(uint32(J) <= 20)
	goto O
J:
	m.StepsLeft = b - 1
	aJ = Fn6064(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto M
	}
	N = aJ
	goto K
L:
	P = i
	goto d
s:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	k = aY
	goto t
u:
	a0 = m.G1
	if a0 == 2 {
		goto P
	}
	l = j
	s = 3601
	n = k
Q:
	a8 = m.G1
	if a8 == 2 {
		goto R
	}
	t = 0
S:
	bf = m.G1
	Q = 0
	if base.B2i32(bf == Q)|base.B2i32(t == Q) != 0 {
		goto T
	}
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(t == 1) != 0 {
		goto V
	}
W:
	bk = m.G1
	if bk == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = 1
	bu = m.G1
	if bu == U {
		x = k
		y = j
		z = U
		goto a
	}
	V = T
	goto v
P:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	l = a5
	s = a6
	n = a7
	goto Q
f:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	T = 0
	goto e
R:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	t = be
	goto S
T:
	m.StepsLeft = b - 1
	Fn8498(m, l)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		S = 0
		goto f
	}
	goto U
V:
	m.StepsLeft = b - 1
	bi = Fn8501(m, l, s, n)
	a = m.M
	b = m.StepsLeft
	R = 1
	bj = m.G1
	if bj == R {
		S = R
		goto f
	}
	goto W
X:
	T = n
	goto e
w:
	m.StepsLeft = b
	return o
y:
	X = 1
	m.StepsLeft = b - 1
	Fn8601(m, w, 0, X)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == X {
		x = w
		y = W
		z = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4102(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ar, as, at, au, av, v, aw, ax, ay, w, d, h, az, aA, aB int32
	var aC, aD, aE, aF, e, aG, aH, T, aI, U, x, aJ, aK, aL, aM, aN int32
	var i, aO, aP, aQ, aR, y, z, A, B, aS, aT, aU, aV, aW, aX, aY int32
	var C, aZ, V, a0, a1, c, a2, W, a3, a4, X, D, a5, Y, a6, a7 int32
	var Z, aa, ab, a8, a9, ba, bb, bc, bd, j, be, bf, bg, ac, bh, k int32
	var bi, bj, l, bk, ad, bl, bm, bn, bo, bp, E, bq, br, bs, F, G int32
	var ae, bt, bu, bv, bw, bx, by, bz, H, bA, bB, f, bC, n, o, bD int32
	var af, bE, bF, ag, bG, p, bH, I, bI, bJ, ah, bK, ai, aj, bL, bM int32
	var bN, bO, bP, bQ, J, bR, bS, bT, ak, al, bU, g, bV, bW, q, bX int32
	var bY, bZ, b0, b1, b2, K, b3, b4, b5, r, L, N, b6, b7, b8, b9 int32
	var ca, cb, cc, O, cd, am, ce, cf, cg, an, ch, ci, ao, cj, ck, cl int32
	var cm, cn, co, P, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var Q, cB, cC, cD, cE, cF, cG, cH, cI, ap, cJ, cK, cL, cM, cN, cO int32
	var cP, aq, cQ, cR, cS, cT, cU, cV, cW, s, t, u, cX, cY, cZ, c0 int32
	var c1, c2, R, c3, c4, c5 int32
	_ = cg
	S = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	w = l0
	d = S
	h = 16807526
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	e = S
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
m:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto n
	}
	k = d
o:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	l = h
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	g = k
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	q = l
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	m.StepsLeft = b
	return
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = aw
	d = ay
	h = ax
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = u
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = s
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return
j:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto k
l:
	aH = m.G0
	T = aH - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d
	goto m
n:
	x = 0
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	y = h
	z = d
	A = x
	B = x
B:
	aS = m.G1
	if aS == 2 {
		goto C
	}
	C = x
D:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(C == V) != 0 {
		goto E
	}
	c = B
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	D = A
H:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(C == 1) != 0 {
		goto I
	}
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G1
	if bh == 1 {
		s = d
		t = h
		u = 0
		goto a
	}
	k = ac
	goto o
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = aO
	z = aR
	A = aP
	B = aQ
	goto B
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	ac = 0
	goto b
C:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	C = aY
	goto D
E:
	m.StepsLeft = b - 1
	a0 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		Z = A
		aa = B
		ab = 0
		goto c
	}
	c = a0
	goto F
G:
	W = c + 16
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a3&32 != 0 {
		goto L
	}
	X = W
M:
	D = X
	goto H
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a4
	goto M
I:
	m.StepsLeft = b - 1
	Fn7445(m, c, D, y, z)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		Z = D
		aa = c
		ab = Y
		goto c
	}
	goto J
K:
	ac = c
	goto b
p:
	bj = *(*int32)(unsafe.Add(a, _consts[52]))
	l = bj
	goto q
r:
	ad = 0
	bl = m.G1
	if bl == 2 {
		goto N
	}
	F = l
	G = k
	ae = ad
O:
	bt = m.G1
	if bt == 2 {
		goto P
	}
	H = ad
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	n = G
	o = ae
S:
	bD = m.G1
	af = 0
	if base.B2i32(bD == af)|base.B2i32(H == af) != 0 {
		goto T
	}
	ag = n
U:
	bG = m.G1
	if bG != 0 {
		goto V
	}
	p = o + 8
W:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(H == 1) != 0 {
		goto X
	}
	ah = p
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bU = m.G1
	if bU == al {
		s = k
		t = l
		u = al
		goto a
	}
	g = ak
	goto s
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = bq
	G = bs
	ae = br
	goto O
e:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aj
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = o
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	ak = 0
	goto d
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	H = bz
	goto Q
R:
	bB = m.G0
	f = bB - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bC
	n = f + 8
	o = f
	goto S
T:
	m.StepsLeft = b - 1
	bE = Fn7606(m, n)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ai = n
		aj = 0
		goto e
	}
	ag = bE
	goto U
V:
	p = ag
	goto W
X:
	I = 1
	m.StepsLeft = b - 1
	bI = Fn6087(m, I, p, F)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == I {
		ai = p
		aj = I
		goto e
	}
	ah = bI
	goto Y
Z:
	m.G0 = o + 16
	ak = ah
	goto d
t:
	bW = *(*int32)(unsafe.Add(a, _consts[53]))
	q = bW
	goto u
v:
	bY = m.G1
	if bY == 2 {
		goto aa
	}
	r = g
	L = q
	N = w
ab:
	b6 = m.G1
	if b6 == 2 {
		goto ac
	}
	O = 0
ad:
	cd = m.G1
	am = 0
	if base.B2i32(cd == am)|base.B2i32(O == am) != 0 {
		goto ae
	}
af:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(O == 1) != 0 {
		goto ag
	}
ah:
	ci = m.G1
	if ci == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		s = g
		t = q
		u = 2
		goto a
	}
	goto w
aa:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	r = b3
	L = b4
	N = b5
	goto ab
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ao
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto f
ac:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	O = cc
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8498(m, r)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ao = 0
		goto g
	}
	goto af
ag:
	m.StepsLeft = b - 1
	cg = Fn8501(m, r, L, N)
	a = m.M
	b = m.StepsLeft
	an = 1
	ch = m.G1
	if ch == an {
		ao = an
		goto g
	}
	goto ah
x:
	cu = m.G1
	if cu == 2 {
		goto ai
	}
	Q = g
aj:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto ak
	}
	ap = 0
al:
	if base.B2i32(cB == 0)|base.B2i32(ap == 0) != 0 {
		goto am
	}
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
ap:
	cV = m.G1
	if cV == 1 {
		s = g
		t = q
		u = 3
		goto a
	}
	goto y
ai:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	Q = cA
	goto aj
aq:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aq
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = Q
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aq
	goto ap
ak:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ap = cI
	goto al
am:
	m.StepsLeft = b - 1
	Fn4134(m, Q, 6, 10)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4120(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aj, ak, al, am, an, g, ao, ap, aq, ar, e, f, t, P, as int32
	var at, au, av, aw, ax, ay, u, az, v, aA, h, i, Q, aB, R, aC int32
	var j, w, aD, S, T, aE, aF, aG, aH, aI, x, aJ, aK, aL, k, d int32
	var U, aM, aN, aO, aP, aQ, aR, aS, l, aT, aU, y, c, aV, V, z int32
	var aW, W, aX, aY, n, aZ, a0, a1, o, a2, a3, X, a4, A, a5, p int32
	var B, a6, a7, a8, Y, a9, C, D, E, ba, bb, bc, bd, be, bf, F int32
	var bg, bh, bi, Z, bj, G, bk, bl, aa, H, bm, bn, bo, bp, bq, br int32
	var I, bs, bt, bu, q, J, K, bv, bw, bx, by, bz, bA, bB, L, bC int32
	var ab, bD, bE, N, bF, ac, bG, bH, ad, ae, bI, bJ, bK, bL, bM, bN int32
	var O, bO, bP, bQ, af, bR, bS, ag, ah, ai, bT, bU, bV, bW, bX, bY int32
	var r, bZ, b0, b1 int32
	s = 0
	aj = m.G1
	if aj == 2 {
		goto g
	}
	e = l0
	f = l1
	t = s
	P = s
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	u = s
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	j = t
	w = P
l:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(u == S) != 0 {
		goto m
	}
	G = j
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	H = f
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
r:
	bS = m.G1
	if bS == 0 {
		goto s
	}
	m.StepsLeft = b
	return
g:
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
	e = ao
	f = ar
	t = ap
	P = aq
	goto h
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ai
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = w
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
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
	u = ay
	goto j
k:
	v = 0
	if e == v {
		h = v
		goto c
	}
	if e&3 != 0 {
		h = v
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	h = base.B2i32(aA&31 == 3)
c:
	i = t << 2 & 12
	if h != 0 {
		goto t
	}
	Q = i + 17967620
u:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if h != 0 {
		goto v
	}
	R = i + 17967588
w:
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aC
	w = aB
	goto l
t:
	Q = i + 17967636
	goto u
v:
	R = i + 17967604
	goto w
m:
	T = 0
	aE = m.G1
	if aE == 2 {
		goto x
	}
	k = w
	d = j
	U = T
y:
	aM = m.G1
	if aM == 2 {
		goto z
	}
	l = T
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	c = U
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	z = k
E:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(l == W) != 0 {
		goto F
	}
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	n = z
d:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	o = n
J:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 1) != 0 {
		goto K
	}
	A = o
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	p = A
	B = d
N:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
	Y = p
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G1
	if bj == 1 {
		ag = f
		ah = j
		ai = 0
		goto b
	}
	G = Z
	goto n
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = aJ
	d = aL
	U = aK
	goto y
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = E
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto e
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = aS
	goto A
B:
	aU = m.G0
	y = aU - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1610612736
	c = y
	goto C
D:
	if k != 0 {
		n = k
		goto d
	}
	V = 17013876
	if d == 0 {
		n = V
		goto d
	}
	z = V
	goto E
F:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		C = z
		D = d
		E = 0
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(a1)
	o = c + 4
	goto J
K:
	m.StepsLeft = b - 1
	a3 = Fn7529(m, o)
	a = m.M
	b = m.StepsLeft
	X = 1
	a4 = m.G1
	if a4 == X {
		C = o
		D = d
		E = X
		goto a
	}
	A = a3
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	p = c + 4
	B = c + 30
	goto N
O:
	m.StepsLeft = b - 1
	a7 = Fn7513(m, 18726576, p, B)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		C = p
		D = B
		E = 2
		goto a
	}
	Y = a7
	goto P
Q:
	m.G0 = c + 32
	Z = Y
	goto e
o:
	if f&1 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bl = Fn7945(m, f)
	a = m.M
	b = m.StepsLeft
	aa = bl
S:
	H = aa
	goto p
R:
	aa = f<<8 | 14
	goto S
q:
	bn = m.G1
	if bn == 2 {
		goto T
	}
	q = G
	J = e
	K = H
U:
	bv = m.G1
	if bv == 2 {
		goto V
	}
	L = 0
W:
	bC = m.G1
	ab = 0
	if base.B2i32(bC == ab)|base.B2i32(L == ab) != 0 {
		goto X
	}
	N = q
Y:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(L == 1) != 0 {
		goto Z
	}
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
ac:
	af = 1
	bR = m.G1
	if bR == af {
		ag = H
		ah = G
		ai = af
		goto b
	}
	goto r
T:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = bs
	J = bt
	K = bu
	goto U
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ad
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	goto ac
V:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	L = bB
	goto W
X:
	m.StepsLeft = b - 1
	bD = Fn4032(m, q, J, K)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ad = q
		ae = 0
		goto f
	}
	N = bD
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4122(m, N)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bG = m.G1
	if bG == ac {
		ad = N
		ae = ac
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4179(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aJ, aK, aL, aM, aN, j, aO, aP, aQ, aR, E, k, l, n, aS int32
	var aT, aU, aV, aW, aX, aY, o, aZ, Z, c, a0, a1, a2, a3, a4, aa int32
	var a5, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, ad, be, bf, F, p int32
	var bg, bh, ae, af, ag, q, G, ah, ai, bi, H, aj, bj, ak, I, J int32
	var bk, al, am, bl, bm, r, bn, bo, bp, bq, br, bs, bt, an, bu, bv int32
	var bw, ao, bx, s, by, d, bz, bA, bB, bC, bD, e, bE, bF, bG, bH int32
	var bI, ap, aq, ar, K, t, bJ, bK, bL, bM, bN, bO, bP, u, bQ, bR int32
	var as, bS, bT, f, v, w, bU, at, bV, au, bW, bX, L, bY, x, bZ int32
	var av, y, b0, b1, aw, b2, g, b3, ax, ay, N, O, b4, b5, b6, az int32
	var b7, aA, b8, P, Q, R, S, b9, ca, cb, cc, cd, ce, h, cf, cg int32
	var ch, aB, aC, ci, z, cj, ck, T, aD, A, aE, aF, cl, aG, B, C int32
	var cm, aH, cn, co, cp, aI, cq, U, V, W, X, Y, cr, cs, ct, cu int32
	var cv, cw, D, cx, cy, cz int32
	i = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	E = l0
	k = i
	l = i
	n = i
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	o = i
i:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(o == Z) != 0 {
		goto j
	}
	s = E
k:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 1) != 0 {
		goto l
	}
	z = k
m:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto n
	}
	T = base.B2i32(s == 0)
o:
	if T != 0 {
		goto p
	}
	aD = 1
q:
	if aD != 0 {
		goto r
	}
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = aO
	k = aR
	l = aP
	n = aQ
	goto g
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = Y
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(D))) = U
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = X
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	o = aY
	goto i
j:
	c = 0
	a0 = m.G1
	if a0 == 2 {
		goto u
	}
	ab = c
	ac = c
v:
	a7 = m.G1
	if a7 == 2 {
		goto w
	}
	ad = c
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	ag = c
	q = ab
	G = ac
	ah = c
	ai = c
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	J = q
B:
	bk = m.G1
	al = 0
	if base.B2i32(bk == al)|base.B2i32(ad == al) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	r = J
b:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		U = E
		V = k
		W = l
		X = n
		Y = 0
		goto a
	}
	s = ao
	goto k
u:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a6
	ac = a5
	goto v
G:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = am
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = J
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	ao = 0
	goto d
w:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = bd
	goto x
y:
	bf = m.G0
	F = bf - 16
	m.G0 = F
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ae = bg + bh<<2
	af = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ag = af
	q = 0
	G = F
	ah = ae
	ai = base.B2i32(uint32(ae) <= uint32(af))
	goto z
A:
	if ai != 0 {
		r = q
		goto b
	}
	H = ag
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bj&128 == 0 {
		goto I
	}
	ak = H + 28
	if uint32(ak) < uint32(ah) {
		H = ak
		goto H
	}
	r = q
	goto b
I:
	m.StepsLeft = b - 1
	I = Fn8607(m, aj)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		r = I
		goto b
	}
	J = I
	goto B
C:
	am = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, am)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = G + 16
	ao = r
	goto d
l:
	d = 0
	bz = m.G1
	if bz == 2 {
		goto J
	}
	ap = d
	aq = d
	ar = d
	K = d
	t = d
K:
	bJ = m.G1
	if bJ == 2 {
		goto L
	}
	u = d
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	f = ap
	v = aq
	w = ar
O:
	bU = m.G1
	if v != 0 {
		goto P
	}
	at = 1
Q:
	if at != 0 {
		goto R
	}
	x = f
S:
	bZ = m.G1
	if bZ == 0 {
		goto T
	}
	y = v
U:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(u == 1) != 0 {
		goto V
	}
	g = x
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	N = y
	O = t
Y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(u == 2) != 0 {
		goto Z
	}
	az = K
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
ac:
	aA = g
ad:
	b8 = m.G1
	if b8 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	ci = m.G1
	if ci == aC {
		U = s
		V = k
		W = l
		X = n
		Y = aC
		goto a
	}
	z = aB
	goto m
J:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = bE
	aq = bF
	ar = bG
	K = bI
	t = bH
	goto K
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = S
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 20
	aB = 0
	goto e
L:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	u = bP
	goto M
N:
	bR = m.G0
	as = bR - 16
	m.G0 = as
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	bT = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	f = bS
	v = base.B2i32(bT == 0)
	w = as
	goto O
P:
	at = bU
	goto Q
R:
	bV = m.G1
	au = 0
	if base.B2i32(bV == au)|base.B2i32(u == au) != 0 {
		goto af
	}
	L = f
ag:
	bY = m.G1
	if bY == 0 {
		aA = L
		goto ad
	}
	x = L
	goto S
af:
	m.StepsLeft = b - 1
	bW = Fn4463(m, f, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		P = f
		Q = v
		R = t
		S = 0
		goto c
	}
	L = bW
	goto ag
T:
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = av
	y = av
	goto U
V:
	m.StepsLeft = b - 1
	b1 = Fn4462(m, y, x, 7, 24)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b2 = m.G1
	if b2 == aw {
		P = x
		Q = y
		R = t
		S = aw
		goto c
	}
	g = b1
	goto W
X:
	ax = g + 20
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = g + 12
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	N = ax
	O = ay
	goto Y
Z:
	m.StepsLeft = b - 1
	b5 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		P = g
		Q = N
		R = O
		S = 2
		goto c
	}
	az = b5
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	goto ac
ae:
	m.G0 = w + 16
	aB = aA
	goto e
n:
	T = l
	goto o
p:
	aD = cj
	goto q
r:
	A = s
	aE = T
	aF = n
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	B = aE
	C = aF
aj:
	cm = m.G1
	aH = 0
	if C&base.B2i32(cm == aH) == aH {
		goto ak
	}
al:
	cp = m.G1
	if cp == 0 {
		goto am
	}
an:
	goto s
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = aG
	C = base.B2i32(aG == 2)
	goto aj
ak:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 2) != 0 {
		goto ao
	}
ap:
	goto al
ao:
	m.StepsLeft = b - 1
	Fn4734(m, B, 2319, z)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		U = A
		V = z
		W = B
		X = C
		Y = 2
		goto a
	}
	goto ap
am:
	aI = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if aI != 0 {
		A = aI
		aE = B
		aF = C
		goto ah
	}
	goto an
t:
	m.StepsLeft = b
	return z
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, X, Y, Z, aa, ab, i, ac, ad, ae, af, s, t, I, J, ag int32
	var ah, ai, aj, ak, al, am, u, an, ao, v, K, ap, aq, e, j, ar int32
	var as, at, L, k, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, g int32
	var d, N, O, w, aE, aF, aG, aH, aI, aJ, aK, l, aL, aM, P, aN int32
	var aO, x, c, aP, n, aQ, Q, aR, aS, o, aT, aU, p, aV, aW, R int32
	var aX, y, aY, aZ, a0, z, A, B, a1, S, a2, a3, a4, C, D, E int32
	var F, G, a5, a6, a7, a8, a9, ba, h, bb, bc, bd, be, q, bf, bg int32
	var T, bh, U, bi, V, W, bj, bk, bl, bm, bn, bo, r, bp, bq, br int32
	_ = a2
	H = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	s = l0
	t = l1
	I = l2
	J = H
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	u = H
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	e = I
	j = J
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(u == L) != 0 {
		goto m
	}
n:
	q = j
o:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	U = q
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	s = ac
	t = ad
	I = ae
	J = af
	goto f
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = W
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	m.StepsLeft = b
	return 0
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	u = am
	goto h
i:
	ao = m.G0
	v = ao - 16
	m.G0 = v
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	ap = *(*int32)(unsafe.Add(a, uint32(K+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+156)))
	e = v
	j = aq
	goto j
k:
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 16885233
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[36]))
	q = as
	goto o
m:
	k = 0
	au = m.G1
	if au == 2 {
		goto s
	}
	g = 16879034
	d = e
	N = k
	O = k
	w = k
t:
	aE = m.G1
	if aE == 2 {
		goto u
	}
	l = k
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	x = N
	c = O
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	n = x
z:
	aQ = m.G1
	Q = 0
	if base.B2i32(aQ == Q)|base.B2i32(l == Q) != 0 {
		goto A
	}
	o = n
B:
	aT = m.G1
	if aT == 0 {
		goto C
	}
	p = w
D:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	y = d
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	z = g
	A = y
	B = o
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
c:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
d:
	be = m.G1
	if be == 1 {
		V = j
		W = 0
		goto b
	}
	goto n
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = az
	d = aD
	N = aA
	O = aB
	w = aC
	goto t
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = G
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	goto d
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto v
w:
	aM = m.G0
	P = aM - 16
	m.G0 = P
	m.StepsLeft = b - 1
	aN = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = base.B2i32(aO&-3 == 0)
	c = P
	goto x
y:
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	n = c + 8
	goto z
A:
	m.StepsLeft = b - 1
	aR = Fn8830(m, n)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		C = g
		D = d
		E = n
		F = w
		G = 0
		goto a
	}
	o = aR
	goto B
C:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = aU
	goto D
E:
	m.StepsLeft = b - 1
	aW = Fn4000(m, 0, o, p, g, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	aX = m.G1
	if aX == R {
		C = g
		D = d
		E = o
		F = p
		G = R
		goto a
	}
	y = aW
	goto F
G:
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
	z = aZ
	A = a0
	B = c + 12
	goto H
I:
	S = 1
	m.StepsLeft = b - 1
	a2 = Fn8712(m, z, A, S, B)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == S {
		C = z
		D = A
		E = B
		F = p
		G = 2
		goto a
	}
	goto c
J:
	m.G0 = c + 16
	goto d
p:
	m.StepsLeft = b - 1
	bg = Fn4170(m, s, t, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	bh = m.G1
	if bh == T {
		V = q
		W = T
		goto b
	}
	U = bg
	goto q
r:
	m.G0 = e + 16
	m.StepsLeft = b
	return U
}
func Fn4222(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak int32
	var g, al, u, am, an, C, D, E, v, ao, F, ap, aq, j, ar, as int32
	var at, au, av, k, aw, ax, ay, az, d, e, h, G, aA, aB, aC, aD int32
	var aE, aF, aG, w, aH, f, aI, aJ, H, I, J, l, n, aK, x, K int32
	var aL, L, aM, aN, aO, N, aP, O, o, p, aQ, aR, y, aS, P, aT int32
	var aU, Q, R, S, T, aV, aW, aX, aY, aZ, a0, q, a1, a2, a3, U int32
	var V, a4, z, a5, a6, r, a7, a8, a9, A, ba, i, bb, bc, bd, s int32
	var t, be, bf, bg, bh, bi, W, bj, bk, bl, bm, bn int32
	B = 0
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
	g = B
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
		i = c
		goto b
	}
	if c&3 != 0 {
		i = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		i = c
		goto b
	}
	D = base.B2i32(C&16415 != 16389)
m:
	if D != 0 {
		goto n
	}
	E = 1
o:
	v = 0
	ao = m.G1
	if base.B2i32(ao == v)|base.B2i32(g == v) != 0 {
		goto p
	}
	F = v
q:
	if F != 0 {
		goto r
	}
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	z = c
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	r = z
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	A = r
y:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	i = A
b:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
B:
	bd = m.G1
	if bd == 0 {
		goto C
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
	g = ak
	goto i
j:
	u = B
	goto k
l:
	D = u
	goto m
n:
	E = am
	goto o
p:
	F = E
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
	j = 0
	ar = m.G1
	if ar == 2 {
		goto D
	}
	d = c
	e = 17967856
	h = j
	G = j
E:
	aA = m.G1
	if aA == 2 {
		goto F
	}
	w = j
G:
	aH = m.G1
	if aH != 0 {
		goto H
	}
	f = base.B2i32(d == 0)
I:
	aI = m.G1
	if aI == 0 {
		goto J
	}
	J = j
	l = h
	n = f
K:
	aK = m.G1
	if aK == 0 {
		goto L
	}
M:
	aL = m.G1
	L = 0
	if base.B2i32(aL == L)|base.B2i32(w == L) != 0 {
		goto N
	}
O:
	aN = m.G1
	if aN == 0 {
		goto P
	}
Q:
	aO = m.G1
	if aO == 0 {
		goto R
	}
	o = l
	p = n
c:
	aQ = m.G1
	if aQ == 0 {
		goto S
	}
	y = e
T:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto U
	}
V:
	aU = m.G1
	if aU == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	a4 = m.G1
	if a4 == V {
		s = c
		t = V
		goto a
	}
	z = U
	goto u
D:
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
	d = aw
	e = ax
	h = az
	G = ay
	goto E
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = T
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	U = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = aG
	goto G
H:
	f = G
	goto I
J:
	if f != 0 {
		o = h
		p = f
		goto c
	}
	if d&3 != 0 {
		o = h
		p = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ&31 != 12 {
		o = h
		p = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = H & -2
	J = I
	l = H
	n = I
	goto K
L:
	x = J
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == x {
		goto Q
	}
	K = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if K != 0 {
		x = K
		goto X
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, n, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		Q = e
		R = l
		S = n
		T = 0
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	N = d + 20
	if l&1 != 0 {
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aP
Z:
	U = O
	goto d
Y:
	O = N
	goto Z
S:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aR
	goto T
U:
	m.StepsLeft = b - 1
	Fn4020(m, d, y)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		Q = y
		R = o
		S = p
		T = P
		goto e
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	r = a6
	goto w
x:
	m.StepsLeft = b - 1
	a8 = Fn4238(m, r, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		s = r
		t = 2
		goto a
	}
	A = a8
	goto y
z:
	m.StepsLeft = b
	return A
A:
	m.StepsLeft = b - 1
	Fn4103(m, i)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		s = i
		t = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4332(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, U, V, W, X, Y, h, Z, aa, ab, x, i, y, ac, ad, ae int32
	var af, ag, ah, ai, o, aj, ak, z, f, g, al, A, am, an, p, ao int32
	var q, ap, B, aq, C, ar, as, at, au, av, r, aw, D, ax, ay, az int32
	var aA, aB, aC, aD, E, aE, F, aF, j, aG, G, H, aH, aI, b, aJ int32
	var I, J, K, aK, L, aL, aM, aN, aO, aP, aQ, aR, s, aS, aT, aU int32
	var t, N, aV, O, k, aW, P, Q, aX, aY, aZ, a0, a1, a2, l, a3 int32
	var a4, a5 int32
	var a6, u, n, v, a7, a8, e, R, S, d, T int64
	w = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	x = l0
	i = l1
	y = w
	u = 0
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	o = w
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	f = x
	g = y
i:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(o == A) != 0 {
		goto j
	}
	p = i
k:
	ao = m.G1
	if ao != 0 {
		goto l
	}
	q = base.B2i32(p < 0)
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	v = u
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	O = g
q:
	k = O
a:
	aW = m.G1
	if aW == 0 {
		goto r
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
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = Z
	i = ab
	y = aa
	u = a6
	goto e
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = Q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = T
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	m.StepsLeft = c
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = ai
	goto g
h:
	ak = m.G0
	z = ak - 144
	m.G0 = z
	f = z
	g = 2
	goto i
j:
	m.StepsLeft = c - 1
	am = Fn4289(m, i, f)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		P = i
		T = u
		Q = 0
		goto c
	}
	p = am
	goto k
l:
	q = p
	goto m
n:
	if q != 0 {
		k = g
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if n == 0 {
		k = g
		goto a
	}
	if !(uint64(n+1073741824) <= 2147483647) {
		v = n
		goto o
	}
	B = 1
	k = base.I32_wrap_i64(n)<<(uint(B)%32) | B
	goto a
p:
	C = 0
	ar = m.G1
	if ar == 2 {
		goto s
	}
	e = v
	D = C
	R = 0
t:
	ax = m.G1
	if ax == 2 {
		goto u
	}
	E = C
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	j = D
	d = R
x:
	aG = m.G1
	G = 0
	if base.B2i32(aG == G)|base.B2i32(E == G) != 0 {
		goto y
	}
	b = j
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = 1
	aV = m.G1
	if aV == N {
		P = q
		T = v
		Q = N
		goto c
	}
	O = t
	goto q
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	a7 = *(*int64)(unsafe.Add(a, uint32(r)))
	a8 = *(*int64)(unsafe.Add(a, uint32(r)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = a7
	D = aw
	R = a8
	goto t
B:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = d
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	t = 0
	goto b
u:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	E = aD
	goto v
w:
	if !(uint64(e+1073741824) <= 2147483647) {
		S = e >> 63
		aF = *(*int32)(unsafe.Add(a, _consts[10]))
		j = aF
		d = S ^ e - S
		goto x
	}
	F = 1
	t = base.I32_wrap_i64(e)<<(uint(F)%32) | F
	goto b
y:
	H = 1
	m.StepsLeft = c - 1
	aH = Fn3252(m, j, 2, H)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == H {
		goto B
	}
	b = aH
	goto z
A:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I&16384 != 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = d
	if 4294967296 <= uint64(d) {
		goto D
	}
	L = base.B2i32(base.I32_wrap_i64(d) != 0)
E:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = L
F:
	if e < 0 {
		goto G
	}
H:
	t = b
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = d
	if base.I32_wrap_i64(d) != 0 {
		goto I
	}
	J = 0
J:
	if 4294967296 <= uint64(d) {
		goto K
	}
	K = J
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = I&-16744449 | K
	goto F
I:
	J = 32768
	goto J
K:
	K = 65536
	goto L
D:
	L = 2
	goto E
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL & -8193
	goto H
r:
	m.G0 = f + 144
	m.StepsLeft = c
	return k
}
func Fn4513(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, e, D, E, F, G, H, f, c, k, p int32
	var q, I, J, K, L, N, O, P, l, Q, r, R, d, i, S, T int32
	var j, U, s, V, W, t, X, Y, Z, n, o, aa, u, ab, ac, v int32
	var w, x, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	f = l0
	c = l1
	k = h
	p = h
	q = h
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	l = h
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	d = p
	i = q
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	j = f
j:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(l == s) != 0 {
		goto k
	}
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	t = j
n:
	X = m.G1
	if X == 0 {
		goto o
	}
	n = t
	o = k
p:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
r:
	ac = m.G1
	if ac == 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 20
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = D
	c = E
	k = H
	p = F
	q = G
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = b
	return
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	l = P
	goto f
g:
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	d = R
	i = r
	goto h
i:
	if d != 0 {
		t = f
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	j = T
	goto j
k:
	m.StepsLeft = b - 1
	Fn4512(m, j, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		v = j
		w = k
		x = 0
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Z
	o = Y
	goto p
q:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, c, n)
	a = m.M
	b = m.StepsLeft
	u = 1
	ab = m.G1
	if ab == u {
		v = n
		w = o
		x = u
		goto b
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	goto a
}
func Fn4619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, d, N, O, P, Q, R, S, f, k, l int32
	var n, x, y, T, U, V, W, X, Y, Z, o, aa, ab, p, c, q int32
	var ac, z, ad, ae, r, af, ag, s, ah, A, ai, aj, ak, al, am, g int32
	var an, ao, ap, aq, t, u, h, B, ar, as, at, au, av, aw, ax, C int32
	var ay, az, v, w, aA, D, aB, aC, aD, aE, aF, aG, aH, aI, aJ, i int32
	var aK, aL, aM, E, aN, aO, F, G, aP, aQ, aR, aS, aT, aU, e, aV int32
	var aW, aX int32
	_ = aB
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	f = l0
	k = l1
	l = l2
	n = l3
	x = j
	y = j
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = j
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	c = x
	q = y
h:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(o == z) != 0 {
		goto i
	}
	r = f
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	s = r
l:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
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
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = N
	k = S
	l = O
	n = P
	x = Q
	y = R
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = G
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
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
	o = Z
	goto f
g:
	ab = m.G0
	p = ab - 272
	m.G0 = p
	c = p
	q = p + 16
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn4603(m, q, 256, f)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		F = f
		G = 0
		goto a
	}
	r = ad
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	ag = *(*int32)(unsafe.Add(a, _consts[56]))
	s = ag
	goto l
m:
	A = 0
	ai = m.G1
	if ai == 2 {
		goto q
	}
	t = s
	u = 17000293
	h = c
	B = A
r:
	ar = m.G1
	if ar == 2 {
		goto s
	}
	C = A
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	w = B
v:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(C == D) != 0 {
		goto w
	}
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = 1
	aN = m.G1
	if aN == E {
		F = s
		G = E
		goto a
	}
	goto n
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
	t = an
	u = ao
	h = ap
	B = aq
	goto r
z:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
	goto b
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	C = ax
	goto t
u:
	az = m.G0
	v = az - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	w = v
	goto v
w:
	m.StepsLeft = b - 1
	aB = Fn9677(m, t, u, h)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto z
	}
	goto x
y:
	m.G0 = w + 16
	goto b
o:
	m.G0 = c + 272
	goto p
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, B, C, D, E, d, F, G, H, I, J, g, j, c, r int32
	var s, K, L, N, O, P, Q, R, k, S, T, U, h, l, V, t int32
	var W, X, e, Y, Z, n, aa, ab, ac, i, o, ad, ae, u, af, v int32
	var p, ag, w, x, y, z, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	q = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	g = l0
	j = l1
	c = l2
	r = l3
	s = q
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = q
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	h = r
	l = s
h:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(k == t) != 0 {
		goto i
	}
	e = g
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	n = h
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	i = e
	o = c
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	v = i
p:
	p = v
a:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = F
	j = J
	c = G
	r = H
	s = I
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = U
	l = T
	goto h
i:
	m.StepsLeft = b - 1
	W = m.T0[l].(func(*base.Module, int32, int32) int32)(m, g, h)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = g
		x = c
		y = h
		z = 0
		goto b
	}
	e = W
	goto j
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	n = Z
	goto l
m:
	if n != 0 {
		p = e
		goto a
	}
	if e != 0 {
		p = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ab
	o = ac
	goto n
o:
	m.StepsLeft = b - 1
	ae = m.T0[o].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	b = m.StepsLeft
	u = 1
	af = m.G1
	if af == u {
		w = i
		x = o
		y = n
		z = u
		goto b
	}
	v = ae
	goto p
q:
	m.StepsLeft = b
	return p
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, B, C, D, E, d, F, G, H, I, J, g, j, c, r int32
	var s, K, L, N, O, P, Q, R, k, S, T, U, h, l, V, t int32
	var W, X, e, Y, Z, n, aa, ab, ac, i, o, ad, ae, u, af, v int32
	var p, ag, w, x, y, z, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	q = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	g = l0
	j = l1
	c = l2
	r = l3
	s = q
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = q
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	h = r
	l = s
h:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(k == t) != 0 {
		goto i
	}
	e = g
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	n = h
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	i = e
	o = c
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	v = i
p:
	p = v
a:
	ag = m.G1
	if ag == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = F
	j = J
	c = G
	r = H
	s = I
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = U
	l = T
	goto h
i:
	m.StepsLeft = b - 1
	W = m.T0[l].(func(*base.Module, int32, int32) int32)(m, g, h)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = g
		x = c
		y = h
		z = 0
		goto b
	}
	e = W
	goto j
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	n = Z
	goto l
m:
	if n != 0 {
		p = e
		goto a
	}
	if e != 0 {
		p = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = ab
	o = ac
	goto n
o:
	m.StepsLeft = b - 1
	ae = m.T0[o].(func(*base.Module, int32, int32) int32)(m, j, i)
	a = m.M
	b = m.StepsLeft
	u = 1
	af = m.G1
	if af == u {
		w = i
		x = o
		y = n
		z = u
		goto b
	}
	v = ae
	goto p
q:
	m.StepsLeft = b
	return p
}
func Fn4727(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, P, Q, R, S, j, T, U, V, g, s, k, W, X, Y int32
	var Z, aa, ab, ac, l, ad, ae, t, d, af, u, ag, ah, c, ai, v int32
	var aj, ak, w, x, y, h, al, n, e, o, am, an, ao, z, ap, A int32
	var B, aq, ar, C, D, E, as, at, au, av, aw, ax, p, ay, az, aA int32
	var q, F, f, G, H, r, I, J, K, L, N, aB, aC int64
	i = 0
	O = m.G1
	if O == 2 {
		goto b
	}
	g = l0
	s = i
	k = i
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	l = i
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	d = s
g:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	c = g
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
	e = c
	o = k
k:
	am = m.G1
	if am|o == 0 {
		B = e >> 1
		goto l
	}
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	A = e
n:
	B = A
l:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = T
	s = V
	k = U
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = E
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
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
	l = ac
	goto e
f:
	ae = m.G0
	t = ae - 16
	m.G0 = t
	d = t
	goto g
h:
	m.StepsLeft = b - 1
	ag = Fn4481(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		C = g
		D = k
		E = 0
		goto a
	}
	c = ag
	goto i
j:
	if c&1 == 0 {
		goto p
	}
	n = c
q:
	e = n
	o = base.B2i32(n&1 == 0)
	goto k
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&16384 == 0 {
		goto r
	}
	w = c + 12
	x = int32(uint32(v)>>15) & 511
s:
	m.StepsLeft = b - 1
	y = Fn6781(m, w, x<<2)
	a = m.M
	b = m.StepsLeft
	h = 1
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	n = (int32(uint32(y)>>(uint(h)%32))&1073741824|(int32(uint32(al)>>13)&h^y&1073741823))<<(uint(h)%32) | h
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = aj
	x = ak
	goto s
m:
	m.StepsLeft = b - 1
	ao = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	z = 1
	ap = m.G1
	if ap == z {
		C = e
		D = o
		E = z
		goto a
	}
	A = ao
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	q = base.I64_extend_i32_u(ar+B) + 2198850233
	F = 0
	f = 32
	G = 772520036
	H = int64(uint64(q) >> (uint(f) % 64))
	r = 4294967295
	I = 3924458997
	J = q & r
	K = I * J
	L = int64(uint64(K)>>(uint(f)%64)) + I*H
	N = J*G + L&r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q*F + F + G*H + int64(uint64(L)>>(uint(f)%64)) + int64(uint64(N)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = K&r | N<<(uint(f)%64)
	aB = *(*int64)(unsafe.Add(a, uint32(d)))
	aC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return base.I32_wrap_i64(aB ^ aC)
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, O, P, Q, R, S, c, T, U, V, W, X, d, o, p, q int32
	var r, Y, Z, aa, ab, ac, ad, ae, h, af, z, A, ag, ah, ai, aj int32
	var ak, B, al, am, i, C, an, ao, ap, aq, ar, as, at, D, au, av int32
	var s, aw, E, ax, ay, F, az, aA, aB, aC, aD, aE, aF, G, aG, aH int32
	var aI, H, aJ, e, aK, aL, t, I, j, f, J, aM, aN, k, aO, aP int32
	var K, aQ, l, aR, aS, aT, L, aU, N, aV, u, v, w, x, y, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	n = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	d = l0
	o = l1
	p = l2
	q = n
	r = n
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	h = n
f:
	af = m.G1
	z = 0
	if base.B2i32(af == z)|base.B2i32(h == z) != 0 {
		goto g
	}
	e = r
h:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto i
	}
	t = base.B2i32(d <= 0)
j:
	if t != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = T
	o = X
	p = U
	q = V
	r = W
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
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
	h = ae
	goto f
g:
	A = 0
	ag = m.G1
	if ag == 2 {
		goto p
	}
	i = d
	C = A
q:
	an = m.G1
	if an == 2 {
		goto r
	}
	D = A
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	s = C
u:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(D == E) != 0 {
		goto v
	}
	F = i
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G1
	if aJ == 1 {
		u = d
		v = o
		w = q
		x = r
		y = 0
		goto a
	}
	e = H
	goto h
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = al
	C = am
	goto q
y:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	H = 0
	goto b
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto s
t:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	s = av
	goto u
v:
	m.StepsLeft = b - 1
	ax = Fn3063(m, s, i)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto y
	}
	F = ax
	goto w
x:
	H = F
	goto b
i:
	t = q
	goto j
k:
	I = aK
	goto l
m:
	j = d
	f = o
	J = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto A
	}
	k = J
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	l = k
D:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	L = l
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
H:
	goto n
A:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	k = aN
	goto B
C:
	m.StepsLeft = b - 1
	aP = Fn4760(m, p, k)
	a = m.M
	b = m.StepsLeft
	K = 1
	aQ = m.G1
	if aQ == K {
		u = j
		v = f
		w = k
		x = e
		y = K
		goto a
	}
	l = aP
	goto D
E:
	m.StepsLeft = b - 1
	aS = Fn3077(m, e, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		u = j
		v = f
		w = l
		x = e
		y = 2
		goto a
	}
	L = aS
	goto F
G:
	N = j - 1
	if N != 0 {
		j = N
		f = f + 4
		J = L
		goto z
	}
	goto H
o:
	m.StepsLeft = b
	return e
}
func Fn4888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aj, ak, al, am, an, j, ao, ap, aq, ar, k, x, y, z, as int32
	var at, au, av, aw, ax, ay, l, az, Q, c, aA, aB, aC, aD, aE, e int32
	var aF, aG, aH, aI, aJ, R, S, T, A, n, aK, aL, aM, aN, aO, aP int32
	var aQ, o, aR, aS, U, aT, aU, f, p, q, aV, V, aW, W, aX, aY int32
	var B, aZ, r, a0, X, s, a1, a2, Y, a3, g, a4, Z, aa, C, D int32
	var a5, a6, a7, ab, a8, ac, a9, E, F, G, H, ba, bb, bc, bd, be int32
	var bf, h, bg, bh, bi, ad, bj, i, bk, bl, I, ae, t, d, af, bm int32
	var bn, u, bo, bp, ag, bq, v, br, bs, bt, ah, bu, ai, bv, J, K int32
	var L, N, O, bw, bx, by, bz, bA, bB, w, bC, bD, bE int32
	P = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	k = l0
	x = l1
	y = l2
	z = P
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	l = P
g:
	az = m.G1
	Q = 0
	if base.B2i32(az == Q)|base.B2i32(l == Q) != 0 {
		goto h
	}
	i = y
i:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto j
	}
	I = base.B2i32(k <= 0)
k:
	if I != 0 {
		goto l
	}
	ae = 1
m:
	if ae != 0 {
		goto n
	}
o:
	bv = m.G1
	if bv == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = ao
	x = ar
	y = ap
	z = aq
	goto e
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = O
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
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
	l = ay
	goto g
h:
	c = 0
	aA = m.G1
	if aA == 2 {
		goto q
	}
	R = c
	S = c
	T = c
	A = c
	n = c
r:
	aK = m.G1
	if aK == 2 {
		goto s
	}
	o = c
t:
	aR = m.G1
	if aR == 0 {
		goto u
	}
	f = R
	p = S
	q = T
v:
	aV = m.G1
	if p != 0 {
		goto w
	}
	V = 1
x:
	if V != 0 {
		goto y
	}
	r = f
z:
	a0 = m.G1
	if a0 == 0 {
		goto A
	}
	s = p
B:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	g = r
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	C = s
	D = n
F:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	ab = A
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
J:
	ac = g
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		J = k
		K = x
		L = y
		N = z
		O = 0
		goto a
	}
	i = ad
	goto i
q:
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
	R = aF
	S = aG
	T = aH
	A = aJ
	n = aI
	goto r
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	ad = 0
	goto c
s:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto t
u:
	aS = m.G0
	U = aS - 16
	m.G0 = U
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	aU = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	f = aT
	p = base.B2i32(aU == 0)
	q = U
	goto v
w:
	V = aV
	goto x
y:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(o == W) != 0 {
		goto M
	}
	B = f
N:
	aZ = m.G1
	if aZ == 0 {
		ac = B
		goto K
	}
	r = B
	goto z
M:
	m.StepsLeft = b - 1
	aX = Fn4463(m, f, 8199, 24)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		E = f
		F = p
		G = n
		H = 0
		goto b
	}
	B = aX
	goto N
A:
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = X
	s = X
	goto B
C:
	m.StepsLeft = b - 1
	a2 = Fn4462(m, s, r, 7, 24)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a3 = m.G1
	if a3 == Y {
		E = r
		F = s
		G = n
		H = Y
		goto b
	}
	g = a2
	goto D
E:
	Z = g + 20
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = g + 12
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	C = Z
	D = aa
	goto F
G:
	m.StepsLeft = b - 1
	a6 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		E = g
		F = C
		G = D
		H = 2
		goto b
	}
	ab = a6
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	goto J
L:
	m.G0 = q + 16
	ad = ac
	goto c
j:
	I = z
	goto k
l:
	ae = bk
	goto m
n:
	t = k
	d = x
	af = I
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = m.G1
	if bm == 0 {
		goto P
	}
	u = af
Q:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto R
	}
	v = u
S:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
	ah = v
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
W:
	goto o
P:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bn
	goto Q
R:
	m.StepsLeft = b - 1
	bp = Fn4858(m, d, u)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		J = t
		K = d
		L = i
		N = u
		O = ag
		goto a
	}
	v = bp
	goto S
T:
	m.StepsLeft = b - 1
	bs = Fn3077(m, i, v)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		J = t
		K = d
		L = i
		N = v
		O = 2
		goto a
	}
	ah = bs
	goto U
V:
	ai = t - 1
	if ai != 0 {
		t = ai
		d = d + 4
		af = ah
		goto O
	}
	goto W
p:
	m.StepsLeft = b
	return i
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, K, L, N, O, c, P, Q, R, S, T, f, g, h, s int32
	var t, U, V, W, X, Y, Z, aa, o, ab, ac, u, ad, d, p, ae int32
	var v, w, af, ag, ah, ai, aj, x, ak, al, i, y, am, an, ao, ap int32
	var aq, ar, as, z, at, au, j, k, av, A, aw, ax, B, ay, az, aA int32
	var aB, aC, aD, aE, C, aF, aG, aH, D, aI, l, aJ, q, aK, r, aL int32
	var aM, E, aN, F, G, H, I, aO, aP, aQ, aR, aS, aT, e, aU, aV int32
	var aW int32
	n = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
	s = n
	t = n
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	o = n
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	d = s
	p = t
h:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(o == v) != 0 {
		goto i
	}
	l = f
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	q = g
l:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
	E = l
n:
	aN = m.G1
	if aN == 0 {
		goto o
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
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = P
	g = T
	h = Q
	s = R
	t = S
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
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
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
	u = ac - 16
	m.G0 = u
	ad = *(*int32)(unsafe.Add(a, uint32(h+4)))
	d = u
	p = ad
	goto h
i:
	w = 0
	af = m.G1
	if af == 2 {
		goto p
	}
	i = g
	y = w
q:
	am = m.G1
	if am == 2 {
		goto r
	}
	z = w
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	k = y
u:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(z == A) != 0 {
		goto v
	}
	B = i
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		G = f
		H = g
		I = 0
		goto a
	}
	l = D
	goto j
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	al = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = ak
	y = al
	goto q
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	D = 0
	goto b
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto s
t:
	au = m.G0
	j = au - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	k = j
	goto u
v:
	m.StepsLeft = b - 1
	aw = Fn3065(m, 2, k)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	B = aw
	goto w
x:
	m.G0 = k + 16
	D = B
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	q = 1
	goto l
m:
	r = 1
	m.StepsLeft = b - 1
	aL = Fn8625(m, p, 141, r, d)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == r {
		G = l
		H = q
		I = r
		goto a
	}
	E = aL
	goto n
o:
	if E&-3 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 6
	F = q
A:
	m.G0 = d + 16
	m.StepsLeft = b
	return F
z:
	F = 0
	goto A
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, z, A, B, C, c, D, E, F, G, H, I, h, f, i int32
	var p, q, r, J, K, L, N, O, P, Q, s, R, S, j, T, U int32
	var t, u, g, k, l, n, o, V, v, w, W, X, x, Y, Z, aa int32
	var ab, ac, ad, ae, d, af, ag, ah int32
	e = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	h = l0
	f = l1
	i = l2
	p = e
	q = e
	r = e
b:
	J = m.G1
	if J == 2 {
		goto c
	}
	s = e
d:
	R = m.G1
	if R == 0 {
		goto e
	}
	g = f
	k = i
	l = p
	n = q
	o = r
f:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(s == v) != 0 {
		goto g
	}
	x = g
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 24
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = D
	f = E
	i = F
	p = I
	q = G
	r = H
	goto b
j:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 24
	m.StepsLeft = b
	return 0
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	s = Q
	goto d
e:
	S = m.G0
	j = S - 16
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, _consts[58]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+f&524287*20+17))))
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	if i != 0 {
		goto k
	}
	u = 53274
l:
	g = f & -1610612737
	k = u
	l = t
	n = j
	o = U<<2 + 12
	goto f
k:
	u = 53530
	goto l
g:
	w = 1
	m.StepsLeft = b - 1
	W = Fn4459(m, l, h, k, g, w, o)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == w {
		goto j
	}
	x = W
	goto h
i:
	m.G0 = n + 16
	m.StepsLeft = b
	return x
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, x, Z, aa, y, c, ab, ac, ad, ae, af, ag int32
	var ah, h, ai, aj, ak, k, z, A, f, al, B, am, C, an, ao, d int32
	var ap, D, E, F, l, aq, n, ar, as, at, au, av, o, aw, ax, ay int32
	var g, G, H, az, aA, aB, aC, aD, aE, aF, I, aG, J, aH, i, j int32
	var aI, K, p, aJ, aK, e, aL, q, L, aM, N, O, aN, aO, aP, aQ int32
	var aR, aS, r, aT, aU, aV, P, Q, aW, s, aX, R, S, aY, aZ, t int32
	var a0, a1, a2, u, v, w, a3, a4, a5, a6, a7, a8, T, a9, ba, bb int32
	U = m.G1
	if U == 2 {
		goto d
	}
	y = l0
	c = l2
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	h = 0
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	f = y
i:
	al = m.G1
	if f != 0 {
		goto j
	}
	B = 1
k:
	if B != 0 {
		goto l
	}
	R = f
	S = c
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	t = R
o:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = Z
	c = aa
	goto e
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = v
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	h = ah
	goto g
h:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&31 != 12 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = ak & -2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 18090968 {
		A = 1
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+52)))
	if z != 0 {
		k = z
		goto s
	}
b:
	A = 0
t:
	f = base.B2i32(A == 0)
	goto i
j:
	B = al
	goto k
l:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(h == C) != 0 {
		goto u
	}
	d = c
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	l = f
x:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	s = l
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	R = s
	S = d
	goto m
u:
	m.StepsLeft = b - 1
	an = Fn9048(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = f
		v = c
		w = 0
		goto a
	}
	d = an
	goto v
w:
	if d == -1 {
		goto B
	}
	D = 0
	E = base.B2i32(d+1073741824 < D)
	if E == D {
		goto C
	}
	l = E
	goto x
B:
	m.StepsLeft = b
	return 2
C:
	F = 1
	m.StepsLeft = b
	return d<<(uint(F)%32) | F
y:
	n = 0
	ar = m.G1
	if ar == 2 {
		goto D
	}
	g = d
	G = n
	H = n
E:
	az = m.G1
	if az == 2 {
		goto F
	}
	I = n
G:
	aG = m.G1
	if aG == 0 {
		goto H
	}
	i = G
	j = H
I:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(I == K) != 0 {
		goto J
	}
	e = i
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	aW = m.G1
	if aW == Q {
		u = l
		v = d
		w = Q
		goto a
	}
	s = P
	goto z
D:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = aw
	G = ax
	H = ay
	goto E
M:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	P = 0
	goto c
F:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = aF
	goto G
H:
	J = g >> 31
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	i = aH
	j = J ^ g - J
	goto I
J:
	p = 1
	m.StepsLeft = b - 1
	aJ = Fn3252(m, i, p, p)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == p {
		goto M
	}
	e = aJ
	goto K
L:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&16384 != 0 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = j
	N = q
	O = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = O
	if g < 0 {
		goto P
	}
Q:
	P = e
	goto c
N:
	L = q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	N = L
	O = j
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = N & -8193
	goto Q
A:
	m.StepsLeft = b
	return s
n:
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	t = aZ
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16897813, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		u = t
		v = S
		w = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4998(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, P, Q, R, h, S, T, U, V, c, p, q, r, W int32
	var X, Y, Z, aa, ab, ac, n, ad, ae, s, af, t, u, e, i, f int32
	var ag, ah, v, o, ai, aj, ak, al, am, w, an, ao, x, y, ap, aq int32
	var ar, as, at, au, av, z, aw, ax, A, ay, B, j, g, az, aA, C int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, D, aK, aL, aM, E, aN, k int32
	var aO, aP, F, aQ, aR, G, aS, H, I, J, aT, aU, K, L, aV, aW int32
	var aX, aY, aZ, a0, l, a1, a2, a3 int32
	d = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	p = d
	q = d
	r = d
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	n = d
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	u = d
	e = p
	i = q
	f = r
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
j:
	ah = m.G1
	v = 0
	if base.B2i32(ah == v)|base.B2i32(n == v) != 0 {
		goto k
	}
	k = c
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	G = k
r:
	aS = m.G1
	if aS != 0 {
		goto s
	}
	H = 24
t:
	I = G
	J = H
u:
	aT = m.G1
	if aT == 0 {
		goto v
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
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = S
	p = V
	q = T
	r = U
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = L
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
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
	ae = m.G0
	s = ae - 16
	m.G0 = s
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(uint32(af)>>8) & 127
	u = t - 88
	e = t
	i = 28
	f = s
	goto h
i:
	switch u {
	case 0:
		I = c
		J = i
		goto u
	case 1:
		G = c
		goto r
	default:
	}
	goto j
k:
	o = 0
	ai = m.G1
	if ai == 2 {
		goto w
	}
	x = o
	y = o
x:
	ap = m.G1
	if ap == 2 {
		goto y
	}
	z = o
z:
	aw = m.G1
	if aw == 0 {
		goto A
	}
	j = x
	g = y
B:
	az = m.G1
	if az == 0 {
		goto C
	}
D:
	aA = m.G1
	C = 0
	if base.B2i32(aA == C)|base.B2i32(z == C) != 0 {
		goto E
	}
F:
	aC = m.G1
	if aC == 0 {
		goto G
	}
H:
	aD = m.G1
	if aD == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		K = c
		L = 0
		goto a
	}
	k = E
	goto l
w:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 8
	am = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ao
	y = an
	goto x
J:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	E = 0
	goto b
y:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	z = av
	goto z
A:
	ax = m.G0
	A = ax - 16
	m.G0 = A
	if uint32(e) <= 111 {
		goto K
	}
	B = 0
L:
	j = B
	g = A
	goto B
K:
	ay = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[59])))
	B = ay
	goto L
C:
	if j != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto D
E:
	m.StepsLeft = b - 1
	Fn4013(m, 16907063, g)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto J
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = g + 16
	E = j
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto n
o:
	m.StepsLeft = b - 1
	Fn4013(m, 16818285, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	aQ = m.G1
	if aQ == F {
		K = k
		L = F
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = i
	goto t
v:
	aU = *(*int32)(unsafe.Add(a, uint32(I+J)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aU
}
func Fn5018(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, J, K, L, N, l, O, P, Q, c, z, A, R, S, T int32
	var U, V, W, X, f, Y, Z, aa, g, d, ab, B, ac, ad, e, ae int32
	var h, af, ag, ah, i, ai, aj, ak, al, am, an, n, ao, ap, aq, j int32
	var o, p, ar, as, at, au, av, aw, ax, q, ay, C, az, aA, aB, D int32
	var aC, aD, E, aE, aF, aG, aH, aI, aJ, r, aK, aL, aM, F, aN, s int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, t, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, G, a4, a5, a6, a7, a8, a9, ba, H, bb, bc, bd, be, bf, bg int32
	var bh, u, v, w, x, bi, bj, bk, bl, bm, bn, y, bo, bp, bq int32
	_ = aB
	k = 0
	I = m.G1
	if I == 2 {
		goto e
	}
	c = l0
	z = k
	A = k
f:
	R = m.G1
	if R == 2 {
		goto g
	}
	f = k
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	g = z
	d = A
j:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(f == B) != 0 {
		goto k
	}
	e = g
l:
	ae = m.G1
	if ae != 0 {
		goto m
	}
	h = base.B2i32(d != 64)
n:
	af = m.G1
	if af == 0 {
		goto o
	}
	i = c
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	s = i
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	m.StepsLeft = b
	return
e:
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
	z = Q
	A = P
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	m.StepsLeft = b
	return
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	f = X
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = *(*int32)(unsafe.Add(a, uint32(c+24)))
	g = aa
	d = Z
	goto j
k:
	m.StepsLeft = b - 1
	ac = Fn4099(m, 16868302, d, g)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		u = c
		v = g
		w = d
		x = 0
		goto a
	}
	e = ac
	goto l
m:
	h = d
	goto n
o:
	if h != 0 {
		s = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ag&131072 == 0 {
		s = c
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[60]))
	i = ah
	goto p
q:
	aj = m.G1
	if aj == 2 {
		goto v
	}
	j = e
	o = i
	p = 27
w:
	ar = m.G1
	if ar == 2 {
		goto x
	}
	q = 0
y:
	ay = m.G1
	C = 0
	if base.B2i32(ay == C)|base.B2i32(q == C) != 0 {
		goto z
	}
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	aD = m.G1
	if aD == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = 1
	aN = m.G1
	if aN == F {
		u = i
		v = e
		w = h
		x = F
		goto a
	}
	goto r
v:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	j = ao
	o = ap
	p = aq
	goto w
d:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	goto c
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
	m.StepsLeft = b - 1
	Fn8498(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		E = 0
		goto d
	}
	goto A
B:
	m.StepsLeft = b - 1
	aB = Fn8501(m, j, o, p)
	a = m.M
	b = m.StepsLeft
	D = 1
	aC = m.G1
	if aC == D {
		E = D
		goto d
	}
	goto C
s:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	t = e
E:
	aW = m.G1
	aX = m.G1
	if aX == 2 {
		goto F
	}
	G = 0
G:
	if base.B2i32(aW == 0)|base.B2i32(G == 0) != 0 {
		goto H
	}
I:
	a5 = m.G1
	if a5 == 0 {
		goto J
	}
K:
	bg = m.G1
	if bg == 1 {
		u = s
		v = e
		w = h
		x = 2
		goto a
	}
	goto t
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	t = aV
	goto E
L:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + H
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = t
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + H
	goto K
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	G = a3
	goto G
H:
	m.StepsLeft = b - 1
	Fn4134(m, t, 6, 10)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto L
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, V, W, X, Y, Z, f, aa, ab, ac, ad, ae, i, j, e, I int32
	var v, af, ag, ah, ai, aj, ak, al, k, am, an, J, c, ao, K, ap int32
	var aq, ar, as, at, l, n, o, au, av, L, aw, p, ax, q, ay, az int32
	var aA, aB, aC, r, aD, aE, aF, aG, w, N, O, P, aH, aI, aJ, aK int32
	var aL, aM, aN, Q, aO, aP, x, g, aQ, d, aR, aS, aT, aU, aV, aW int32
	var R, aX, aY, y, aZ, S, a0, z, a1, s, A, B, C, a2, T, U int32
	var a3, a4, a5, a6, a7, a8, a9, ba, t, bb, bc, bd, be, bf, D, E int32
	var F, G, H, bg, bh, bi, bj, bk, bl, h, bm, bn, bo int32
	u = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	i = l0
	j = l1
	e = l2
	I = u
	v = u
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	k = u
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	c = I
i:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(k == K) != 0 {
		goto j
	}
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	l = i
	n = j
	o = v
m:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	p = e
o:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(k == 2) != 0 {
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
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aa
	j = ae
	e = ab
	I = ac
	v = ad
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = H
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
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
	k = al
	goto g
h:
	an = m.G0
	J = an - 16
	m.G0 = J
	c = J
	goto i
j:
	m.StepsLeft = b - 1
	Fn5255(m, i, j, c, e)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		D = i
		E = j
		F = e
		G = v
		H = 0
		goto a
	}
	goto k
l:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = at
	n = ar
	o = as & 1
	goto m
n:
	m.StepsLeft = b - 1
	av = Fn5041(m, l, n, o, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		D = l
		E = n
		F = e
		G = o
		H = L
		goto a
	}
	p = av
	goto o
p:
	q = 0
	ay = m.G1
	if ay == 2 {
		goto s
	}
	w = p
	N = q
	O = q
	P = q
t:
	aH = m.G1
	if aH == 2 {
		goto u
	}
	Q = q
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	A = N
	B = O
	C = P
x:
	a2 = m.G1
	T = 0
	if base.B2i32(a2 == T)|base.B2i32(Q == T) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
c:
	be = m.G1
	if be == 1 {
		D = l
		E = n
		F = p
		G = o
		H = 2
		goto a
	}
	goto q
s:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	w = aD
	N = aE
	O = aG
	P = aF
	goto t
B:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = U
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = B
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	goto c
u:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto v
w:
	aP = m.G0
	x = aP - 16
	m.G0 = x
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	d = aQ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 0 {
		goto D
	}
E:
	aT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU&2147418113 == 1717960705 {
		goto F
	}
	R = d + 28
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if uint32(R) < uint32(aX+aY<<2) {
		d = R
		goto C
	}
	s = 0
b:
	A = s
	B = g
	C = x
	goto x
G:
	y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aZ&2 != 0 {
		s = y
		goto b
	}
	S = y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(S-4)))
	z = a0 & -4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a1&2 == 0 {
		S = z
		goto H
	}
	s = z
	goto b
D:
	aS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aS != 0 {
		goto G
	}
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	s = aW
	goto b
y:
	U = 0
	m.StepsLeft = b - 1
	Fn8653(m, B, A, U, w)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto B
	}
	goto z
A:
	m.G0 = C + 16
	goto c
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
}
func Fn5166(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ay, az, aA, aB, aC, H, aD, aE, aF, v, I, J, aG, aH, aI int32
	var aJ, aK, aL, aM, w, aN, ad, ae, aO, aP, aQ, aR, aS, af, aT, aU int32
	var c, ag, aV, aW, aX, aY, aZ, a0, a1, e, a2, o, a3, K, x, a4 int32
	var ah, L, a5, ai, a6, a7, p, a8, y, a9, aj, ba, bb, q, bc, bd int32
	var be, N, bf, bg, z, bh, bi, bj, O, P, bk, bl, bm, bn, Q, bo int32
	var bp, bq, g, h, i, br, bs, bt, bu, bv, bw, ak, bx, by, bz, al int32
	var bA, j, bB, am, A, B, bC, an, C, r, bD, bE, ao, bF, bG, bH int32
	var bI, bJ, ap, bK, bL, d, aq, bM, bN, bO, bP, bQ, bR, bS, f, bT int32
	var s, bU, R, D, bV, ar, S, bW, as, bX, bY, t, bZ, E, b0, at int32
	var b1, b2, u, b3, b4, b5, T, b6, b7, F, b8, b9, ca, U, V, cb int32
	var cc, cd, ce, W, cf, cg, ch, k, l, n, ci, cj, ck, cl, cm, cn int32
	var au, co, cp, cq, av, cr, cs, aw, ax, ct, cu, X, cv, cw, cx, Y int32
	var Z, aa, ab, cy, cz, cA, cB, cC, cD, ac, cE, cF, cG int32
	G = 0
	ay = m.G1
	if ay == 2 {
		goto i
	}
	v = l0
	I = G
	J = G
j:
	aG = m.G1
	if aG == 2 {
		goto k
	}
	w = G
l:
	aN = m.G1
	ad = 0
	if base.B2i32(aN == ad)|base.B2i32(w == ad) != 0 {
		goto m
	}
	j = v
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	A = I
	B = J
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	C = A
	r = B
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
c:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	aw = C
	ax = r
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	X = j
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(w == 2) != 0 {
		goto z
	}
A:
	cx = m.G1
	if cx == 0 {
		goto B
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
	H = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	v = aD
	I = aE
	J = aF
	goto j
d:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ab
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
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
	w = aM
	goto l
m:
	ae = 0
	aO = m.G1
	if aO == 2 {
		goto C
	}
	c = v
	ag = ae
D:
	aV = m.G1
	if aV == 2 {
		goto E
	}
	e = ae
F:
	a2 = m.G1
	if a2 != 0 {
		goto G
	}
	o = base.B2i32(c == 0)
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	x = o
J:
	a4 = m.G1
	if x != 0 {
		goto K
	}
	ah = 1
L:
	L = 0
	a5 = m.G1
	if base.B2i32(a5 == L)|base.B2i32(e == L) != 0 {
		goto M
	}
	ai = L
N:
	if ai != 0 {
		goto O
	}
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	y = x
R:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 1) != 0 {
		goto S
	}
T:
	bb = m.G1
	if bb == 0 {
		goto U
	}
	q = y
e:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 2) != 0 {
		goto V
	}
W:
	be = m.G1
	if be == 0 {
		goto X
	}
	N = q
Y:
	bf = m.G1
	if bf == 0 {
		goto Z
	}
	z = c
aa:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
ac:
	bj = m.G1
	if bj == 0 {
		goto ad
	}
	O = z
	P = N
ae:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	bm = m.G1
	if bm == 0 {
		goto ah
	}
	Q = O
ai:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 5) != 0 {
		goto aj
	}
ak:
	bq = m.G1
	if bq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G1
	if bA == 1 {
		Y = v
		Z = I
		aa = J
		ab = 0
		goto d
	}
	j = al
	goto n
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	aU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	c = aT
	ag = aU
	goto D
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = i
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	al = 0
	goto g
E:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto F
G:
	o = ag
	goto H
I:
	if o != 0 {
		q = o
		goto e
	}
	if c&3 != 0 {
		q = o
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&2048 != 0 {
		q = K
		goto e
	}
	x = base.B2i32(K&16415 != 16389)
	goto J
K:
	ah = a4
	goto L
M:
	ai = ah
	goto N
O:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		g = c
		h = x
		i = 0
		goto a
	}
	goto P
Q:
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if p == 0 {
		N = p
		goto Y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 < 0 {
		O = c
		P = p
		goto ae
	}
	y = p
	goto R
S:
	m.StepsLeft = b - 1
	Fn5062(m, y)
	a = m.M
	b = m.StepsLeft
	aj = 1
	ba = m.G1
	if ba == aj {
		g = c
		h = y
		i = aj
		goto a
	}
	goto T
U:
	al = c
	goto g
V:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = c
		h = q
		i = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bg = *(*int32)(unsafe.Add(a, _consts[61]))
	z = bg
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = z
		h = N
		i = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = O
		h = P
		i = 4
		goto a
	}
	goto ag
ah:
	bn = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = bn
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = Q
		h = P
		i = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(j+12)))
	A = base.B2i32(am == 0)
	B = am
	goto p
q:
	if A != 0 {
		aw = A
		ax = B
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(B - -64)))
	C = base.B2i32(an == 0)
	r = an
	goto r
s:
	if C != 0 {
		goto c
	}
	if j == r {
		goto c
	}
	goto t
u:
	ao = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	d = r
	aq = ao
an:
	bM = m.G1
	if bM == 2 {
		goto ao
	}
	f = ao
ap:
	bT = m.G1
	if bT != 0 {
		goto aq
	}
	s = base.B2i32(d == 0)
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	D = s
at:
	bV = m.G1
	if D != 0 {
		goto au
	}
	ar = 1
av:
	S = 0
	bW = m.G1
	if base.B2i32(bW == S)|base.B2i32(f == S) != 0 {
		goto aw
	}
	as = S
ax:
	if as != 0 {
		goto ay
	}
az:
	bY = m.G1
	if bY == 0 {
		goto aA
	}
	E = D
aB:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 1) != 0 {
		goto aC
	}
aD:
	b2 = m.G1
	if b2 == 0 {
		goto h
	}
	u = E
f:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto aE
	}
aF:
	b5 = m.G1
	if b5 == 0 {
		goto aG
	}
	T = u
aH:
	b6 = m.G1
	if b6 == 0 {
		goto aI
	}
	F = d
aJ:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto aK
	}
aL:
	ca = m.G1
	if ca == 0 {
		goto aM
	}
	U = F
	V = T
aN:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto aO
	}
aP:
	cd = m.G1
	if cd == 0 {
		goto aQ
	}
	W = U
aR:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 5) != 0 {
		goto aS
	}
aT:
	ch = m.G1
	if ch == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = 1
	cr = m.G1
	if cr == av {
		Y = j
		Z = C
		aa = r
		ab = av
		goto d
	}
	goto c
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	d = bK
	aq = bL
	goto an
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = l
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto h
ao:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	f = bS
	goto ap
aq:
	s = aq
	goto ar
as:
	if s != 0 {
		u = s
		goto f
	}
	if d&3 != 0 {
		u = s
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&2048 != 0 {
		u = R
		goto f
	}
	D = base.B2i32(R&16415 != 16389)
	goto at
au:
	ar = bV
	goto av
aw:
	as = ar
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		k = d
		l = D
		n = 0
		goto b
	}
	goto az
aA:
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if t == 0 {
		T = t
		goto aH
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bZ < 0 {
		U = d
		V = t
		goto aN
	}
	E = t
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5062(m, E)
	a = m.M
	b = m.StepsLeft
	at = 1
	b1 = m.G1
	if b1 == at {
		k = d
		l = E
		n = at
		goto b
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = d
		l = u
		n = 2
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	b7 = *(*int32)(unsafe.Add(a, _consts[61]))
	F = b7
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		k = F
		l = T
		n = 3
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		k = U
		l = V
		n = 4
		goto b
	}
	goto aP
aQ:
	ce = *(*int32)(unsafe.Add(a, _consts[61]))
	W = ce
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3993(m, W, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = W
		l = V
		n = 5
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b
	return j
x:
	cu = *(*int32)(unsafe.Add(a, _consts[61]))
	X = cu
	goto y
z:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		Y = X
		Z = aw
		aa = ax
		ab = 2
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5227(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bw, bx, by, bz, bA, aH, bB, bC, X, aI, bD, bE, bF, bG, bH int32
	var bI, bJ, F, bK, bL, aJ, G, H, bM, aK, bN, aL, I, bO, bP, bQ int32
	var bR, bS, Y, bT, bU, bV, aM, aN, aO, bW, bX, bY, bZ, b0, b1, b2 int32
	var Z, b3, aP, aQ, b4, J, aa, l, b5, aR, ab, K, b6, ac, b7, b8 int32
	var ad, n, b9, aS, ca, cb, L, cc, ae, cd, ce, aT, aU, N, af, cf int32
	var O, ag, cg, ch, P, aV, ci, ah, aW, ai, aX, cj, aY, ck, cl, o int32
	var cm, aZ, a0, a1, cn, co, cp, cq, cr, cs, aj, ct, cu, cv, a2, cw int32
	var ak, cx, e, cy, cz, a3, cA, cB, al, cC, cD, cE, cF, cG, f, cH int32
	var cI, cJ, cK, cL, cM, Q, R, am, S, an, a4, cN, p, cO, cP, cQ int32
	var cR, cS, cT, cU, ao, cV, a5, ap, cW, cX, d, cY, cZ, a6, q, c0 int32
	var aq, ar, a7, c1, as, a8, c2, a9, c3, c4, ba, bb, bc, bd, c5, c6 int32
	var c7, c8, c9, da, g, db, dc, dd, be, bf, de, bg, T, df, at, dg int32
	var dh, di, dj, dk, au, dl, dm, dn, c, bh, U, do, dp, dq, dr, ds int32
	var dt, du, h, dv, r, dw, av, aw, s, t, dx, bi, ax, dy, bj, dz int32
	var dA, V, dB, u, W, dC, v, i, dD, bk, w, ay, az, aA, dE, dF int32
	var bl, dG, bm, x, j, y, dH, dI, dJ, bn, bo, bp, aB, dK, k, z int32
	var A, dL, dM, dN, bq, br, bs, dO, dP, aC, dQ, dR, dS, B, C, D int32
	var E, dT, dU, dV, dW, dX, dY, aD, dZ, d0, d1, bt, d2, bu, d3, aE int32
	var aF, d4, d5, d6, d7, d8, d9, bv, ea, eb, ec int32
	aG = 0
	bw = m.G1
	if bw == 2 {
		goto n
	}
	X = l0
	aI = aG
o:
	bD = m.G1
	if bD == 2 {
		goto p
	}
	F = aG
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	G = X
	H = aI
s:
	bM = m.G1
	if H != 0 {
		goto t
	}
	aK = 1
u:
	if aK != 0 {
		goto v
	}
	e = G
w:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto x
	}
	a3 = e & 3
y:
	if cy|a3 == 0 {
		goto z
	}
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(F == 1) != 0 {
		goto B
	}
	bg = e
C:
	T = bg
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(F == 2) != 0 {
		goto E
	}
	bu = T
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	X = bB
	aI = bC
	goto o
c:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = aF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aE
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = H
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	m.StepsLeft = b
	return 0
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	F = bJ
	goto q
r:
	bL = *(*int32)(unsafe.Add(a, uint32(X+20)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	G = aJ
	H = aJ & -3
	goto s
t:
	aK = bM
	goto u
v:
	bN = m.G1
	aL = 0
	if base.B2i32(bN == aL)|base.B2i32(F == aL) != 0 {
		goto H
	}
	ak = G
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	e = ak
	goto w
H:
	I = 0
	bO = m.G1
	if bO == 2 {
		goto K
	}
	aM = I
	aN = I
	aO = I
L:
	bW = m.G1
	if bW == 2 {
		goto M
	}
	Z = I
N:
	b3 = m.G1
	if b3 == 0 {
		goto O
	}
	J = aM
	aa = aN
	l = aO
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	ab = J
	K = aa
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	n = ab
T:
	b9 = m.G1
	aS = 0
	if base.B2i32(b9 == aS)|base.B2i32(Z == aS) != 0 {
		goto U
	}
	L = K
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	aT = n
	aU = L
X:
	N = aT
	af = aU
Y:
	cf = m.G1
	if cf == 0 {
		goto Z
	}
	O = N
	ag = af
f:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
	ai = O
	aX = ag
ab:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(Z == 1) != 0 {
		goto ac
	}
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	o = ai
b:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = m.G1
	if cw == 1 {
		aE = G
		aF = 0
		goto c
	}
	ak = a2
	goto I
K:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aM = bT
	aN = bV
	aO = bU
	goto L
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a1
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	a2 = 0
	goto g
M:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	Z = b2
	goto N
O:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	b4 = *(*int32)(unsafe.Add(a, _consts[42]))
	J = b4
	aa = aP
	l = aQ
	goto P
Q:
	if J != 0 {
		O = J
		ag = aa
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, _consts[43]))
	ab = base.B2i32(aR < 0)
	K = aR
	goto R
S:
	if ab != 0 {
		n = 2
		goto T
	}
	ac = K & 16777215
	b7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if ac < b7 {
		goto ag
	}
	ad = 0
ah:
	*(*int32)(unsafe.Add(a, _consts[42])) = ad
	N = ad
	af = ac
	goto Y
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[45])))
	ad = b8
	goto ah
U:
	m.StepsLeft = b - 1
	ca = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aZ = n
		a0 = K
		a1 = 0
		goto h
	}
	L = ca
	goto V
W:
	if L < 0 {
		o = n
		goto b
	}
	ae = L & 16777215
	cd = *(*int32)(unsafe.Add(a, _consts[44]))
	if cd <= ae {
		o = n
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae<<4)+uint32(_consts[45])))
	aT = ce
	aU = ae
	goto X
Z:
	if N != 0 {
		O = N
		ag = af
		goto f
	}
	o = 2
	goto b
aa:
	ch = *(*int32)(unsafe.Add(a, uint32(O+68)))
	P = ch & 16777215
	aV = base.B2i32(255 < uint32(P))
	if aV == 0 {
		goto ai
	}
	aW = aV
aj:
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	ai = aW
	aX = P
	goto ab
ai:
	ci = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	ah = Fn3087(m, ci, P)
	a = m.M
	b = m.StepsLeft
	if ah != 2 {
		o = ah
		goto b
	}
	aW = ah
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, l)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ck = m.G1
	if ck == aY {
		aZ = ai
		a0 = aX
		a1 = aY
		goto h
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = l + 16
	a2 = o
	goto g
J:
	m.StepsLeft = b
	return ak
x:
	a3 = H
	goto y
z:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if cA&31 == 11 {
		T = e
		goto D
	}
	goto A
B:
	al = 0
	cC = m.G1
	if cC == 2 {
		goto ak
	}
	Q = e
	R = 11
	am = 16923455
	S = 3441
	an = al
	a4 = al
al:
	cN = m.G1
	if cN != 0 {
		goto am
	}
	p = 2
an:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	ao = al
ap:
	cV = m.G1
	a5 = 0
	if base.B2i32(cV == a5)|base.B2i32(ao == a5) != 0 {
		goto aq
	}
	d = an
ar:
	cY = m.G1
	if cY == 0 {
		goto as
	}
	as = R
	a8 = p
at:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ao == 1) != 0 {
		goto au
	}
av:
	c4 = m.G1
	if c4 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = 1
	de = m.G1
	if de == bf {
		aE = e
		aF = bf
		goto c
	}
	bg = be
	goto C
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bd
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bb
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	be = 0
	goto i
ak:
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
	Q = cH
	R = cI
	am = cJ
	S = cK
	an = cL
	a4 = cM
	goto al
am:
	p = a4
	goto an
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ao = cU
	goto ap
aq:
	ap = 0
	m.StepsLeft = b - 1
	cW = Fn8762(m, Q, S, ap, ap)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		ba = R
		bb = p
		bc = an
		bd = ap
		goto j
	}
	d = cW
	goto ar
as:
	switch d - 2 {
	case 0, 8:
		a7 = p
		goto ax
	default:
	}
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = p
	ar = cZ & 31
l:
	if ar != R {
		goto ay
	}
	a7 = d
ax:
	be = a7
	goto i
ay:
	m.StepsLeft = b - 1
	c1 = Fn7947(m, S)
	a = m.M
	b = m.StepsLeft
	as = c1
	a8 = aq
	goto at
k:
	a6 = 1
	q = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&a6) == 0 {
		aq = q
		ar = d&a6 | 20
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[63])))
	aq = q
	ar = c0
	goto l
au:
	m.StepsLeft = b - 1
	Fn4040(m, Q, am, as, d)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	c3 = m.G1
	if c3 == a9 {
		ba = as
		bb = a8
		bc = d
		bd = a9
		goto j
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	at = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	c = T
	bh = at
	U = at
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	h = at
aC:
	dv = m.G1
	if dv != 0 {
		goto aD
	}
	r = base.B2i32(c == 0)
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	s = r
	t = U
aG:
	dx = m.G1
	if s != 0 {
		goto aH
	}
	bi = 1
aI:
	ax = 0
	dy = m.G1
	if base.B2i32(dy == ax)|base.B2i32(h == ax) != 0 {
		goto aJ
	}
	bj = ax
aK:
	if bj != 0 {
		goto aL
	}
aM:
	dA = m.G1
	if dA == 0 {
		goto aN
	}
	u = c
	W = s
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	ay = u
	az = W
	aA = t
aQ:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 1) != 0 {
		goto aR
	}
	bm = az
aS:
	x = ay
	j = bm
	y = aA
d:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(h == 2) != 0 {
		goto aT
	}
	bn = y
aU:
	bo = x
	bp = j
	aB = bn
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	k = bo
	z = bp
	A = aB
e:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 3) != 0 {
		goto aX
	}
aY:
	dN = m.G1
	if dN == 0 {
		goto aZ
	}
	bq = k
	br = z
	bs = A
a0:
	dO = m.G1
	if dO == 0 {
		goto a1
	}
	aC = bq
a2:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 4) != 0 {
		goto a3
	}
a4:
	dS = m.G1
	if dS == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d2 = m.G1
	if d2 == 1 {
		aE = T
		aF = 2
		goto c
	}
	bu = bt
	goto F
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	dm = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	c = dl
	bh = dn
	U = dm
	goto aA
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = E
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = B
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = D
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bt = 0
	goto m
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	h = du
	goto aC
aD:
	r = bh
	goto aE
aF:
	if r != 0 {
		k = c
		z = r
		A = U
		goto e
	}
	if c&3 != 0 {
		k = c
		z = r
		A = U
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = av & 2048
	if aw != 0 {
		k = c
		z = av
		A = aw
		goto e
	}
	s = base.B2i32(av&16415 != 16389)
	t = aw
	goto aG
aH:
	bi = dx
	goto aI
aJ:
	bj = bi
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		B = c
		C = s
		D = t
		E = 0
		goto a
	}
	goto aM
aN:
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if V == 0 {
		bq = V
		br = s
		bs = t
		goto a0
	}
	dB = *(*int32)(unsafe.Add(a, uint32(V+72)))
	u = V
	W = dB
	goto aO
aP:
	if W != 0 {
		x = u
		j = W
		y = t
		goto d
	}
	v = 2
	i = *(*int32)(unsafe.Add(a, uint32(u+68)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	bk = 0
	w = base.B2i32(dD&v == bk)
	if w == bk {
		goto a6
	}
	if i != 0 {
		x = w
		j = i
		y = v
		goto d
	}
	ay = w
	az = i
	aA = v
	goto aQ
a6:
	if i != 0 {
		x = w
		j = i
		y = v
		goto d
	}
	bo = w
	bp = i
	aB = v
	goto aV
aR:
	m.StepsLeft = b - 1
	dF = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dG = m.G1
	if dG == bl {
		B = ay
		C = az
		D = aA
		E = bl
		goto a
	}
	bm = dF
	goto aS
aT:
	m.StepsLeft = b - 1
	dI = Fn3563(m, j)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		B = x
		C = j
		D = y
		E = 2
		goto a
	}
	bn = dI
	goto aU
aW:
	bt = aB
	goto m
aX:
	m.StepsLeft = b - 1
	Fn4103(m, k)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		B = k
		C = z
		D = A
		E = 3
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	dP = *(*int32)(unsafe.Add(a, _consts[61]))
	aC = dP
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		B = aC
		C = br
		D = bs
		E = 4
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b
	return bu
}
func Fn5228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, a9, ba, bb, bc, bd, an, be, bf, I, ao, bg, bh, bi, bj, bk int32
	var bl, bm, s, bn, bo, ap, t, u, bp, aq, bq, ar, v, br, bs, bt int32
	var bu, bv, J, bw, bx, by, as, at, au, bz, bA, bB, bC, bD, bE, bF int32
	var K, bG, av, aw, bH, w, L, j, bI, ax, N, x, bJ, O, bK, bL int32
	var P, k, bM, ay, bN, bO, y, bP, Q, bQ, bR, az, aA, z, R, bS int32
	var A, S, bT, bU, B, aB, bV, T, aC, U, aD, bW, aE, bX, bY, l int32
	var bZ, aF, aG, aH, b0, b1, b2, b3, b4, b5, V, b6, b7, b8, aI, b9 int32
	var W, ca, e, cb, cc, aJ, cd, ce, X, cf, cg, ch, ci, cj, f, ck int32
	var cl, cm, cn, co, cp, C, D, Y, E, Z, aK, cq, n, cr, cs, ct int32
	var cu, cv, cw, cx, aa, cy, aL, ab, cz, cA, d, cB, cC, aM, o, cD int32
	var ac, ad, aN, cE, ae, aO, cF, aP, cG, cH, aQ, aR, aS, aT, cI, cJ int32
	var cK, cL, cM, cN, g, cO, cP, cQ, aU, aV, cR, aW, F, cS, aX, cT int32
	var cU, cV, cW, cX, cY, cZ, c, c0, c1, c2, c3, c4, c5, c6, h, c7 int32
	var af, c8, c9, aY, aZ, a0, ag, da, a1, db, dc, G, dd, de, p, df int32
	var a2, dg, dh, a3, di, a4, H, dj, dk, dl, ah, dm, i, dn, do, dp int32
	var a5, dq, dr, ai, ds, dt, du, q, r, dv, dw, dx, dy, dz, a6, dA int32
	var dB, dC, dD, dE, aj, dF, a7, dG, ak, al, dH, dI, dJ, dK, dL, dM int32
	var a8, dN, dO, dP int32
	am = 0
	a9 = m.G1
	if a9 == 2 {
		goto m
	}
	I = l0
	ao = am
n:
	bg = m.G1
	if bg == 2 {
		goto o
	}
	s = am
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	t = I
	u = ao
r:
	bp = m.G1
	if u != 0 {
		goto s
	}
	aq = 1
t:
	if aq != 0 {
		goto u
	}
	e = t
v:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto w
	}
	aJ = e & 3
x:
	if cb|aJ == 0 {
		goto y
	}
z:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	aW = e
B:
	F = aW
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(s == 2) != 0 {
		goto D
	}
	a7 = F
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(an)))
	bf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	I = be
	ao = bf
	goto n
c:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = al
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ak
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = u
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	m.StepsLeft = b
	return 0
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	s = bm
	goto p
q:
	bo = *(*int32)(unsafe.Add(a, uint32(I+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	t = ap
	u = ap & -3
	goto r
s:
	aq = bp
	goto t
u:
	bq = m.G1
	ar = 0
	if base.B2i32(bq == ar)|base.B2i32(s == ar) != 0 {
		goto G
	}
	W = t
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	e = W
	goto v
G:
	v = 0
	br = m.G1
	if br == 2 {
		goto J
	}
	as = v
	at = v
	au = v
K:
	bz = m.G1
	if bz == 2 {
		goto L
	}
	K = v
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	w = as
	L = at
	j = au
O:
	bI = m.G1
	if bI == 0 {
		goto P
	}
	N = w
	x = L
Q:
	bJ = m.G1
	if bJ == 0 {
		goto R
	}
	k = N
S:
	bM = m.G1
	ay = 0
	if base.B2i32(bM == ay)|base.B2i32(K == ay) != 0 {
		goto T
	}
	y = x
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	az = k
	aA = y
W:
	z = az
	R = aA
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	A = z
	S = R
f:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	U = A
	aD = S
aa:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(K == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	l = U
b:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		ak = t
		al = 0
		goto c
	}
	W = aI
	goto H
J:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	by = *(*int32)(unsafe.Add(a, uint32(J)+4))
	as = bw
	at = by
	au = bx
	goto K
h:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aH
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = j
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	aI = 0
	goto g
L:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	K = bF
	goto M
N:
	av = m.G0
	aw = av - 16
	m.G0 = aw
	bH = *(*int32)(unsafe.Add(a, _consts[42]))
	w = bH
	L = av
	j = aw
	goto O
P:
	if w != 0 {
		A = w
		S = L
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	N = base.B2i32(ax < 0)
	x = ax
	goto Q
R:
	if N != 0 {
		k = 2
		goto S
	}
	O = x & 16777215
	bK = *(*int32)(unsafe.Add(a, _consts[44]))
	if O < bK {
		goto af
	}
	P = 0
ag:
	*(*int32)(unsafe.Add(a, _consts[42])) = P
	z = P
	R = O
	goto X
af:
	bL = *(*int32)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[45])))
	P = bL
	goto ag
T:
	m.StepsLeft = b - 1
	bN = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aF = k
		aG = x
		aH = 0
		goto h
	}
	y = bN
	goto U
V:
	if y < 0 {
		l = k
		goto b
	}
	Q = y & 16777215
	bQ = *(*int32)(unsafe.Add(a, _consts[44]))
	if bQ <= Q {
		l = k
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q<<4)+uint32(_consts[45])))
	az = bR
	aA = Q
	goto W
Y:
	if z != 0 {
		A = z
		S = R
		goto f
	}
	l = 2
	goto b
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(A+68)))
	B = bU & 16777215
	aB = base.B2i32(255 < uint32(B))
	if aB == 0 {
		goto ah
	}
	aC = aB
ai:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	U = aC
	aD = B
	goto aa
ah:
	bV = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	T = Fn3087(m, bV, B)
	a = m.M
	b = m.StepsLeft
	if T != 2 {
		l = T
		goto b
	}
	aC = T
	goto ai
ab:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, j)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bX = m.G1
	if bX == aE {
		aF = U
		aG = aD
		aH = aE
		goto h
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = j + 16
	aI = l
	goto g
I:
	m.StepsLeft = b
	return W
w:
	aJ = u
	goto x
y:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 == 11 {
		F = e
		goto C
	}
	goto z
A:
	X = 0
	cf = m.G1
	if cf == 2 {
		goto aj
	}
	C = e
	D = 11
	Y = 16923455
	E = 3441
	Z = X
	aK = X
ak:
	cq = m.G1
	if cq != 0 {
		goto al
	}
	n = 2
am:
	cr = m.G1
	if cr == 2 {
		goto an
	}
	aa = X
ao:
	cy = m.G1
	aL = 0
	if base.B2i32(cy == aL)|base.B2i32(aa == aL) != 0 {
		goto ap
	}
	d = Z
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	ae = D
	aO = n
as:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(aa == 1) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = 1
	cR = m.G1
	if cR == aV {
		ak = e
		al = aV
		goto c
	}
	aW = aU
	goto B
j:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aT
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aR
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	aU = 0
	goto i
aj:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = ck
	D = cl
	Y = cm
	E = cn
	Z = co
	aK = cp
	goto ak
al:
	n = aK
	goto am
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aa = cx
	goto ao
ap:
	ab = 0
	m.StepsLeft = b - 1
	cz = Fn8762(m, C, E, ab, ab)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aQ = D
		aR = n
		aS = Z
		aT = ab
		goto j
	}
	d = cz
	goto aq
ar:
	switch d - 2 {
	case 0, 8:
		aN = n
		goto aw
	default:
	}
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = n
	ad = cC & 31
l:
	if ad != D {
		goto ax
	}
	aN = d
aw:
	aU = aN
	goto i
ax:
	m.StepsLeft = b - 1
	cE = Fn7947(m, E)
	a = m.M
	b = m.StepsLeft
	ae = cE
	aO = ac
	goto as
k:
	aM = 1
	o = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(o) <= 5)&(int32(base.Ui32(int32(43))>>(uint(o)%32))&aM) == 0 {
		ac = o
		ad = d&aM | 20
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[63])))
	ac = o
	ad = cD
	goto l
at:
	m.StepsLeft = b - 1
	Fn4040(m, C, Y, ae, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cG = m.G1
	if cG == aP {
		aQ = ae
		aR = aO
		aS = d
		aT = aP
		goto j
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aX = 0
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	c = F
az:
	c0 = m.G1
	if c0 == 2 {
		goto aA
	}
	h = aX
aB:
	c7 = m.G1
	if c7 != 0 {
		goto aC
	}
	af = base.B2i32(c == 0)
aD:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto aE
	}
	if af != 0 {
		i = c
		goto d
	}
	if c&3 != 0 {
		i = c
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&2048 != 0 {
		i = c
		goto d
	}
	aZ = base.B2i32(aY&16415 != 16389)
aF:
	if aZ != 0 {
		goto aG
	}
	a0 = 1
aH:
	ag = 0
	da = m.G1
	if base.B2i32(da == ag)|base.B2i32(h == ag) != 0 {
		goto aI
	}
	a1 = ag
aJ:
	if a1 != 0 {
		goto aK
	}
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	p = c
aN:
	df = m.G1
	if p != 0 {
		goto aO
	}
	a2 = 1
aP:
	if a2 != 0 {
		goto aQ
	}
	H = p
aR:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 2) != 0 {
		goto aS
	}
	ah = H
aT:
	dm = m.G1
	if dm == 0 {
		goto aU
	}
	i = ah
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto aV
	}
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	a5 = i
aY:
	dq = m.G1
	if dq == 0 {
		goto aZ
	}
	ai = a5
a0:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto a1
	}
a2:
	du = m.G1
	if du == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dF = m.G1
	if dF == 1 {
		ak = F
		al = 2
		goto c
	}
	a7 = aj
	goto E
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c = cZ
	goto az
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = r
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + a6
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = q
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a6
	aj = 0
	goto e
aA:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	h = c6
	goto aB
aC:
	af = aX
	goto aD
aE:
	aZ = af
	goto aF
aG:
	a0 = c8
	goto aH
aI:
	a1 = a0
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		q = c
		r = 0
		goto a
	}
	goto aL
aM:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G == 0 {
		a5 = G
		goto aY
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G+72)))
	if dd != 0 {
		de = *(*int32)(unsafe.Add(a, uint32(G+68)))
		p = de
		goto aN
	}
	aj = 2
	goto e
aO:
	a2 = df
	goto aP
aQ:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 1) != 0 {
		goto a4
	}
	a4 = p
a5:
	H = a4
	goto aR
a4:
	m.StepsLeft = b - 1
	dh = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	di = m.G1
	if di == a3 {
		q = p
		r = a3
		goto a
	}
	a4 = dh
	goto a5
aS:
	m.StepsLeft = b - 1
	dk = Fn3563(m, H)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		q = H
		r = 2
		goto a
	}
	ah = dk
	goto aT
aU:
	aj = ah
	goto e
aV:
	m.StepsLeft = b - 1
	Fn4103(m, i)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = i
		r = 3
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dr = *(*int32)(unsafe.Add(a, _consts[61]))
	ai = dr
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		q = ai
		r = 4
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b
	return a7
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, r, s, t, u, i int32
	var aj, ak, al, am, an, ao, ap, j, aq, F, v, ar, as, at, au, av int32
	var k, aw, ax, ay, az, d, l, G, H, aA, aB, aC, aD, aE, aF, aG int32
	var w, aH, aI, I, f, c, aJ, aK, J, aL, aM, K, n, aN, L, aO int32
	var aP, x, y, aQ, N, aR, aS, O, P, Q, R, aT, aU, aV, aW, aX int32
	var aY, o, aZ, a0, a1, S, a2, g, a3, p, a4, z, a5, a6, q, a7 int32
	var A, a8, a9, T, ba, bb, bc, bd, be, bf, bg, U, bh, bi, bj, bk int32
	var bl, bm, bn, V, bo, bp, B, bq, W, X, br, bs, bt, bu, bv, bw int32
	var bx, Y, by, bz, bA, bB, bC, bD, bE, bF, C, D, E, bG, bH, bI int32
	var bJ, bK, bL, h, bM, bN, bO int32
	Z = m.G1
	if Z == 2 {
		goto f
	}
	r = l0
	s = l1
	t = l2
	u = l3
	i = l4
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	j = 0
i:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(j == F) != 0 {
		goto j
	}
	g = r
k:
	a3 = m.G1
	if a3 != 0 {
		goto l
	}
	p = base.B2i32(g == 0)
m:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	q = p
o:
	a7 = m.G1
	if a7 != 0 {
		goto p
	}
	A = base.B2i32(g == 0)
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
b:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = E
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = ae
	s = af
	t = ag
	u = ah
	i = ai
	goto g
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	j = ap
	goto i
j:
	v = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	d = i
	l = 16838567
	G = v
	H = v
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	w = v
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	f = G
	c = H
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	aK = m.G1
	J = 0
	if base.B2i32(aK == J)|base.B2i32(w == J) != 0 {
		goto E
	}
F:
	aM = m.G1
	if aM != 0 {
		goto G
	}
	K = base.B2i32(d != 2)
H:
	n = K
c:
	aN = m.G1
	if aN == 0 {
		goto I
	}
	L = n
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	x = d
	y = l
L:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto M
	}
N:
	aS = m.G1
	if aS == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = m.G1
	if a2 == 1 {
		C = r
		D = i
		E = 0
		goto a
	}
	g = S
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
	d = aw
	l = ax
	G = az
	H = ay
	goto y
e:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	S = 0
	goto d
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = aG
	goto A
B:
	aI = m.G0
	I = aI - 32
	m.G0 = I
	f = 1
	c = I
	goto C
D:
	switch d {
	case 0:
		goto P
	default:
	case 6:
		n = f
		goto c
	}
	L = f
	goto J
P:
	n = 0
	goto c
E:
	m.StepsLeft = b - 1
	Fn4006(m, 17977440, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		O = d
		P = l
		Q = f
		R = 0
		goto e
	}
	goto F
G:
	K = f
	goto H
I:
	m.G0 = c + 32
	S = n
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	x = aP
	y = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, x, 17977440, y)
	a = m.M
	b = m.StepsLeft
	N = 1
	aR = m.G1
	if aR == N {
		O = x
		P = y
		Q = L
		R = N
		goto e
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = i
	goto m
n:
	z = 1
	m.StepsLeft = b - 1
	a5 = Fn5264(m, s, t, u, p, z)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == z {
		C = g
		D = p
		E = z
		goto a
	}
	q = a5
	goto o
p:
	A = g
	goto q
r:
	if A != 0 {
		goto b
	}
	if q != 2 {
		goto b
	}
	goto s
t:
	T = 0
	ba = m.G1
	if ba == 2 {
		goto Q
	}
	U = T
R:
	bh = m.G1
	if bh == 2 {
		goto S
	}
	V = T
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	B = U
V:
	bq = m.G1
	W = 0
	if base.B2i32(bq == W)|base.B2i32(V == W) != 0 {
		goto W
	}
X:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
Z:
	bD = m.G1
	if bD == 1 {
		C = A
		D = q
		E = 2
		goto a
	}
	goto u
Q:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	U = bg
	goto R
aa:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = X
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + Y
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = B
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + Y
	goto Z
S:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	V = bn
	goto T
U:
	bp = *(*int32)(unsafe.Add(a, _consts[64]))
	B = bp
	goto V
W:
	X = 0
	m.StepsLeft = b - 1
	Fn3993(m, B, 16902570, X)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return q
}
func Fn5332(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, N, c, r, s, t int32
	var u, O, P, Q, R, S, T, U, n, V, W, h, X, i, f, j int32
	var k, Y, v, Z, aa, ab, ac, ad, ae, l, o, p, q, af, ag, w int32
	var ah, x, ai, y, z, A, B, C, aj, ak, al, am, an, ao, g, ap int32
	var aq, ar int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	r = d
	s = d
	t = d
	u = d
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	n = d
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	i = r
	f = s
	j = t
	k = u
g:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(n == v) != 0 {
		goto h
	}
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = c
	o = i
	p = j
	q = k
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
	x = l
m:
	ai = m.G1
	if ai == 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = I
	r = N
	s = J
	t = K
	u = L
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
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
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
	n = U
	goto e
f:
	W = m.G0
	h = W - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 12
	f = h
	j = h + 8
	k = X
	goto g
h:
	m.StepsLeft = b - 1
	Fn5325(m, k, i, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		y = c
		z = i
		A = j
		B = k
		C = 0
		goto a
	}
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = ae
	o = ac
	p = ad
	q = ab
	goto k
l:
	m.StepsLeft = b - 1
	ag = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, q, o, p)
	a = m.M
	b = m.StepsLeft
	w = 1
	ah = m.G1
	if ah == w {
		y = l
		z = o
		A = p
		B = q
		C = w
		goto a
	}
	x = ag
	goto m
n:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
}
func Fn5497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, x, y, z, A, c, B, C, D, E, F, d, h, i, n int32
	var o, G, H, I, J, K, L, N, p, O, k, l, P, q, Q, R int32
	var e, S, r, T, U, s, t, u, f, V, v, W, X, Y, Z, aa int32
	var ab, g, ac, ad, ae int32
	j = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	d = l0
	h = l1
	i = l2
	n = j
	o = j
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	p = j
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	k = n
	l = o
g:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto h
	}
	e = i
i:
	S = m.G1
	if S == 0 {
		goto j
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
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = B
	h = C
	i = D
	n = F
	o = E
	goto c
k:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 20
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
	p = N
	goto e
f:
	k = h - 6
	l = 0
	goto g
h:
	m.StepsLeft = b - 1
	Q = Fn5043(m, i, k)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto k
	}
	e = Q
	goto i
j:
	if e != 2 {
		goto l
	}
	v = l
m:
	m.StepsLeft = b
	return v
l:
	r = e + 16
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if T&32 != 0 {
		goto n
	}
	s = r
o:
	t = h - 1
	u = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if u < t {
		goto p
	}
	f = t
q:
	if f == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, d, s, f)
a:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(V)
	v = d
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U
	goto o
p:
	f = u
	goto q
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Z, aa, ab, ac, ad, i, ae, af, ag, ah, g, c, d, B, ai int32
	var aj, ak, al, am, an, ao, t, ap, j, aq, ar, k, as, C, D, at int32
	var au, av, aw, ax, l, ay, az, aA, aB, h, e, f, E, aC, aD, aE int32
	var aF, aG, aH, aI, u, aJ, n, aK, aL, o, aM, F, aN, aO, v, aP int32
	var aQ, w, p, aR, G, aS, H, aT, I, aU, J, aV, K, L, aW, N int32
	var O, P, aX, aY, aZ, a0, a1, a2, q, a3, a4, a5, x, a6, y, a7 int32
	var a8, z, r, a9, Q, ba, R, bb, S, bc, T, bd, U, V, be, W int32
	var X, Y, bf, bg, bh, bi, bj, bk, s, bl, bm, bn int32
	A = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	g = l0
	c = l1
	d = l2
	B = A
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = A
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	j = base.B2i32(d == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	k = j
k:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(t == C) != 0 {
		goto l
	}
	y = k
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	z = d
	r = y
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	S = g
q:
	bc = m.G1
	if S|bc == 0 {
		V = r
		goto r
	}
	T = r
s:
	bd = m.G1
	if bd != 0 {
		goto t
	}
	U = 1
u:
	V = U
r:
	be = m.G1
	if be == 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = ae
	c = ah
	d = af
	B = ag
	goto e
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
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
	t = ao
	goto g
h:
	j = B
	goto i
j:
	if j != 0 {
		T = j
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+32)))
	k = ar
	goto k
l:
	D = 0
	at = m.G1
	if at == 2 {
		goto w
	}
	h = g
	e = c
	f = k
	E = D
x:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	u = D
z:
	aJ = m.G1
	if aJ != 0 {
		goto A
	}
	n = base.B2i32(f == 0)
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	o = n
D:
	aM = m.G1
	F = 0
	if base.B2i32(aM == F)|base.B2i32(u == F) != 0 {
		goto E
	}
	v = o
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	w = f
	p = v
H:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	I = h
J:
	aU = m.G1
	if I|aU == 0 {
		L = p
		goto K
	}
	J = p
L:
	aV = m.G1
	if aV != 0 {
		goto M
	}
	K = 1
N:
	L = K
K:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a6 = m.G1
	if a6 == 1 {
		W = d
		X = k
		Y = 0
		goto b
	}
	y = x
	goto m
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = ay
	e = aB
	f = az
	E = aA
	goto x
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	x = 0
	goto a
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto z
A:
	n = E
	goto B
C:
	if n != 0 {
		J = n
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	o = aL
	goto D
E:
	m.StepsLeft = b - 1
	aN = Fn5529(m, h, e, o)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		N = f
		O = o
		P = 0
		goto c
	}
	v = aN
	goto F
G:
	if v != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
		w = aQ
		p = 0
		goto H
	}
	x = 0
	goto a
I:
	G = 0
	m.StepsLeft = b - 1
	aS = Fn5554(m, h, e, e, e, w, G, G)
	a = m.M
	b = m.StepsLeft
	H = 1
	aT = m.G1
	if aT == H {
		N = w
		O = p
		P = H
		goto c
	}
	I = aS
	goto J
M:
	K = J
	goto N
O:
	x = L
	goto a
n:
	if y != 0 {
		a8 = *(*int32)(unsafe.Add(a, uint32(d+24)))
		z = a8
		r = 0
		goto o
	}
	m.StepsLeft = b
	return 0
p:
	Q = 0
	m.StepsLeft = b - 1
	ba = Fn5554(m, g, c, c, c, z, Q, Q)
	a = m.M
	b = m.StepsLeft
	R = 1
	bb = m.G1
	if bb == R {
		W = z
		X = r
		Y = R
		goto b
	}
	S = ba
	goto q
t:
	U = T
	goto u
v:
	m.StepsLeft = b
	return V
}
func Fn5700(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, y, z, A, B, h, C, D, E, d, i, j, F, G, H int32
	var I, J, K, L, k, N, p, O, P, c, Q, l, R, e, S, T int32
	var f, n, U, q, V, W, r, X, s, Y, Z, aa, ab, t, u, v int32
	var w, ac, ad, ae, af, ag, ah, o, ai, aj, ak int32
	g = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	d = l0
	i = g
	j = g
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	k = g
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(k == p) != 0 {
		goto g
	}
	c = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	f = d
	n = j
j:
	U = m.G1
	if f != 0 {
		goto k
	}
	q = 1
l:
	if q != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = C
	i = E
	j = D
	goto d
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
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
	k = L
	goto f
g:
	m.StepsLeft = b - 1
	O = Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		t = d
		u = i
		v = j
		w = 0
		goto a
	}
	c = O
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l+86))))
	if R&32 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+108)))
	if e == 0 {
		goto b
	}
	if c != e {
		goto p
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l+32)))
	m.StepsLeft = b
	return S
p:
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	f = base.B2i32(e != T)
	n = e
	goto j
k:
	q = U
	goto l
m:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	s = f
r:
	Y = m.G1
	if Y == 0 {
		goto s
	}
	goto n
q:
	m.StepsLeft = b - 1
	W = Fn5669(m, c)
	a = m.M
	b = m.StepsLeft
	r = 1
	X = m.G1
	if X == r {
		t = f
		u = c
		v = n
		w = r
		goto a
	}
	s = W
	goto r
s:
	m.StepsLeft = b
	return s
o:
	aa = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	m.StepsLeft = b
	return ab
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, d, H, I, J, K, k, e, q, r, L int32
	var N, O, P, Q, R, S, l, T, U, s, c, t, V, W, u, f int32
	var g, h, n, X, v, Y, Z, o, aa, w, ab, p, ac, x, ad, ae int32
	var y, z, af, A, B, ag, ah, ai, aj, ak, al, i, am, an, ao int32
	j = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	k = l0
	e = l1
	q = j
	r = j
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	l = j
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	f = k
	g = e
	h = q
	n = r
g:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(l == v) != 0 {
		goto h
	}
	o = f
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	p = o
k:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
m:
	ae = m.G1
	if ae != 0 {
		goto n
	}
	y = 6
o:
	z = y
p:
	af = m.G1
	if af == 0 {
		goto q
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
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = H
	e = K
	q = I
	r = J
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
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
	l = S
	goto e
f:
	U = m.G0
	s = 16
	c = U - s
	m.G0 = c
	t = e + s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if V&32 != 0 {
		goto r
	}
	u = t
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	f = k + 236
	g = c + 12
	h = c
	n = c + 8
	goto g
r:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W
	goto s
h:
	m.StepsLeft = b - 1
	Y = Fn7475(m, f, g, n)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = f
		B = 0
		goto a
	}
	o = Y
	goto i
j:
	w = 0
	if o == w {
		z = w
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = ab
	goto k
l:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	x = 1
	ad = m.G1
	if ad == x {
		A = p
		B = x
		goto a
	}
	goto m
n:
	y = g
	goto o
q:
	m.G0 = h + 16
	m.StepsLeft = b
	return z
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, aI, aJ, aK, aL, aM, q, aN, aO, aP, aQ, H, r, f, ae, aR int32
	var aS, aT, aU, aV, aW, aX, s, aY, aZ, I, g, a0, af, J, a1, a2 int32
	var a3, a4, a5, K, a6, a7, a8, c, ag, ah, a9, ba, bb, bc, bd, be int32
	var bf, j, bg, bh, ai, L, k, bi, bj, aj, ak, al, t, bk, am, bl int32
	var bm, N, bn, h, an, bo, ao, bp, e, l, bq, br, ap, bs, u, bt int32
	var O, v, bu, bv, bw, aq, P, ar, bx, Q, as, by, bz, R, bA, bB int32
	var bC, w, x, y, bD, bE, bF, bG, bH, bI, S, bJ, bK, bL, at, bM int32
	var z, bN, T, bO, bP, bQ, bR, bS, U, bT, bU, bV, d, au, av, bW int32
	var bX, bY, bZ, b0, b1, b2, n, b3, b4, aw, A, i, b5, b6, b7, o int32
	var b8, ax, b9, ay, ca, cb, V, cc, p, cd, az, ce, aA, cf, W, cg int32
	var B, ch, ci, cj, aB, ck, cl, aC, C, aD, cm, cn, co, aE, cp, D int32
	var E, F, cq, cr, cs, ct, cu, cv, X, cw, cx, cy, aF, aG, cz, Y int32
	var cA, aH, cB, Z, cC, cD, cE, aa, ab, ac, cF, cG, cH, cI, cJ, cK int32
	var G, cL, cM, cN int32
	ad = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	H = l0
	r = l1
	f = l2
	ae = ad
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	s = ad
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	g = ae
m:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(s == af) != 0 {
		goto n
	}
	z = r
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Y = f
q:
	cA = m.G1
	if cA == 0 {
		goto r
	}
	Z = Y
s:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(s == 2) != 0 {
		goto t
	}
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H = aN
	r = aQ
	f = aO
	ae = aP
	goto i
c:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ac
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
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
	s = aX
	goto k
l:
	aZ = m.G0
	I = aZ - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = f
	g = I
	goto m
n:
	J = 0
	a1 = m.G1
	if a1 == 2 {
		goto w
	}
	c = r
	ag = J
	ah = J
x:
	a9 = m.G1
	if a9 == 2 {
		goto y
	}
	j = J
z:
	bg = m.G1
	if bg == 0 {
		goto A
	}
	L = ag
	k = ah
B:
	bi = m.G1
	if bi|L == 0 {
		goto C
	}
	t = L
D:
	bk = m.G1
	am = 0
	if base.B2i32(bk == am)|base.B2i32(j == am) != 0 {
		goto E
	}
	N = c
F:
	bn = m.G1
	if bn == 0 {
		P = N
		ar = t
		goto G
	}
	h = N
	an = t
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	e = h
	l = an
d:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
	u = l
K:
	bt = m.G1
	if base.B2i32(bt == 0)&base.B2i32(u == 2) != 0 {
		Q = e
		as = u
		goto L
	}
	O = e
	v = u
M:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	aq = O
O:
	P = aq
	ar = v
G:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	Q = P
	as = ar
L:
	by = m.G1
	if by == 0 {
		goto Q
	}
	R = Q
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bM = m.G1
	if bM == 1 {
		aa = r
		ab = f
		ac = 0
		goto c
	}
	z = at
	goto o
w:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = a6
	ag = a8
	ah = a7
	goto x
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = y
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	at = 0
	goto e
y:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	j = bf
	goto z
A:
	bh = m.G0
	ai = bh - 16
	m.G0 = ai
	L = base.B2i32(c&255 == 14)
	k = ai
	goto B
C:
	bj = base.B2i32(c == 0)
	if c == 0 {
		e = c
		l = bj
		goto d
	}
	aj = c & 3
	if aj != 0 {
		e = c
		l = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = base.B2i32(ak&31 != 20)
	if ak&31 != 20 {
		h = c
		an = al
		goto H
	}
	t = al
	goto D
E:
	m.StepsLeft = b - 1
	bl = Fn7932(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		w = c
		x = t
		y = 0
		goto a
	}
	N = bl
	goto F
I:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = base.B2i32(ao&31 != 5)
	if ao&31 != 5 {
		e = h
		l = bp
		goto d
	}
	O = h
	v = h
	goto M
J:
	m.StepsLeft = b - 1
	br = Fn6096(m, e, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bs = m.G1
	if bs == ap {
		w = e
		x = l
		y = ap
		goto a
	}
	u = br
	goto K
N:
	m.StepsLeft = b - 1
	bv = Fn7941(m, v)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		w = O
		x = v
		y = 2
		goto a
	}
	aq = bv
	goto O
P:
	m.G0 = k + 16
	at = P
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	R = bz
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16860708, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		w = R
		x = as
		y = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	T = 0
	bO = m.G1
	if bO == 2 {
		goto V
	}
	d = f
	au = T
	av = T
W:
	bW = m.G1
	if bW == 2 {
		goto X
	}
	n = T
Y:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	A = au
	i = av
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	o = A
ac:
	b8 = m.G1
	if o != 0 {
		goto ad
	}
	ax = 1
ae:
	if ax != 0 {
		goto af
	}
	p = o
ag:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 1) != 0 {
		goto ah
	}
	W = d
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
	B = W
ak:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 2) != 0 {
		goto al
	}
	aB = B
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	aC = aB
ao:
	C = aC
	aD = p
ap:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(n == 3) != 0 {
		goto aq
	}
	aE = C
ar:
	cp = m.G1
	if cp == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	cz = m.G1
	if cz == aG {
		aa = z
		ab = f
		ac = aG
		goto c
	}
	Y = aF
	goto q
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	bU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d = bT
	au = bV
	av = bU
	goto W
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = F
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = i
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	aF = 0
	goto f
X:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	n = b2
	goto Y
Z:
	b4 = m.G0
	aw = b4 - 16
	m.G0 = aw
	A = base.B2i32(d == 0)
	i = aw
	goto aa
ab:
	if A != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6&31 == 5 {
		C = d
		aD = A
		goto ap
	}
g:
	b7 = *(*int32)(unsafe.Add(a, _consts[66]))
	o = b7
	goto ac
ad:
	ax = b8
	goto ae
af:
	b9 = m.G1
	ay = 0
	if base.B2i32(b9 == ay)|base.B2i32(n == ay) != 0 {
		goto at
	}
	V = o
au:
	cc = m.G1
	if cc == 0 {
		goto av
	}
aw:
	p = V
	goto ag
at:
	m.StepsLeft = b - 1
	ca = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		D = d
		E = o
		F = 0
		goto b
	}
	V = ca
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[66])) = V
	goto aw
ah:
	az = 0
	m.StepsLeft = b - 1
	ce = Fn8763(m, d, p, az, az, d)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cf = m.G1
	if cf == aA {
		D = d
		E = p
		F = aA
		goto b
	}
	W = ce
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W
	B = i + 12
	goto ak
al:
	m.StepsLeft = b - 1
	ci = Fn7606(m, B)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		D = B
		E = p
		F = 2
		goto b
	}
	aB = ci
	goto am
an:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = cl
	goto ao
aq:
	m.StepsLeft = b - 1
	cn = Fn4283(m, C)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		D = C
		E = aD
		F = 3
		goto b
	}
	aE = cn
	goto ar
as:
	m.G0 = i + 16
	aF = aE
	goto f
r:
	aH = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aH))) = Y
	cB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = cB
	goto s
t:
	m.StepsLeft = b - 1
	Fn8521(m, H, z, Z)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aa = z
		ab = Z
		ac = 2
		goto c
	}
	goto u
v:
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn5800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, K, L, N, O, P, g, Q, R, S, T, e, h, d, t, U int32
	var V, W, X, Y, Z, aa, f, ab, B, ac, ad, ae, c, af, ag, C int32
	var ah, D, ai, E, i, j, aj, ak, al, u, am, an, ao, ap, aq, k int32
	var ar, as, at, au, v, w, F, G, av, aw, ax, ay, az, aA, aB, H int32
	var aC, aD, l, aE, x, y, z, aF, I, J, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, n, aP, aQ, aR, aS, aT, aU, aV, o, p, q, r, aW int32
	var aX, aY, aZ, a0, a1, s, a2, a3, a4 int32
	_, _ = aG, aU
	A = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	e = l0
	h = l1
	d = l2
	t = A
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	f = A
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(f == B) != 0 {
		goto h
	}
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	c = t
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	D = e
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	i = D
	j = d
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 3) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = Q
	h = T
	d = R
	t = S
	goto e
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = r
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	f = aa
	goto g
h:
	m.StepsLeft = b - 1
	Fn5790(m, h, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		o = e
		p = d
		q = t
		r = 0
		goto b
	}
	goto i
j:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ae
	goto k
l:
	m.StepsLeft = b - 1
	ag = Fn7565(m, c, e, h)
	a = m.M
	b = m.StepsLeft
	C = 1
	ah = m.G1
	if ah == C {
		o = e
		p = d
		q = c
		r = C
		goto b
	}
	D = ag
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = base.B2i32(E == 0)
	j = E
	goto o
p:
	if i != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ak < 1024 {
		goto a
	}
	goto q
r:
	u = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	v = j
	w = c
	F = u
	G = u
v:
	av = m.G1
	if av == 2 {
		goto w
	}
	H = u
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	x = w
	y = F
	z = G
z:
	aF = m.G1
	I = 0
	if base.B2i32(aF == I)|base.B2i32(H == I) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		o = i
		p = j
		q = c
		r = 2
		goto b
	}
	goto s
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = ar
	w = as
	F = au
	G = at
	goto v
D:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	goto c
w:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	H = aB
	goto x
y:
	aD = m.G0
	l = aD - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	aE = *(*int32)(unsafe.Add(a, _consts[67]))
	x = aE
	y = l + 12
	z = l
	goto z
A:
	J = 1
	m.StepsLeft = b - 1
	aG = Fn8712(m, v, x, J, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == J {
		goto D
	}
	goto B
C:
	m.G0 = z + 16
	goto c
t:
	m.StepsLeft = b - 1
	aU = Fn7528(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		o = i
		p = j
		q = c
		r = 3
		goto b
	}
	goto a
	goto a
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, T, U, V, W, i, X, Y, Z, b, w, f, aa, ab, ac, ad int32
	var ae, af, ag, j, ah, ai, k, aj, x, ak, l, al, y, z, am, an int32
	var ao, ap, aq, ar, as, A, at, au, av, aw, ax, ay, az, B, aA, aB int32
	var d, aC, C, aD, D, aE, aF, n, aG, E, aH, aI, aJ, aK, aL, aM int32
	var F, aN, aO, aP, aQ, aR, G, aS, o, aT, g, aU, p, e, aV, q int32
	var H, aW, aX, r, I, aY, aZ, s, J, a0, a1, K, h, a2, t, L int32
	var a3, N, a4, u, a5, O, a6, a7, a8, P, Q, R, a9, ba, bb, bc int32
	var bd, be, v, bf, bg, bh int32
	S = m.G1
	if S == 2 {
		goto f
	}
	b = l0
	w = l1
	f = l2
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	j = 0
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	k = w
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	l = k
m:
	al = m.G1
	y = 0
	if base.B2i32(al == y)|base.B2i32(j == y) != 0 {
		goto n
	}
	o = l
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	u = b
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto u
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
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = X
	w = Y
	f = Z
	goto g
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = R
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	m.StepsLeft = c
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	j = ag
	goto i
j:
	ai = *(*int32)(unsafe.Add(a, _consts[68]))
	k = base.B2i32(ai == b)
	goto k
l:
	if k != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[69]))
	ak = base.B2i32(x == b)
	if x == b {
		goto a
	}
	l = ak
	goto m
n:
	z = 0
	am = m.G1
	if am == 2 {
		goto v
	}
	A = z
w:
	at = m.G1
	if at == 2 {
		goto x
	}
	B = z
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	d = A
A:
	aC = m.G1
	if d != 0 {
		goto B
	}
	C = 1
C:
	if C != 0 {
		goto D
	}
	E = d
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		P = b
		Q = l
		R = 0
		goto b
	}
	o = G
	goto o
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	A = as
	goto w
G:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + F
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + F
	G = 0
	goto c
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	B = az
	goto y
z:
	aB = *(*int32)(unsafe.Add(a, _consts[70]))
	d = aB
	goto A
B:
	C = aC
	goto C
D:
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(B == D) != 0 {
		goto H
	}
	n = d
I:
	aG = m.G1
	if aG == 0 {
		goto J
	}
K:
	E = n
	goto E
H:
	m.StepsLeft = c - 1
	aE = Fn7939(m, 16862160, 8)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto G
	}
	n = aE
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[70])) = n
	goto K
F:
	G = E
	goto c
p:
	if b == o {
		goto a
	}
	g = 0
	aU = m.G0
	p = aU - 16
	if 174 < uint32(b) {
		goto L
	}
	e = b
M:
	if e == 0 {
		t = g
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(aV) <= uint32(e) {
		t = g
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	H = q + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if aW&1 == 0 {
		goto N
	}
	r = H
O:
	I = int32(uint32(e) >> 9)
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aY) <= uint32(I) {
		h = g
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = *(*int32)(unsafe.Add(a, uint32(aZ+I<<2)))
	if s == 0 {
		h = g
		goto e
	}
	J = s + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if a0&1 != 0 {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a1
Q:
	h = K + e&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	if h == 0 {
		goto R
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	t = a2
d:
	L = t
S:
	if L == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	N = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[73]))
	u = a4
	goto q
L:
	e = int32(uint32(b) >> 4)
	goto M
N:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	r = aX
	goto O
P:
	K = J
	goto Q
R:
	L = 0
	goto S
r:
	m.StepsLeft = c - 1
	Fn3993(m, u, 16809883, 0)
	a = m.M
	c = m.StepsLeft
	O = 1
	a6 = m.G1
	if a6 == O {
		P = u
		Q = o
		R = O
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = c
	return 0
}
func Fn5888(m *base.Module, l0 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, h, am, an, ao, E, F, G, ap, aq, ar int32
	var as, at, au, av, t, aw, ax, u, H, ay, i, j, v, az, I, w int32
	var aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, x, k, l, n int32
	var J, K, aL, aM, aN, aO, aP, aQ, aR, y, aS, aT, z, L, aU, aV int32
	var aW, o, p, A, aX, N, O, aY, aZ, c, a0, a1, P, q, r, B int32
	var a2, Q, R, S, a3, T, U, V, W, a4, X, a5, a6, Y, Z, aa int32
	var ab, a7, a8, a9, ba, bb, bc, f, bd, be, bf, ac, bg, d, bh, C int32
	var bi, bj, bk, ad, bl, bm, ae, af, ag, bn, bo, bp, bq, br, bs, s int32
	var bt, bu, bv int32
	var bw, D float64
	g = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	D = l0
	E = g
	F = g
	G = g
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	t = g
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	i = E
	j = F
	v = G
k:
	az = m.G1
	I = 0
	if base.B2i32(az == I)|base.B2i32(t == I) != 0 {
		goto l
	}
	d = i
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	C = j
o:
	bi = m.G1
	if bi == 0 {
		goto p
	}
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
a:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	bw = *(*float64)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = bw
	E = ao
	F = am
	G = an
	goto g
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ag
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*float64)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = v
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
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
	t = av
	goto i
j:
	ax = m.G0
	u = ax - 16
	m.G0 = u
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	ay = *(*int32)(unsafe.Add(a, _consts[74]))
	i = H
	j = ay
	v = u
	goto k
l:
	w = 0
	aA = m.G1
	if aA == 2 {
		goto t
	}
	x = i
	k = j
	l = 4
	n = 20
	J = w
	K = w
u:
	aL = m.G1
	if aL == 2 {
		goto v
	}
	y = w
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	o = x
	p = J
	A = K
y:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(y == N) != 0 {
		goto z
	}
	c = o
A:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c&3 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 26 {
		goto b
	}
	if q&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q & -131078
	R = q
	S = P
C:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	T = R
	U = S
	V = base.B2i32(a3&64 == 0)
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
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bg = m.G1
	if bg == 1 {
		ae = i
		af = j
		ag = 0
		goto c
	}
	d = ac
	goto m
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aF
	k = aK
	l = aG
	n = aH
	J = aI
	K = aJ
	goto u
e:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	ac = 0
	goto d
v:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = aR
	goto w
x:
	aT = m.G0
	z = aT - 16
	m.G0 = z
	L = 12
	aU = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+L)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	o = aW
	p = z
	A = z + L
	goto y
z:
	O = 1
	m.StepsLeft = b - 1
	aY = Fn4460(m, o, k, l, O, n, A)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == O {
		Y = o
		Z = l
		aa = n
		ab = 0
		goto e
	}
	c = aY
	goto A
B:
	T = l
	U = n
	V = k
	goto D
b:
	r = int32(uint32(P-12) >> 2)
	B = 127
	a2 = base.B2i32(uint32(r) < uint32(B))
	if uint32(r) < uint32(B) {
		goto J
	}
	Q = B
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q<<19 | 1610612736
	R = a2
	S = r
	goto C
J:
	Q = r
	goto K
E:
	W = a0
	goto F
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(y == 1) != 0 {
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
	a5 = m.G1
	if a5 == X {
		Y = c
		Z = T
		aa = U
		ab = X
		goto e
	}
	goto M
I:
	m.G0 = p + 16
	ac = c
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = D
	C = base.B2i32(d == 0)
	goto o
p:
	if C != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bj&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bl = m.G1
	if bl == ad {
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
func Fn5940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, S, T, U, V, W, o, X, Y, Z, e, B, i, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, C, ai, k, D, aj, E, ak, al, p, am int32
	var c, an, l, ao, ap, aq, ar, F, as, q, at, f, au, r, av, aw int32
	var ax, ay, az, s, aA, aB, aC, d, G, H, aD, aE, aF, aG, aH, aI int32
	var aJ, t, aK, aL, I, J, h, aM, n, g, aN, K, aO, aP, u, aQ int32
	var aR, aS, L, aT, N, aU, O, P, aV, aW, aX, aY, aZ, a0, v, a1 int32
	var a2, a3, Q, a4, R, a5, w, x, y, a6, a7, a8, a9, ba, bb, z int32
	var bc, bd, be int32
	A = 0
	S = m.G1
	if S == 2 {
		goto g
	}
	e = l0
	B = A
	i = 10
h:
	aa = m.G1
	if aa == 2 {
		goto i
	}
	j = A
j:
	ah = m.G1
	C = 1
	ai = m.G1
	if ai != 0 {
		goto k
	}
	k = base.B2i32(e&C == 0)
l:
	if k != 0 {
		goto m
	}
	D = C
n:
	if D != 0 {
		goto o
	}
	c = e
p:
	an = m.G1
	if an != 0 {
		goto q
	}
	l = base.B2i32(c == 0)
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
t:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	q = c
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	f = q
b:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	R = f
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e = X
	B = Z
	i = Y
	goto h
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = y
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(z))) = w
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = b
	return 0
i:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	j = ag
	goto j
k:
	k = B
	goto l
m:
	D = ah
	goto n
o:
	aj = m.G1
	E = 0
	if base.B2i32(aj == E)|base.B2i32(j == E) != 0 {
		goto A
	}
	p = e
B:
	am = m.G1
	if am == 0 {
		goto C
	}
	c = p
	goto p
A:
	m.StepsLeft = b - 1
	ak = Fn5938(m, e, i)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		w = e
		x = k
		y = 0
		goto c
	}
	p = ak
	goto B
C:
	m.StepsLeft = b
	return p
q:
	l = k
	goto r
s:
	if l != 0 {
		f = c
		goto b
	}
	if c&2 != 0 {
		f = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 10 {
		f = c
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	ar = Fn3292(m, c, i)
	a = m.M
	b = m.StepsLeft
	F = 1
	as = m.G1
	if as == F {
		w = c
		x = l
		y = F
		goto c
	}
	q = ar
	goto v
w:
	m.StepsLeft = b
	return q
x:
	r = 0
	av = m.G1
	if av == 2 {
		goto D
	}
	d = f
	G = r
	H = r
E:
	aD = m.G1
	if aD == 2 {
		goto F
	}
	t = r
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
	n = G
	g = H
I:
	aN = m.G1
	K = 0
	if base.B2i32(aN == K)|base.B2i32(t == K) != 0 {
		goto J
	}
	u = n
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
M:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
	N = d
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		w = f
		x = l
		y = 2
		goto c
	}
	R = Q
	goto y
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = aA
	G = aC
	H = aB
	goto E
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = P
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Q = 0
	goto d
F:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	t = aJ
	goto G
H:
	aL = m.G0
	I = aL - 16
	m.G0 = I
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	h = d + 4
a:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	n = aM
	g = I
	goto I
f:
	switch d {
	case 0:
		h = 18725124
		goto a
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if d&1 != 0 {
		goto S
	}
	J = 18726620
T:
	h = J
	goto a
R:
	h = 18725120
	goto a
Q:
	h = 18725116
	goto a
S:
	J = 18725052
	goto T
J:
	m.StepsLeft = b - 1
	aO = Fn8438(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		O = n
		P = 0
		goto e
	}
	u = aO
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn7449(m, 16941092, g)
	a = m.M
	b = m.StepsLeft
	L = 1
	aT = m.G1
	if aT == L {
		O = u
		P = L
		goto e
	}
	N = aS
	goto O
P:
	m.G0 = g + 16
	Q = N
	goto d
z:
	m.StepsLeft = b
	return R
}
func Fn5995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, E, F, G, q, H, I, e, c, J, K, L, N, O int32
	var P, Q, g, R, r, S, h, T, s, f, t, U, V, u, W, X int32
	var v, d, Y, w, Z, aa, x, ab, y, j, i, ac, k, z, ad, A int32
	var ae, af, l, n, o, ag, ah, ai, aj, ak, al, B, am, an, ao int32
	p = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	c = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	g = p
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	r = base.B2i32(2 <= uint32(e))
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	h = e
j:
	T = m.G1
	if T != 0 {
		goto k
	}
	if h != 0 {
		j = h
		i = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	t = base.B2i32(s&1 == 0)
l:
	U = m.G1
	if t|U == 0 {
		goto m
	}
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(g == u) != 0 {
		goto n
	}
	v = f
o:
	d = v
p:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)&base.B2i32(w <= d) != 0 {
		j = d
		i = c
		goto b
	}
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	y = c
r:
	j = d
	i = y
b:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	k = j
	z = i
t:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = H
	c = I
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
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
	g = Q
	goto f
g:
	r = p
	goto h
i:
	if r != 0 {
		k = e
		z = c
		goto t
	}
	h = base.B2i32(e == 0)
	goto j
k:
	f = h
	t = l1
	goto l
m:
	d = f >> 1
	goto p
n:
	m.StepsLeft = b - 1
	W = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		l = f
		n = c
		o = 0
		goto a
	}
	v = W
	goto o
q:
	m.StepsLeft = b - 1
	aa = Fn5908(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = 1
	ab = m.G1
	if ab == x {
		l = d
		n = c
		o = x
		goto a
	}
	y = aa
	goto r
s:
	m.StepsLeft = b
	return i
u:
	A = 1
	m.StepsLeft = b - 1
	Fn8601(m, k, 0, A)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == A {
		l = k
		n = z
		o = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, D, E, F, G, q, H, I, e, c, J, K, L, N, O int32
	var P, Q, g, R, r, S, h, T, s, f, t, U, V, u, W, X int32
	var v, d, Y, w, Z, aa, x, ab, y, j, i, ac, k, z, ad, A int32
	var ae, af, l, n, o, ag, ah, ai, aj, ak, al, B, am, an, ao int32
	p = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	c = l2
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	g = p
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	r = base.B2i32(2 <= uint32(e))
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	h = e
j:
	T = m.G1
	if T != 0 {
		goto k
	}
	if h != 0 {
		j = h
		i = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	t = base.B2i32(s&1 == 0)
l:
	U = m.G1
	if t|U == 0 {
		goto m
	}
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(g == u) != 0 {
		goto n
	}
	v = f
o:
	d = v
p:
	Y = m.G1
	w = 0
	if base.B2i32(Y == w)&base.B2i32(w <= d) != 0 {
		j = d
		i = c
		goto b
	}
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	y = c
r:
	j = d
	i = y
b:
	ac = m.G1
	if ac == 0 {
		goto s
	}
	k = j
	z = i
t:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = H
	c = I
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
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
	g = Q
	goto f
g:
	r = p
	goto h
i:
	if r != 0 {
		k = e
		z = c
		goto t
	}
	h = base.B2i32(e == 0)
	goto j
k:
	f = h
	t = l1
	goto l
m:
	d = f >> 1
	goto p
n:
	m.StepsLeft = b - 1
	W = Fn5901(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		l = f
		n = c
		o = 0
		goto a
	}
	v = W
	goto o
q:
	m.StepsLeft = b - 1
	aa = Fn5915(m, c, d)
	a = m.M
	b = m.StepsLeft
	x = 1
	ab = m.G1
	if ab == x {
		l = d
		n = c
		o = x
		goto a
	}
	y = aa
	goto r
s:
	m.StepsLeft = b
	return i
u:
	A = 1
	m.StepsLeft = b - 1
	Fn8601(m, k, 0, A)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == A {
		l = k
		n = z
		o = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, i, Y, Z, aa, ab, s, e, t, n, ac int32
	var ad, ae, af, ag, ah, ai, j, aj, u, v, o, f, ak, w, x, al int32
	var am, an, ao, ap, aq, ar, c, as, at, au, av, aw, ax, ay, y, az int32
	var z, aA, aB, aC, A, aD, aE, B, C, aF, aG, aH, aI, aJ, aK, D int32
	var aL, aM, aN, aO, aP, E, aQ, g, aR, aS, F, G, aT, H, aU, aV int32
	var aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, I, a8, J int32
	var a9, ba, bb, K, bc, bd, L, N, be, bf, bg, bh, bi, bj, O, bk int32
	var bl, bm, bn, bo, P, Q, bp, h, bq, br, R, bs, bt, S, p, bu int32
	var q, r, bv, bw, bx, by, bz, bA, k, bB, bC, bD int32
	l = 0
	T = m.G1
	if T == 2 {
		goto g
	}
	s = l0
	e = l1
	t = l
	n = l
h:
	ac = m.G1
	if ac == 2 {
		goto i
	}
	j = l
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	o = s
	f = t
l:
	ak = m.G1
	w = 0
	if base.B2i32(ak == w)|base.B2i32(j == w) != 0 {
		goto m
	}
	g = o
n:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto o
	}
	F = base.B2i32(g != 2)
p:
	if F != 0 {
		goto q
	}
	G = 1
r:
	if G == 0 {
		p = g
		goto b
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	h = g
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	S = h
x:
	p = S
b:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = Y
	e = ab
	t = Z
	n = aa
	goto h
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = r
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	m.StepsLeft = b
	return 0
i:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto j
k:
	u = m.G0
	v = u - 16
	m.G0 = v
	o = u
	f = v
	goto l
m:
	x = 0
	al = m.G1
	if al == 2 {
		goto z
	}
	c = e
A:
	as = m.G1
	if as == 2 {
		goto B
	}
	y = x
C:
	az = m.G1
	if az != 0 {
		goto D
	}
	z = base.B2i32(c == 0)
E:
	aA = m.G1
	if aA == 0 {
		goto F
	}
G:
	aC = m.G1
	A = 0
	if base.B2i32(aC == A)|base.B2i32(y == A) != 0 {
		goto H
	}
	B = c
I:
	C = B
J:
	aF = m.G1
	if aF == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = m.G1
	if aQ == 1 {
		q = o
		r = 0
		goto a
	}
	g = E
	goto n
z:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	c = ar
	goto A
L:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + D
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = c
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + D
	E = 0
	goto c
B:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	y = ay
	goto C
D:
	z = x
	goto E
F:
	if z != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 == 7 {
		C = c
		goto J
	}
d:
	goto G
H:
	m.StepsLeft = b - 1
	aD = Fn6096(m, c, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto L
	}
	B = aD
	goto I
K:
	E = C
	goto c
o:
	F = n
	goto p
q:
	G = aR
	goto r
s:
	H = 0
	aU = m.G1
	if aU == 2 {
		goto M
	}
	d = e
N:
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	I = H
P:
	a8 = m.G1
	if a8 != 0 {
		goto Q
	}
	J = base.B2i32(d == 0)
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
T:
	bb = m.G1
	K = 0
	if base.B2i32(bb == K)|base.B2i32(I == K) != 0 {
		goto U
	}
	L = d
V:
	N = L
W:
	be = m.G1
	if be == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = 1
	bp = m.G1
	if bp == Q {
		q = g
		r = Q
		goto a
	}
	h = P
	goto t
M:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d = a0
	goto N
Y:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + O
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = d
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + O
	P = 0
	goto e
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	I = a7
	goto P
Q:
	J = H
	goto R
S:
	if J != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 == 7 {
		N = d
		goto W
	}
f:
	goto T
U:
	m.StepsLeft = b - 1
	bc = Fn6096(m, d, 7, 16781400, 3457)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Y
	}
	L = bc
	goto V
X:
	P = N
	goto e
u:
	if h != 2 {
		p = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto v
w:
	R = 1
	m.StepsLeft = b - 1
	bs = Fn3065(m, R, f)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == R {
		q = h
		r = 2
		goto a
	}
	S = bs
	goto x
y:
	m.G0 = f + 16
	m.StepsLeft = b
	return p
}
func Fn6133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, aw, ax, ay, az, L, aA, aB, N, d, aC, aD, aE, aF, aG, aH int32
	var aI, l, aJ, aK, h, O, aL, P, Q, aM, aN, aO, aP, aQ, aR, aS int32
	var f, aT, aU, aV, aW, aX, aY, aZ, R, a0, S, a1, a2, a3, T, a4 int32
	var a5, U, V, a6, a7, a8, a9, ba, bb, W, bc, bd, be, bf, bg, X int32
	var bh, g, bi, n, bj, o, Y, y, bk, i, bl, bm, bn, bo, bp, p int32
	var bq, br, bs, bt, c, Z, z, j, bu, bv, bw, bx, by, bz, bA, q int32
	var bB, r, bC, bD, aa, s, t, bE, ab, bF, bG, e, bH, u, bI, bJ int32
	var ac, v, w, bK, bL, ad, bM, ae, bN, bO, af, ag, ah, ai, aj, bP int32
	var ak, al, am, an, bQ, bR, A, bS, bT, bU, B, C, D, E, F, bV int32
	var bW, bX, bY, bZ, b0, x, b1, b2, b3, ao, ap, b4, aq, G, b5, k int32
	var b6, b7, b8, b9, ca, cb, ar, cc, cd, H, I, ce, cf, cg, ch, ci int32
	var cj, ck, cl, as, cm, cn, co, cp, cq, cr, cs, ct, at, cu, cv, cw int32
	var cx, cy, J, K, cz, cA, cB, cC, cD, cE, au, cF, cG, cH int32
	av = m.G1
	if av == 2 {
		goto h
	}
	N = l0
	d = l1
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	l = 0
k:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto l
	}
	h = base.B2i32(d == 2)
m:
	if h != 0 {
		goto n
	}
	O = 1
o:
	if O != 0 {
		goto p
	}
	y = h
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	aq = y
s:
	G = aq
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	k = G
a:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = aA
	d = aB
	goto i
b:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = K
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	m.StepsLeft = b
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto k
l:
	h = N
	goto m
n:
	O = aJ
	goto o
p:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(l == P) != 0 {
		goto y
	}
	g = h
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	Y = g
B:
	y = Y
	goto q
y:
	Q = 0
	aM = m.G1
	if aM == 2 {
		goto C
	}
	f = d
D:
	aT = m.G1
	if aT == 2 {
		goto E
	}
	R = Q
F:
	a0 = m.G1
	if a0 != 0 {
		goto G
	}
	S = base.B2i32(f == 0)
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
J:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(R == T) != 0 {
		goto K
	}
	U = f
L:
	V = U
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		J = h
		K = 0
		goto b
	}
	g = X
	goto z
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto D
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + W
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = f
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + W
	X = 0
	goto d
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = aZ
	goto F
G:
	S = Q
	goto H
I:
	if S != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2&31 == 8 {
		V = f
		goto M
	}
e:
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn6096(m, f, 8, 16857692, 3409)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto O
	}
	U = a4
	goto L
N:
	X = V
	goto d
A:
	if g != 2 {
		G = g
		goto t
	}
	if d == 0 {
		k = g
		goto a
	}
	if d&3 != 0 {
		k = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n&31 != 7 {
		k = n
		goto a
	}
	if n&8192 != 0 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = bj
Q:
	if o != 0 {
		k = o
		goto a
	}
	Y = o
	goto B
P:
	o = int32(uint32(n)>>15) & 127
	goto Q
r:
	i = 0
	bl = m.G1
	if bl == 2 {
		goto R
	}
	c = i
	Z = i
	z = i
	j = i
S:
	bu = m.G1
	if bu == 2 {
		goto T
	}
	q = i
U:
	bB = m.G1
	if bB != 0 {
		goto V
	}
	r = base.B2i32(c < 0)
W:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	s = r
	t = z
Y:
	bE = m.G1
	ab = 0
	if base.B2i32(bE == ab)|base.B2i32(q == ab) != 0 {
		goto Z
	}
	e = s
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	u = t
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	v = u
	w = j
ae:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto af
	}
	ae = c
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	ag = ae
ai:
	ah = ag
	ai = v
	aj = w
aj:
	bP = m.G1
	if bP == 0 {
		goto ak
	}
	ak = ah
	al = e
	am = ai
	an = aj
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	A = ak
an:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(q == 2) != 0 {
		goto ao
	}
ap:
	bU = m.G1
	if bU == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	b4 = m.G1
	if b4 == ap {
		J = y
		K = ap
		goto b
	}
	aq = ao
	goto s
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bq
	Z = bt
	z = br
	j = bs
	goto S
c:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = F
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = B
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = E
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	ao = 0
	goto f
T:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	q = bA
	goto U
V:
	r = Z
	goto W
X:
	if r != 0 {
		ak = c
		al = r
		am = z
		an = j
		goto al
	}
	bD = *(*int32)(unsafe.Add(a, _consts[76]))
	if 4 < uint32(c) {
		goto g
	}
	if uint32(c) <= 2 {
		goto g
	}
	aa = c<<3 + 20
ar:
	s = bD
	t = aa
	goto Y
g:
	aa = 40
	goto ar
Z:
	m.StepsLeft = b - 1
	bF = Fn4463(m, s, 8, t)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		B = c
		C = s
		D = t
		E = j
		F = 0
		goto c
	}
	e = bF
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	u = base.B2i32(uint32(c) < 5)
	goto ac
ad:
	if u != 0 {
		ah = c
		ai = u
		aj = j
		goto aj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bJ&16777216 != 0 {
		goto as
	}
	ac = 17968704
at:
	v = e + 16
	w = ac
	goto ae
as:
	ac = 17968592
	goto at
af:
	m.StepsLeft = b - 1
	bL = Fn7450(m, v, w, c)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bM = m.G1
	if bM == ad {
		B = c
		C = e
		D = v
		E = w
		F = ad
		goto c
	}
	ae = bL
	goto ag
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	af = bO | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = af
	goto ai
ak:
	ao = e
	goto f
am:
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	A = bR
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		B = A
		C = al
		D = am
		E = an
		F = 2
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return G
v:
	b7 = m.G1
	if b7 == 2 {
		goto au
	}
	H = d
	I = 16857692
av:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto aw
	}
	as = 0
ax:
	if base.B2i32(ce == 0)|base.B2i32(as == 0) != 0 {
		goto ay
	}
az:
	cn = m.G1
	if cn == 0 {
		goto aA
	}
aB:
	cx = m.G1
	if cx == 1 {
		J = k
		K = 2
		goto b
	}
	goto w
au:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	cd = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	H = cc
	I = cd
	goto av
aC:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = I
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	goto aB
aw:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	as = cl
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4037(m, H, I, 16787813)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6139(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, an, ao, ap, aq, ar, I, as, at, c, J, au, av, aw, ax, ay int32
	var az, aA, d, aB, e, aC, aD, f, aE, K, x, aF, L, aG, aH, g int32
	var aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, y, N, O, P, aR, aS int32
	var aT, aU, aV, aW, aX, z, aY, aZ, A, a0, i, j, B, k, a1, Q int32
	var a2, a3, l, a4, a5, R, S, a6, a7, T, a8, U, V, a9, W, X int32
	var ba, bb, bc, bd, be, bf, n, bg, bh, bi, Y, Z, bj, o, bk, bl int32
	var bm, aa, ab, bn, bo, bp, C, bq, p, br, bs, bt, bu, bv, q, bw int32
	var bx, by, bz, D, ac, ad, ae, bA, bB, bC, bD, bE, bF, bG, E, bH int32
	var bI, F, bJ, r, af, G, s, bK, ag, bL, bM, t, bN, bO, ah, ai int32
	var bP, bQ, aj, bR, bS, ak, al, bT, bU, bV, bW, bX, bY, u, bZ, b0 int32
	var b1, b2, b3, v, w, b4, b5, b6, b7, b8, b9, am, ca, cb, cc int32
	_ = bQ
	H = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	c = l0
	J = H
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	d = H
j:
	aB = m.G1
	if aB != 0 {
		goto k
	}
	e = base.B2i32(c == 0)
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	f = e
n:
	aE = m.G1
	if f != 0 {
		goto o
	}
	K = 1
p:
	x = 0
	aF = m.G1
	if base.B2i32(aF == x)|base.B2i32(d == x) != 0 {
		goto q
	}
	L = x
r:
	if L != 0 {
		goto s
	}
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	o = f
v:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto w
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aa = bm & 8
x:
	if aa != 0 {
		goto y
	}
	ab = 1
z:
	if ab != 0 {
		goto A
	}
B:
	bp = m.G1
	if bp == 0 {
		goto C
	}
	C = o
b:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	at = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = as
	J = at
	goto h
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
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
	d = aA
	goto j
k:
	e = J
	goto l
m:
	if e != 0 {
		C = e
		goto b
	}
	if c&3 != 0 {
		C = e
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	f = aD & 8
	goto n
o:
	K = aE
	goto p
q:
	L = K
	goto r
s:
	m.StepsLeft = b - 1
	Fn3401(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		v = f
		w = 0
		goto a
	}
	goto t
u:
	g = 0
	aI = m.G1
	if aI == 2 {
		goto G
	}
	y = c
	N = g
	O = g
	P = g
H:
	aR = m.G1
	if aR == 2 {
		goto I
	}
	z = g
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	i = y
	j = N
	B = O
	k = P
L:
	a1 = m.G1
	Q = 0
	if base.B2i32(a1 == Q)|base.B2i32(z == Q) != 0 {
		goto M
	}
	l = i
N:
	a4 = m.G1
	a5 = m.G1
	if a5 != 0 {
		goto O
	}
	R = base.B2i32(l == 2)
P:
	if R != 0 {
		goto Q
	}
	S = 1
R:
	if S != 0 {
		goto S
	}
	V = j
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	bj = m.G1
	if bj == Z {
		v = f
		w = Z
		goto a
	}
	o = Y
	goto v
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = aN
	N = aQ
	O = aO
	P = aP
	goto H
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	Y = 0
	goto c
I:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	goto J
K:
	aZ = m.G0
	A = aZ - 16
	m.G0 = A
	m.StepsLeft = b - 1
	a0 = Fn6056(m, y)
	a = m.M
	b = m.StepsLeft
	i = a0
	j = 2
	B = A
	k = A + 15
	goto L
M:
	m.StepsLeft = b - 1
	a2 = Fn8430(m, i, k, 4644)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		W = i
		X = 0
		goto d
	}
	l = a2
	goto N
O:
	R = k
	goto P
Q:
	S = a4
	goto R
S:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(z == 1) != 0 {
		goto V
	}
	U = j
W:
	V = U
	goto T
V:
	m.StepsLeft = b - 1
	a7 = Fn7560(m, l)
	a = m.M
	b = m.StepsLeft
	T = 1
	a8 = m.G1
	if a8 == T {
		W = l
		X = T
		goto d
	}
	U = a7
	goto W
U:
	m.G0 = B + 16
	Y = V
	goto c
w:
	aa = o
	goto x
y:
	ab = bk
	goto z
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 2) != 0 {
		goto X
	}
Y:
	goto B
X:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = o
		w = 2
		goto a
	}
	goto Y
C:
	m.StepsLeft = b
	return c
D:
	p = 0
	br = m.G1
	if br == 2 {
		goto Z
	}
	D = c
	ac = p
	ad = p
	ae = p
aa:
	bA = m.G1
	if bA == 2 {
		goto ab
	}
	E = p
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
	r = D
	af = ac
	G = ad
	s = ae
ae:
	bK = m.G1
	ag = 0
	if base.B2i32(bK == ag)|base.B2i32(E == ag) != 0 {
		goto af
	}
	t = r
ag:
	bN = m.G1
	bO = m.G1
	if bO != 0 {
		goto ah
	}
	ah = base.B2i32(t == 2)
ai:
	if ah != 0 {
		goto aj
	}
	ai = 1
ak:
	if ai != 0 {
		goto al
	}
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		v = C
		w = 3
		goto a
	}
	goto E
Z:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	D = bw
	ac = bz
	ad = bx
	ae = by
	goto aa
f:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = al
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	goto e
ab:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	E = bG
	goto ac
ad:
	bI = m.G0
	F = bI - 16
	m.G0 = F
	m.StepsLeft = b - 1
	bJ = Fn6056(m, D)
	a = m.M
	b = m.StepsLeft
	r = bJ
	af = 2
	G = F
	s = F + 15
	goto ae
af:
	m.StepsLeft = b - 1
	bL = Fn8430(m, r, s, 4644)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ak = r
		al = 0
		goto f
	}
	t = bL
	goto ag
ah:
	ah = s
	goto ai
aj:
	ai = bN
	goto ak
al:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(E == 1) != 0 {
		goto ao
	}
ap:
	goto am
ao:
	m.StepsLeft = b - 1
	bQ = Fn7560(m, t)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bR = m.G1
	if bR == aj {
		ak = t
		al = aj
		goto f
	}
	goto ap
an:
	m.G0 = G + 16
	goto e
F:
	m.StepsLeft = b
	return c
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, x, y, z, A, B, h, C, D, E, d, e, o, F, G, H int32
	var I, J, K, L, f, N, O, P, c, p, q, Q, r, R, S, i int32
	var T, g, U, s, V, t, W, u, X, Y, Z, v, aa, ab, w, ac int32
	var j, k, ad, ae, af, ag, ah, ai, l, aj, ak, al int32
	_ = X
	n = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	d = l0
	e = l1
	o = n
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	f = n
e:
	N = m.G1
	O = m.G1
	if O != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	c = P
	p = base.B2i32(l2 == 0)
g:
	if p != 0 {
		goto h
	}
	q = 1
i:
	if q != 0 {
		goto j
	}
	g = d
k:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	t = g
n:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(f == 2) != 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = C
	e = D
	o = E
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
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
	f = L
	goto e
f:
	c = o
	p = l2
	goto g
h:
	q = N
	goto i
j:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(f == r) != 0 {
		goto r
	}
	i = d
s:
	T = m.G1
	if T == 0 {
		t = i
		goto n
	}
	g = i
	goto k
r:
	m.StepsLeft = b - 1
	R = Fn7565(m, c, 16957737, 4)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		j = d
		k = 0
		goto a
	}
	i = R
	goto s
l:
	m.StepsLeft = b - 1
	Fn8513(m, g, 3503, e)
	a = m.M
	b = m.StepsLeft
	s = 1
	V = m.G1
	if V == s {
		j = g
		k = s
		goto a
	}
	goto m
o:
	u = 1
	m.StepsLeft = b - 1
	X = Fn7565(m, c, 16942009, u)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == u {
		j = t
		k = 2
		goto a
	}
	goto p
q:
	v = c + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aa&32 != 0 {
		goto t
	}
	w = v
u:
	ac = 35
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ac)
	m.StepsLeft = b
	return c
t:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab
	goto u
}
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, s, t, u, v, w, d, x, y, z, A, B, g, j, e, l int32
	var k, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	i = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	j = l1
	e = l2
	l = i
	k = i
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = i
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
	j = y
	e = A
	l = B
	k = z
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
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
	N = Fn5868(m, h, 38, 32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 9728
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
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
func Fn6279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, y, z, A, B, j, C, D, c, d, E, F, G, H, I int32
	var J, K, h, L, k, l, n, N, o, O, i, e, P, p, Q, R int32
	var f, S, q, T, r, U, s, V, t, W, X, u, v, Y, Z, aa int32
	var ab, ac, ad, w, ae, af, ag int32
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	h = g
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	l = g
	n = g
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	e = d
i:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(h == p) != 0 {
		goto j
	}
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	f = e
m:
	S = m.G1
	if S == 0 {
		goto n
	}
o:
	r = f
p:
	U = m.G1
	if U == 0 {
		goto q
	}
	s = r
r:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	X = m.G1
	if X == 0 {
		goto u
	}
	m.StepsLeft = b
	return
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = C
	d = D
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 8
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
	h = K
	goto e
f:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c+240))))
	l = k
	n = k & 16384
	goto g
h:
	if n != 0 {
		f = d
		goto m
	}
	o = c + 92
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	i = O<<1 | d
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	if l&256 == 0 {
		r = i
		goto p
	}
	e = i
	goto i
j:
	m.StepsLeft = b - 1
	Fn6205(m, c, e, 16965984, 694)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		u = e
		v = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return
n:
	q = c + 96
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T != 0 {
		s = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c+100))) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto o
q:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn4013(m, 16846701, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	W = m.G1
	if W == t {
		u = s
		v = t
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, s, t, u, v, w, e, x, y, z, A, f, i, d, k, B int32
	var C, D, E, F, G, H, l, I, J, g, K, n, o, L, N, b int32
	var O, p, q, P, Q, R, S, T, U, V, W, h, X, Y, Z int32
	var r, aa, ab int64
	j = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	i = l1
	d = l2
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
	g = k
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = x
	i = y
	d = z
	k = A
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
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	l = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(f+204)))
	g = J
	goto f
g:
	o = 1
	m.StepsLeft = c - 1
	L = Fn5868(m, g, o, 36)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == o {
		goto j
	}
	b = L
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 256
	aa = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = f + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	m.StepsLeft = c
	return b
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, d, w, x, y, z, e, h, i, k, A int32
	var B, C, D, E, F, G, l, H, I, f, J, n, K, L, b, N int32
	var O, o, p, P, Q, R, S, T, U, g, V, W, X int32
	var q, Y, Z int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	h = l1
	i = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	f = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = f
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
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = w
	h = x
	i = y
	k = z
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
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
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
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(e+204)))
	f = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn5868(m, f, 72, 36)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18432
	Y = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 32767
	o = e + 208
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	m.StepsLeft = c
	return b
}
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, e, w, x, y, z, f, g, d, k, A int32
	var B, C, D, E, F, G, l, H, I, h, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, i, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	g = l1
	d = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	h = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = h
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
	f = w
	g = x
	d = y
	k = z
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
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	l = G
	goto d
e:
	if g != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(f+204)))
		h = I
		goto f
	}
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	K = Fn5868(m, h, 74, 32)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18944
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	o = f + 208
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	m.StepsLeft = c
	return b
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, e, w, x, y, z, f, i, d, k, A int32
	var B, C, D, E, F, G, l, H, I, g, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, h, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	i = l1
	d = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	g = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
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
	f = w
	i = x
	d = y
	k = z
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
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(f+204)))
	g = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn5868(m, g, 73, 32)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 18688
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	o = f + 208
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	m.StepsLeft = c
	return b
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, r, s, t, u, v, e, w, x, y, z, f, i, d, k, A int32
	var B, C, D, E, F, G, l, H, I, g, J, n, K, L, b, N int32
	var o, p, O, P, Q, R, S, T, U, V, h, W, X, Y int32
	var q, Z, aa int64
	j = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	i = l1
	d = l2
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	g = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	b = g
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
	f = w
	i = x
	d = y
	k = z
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
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(f+204)))
	g = I
	goto f
g:
	m.StepsLeft = c - 1
	K = Fn5868(m, g, 45, 32)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	b = K
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11520
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	o = f + 208
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O&32767 | P<<15
	m.StepsLeft = c
	return b
}
func Fn6326(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ah, ai, aj, ak, al, k, am, an, ao, ap, h, g, H, I, aq int32
	var ar, as, at, au, av, aw, v, ax, ay, J, i, l, az, K, n, w int32
	var aA, L, f, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, b, j, x, o, y, N, O, P, z, aP, aQ, aR, aS, aT int32
	var aU, aV, A, aW, aX, Q, aY, aZ, a0, R, S, a1, a2, p, q, B int32
	var C, a3, T, a4, a5, U, a6, V, a7, a8, W, a9, ba, bb, r, D int32
	var E, F, bc, bd, X, be, Y, bf, Z, aa, ab, ac, ad, bg, bh, bi int32
	var bj, bk, bl, e, bm, bn, bo, bp, s, bq, br, bs, G, bt, ae, bu int32
	var bv, af, ag, bw, bx, by, bz, bA, bB, t, bC, bD, bE int32
	u = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	h = l0
	g = l1
	H = u
	I = u
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	v = u
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	i = H
	l = I
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	w = l
l:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(v == L) != 0 {
		goto m
	}
n:
	s = w
a:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	G = s
p:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = am
	g = an
	H = ap
	I = ao
	goto f
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ag
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	m.StepsLeft = c
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	v = aw
	goto h
i:
	ay = m.G0
	J = ay - 16
	m.G0 = J
	i = J
	l = base.B2i32(uint32(g) < 3904)
	goto j
k:
	if l != 0 {
		s = l
		goto a
	}
	K = g & 14
	if K != 0 {
		s = K
		goto a
	}
	n = int32(uint32(g)>>4) - 243
	if 9 < uint32(n) {
		s = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	w = n
	goto l
m:
	f = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	b = h
	j = f
	x = 16827576
	o = i
	y = f
	N = f
	O = f
	P = f
	z = f
v:
	aP = m.G1
	if aP == 2 {
		goto w
	}
	A = f
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	p = j
	q = N
	B = O
	C = P
z:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(A == T) != 0 {
		goto A
	}
	U = p
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	r = b
	D = U
	E = y
	F = z
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	Y = r
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
c:
	bp = m.G1
	if bp == 1 {
		af = w
		ag = 0
		goto b
	}
	goto n
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aG
	j = aO
	x = aH
	o = aI
	y = aJ
	N = aK
	O = aL
	P = aM
	z = aN
	goto v
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 36
	goto c
w:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	A = aV
	goto x
y:
	aX = m.G0
	Q = aX - 16
	m.G0 = Q
	if j != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	R = aZ - a0
	S = b + 144
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+180)))
	p = a2
	q = Q
	B = R
	C = a1
	goto z
H:
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	R = aY
	S = j + 8
	goto I
A:
	m.StepsLeft = c - 1
	a4 = Fn5032(m, p)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		Z = b
		aa = p
		ab = y
		ac = z
		ad = 0
		goto d
	}
	U = a4
	goto B
C:
	V = b + 240
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	a8 = a7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	W = b + 260
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+156)))
	r = bb
	D = W
	E = a9
	F = ba
	goto D
E:
	m.StepsLeft = c - 1
	bd = Fn3992(m, E, F, C, B, r, x, o)
	a = m.M
	c = m.StepsLeft
	X = 1
	be = m.G1
	if be == X {
		Z = r
		aa = D
		ab = E
		ac = F
		ad = X
		goto d
	}
	Y = bd
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	m.G0 = q + 16
	goto c
o:
	br = *(*int32)(unsafe.Add(a, uint32(h+128)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	G = bs
	goto p
q:
	m.StepsLeft = c - 1
	Fn6328(m, h, 15520, 16808135, G, g)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bu = m.G1
	if bu == ae {
		af = G
		ag = ae
		goto b
	}
	goto r
s:
	m.G0 = i + 16
	goto t
}
func Fn6409(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, z, A, B, C, r, D, E, c, s, F, G, H, I, J int32
	var K, L, d, N, O, e, t, P, f, Q, u, R, S, g, T, v int32
	var U, V, n, w, o, W, h, X, Y, p, Z, q, aa, ab, i, j int32
	var k, ac, ad, ae, af, ag, ah, x, ai, aj, ak int32
	l = 0
	y = m.G1
	if y == 2 {
		goto d
	}
	c = l0
	s = l
e:
	F = m.G1
	if F == 2 {
		goto f
	}
	d = l
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	e = s
	t = l
i:
	P = m.G1
	if P == 0 {
		goto j
	}
	f = e
k:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(d == u) != 0 {
		goto l
	}
m:
	S = m.G1
	if S != 0 {
		goto n
	}
	g = c + 12
o:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	V = m.G1
	if V == 0 {
		goto r
	}
	w = g
s:
	o = w
t:
	W = m.G1
	if W != 0 {
		goto u
	}
	h = o + 4
v:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	p = h
b:
	Z = m.G1
	if Z != 0 {
		goto y
	}
	q = c + 16
z:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
c:
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = D
	s = E
	goto e
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	m.StepsLeft = b
	return
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = L
	goto g
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = c
	t = O
	goto i
j:
	switch t {
	case 0, 1:
	case 2, 3:
		o = e
		goto t
	default:
		p = e
		goto b
	}
	f = c + 4
	goto k
l:
	m.StepsLeft = b - 1
	Fn4520(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		i = c
		j = f
		k = 0
		goto a
	}
	goto m
n:
	g = f
	goto o
p:
	m.StepsLeft = b - 1
	Fn4520(m, g)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		i = c
		j = g
		k = v
		goto a
	}
	goto q
r:
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n == 0 {
		p = n
		goto b
	}
	w = n
	goto s
u:
	h = o
	goto v
w:
	m.StepsLeft = b - 1
	Fn4520(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		i = c
		j = h
		k = 2
		goto a
	}
	goto x
y:
	q = c
	goto z
A:
	m.StepsLeft = b - 1
	Fn4520(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		i = q
		j = p
		k = 3
		goto a
	}
	goto c
	goto c
}
func Fn6485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aE, aF, aG, aH, aI, E, aJ, aK, aL, h, l, F, aM, aN, aO int32
	var aP, aQ, aR, aS, n, aT, ab, ac, aU, aV, aW, aX, aY, ad, aZ, a0 int32
	var c, ae, a1, a2, a3, a4, a5, a6, a7, i, a8, o, a9, af, ag, ba int32
	var bb, G, ah, bc, H, I, p, J, bd, ai, aj, be, bf, q, bg, ak int32
	var bh, bi, al, bj, r, bk, bl, s, bm, bn, bo, t, bp, bq, br, u int32
	var bs, v, w, x, bt, bu, bv, bw, bx, by, am, bz, bA, bB, an, bC int32
	var y, bD, bE, z, bF, A, bG, bH, bI, bJ, bK, e, bL, bM, bN, bO int32
	var bP, bQ, K, B, L, j, N, ao, bR, bS, bT, bU, bV, bW, bX, O int32
	var bY, bZ, d, P, C, Q, k, b0, ap, R, b1, aq, ar, b2, b3, S int32
	var b4, as, T, U, b5, b6, at, b7, au, b8, av, aw, ax, ay, b9, ca int32
	var cb, cc, cd, ce, f, cf, cg, ch, az, aA, ci, g, cj, aB, ck, cl int32
	var D, cm, cn, aC, co, cp, cq, aD, cr, V, W, X, Y, cs, ct, cu int32
	var cv, cw, cx, Z, cy, cz, cA int32
	aa = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	h = l0
	l = l1
	F = aa
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	n = aa
k:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(n == ab) != 0 {
		goto l
	}
	y = F
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	z = l
o:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	g = h
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	aC = z
s:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	aD = g
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h = aJ
	l = aL
	F = aK
	goto i
b:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Y
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 12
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
	n = aS
	goto k
l:
	ac = 0
	aU = m.G1
	if aU == 2 {
		goto w
	}
	c = l
	ae = ac
x:
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	i = ac
z:
	a8 = m.G1
	if a8 != 0 {
		goto A
	}
	o = base.B2i32(c == 0)
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	J = o
D:
	bd = m.G1
	ai = 0
	if base.B2i32(bd == ai)|base.B2i32(i == ai) != 0 {
		goto E
	}
	q = J
F:
	bg = m.G1
	if q != 0 {
		goto G
	}
	ak = 1
H:
	if ak == 0 {
		u = c
		goto c
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	r = c
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	s = q
L:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	t = r
N:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto O
	}
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
	u = t
c:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		V = h
		W = l
		X = F
		Y = 0
		goto b
	}
	y = an
	goto m
w:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c = aZ
	ae = a0
	goto x
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = x
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = w
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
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
	i = a7
	goto z
A:
	o = ae
	goto B
C:
	if o != 0 {
		p = o
		goto d
	}
	af = c & 3
	if af != 0 {
		p = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = base.B2i32(ag&31 != 12)
	if ag&31 != 12 {
		p = ba
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = bb & -2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18074496 {
		u = c
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ah != 0 {
		G = ah
		goto S
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = bc & -2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18074624 {
		u = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if I != 0 {
		H = I
		goto T
	}
	p = I
d:
	J = p
	goto D
E:
	aj = 1
	m.StepsLeft = b - 1
	be = Fn8731(m, c, 3569, aj)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == aj {
		v = c
		w = J
		x = 0
		goto a
	}
	q = be
	goto F
G:
	ak = bg
	goto H
I:
	m.StepsLeft = b - 1
	bi = Fn7536(m, 16897857, 27)
	a = m.M
	b = m.StepsLeft
	al = 1
	bj = m.G1
	if bj == al {
		v = c
		w = q
		x = al
		goto a
	}
	r = bi
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	s = bl
	goto L
M:
	m.StepsLeft = b - 1
	bn = Fn3997(m, s, r)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		v = r
		w = s
		x = 2
		goto a
	}
	t = bn
	goto N
O:
	m.StepsLeft = b - 1
	Fn4122(m, t)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		v = t
		w = s
		x = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	an = u
	goto e
n:
	bE = *(*int32)(unsafe.Add(a, _consts[79]))
	z = bE
	goto o
p:
	A = 0
	bG = m.G1
	if bG == 2 {
		goto U
	}
	K = z
	B = 3201
	L = A
	j = 3545
	N = h
	ao = A
V:
	bR = m.G1
	if bR == 2 {
		goto W
	}
	O = A
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	C = K
	Q = L
	k = ao
Z:
	b0 = m.G1
	if C != 0 {
		goto aa
	}
	ap = 1
ab:
	R = 0
	b1 = m.G1
	if base.B2i32(b1 == R)|base.B2i32(O == R) != 0 {
		goto ac
	}
	aq = R
ad:
	if aq != 0 {
		goto ae
	}
	S = Q
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	T = C
	U = B
ah:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(O == 1) != 0 {
		goto ai
	}
	au = j
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = 1
	ci = m.G1
	if ci == aA {
		V = h
		W = z
		X = y
		Y = aA
		goto b
	}
	g = az
	goto q
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = bL
	B = bM
	L = bN
	j = bO
	N = bP
	ao = bQ
	goto V
g:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ay
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	az = 0
	goto f
W:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	O = bX
	goto X
Y:
	bZ = m.G0
	d = bZ - 32
	m.G0 = d
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	C = base.B2i32(j == P)
	Q = P
	k = d
	goto Z
aa:
	ap = b0
	goto ab
ac:
	aq = ap
	goto ad
ae:
	ar = 0
	m.StepsLeft = b - 1
	b2 = Fn6413(m, j, N, ar, -1)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		av = C
		aw = B
		ax = Q
		ay = ar
		goto g
	}
	S = b2
	goto af
ag:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = as
	T = k + 8
	U = as
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn8784(m, 4743, T, S, U)
	a = m.M
	b = m.StepsLeft
	at = 1
	b7 = m.G1
	if b7 == at {
		av = T
		aw = U
		ax = S
		ay = at
		goto g
	}
	au = b6
	goto aj
ak:
	m.G0 = k + 32
	az = au
	goto f
r:
	aB = g + 20
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if ck&1 == 0 {
		goto al
	}
	D = aB
am:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	cn = cm | 256
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cn)
	aC = D
	goto s
al:
	cl = *(*int32)(unsafe.Add(a, uint32(aB)))
	D = cl
	goto am
t:
	m.StepsLeft = b - 1
	cp = Fn6470(m, g, y)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		V = g
		W = aC
		X = y
		Y = 2
		goto b
	}
	aD = cp
	goto u
v:
	m.StepsLeft = b
	return aD
}
func Fn6504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, P, Q, R, S, d, T, U, V, W, X, n, o, w, h int32
	var x, Y, Z, aa, ab, ac, ad, ae, i, af, y, z, p, e, ag, A int32
	var q, ah, ai, aj, ak, al, B, am, an, C, D, ao, ap, aq, ar, as int32
	var at, au, E, av, aw, r, F, ax, ay, j, f, az, aA, aB, G, aC int32
	var H, aD, aE, aF, aG, aH, aI, aJ, I, aK, aL, aM, J, aN, c, aO int32
	var aP, K, aQ, k, aR, L, s, aS, aT, aU, N, aV, t, u, v, aW int32
	var aX, aY, aZ, a0, a1, g, a2, a3, a4 int32
	l = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	n = l0
	o = l1
	w = l2
	h = l
	x = l
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	i = l
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	p = w
	e = x
h:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(i == A) != 0 {
		goto i
	}
	c = p
j:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	k = h
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	s = k
n:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	N = c
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = T
	o = X
	w = U
	h = V
	x = W
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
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
	i = ae
	goto f
g:
	y = m.G0
	z = y - 16
	m.G0 = z
	p = y
	e = z
	goto h
i:
	q = 0
	ah = m.G1
	if ah == 2 {
		goto r
	}
	C = q
	D = q
s:
	ao = m.G1
	if ao == 2 {
		goto t
	}
	E = q
u:
	av = m.G1
	if av == 0 {
		goto v
	}
	j = C
	f = D
w:
	az = m.G1
	if az == 0 {
		goto x
	}
y:
	aB = m.G1
	G = 0
	if base.B2i32(aB == G)|base.B2i32(E == G) != 0 {
		goto z
	}
A:
	H = j
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aN = m.G1
	if aN == 1 {
		t = p
		u = h
		v = 0
		goto a
	}
	c = J
	goto j
r:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	an = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = an
	D = am
	goto s
D:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	J = 0
	goto b
t:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	E = au
	goto u
v:
	aw = m.G0
	r = aw - 16
	m.G0 = r
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	ax = *(*int32)(unsafe.Add(a, uint32(F+28)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+156)))
	j = ay
	f = r
	goto w
x:
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 16891892
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	H = aA
	goto B
z:
	m.StepsLeft = b - 1
	Fn4006(m, 16879034, f)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto D
	}
	goto A
C:
	m.G0 = f + 16
	J = H
	goto b
k:
	m.StepsLeft = b - 1
	aP = Fn8723(m, c, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aQ = m.G1
	if aQ == K {
		t = c
		u = h
		v = K
		goto a
	}
	k = aP
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	if k != 0 {
		goto E
	}
	L = e + 12
F:
	s = L
	goto n
E:
	L = k + 16
	goto F
o:
	m.StepsLeft = b - 1
	aT = Fn6513(m, n, o, c, s)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		t = c
		u = s
		v = 2
		goto a
	}
	N = aT
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = b
	return N
}
func Fn6604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, G, H, d, I, J, K, L, N, O, P, e int32
	var Q, l, R, S, T, U, V, W, X, c, Y, f, Z, aa, ab, ac int32
	var ad, ae, af, ag, n, ah, ai, aj, ak, al, am, an, g, ao, ap, aq int32
	var ar, as, at, au, av, o, p, aw, ax, ay, az, aA, aB, aC, aD, q int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, r, aP, aQ, aR, aS int32
	var aT, aU, aV, h, aW, aX, aY, aZ, a0, s, a1, a2, t, u, a3, a4 int32
	var a5, a6, a7, a8, a9, v, ba, bb, i, bc, bd, be, j, k, bf, w int32
	var bg, bh, bi, bj, bk, bl, bm, bn, x, bo, bp, bq, y, br, bs, z int32
	var bt, bu, bv, bw, bx, A, by, bz, bA, bB, bC int32
	_ = aw
	B = m.G1
	if B == 2 {
		goto d
	}
	d = l1
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	e = 0
g:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(e == l) != 0 {
		goto h
	}
i:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	d = H
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + A
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = d
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + A
	m.StepsLeft = b
	return 0
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = P
	goto g
h:
	R = m.G1
	if R == 2 {
		goto m
	}
	c = d
n:
	Y = m.G1
	f = 0
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto o
	}
	n = 0
p:
	if base.B2i32(base.B2i32(Y == f)&(c&1) == f)&(base.B2i32(Z == f)|base.B2i32(n == 0)) != 0 {
		goto q
	}
b:
	aU = m.G1
	if aU == 1 {
		z = 0
		goto a
	}
	goto i
r:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + r
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + r
	goto b
m:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	c = X
	goto n
o:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	n = ag
	goto p
q:
	ah = m.G1
	if ah == 2 {
		goto s
	}
	g = c
t:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto u
	}
	o = 0
v:
	if base.B2i32(ao == 0)|base.B2i32(o == 0) != 0 {
		goto w
	}
x:
	ay = m.G1
	if ay == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G1
	if aJ == 1 {
		goto r
	}
	goto b
s:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto t
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = p
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + q
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = g
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + q
	goto c
u:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	o = av
	goto v
w:
	p = 0
	m.StepsLeft = b - 1
	aw = Fn5926(m, g, p)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	goto x
j:
	h = 0
	aW = m.G1
	if aW == 2 {
		goto z
	}
	t = h
	u = h
A:
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	v = h
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	j = t
	k = u
E:
	bf = m.G1
	w = 0
	if base.B2i32(bf == w)|base.B2i32(v == w) != 0 {
		goto F
	}
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
I:
	y = 1
	br = m.G1
	if br == y {
		z = y
		goto a
	}
	goto k
z:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 8
	a0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = a2
	u = a1
	goto A
J:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto I
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	v = a9
	goto C
D:
	bb = m.G0
	i = bb - 16
	m.G0 = i
	bc = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	bd = Fn4151(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn7930(m, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	j = bc
	k = i
	goto E
F:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16876861, k)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto J
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, w, x, y, z, d, A, B, C, D, E, g, h, c, o int32
	var p, F, G, H, I, J, K, L, k, N, O, P, i, l, Q, q int32
	var R, S, e, T, U, V, W, n, X, r, Y, Z, s, t, u, aa int32
	var ab, ac, ad, ae, af, f, ag, ah, ai int32
	j = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
	h = l1
	c = l2
	o = j
	p = j
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	k = j
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	i = o
	l = p
h:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(k == q) != 0 {
		goto i
	}
	e = i
j:
	T = m.G1
	if T == 0 {
		goto k
	}
	n = g
l:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = A
	h = E
	c = B
	o = C
	p = D
	goto d
a:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = u
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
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
	k = L
	goto f
g:
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	i = P
	l = O
	goto h
i:
	m.StepsLeft = b - 1
	R = Fn6761(m, i, l)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		s = g
		t = i
		u = 0
		goto a
	}
	e = R
	goto j
k:
	if e == 0 {
		W = *(*int32)(unsafe.Add(a, _consts[81]))
		n = W
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == V {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = h
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16898850, 0)
	a = m.M
	b = m.StepsLeft
	r = 1
	Y = m.G1
	if Y == r {
		s = n
		t = e
		u = r
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6767(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, E, F, G, H, I, i, J, K, L, c, d, s, N, O, P int32
	var Q, R, S, T, e, U, t, j, V, u, W, X, f, Y, Z, k int32
	var aa, v, w, x, y, ab, g, z, ac, l, ad, ae, A, af, h, ag int32
	var ah, B, C, ai, aj, n, ak, al, am, D, an, ao, o, p, ap, aq int32
	var ar, as, at, au, q, av, aw, ax int32
	r = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	c = l0
	d = l1
	s = r
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	e = r
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	j = s
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(e == u) != 0 {
		goto j
	}
	f = j
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	l = f
m:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	h = l
o:
	ag = m.G1
	if ag == 0 {
		goto p
	}
	B = h
q:
	C = B
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	n = C
t:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	D = c
v:
	an = m.G1
	if an == 0 {
		goto w
	}
a:
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = J
	d = L
	s = K
	goto e
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = p
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = b
	return
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	e = T
	goto g
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 0 {
		goto a
	}
	j = t
	goto i
j:
	m.StepsLeft = b - 1
	W = Fn4493(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		o = j
		p = 0
		goto b
	}
	f = W
	goto k
l:
	if f != 0 {
		C = f
		goto r
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	Z = m.G0
	k = Z - 16
	m.G0 = k
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	if v != 0 {
		g = v
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if y == x {
		g = x
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+12)))
	g = ab
c:
	z = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	m.G0 = k + 16
	ac = base.B2i32(base.B2i32(z == g) == 0)
	if base.B2i32(z == g) == 0 {
		goto a
	}
	l = ac
	goto m
n:
	m.StepsLeft = b - 1
	ae = Fn4554(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	af = m.G1
	if af == A {
		o = l
		p = A
		goto b
	}
	h = ae
	goto o
p:
	ah = base.B2i32(h == 0)
	if h == 0 {
		goto a
	}
	B = ah
	goto q
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = aj
	goto t
u:
	m.StepsLeft = b - 1
	al = Fn6663(m, c, n)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		o = n
		p = 2
		goto b
	}
	D = al
	goto v
w:
	if D == 0 {
		goto a
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	goto a
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, n, N, O, P, d, c, o, Q, R, S, T int32
	var U, V, W, e, X, y, Y, Z, f, aa, ab, z, ac, g, ad, p int32
	var h, ae, af, ag, A, q, ah, r, ai, aj, s, ak, B, al, am, an int32
	var ao, ap, C, aq, ar, t, D, as, at, au, av, aw, ax, ay, E, az int32
	var aA, u, aB, v, w, aC, F, aD, aE, aF, aG, aH, aI, aJ, aK, G int32
	var aL, aM, aN, aO, aP, i, j, k, l, aQ, aR, aS, aT, aU, aV, x int32
	var aW, aX, aY int32
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	c = l1
	o = l2
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	e = 0
f:
	X = m.G1
	y = 0
	if base.B2i32(X == y)|base.B2i32(e == y) != 0 {
		goto g
	}
	f = o
h:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
	g = d
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	h = c
l:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 2) != 0 {
		goto m
	}
	A = h
n:
	q = A
b:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	r = q
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	s = g
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 3) != 0 {
		goto s
	}
t:
	aP = m.G1
	if aP == 0 {
		goto u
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
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = N
	c = O
	o = P
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = l
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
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
	e = W
	goto f
g:
	m.StepsLeft = b - 1
	Y = Fn6773(m)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		i = d
		j = c
		k = o
		l = 0
		goto a
	}
	f = Y
	goto h
i:
	m.StepsLeft = b - 1
	ab = Fn6806(m, d, c, 2, 18076100, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	ac = m.G1
	if ac == z {
		i = d
		j = c
		k = f
		l = z
		goto a
	}
	g = ab
	goto j
k:
	switch g {
	case 0:
	default:
		q = c
		goto b
	case 2:
		r = c
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&1 != 0 {
		q = p
		goto b
	}
	h = p
	goto l
m:
	m.StepsLeft = b - 1
	af = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		i = g
		j = h
		k = f
		l = 2
		goto a
	}
	A = af
	goto n
o:
	m.StepsLeft = b
	return g
q:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aj
	goto r
s:
	B = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	t = s
	D = B
w:
	as = m.G1
	if as == 2 {
		goto x
	}
	E = B
y:
	az = m.G1
	if az == 0 {
		goto z
	}
	v = t
	w = D
A:
	aC = m.G1
	F = 0
	if base.B2i32(aC == F)|base.B2i32(E == F) != 0 {
		goto B
	}
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
E:
	aO = m.G1
	if aO == 1 {
		i = s
		j = r
		k = f
		l = 3
		goto a
	}
	goto t
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+4))
	t = aq
	D = ar
	goto w
F:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = v
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	goto E
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = ay
	goto y
z:
	aA = m.G0
	u = aA - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	v = aB
	w = u
	goto A
B:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16997534, w)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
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
}
func Fn6801(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, az, aA, aB, aC, aD, N, aE, aF, O, d, aG, aH, aI, aJ, aK int32
	var aL, aM, e, aN, aO, j, aP, P, k, aQ, aR, aS, aT, aU, l, aV int32
	var aW, aX, aY, n, Q, R, S, aZ, a0, a1, a2, a3, a4, a5, T, a6 int32
	var a7, U, a8, A, c, a9, V, W, ba, bb, bc, X, Y, Z, aa, bd int32
	var be, ab, ac, o, B, bf, ad, bg, bh, C, bi, bj, ae, af, D, bk int32
	var bl, bm, bn, bo, bp, bq, p, br, bs, bt, ag, bu, f, bv, ah, bw int32
	var E, bx, by, q, bz, bA, r, bB, s, bC, bD, bE, bF, bG, g, bH int32
	var bI, bJ, bK, bL, t, u, ai, aj, ak, bM, bN, bO, bP, bQ, bR, bS int32
	var F, bT, bU, G, al, am, bV, bW, an, ao, bX, h, v, H, bY, ap int32
	var bZ, aq, b0, b1, I, b2, J, b3, b4, ar, b5, b6, b7, as, at, b8 int32
	var b9, ca, au, av, cb, cc, cd, ce, cf, cg, i, ch, ci, cj, ck, K int32
	var aw, cl, w, cm, cn, co, ax, cp, x, y, z, cq, cr, cs, ct, cu int32
	var cv, ay, cw, cx, cy int32
	_ = b4
	L = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	O = l0
	d = L
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	e = L
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	j = O
k:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(e == P) != 0 {
		goto l
	}
	f = j
m:
	bv = m.G1
	if f != 0 {
		goto n
	}
	ah = 1
o:
	if ah != 0 {
		goto p
	}
	K = f
	aw = d
q:
	cl = m.G1
	if cl != 0 {
		goto r
	}
	w = K + 4
s:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
	ax = w
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = aE
	d = aF
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = y
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	e = aM
	goto i
j:
	aO = *(*int32)(unsafe.Add(a, _consts[83]))
	j = aO
	goto k
l:
	k = 0
	aQ = m.G1
	if aQ == 2 {
		goto w
	}
	n = j
	Q = k
	R = k
	S = k
x:
	aZ = m.G1
	if aZ == 2 {
		goto y
	}
	T = k
z:
	a6 = m.G1
	if a6 == 0 {
		goto A
	}
	A = Q
	c = S
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	o = A
	B = R
D:
	bf = m.G1
	ad = 0
	if base.B2i32(bf == ad)|base.B2i32(T == ad) != 0 {
		goto E
	}
	C = o
F:
	bi = m.G1
	if bi == 0 {
		goto G
	}
	af = C
H:
	D = af
b:
	bk = m.G1
	if bk == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = m.G1
	if bu == 1 {
		x = j
		y = d
		z = 0
		goto a
	}
	f = ag
	goto m
w:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aV
	Q = aW
	R = aY
	S = aX
	goto x
J:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	ag = 0
	goto c
y:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = a5
	goto z
A:
	a7 = m.G0
	U = a7 - 16
	m.G0 = U
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
	A = a8
	c = U
	goto B
C:
	if A == 0 {
		goto K
	}
L:
	X = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if X == 10 {
		goto M
	}
	Y = X
N:
	D = Y
	goto b
O:
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	if Z != 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	bd = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	ab = be
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(ab+288)))
	if ac == 0 {
		D = 0
		goto b
	}
	o = c + 4
	B = ac
	goto D
K:
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(W+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(W+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+32)))
	if ba != bc {
		goto O
	}
	goto L
M:
	Y = 0
	goto N
P:
	ab = Z
	goto Q
E:
	m.StepsLeft = b - 1
	bg = Fn7464(m, B, n, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto J
	}
	C = bg
	goto F
G:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto R
	}
	ae = 0
S:
	af = ae
	goto H
R:
	ae = bj
	goto S
I:
	m.G0 = c + 16
	ag = D
	goto c
n:
	ah = bv
	goto o
p:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	q = f
U:
	bz = m.G1
	if bz == 0 {
		goto V
	}
	r = d
W:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
Y:
	K = q
	aw = r
	goto q
T:
	E = 1
	m.StepsLeft = b - 1
	bx = Fn4475(m, E, 2508)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == E {
		x = f
		y = d
		z = E
		goto a
	}
	q = bx
	goto U
V:
	bA = *(*int32)(unsafe.Add(a, _consts[83]))
	r = bA
	goto W
X:
	s = 0
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	t = r
	u = q
	ai = s
	aj = s
	ak = s
aa:
	bM = m.G1
	if bM == 2 {
		goto ab
	}
	F = s
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	h = ai
	v = aj
	H = ak
ae:
	bY = m.G1
	if h != 0 {
		goto af
	}
	ap = 1
ag:
	if ap != 0 {
		goto ah
	}
	J = h
ai:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(F == 1) != 0 {
		goto aj
	}
ak:
	b6 = m.G1
	if b6 == 0 {
		goto al
	}
d:
	ck = m.G1
	if ck == 1 {
		x = q
		y = r
		z = 2
		goto a
	}
	goto Y
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = bH
	u = bL
	ai = bI
	aj = bJ
	ak = bK
	goto aa
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = av
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	goto d
ab:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	F = bS
	goto ac
ad:
	bU = m.G0
	G = bU - 16
	m.G0 = G
	al = *(*int32)(unsafe.Add(a, _consts[38]))
	if al != 0 {
		goto am
	}
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = am
	bV = *(*int32)(unsafe.Add(a, uint32(am+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	an = bW
an:
	ao = an + 288
	bX = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = bX
	v = G
	H = ao
	goto ae
am:
	an = al
	goto an
af:
	ap = bY
	goto ag
ah:
	bZ = m.G1
	aq = 0
	if base.B2i32(bZ == aq)|base.B2i32(F == aq) != 0 {
		goto ao
	}
	I = h
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
ar:
	J = I
	goto ai
ao:
	m.StepsLeft = b - 1
	b0 = Fn7454(m)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		au = h
		av = 0
		goto e
	}
	I = b0
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	goto ar
aj:
	m.StepsLeft = b - 1
	b4 = Fn7467(m, J, t, u)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b5 = m.G1
	if b5 == ar {
		au = J
		av = ar
		goto e
	}
	goto ak
al:
	b7 = *(*int32)(unsafe.Add(a, _consts[38]))
	if b7 == 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(t+4))) = u
au:
	m.G0 = v + 16
	goto d
as:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(as+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(at+12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(at+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+32)))
	if b8 != ca {
		goto au
	}
	goto at
r:
	w = K
	goto s
t:
	m.StepsLeft = b - 1
	cn = Fn3274(m, w, 624, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = w
		y = aw
		z = 3
		goto a
	}
	ax = cn
	goto u
v:
	m.StepsLeft = b
	return ax
}
func Fn6984(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, k, y, z, c, d, A, B, C, D, E int32
	var F, G, e, H, I, l, n, J, o, K, L, N, O, f, p, P int32
	var Q, q, R, S, r, T, U, V, W, g, X, Y, Z, h, i, aa int32
	var ab, ac, ad, ae, af, s, ag, ah, ai int32
	_, _ = K, S
	j = 0
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	d = l1
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	e = j
f:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto g
	}
	l = base.B2i32(c == d)
h:
	if l != 0 {
		goto i
	}
	n = 1
j:
	if n != 0 {
		goto k
	}
l:
	U = m.G1
	if U == 0 {
		goto m
	}
a:
	V = m.G1
	if V == 0 {
		goto n
	}
	g = c
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
q:
	Z = m.G1
	if Z == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = y
	d = z
	goto d
b:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = i
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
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
	e = G
	goto f
g:
	l = j
	goto h
i:
	n = H
	goto j
k:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(e == o) != 0 {
		goto s
	}
t:
	N = m.G1
	if N == 0 {
		goto u
	}
v:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	goto l
s:
	m.StepsLeft = b - 1
	K = Fn6070(m, c, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		h = c
		i = 0
		goto b
	}
	goto t
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if O&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 0 {
		goto a
	}
	p = f + 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if P&32 != 0 {
		goto y
	}
	q = p
z:
	if q == 0 {
		goto a
	}
	goto v
y:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Q
	goto z
w:
	m.StepsLeft = b - 1
	S = Fn6985(m, c, d)
	a = m.M
	b = m.StepsLeft
	r = 1
	T = m.G1
	if T == r {
		h = c
		i = r
		goto b
	}
	goto x
m:
	m.StepsLeft = b
	return c
n:
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	g = W
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, g, 16832559, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		h = g
		i = 2
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6998(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, S, T, U, V, z, W, X, A, b, Y, Z, aa, ab, ac, ad int32
	var ae, f, af, k, ag, ah, B, ai, l, d, aj, n, ak, al, C, g int32
	var am, o, D, an, ao, p, E, ap, aq, q, F, ar, as, G, h, at int32
	var r, s, i, au, H, av, aw, t, ax, e, ay, az, aA, aB, aC, aD int32
	var aE, aF, j, aG, aH, aI, aJ, aK, aL, aM, aN, I, aO, aP, J, aQ int32
	var aR, aS, aT, aU, aV, K, aW, aX, aY, aZ, a0, L, N, a1, O, u int32
	var v, a2, a3, a4, P, a5, w, x, y, a6, a7, a8, a9, ba, bb, Q int32
	var bc, bd, be int32
	R = m.G1
	if R == 2 {
		goto h
	}
	A = l0
	b = l1
i:
	Y = m.G1
	if Y == 2 {
		goto j
	}
	f = 0
k:
	af = m.G1
	if af != 0 {
		goto l
	}
	k = base.B2i32(b&255 == 14)
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	i = k
o:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(f == H) != 0 {
		goto p
	}
	t = i
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	e = t
a:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	O = b
t:
	u = e
	v = O
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	P = u
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = W
	b = X
	goto i
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = y
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = x
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
	m.StepsLeft = c
	return 0
j:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto k
l:
	k = A
	goto m
n:
	if k != 0 {
		goto y
	}
	ah = base.B2i32(b == 0)
	if b == 0 {
		e = ah
		goto a
	}
	B = b & 3
	if B != 0 {
		e = B
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	l = ai&31 - 5
	switch l {
	case 0:
		u = l
		v = b
		goto u
	default:
		e = l
		goto a
	case 15:
	}
y:
	d = 0
	aj = m.G0
	n = aj - 16
	if b == d {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak&31 != 20 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = al
d:
	i = s
	goto o
c:
	if 44799 < uint32(b) {
		goto z
	}
	C = 8
A:
	g = int32(uint32(b) >> (uint(C) % 32))
	if g == 0 {
		r = d
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(am) <= uint32(g) {
		r = d
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	D = o + 20
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if an&1 == 0 {
		goto B
	}
	p = D
C:
	E = int32(uint32(g) >> 9)
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ap) <= uint32(E) {
		h = d
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = *(*int32)(unsafe.Add(a, uint32(aq+E<<2)))
	if q == 0 {
		h = d
		goto f
	}
	F = q + 20
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if ar&1 != 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	G = as
E:
	h = G + g&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	if h == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	r = at
e:
	s = r
	goto d
z:
	C = 12
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	p = ao
	goto C
D:
	G = F
	goto E
F:
	s = 0
	goto d
p:
	m.StepsLeft = c - 1
	av = Fn6982(m, i)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		w = i
		x = b
		y = 0
		goto b
	}
	t = av
	goto q
r:
	m.StepsLeft = c
	return t
s:
	az = m.G1
	if az == 2 {
		goto G
	}
	j = b
H:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto I
	}
	I = 0
J:
	if base.B2i32(aG == 0)|base.B2i32(I == 0) != 0 {
		goto K
	}
	J = j
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = 1
	a1 = m.G1
	if a1 == N {
		w = e
		x = b
		y = N
		goto b
	}
	O = L
	goto t
G:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	j = aF
	goto H
N:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + K
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = j
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + K
	L = 0
	goto g
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	I = aN
	goto J
K:
	m.StepsLeft = c - 1
	aO = Fn6094(m, j, 5, 16860765, 3377)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto N
	}
	J = aO
	goto L
M:
	L = J
	goto g
v:
	m.StepsLeft = c - 1
	a3 = Fn6982(m, v)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		w = u
		x = v
		y = 2
		goto b
	}
	P = a3
	goto w
x:
	m.StepsLeft = c
	return P
}
func Fn7080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, k, b, l, n, d, o, e, f, p, q, r, g, s, h int32
	var i, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	k = m.G0
	b = k - 48
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if n != 0 {
		} else {
			d = l0 + 4
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			e = l0 + 20
			*(*int32)(unsafe.Add(a, uint32(d))) = e
			f = l0 + 8
			p = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = e + (p - o)
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		if r != 0 {
		} else {
			g = l1 + 4
			s = *(*int32)(unsafe.Add(a, uint32(g)))
			h = l1 + 20
			*(*int32)(unsafe.Add(a, uint32(g))) = h
			i = l1 + 8
			t = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = h + (t - s)
		}
	}
	return
}
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, h, G, o, p, q, e, H, i, I, r, s, t, u, v int32
	var j, w, d, k, J, x, y, z, f, K, A, l, n, L, B, C int32
	var D, E, N, g int32
	F = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if 536870910 < uint32(c) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(c) < uint32(h) {
		goto c
	}
	o = 1
	if uint32(h) <= uint32(o) {
		goto d
	}
	p = h
e:
	q = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = q << 1
	if uint32(e) <= uint32(c) {
		q = e
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn9851(m, H, e)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = i
	s = I
h:
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(F)
	t = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(u) <= uint32(c) {
		goto i
	}
	j = u
j:
	w = -5
	d = j + 4
	if d < 0 {
		g = w
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(d) <= uint32(k) {
		goto k
	}
	x = 1
	if uint32(k) <= uint32(x) {
		goto l
	}
	y = k
m:
	z = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = z << 1
	if uint32(f) < uint32(d) {
		z = f
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 2147483647
	if uint32(A) <= uint32(f) {
		goto o
	}
	l = f
p:
	m.StepsLeft = b - 1
	n = Fn9851(m, K, l)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		g = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = L
	C = n
q:
	*(*int32)(unsafe.Add(a, uint32(B+C))) = l2
	D = 0
	E = l0 + 4
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(d) <= uint32(N) {
		g = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	g = D
a:
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return -226
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = G
	s = c
	goto h
d:
	p = o
	goto e
g:
	m.StepsLeft = b
	return -5
i:
	v = c + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	j = v
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = j
	C = J
	goto q
l:
	y = x
	goto m
o:
	l = A
	goto p
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, c, G, H, I, J, K, L, N, f, g int32
	var k, l, n, t, u, O, P, Q, R, S, T, U, v, V, o, W int32
	var w, p, e, q, x, X, y, Y, h, r, i, Z, z, aa, ab, s int32
	var ac, A, ad, ae, af, ag, ah, ai, aj, d, ak, al, am int32
	j = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	f = l0
	g = l1
	k = l2
	l = l3
	n = l4
	t = j
	u = j
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	v = j
e:
	V = m.G1
	if V != 0 {
		goto f
	}
	o = base.B2i32(k == 0)
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	w = n
	p = o
i:
	e = k
	q = w
	x = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = m.G1
	if X == 0 {
		goto k
	}
	h = e
	r = q
	i = x
l:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(v == z) != 0 {
		goto m
	}
	s = h
n:
	ac = m.G1
	if s != 0 {
		goto o
	}
	A = 1
p:
	if A == 0 {
		e = s
		q = r
		x = i
		goto j
	}
a:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 28
	F = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = G
	g = N
	k = H
	l = I
	n = J
	t = K
	u = L
	goto c
r:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 28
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
	v = U
	goto e
f:
	o = t
	goto g
h:
	if o != 0 {
		goto a
	}
	w = n + 1
	p = f + 56
	goto i
k:
	y = q - 1
	if y <= 0 {
		goto s
	}
	if uint32(e) <= uint32(g) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	h = e - 1
	r = y
	i = Y
	goto l
s:
	m.StepsLeft = b
	return e
m:
	m.StepsLeft = b - 1
	aa = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, h, l, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto r
	}
	s = aa
	goto n
o:
	A = ac
	goto p
q:
	m.StepsLeft = b
	return 0
}
func Fn7107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, C, D, E, F, e, G, H, I, J, K, h, l, c, r int32
	var s, L, N, O, P, Q, R, S, t, T, n, o, U, u, d, v int32
	var i, V, W, j, X, w, Y, Z, f, aa, x, y, p, q, ab, z int32
	var A, ac, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	k = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	h = l0
	l = l1
	c = l2
	r = k
	s = k
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	t = k
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	n = r
	o = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	u = o
i:
	d = l
	v = n
	i = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto k
	}
	j = v
l:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(t == w) != 0 {
		goto m
	}
	f = j
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	z = i
p:
	A = z
q:
	ac = m.G1
	if ac == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = G
	l = K
	c = H
	r = I
	s = J
	goto c
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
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
	t = S
	goto e
f:
	n = base.B2i32(uint32(c) <= uint32(l))
	o = 0
	goto g
h:
	if n != 0 {
		A = o
		goto q
	}
	u = 0
	goto i
k:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	j = W
	goto l
m:
	m.StepsLeft = b - 1
	Y = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, d, c, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto s
	}
	f = Y
	goto n
o:
	x = i + 1
	if uint32(c) < uint32(d+f) {
		goto t
	}
	y = f
u:
	if 0 < f {
		p = y
		goto a
	}
	if -2 < f {
		p = 1
		goto a
	}
	p = c - d
a:
	q = p + d
	ab = base.B2i32(uint32(q) < uint32(c))
	if uint32(q) < uint32(c) {
		d = q
		v = ab
		i = x
		goto j
	}
	z = x
	goto p
t:
	y = c - d
	goto u
r:
	m.StepsLeft = b
	return A
}
func Fn7138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var k, A, l, v, n, o, d, g, B, p, q, e, b, C, h, r int32
	var i, s, D, E, t, u, F, w, j, x, G, H, y, z, f int32
	_ = B
	k = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l = -1
	v = l2 - 1
	if v < k {
		e = k
		goto b
	}
	n = v
	o = k
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = base.I32_div_s(n+o, int32(2))
	g = *(*int32)(unsafe.Add(a, uint32(l1+d<<5)))
	if g == l3 {
		e = d
		goto b
	}
	B = base.B2i32(uint32(g) < uint32(l3))
	if uint32(g) < uint32(l3) {
		goto d
	}
	p = o
e:
	if uint32(g) < uint32(l3) {
		goto f
	}
	q = d - 1
g:
	if p <= q {
		n = q
		o = p
		goto c
	}
	e = d
b:
	if e < 0 {
		f = l
		goto a
	}
	if l2 <= e {
		f = l
		goto a
	}
	b = l1 + e<<5
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != l3 {
		f = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = b
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if r == -1 {
		f = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l5+r<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(l4+D*24+8)))
	t = A & -2
	u = E - base.B2i32(t == 68)
	F = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	w = F + r<<3
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if u < j {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if G == 2147483647 {
		goto i
	}
	z = 1
	f = s + h + (j-z)*i + (u-j+z)*(x+i)
a:
	m.StepsLeft = c
	return f
d:
	p = d + 1
	goto e
f:
	q = n
	goto g
h:
	m.StepsLeft = c
	return s + h + i*u
i:
	H = base.B2i32(t&255 == 68)
	if t&255 == 68 {
		goto j
	}
	y = x
k:
	m.StepsLeft = c
	return s + h + y + (j-H)*i
j:
	y = 0
	goto k
}
func Fn7293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, o, p, i, g int32
	var E, al, am, an, ao, ap, aq, ar, q, as, at, F, c, au, G, H int32
	var av, aw, ax, ay, az, r, aA, aB, aC, j, s, t, aD, aE, aF, aG int32
	var aH, aI, aJ, u, aK, I, aL, aM, k, aN, aO, J, aP, K, aQ, L int32
	var N, aR, aS, aT, aU, aV, aW, v, aX, aY, aZ, O, a0, l, a1, a2 int32
	var w, a3, a4, a5, a6, a7, d, a8, a9, ba, bb, bc, bd, x, y, z int32
	var n, P, Q, be, bf, bg, bh, bi, bj, bk, R, bl, bm, A, S, B int32
	var C, bn, T, bo, bp, U, bq, br, bs, bt, bu, bv, bw, e, bx, by int32
	var bz, V, W, bA, X, bB, Y, Z, bC, bD, bE, bF, bG, bH, h, bI int32
	var bJ, bK int32
	var aa int64
	D = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	o = l0
	p = l1
	i = l2
	g = l3
	E = D
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	q = D
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	c = E
j:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(q == G) != 0 {
		goto k
	}
	l = i
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	X = g
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = ag
	p = ak
	i = ah
	g = ai
	E = aj
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = Z
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto h
i:
	at = m.G0
	F = at - 32
	m.G0 = F
	c = F
	goto j
k:
	H = 0
	av = m.G1
	if av == 2 {
		goto r
	}
	j = i
	s = g
	t = H
s:
	aD = m.G1
	if aD == 2 {
		goto t
	}
	u = H
u:
	aK = m.G1
	I = 0
	if base.B2i32(aK == I)|base.B2i32(u == I) != 0 {
		goto v
	}
	k = j
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	K = k
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a0 = m.G1
	if a0 == 1 {
		Y = i
		Z = 0
		goto a
	}
	l = O
	goto l
r:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = aA
	s = aB
	t = aC
	goto s
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	O = 0
	goto b
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto u
v:
	m.StepsLeft = b - 1
	aL = Fn5319(m, j, s, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		L = j
		N = 0
		goto c
	}
	k = aL
	goto w
x:
	m.StepsLeft = b - 1
	aO = Fn5311(m, k)
	a = m.M
	b = m.StepsLeft
	J = 1
	aP = m.G1
	if aP == J {
		L = k
		N = J
		goto c
	}
	K = aO
	goto y
z:
	O = K
	goto b
m:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	goto n
o:
	w = 0
	a3 = m.G1
	if a3 == 2 {
		goto A
	}
	x = 4043
	y = c
	z = 4044
	n = l
	P = w
	Q = w
B:
	be = m.G1
	if be == 2 {
		goto C
	}
	R = w
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	B = P
	C = Q
F:
	bn = m.G1
	T = 0
	if base.B2i32(bn == T)|base.B2i32(R == T) != 0 {
		goto G
	}
	U = n
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	bA = m.G1
	if bA == W {
		Y = l
		Z = W
		goto a
	}
	X = V
	goto p
A:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = a8
	y = a9
	z = ba
	n = bb
	P = bd
	Q = bc
	goto B
J:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 24
	V = 0
	goto d
C:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	R = bk
	goto D
E:
	bm = m.G0
	A = bm - 16
	m.G0 = A
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = S
	B = S
	C = A
	goto F
G:
	m.StepsLeft = b - 1
	bo = Fn4149(m, B, x, y, z, n)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto J
	}
	U = bo
	goto H
I:
	m.G0 = C + 16
	V = U
	goto d
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return X
}
func Fn7295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, o, p, i, g int32
	var E, ak, al, am, an, ao, ap, aq, q, ar, as, F, c, at, G, au int32
	var av, aw, ax, ay, r, az, aA, aB, j, s, t, aC, aD, aE, aF, aG int32
	var aH, aI, u, aJ, H, aK, aL, k, aM, aN, I, aO, J, aP, K, L int32
	var aQ, aR, aS, aT, aU, aV, v, aW, aX, aY, N, aZ, l, a0, a1, w int32
	var a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, x, y, z, n int32
	var O, P, bd, be, bf, bg, bh, bi, bj, Q, bk, bl, A, R, B, C int32
	var bm, S, bn, bo, T, bp, bq, br, bs, bt, bu, bv, e, bw, bx, by int32
	var U, V, bz, W, bA, X, Y, bB, bC, bD, bE, bF, bG, h, bH, bI int32
	var bJ int32
	var Z int64
	D = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	o = l0
	p = l1
	i = l2
	g = l3
	E = D
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	q = D
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	c = E
j:
	at = m.G1
	G = 0
	if base.B2i32(at == G)|base.B2i32(q == G) != 0 {
		goto k
	}
	l = i
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	W = g
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = af
	p = aj
	i = ag
	g = ah
	E = ai
	goto f
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = Y
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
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
	q = aq
	goto h
i:
	as = m.G0
	F = as - 32
	m.G0 = F
	c = F
	goto j
k:
	au = m.G1
	if au == 2 {
		goto r
	}
	j = i
	s = g
	t = 128
s:
	aC = m.G1
	if aC == 2 {
		goto t
	}
	u = 0
u:
	aJ = m.G1
	H = 0
	if base.B2i32(aJ == H)|base.B2i32(u == H) != 0 {
		goto v
	}
	k = j
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	J = k
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		X = i
		Y = 0
		goto a
	}
	l = N
	goto l
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = az
	s = aA
	t = aB
	goto s
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = L
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	N = 0
	goto b
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	u = aI
	goto u
v:
	m.StepsLeft = b - 1
	aK = Fn5319(m, j, s, t)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		K = j
		L = 0
		goto c
	}
	k = aK
	goto w
x:
	m.StepsLeft = b - 1
	aN = Fn5311(m, k)
	a = m.M
	b = m.StepsLeft
	I = 1
	aO = m.G1
	if aO == I {
		K = k
		L = I
		goto c
	}
	J = aN
	goto y
z:
	N = J
	goto b
m:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	goto n
o:
	w = 0
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	x = 4045
	y = c
	z = 4044
	n = l
	O = w
	P = w
B:
	bd = m.G1
	if bd == 2 {
		goto C
	}
	Q = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	B = O
	C = P
F:
	bm = m.G1
	S = 0
	if base.B2i32(bm == S)|base.B2i32(Q == S) != 0 {
		goto G
	}
	T = n
H:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	bz = m.G1
	if bz == V {
		X = l
		Y = V
		goto a
	}
	W = U
	goto p
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = a7
	y = a8
	z = a9
	n = ba
	O = bc
	P = bb
	goto B
J:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	U = 0
	goto d
C:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Q = bj
	goto D
E:
	bl = m.G0
	A = bl - 16
	m.G0 = A
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = R
	B = R
	C = A
	goto F
G:
	m.StepsLeft = b - 1
	bn = Fn4149(m, B, x, y, z, n)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto J
	}
	T = bn
	goto H
I:
	m.G0 = C + 16
	U = T
	goto d
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return W
}
func Fn7357(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, n, aE, aF, aG, aH, e, O, P, r, aI int32
	var aJ, aK, aL, aM, aN, aO, s, aP, aQ, Q, aR, c, h, aS, R, aT int32
	var aU, aV, aW, aX, aY, aZ, d, a0, a1, a2, a3, a4, a5, a6, S, a7 int32
	var a8, T, U, V, i, W, o, a9, X, t, ba, u, Y, bb, v, bc int32
	var Z, aa, bd, be, bf, bg, bh, bi, bj, ab, bk, bl, bm, bn, bo, ac int32
	var bp, w, bq, x, br, bs, ad, y, ae, bt, bu, bv, bw, p, z, A int32
	var bx, B, by, bz, bA, bB, bC, f, bD, bE, bF, bG, bH, bI, C, D int32
	var E, F, af, ag, bJ, bK, bL, bM, bN, bO, bP, ah, bQ, bR, ai, G int32
	var H, bS, j, aj, I, ak, bT, J, al, am, K, bU, k, bV, an, L int32
	var N, bW, ao, ap, bX, bY, aq, bZ, b0, b1, b2, b3, b4, b5, g, b6 int32
	var b7, b8, ar, as, b9, at, au, ca, av, aw, ax, ay, cb, cc, cd, ce int32
	var cf, cg, q, ch, ci, cj int32
	l = 0
	az = m.G1
	if az == 2 {
		goto i
	}
	e = l0
	O = l
	P = l
	r = l
j:
	aI = m.G1
	if aI == 2 {
		goto k
	}
	s = l
l:
	aP = m.G1
	if aP == 0 {
		goto m
	}
	c = O
	h = P
n:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(s == R) != 0 {
		goto o
	}
	w = c
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	x = base.B2i32(w == 0)
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	p = e
	z = x
	A = r
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	at = p
v:
	au = at
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aE
	O = aH
	P = aF
	r = aG
	goto j
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ay
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ax
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	m.StepsLeft = b
	return 0
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = aO
	goto l
m:
	aQ = m.G0
	Q = aQ - 16
	m.G0 = Q
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	c = aR
	h = Q
	goto n
o:
	aT = m.G1
	if aT == 2 {
		goto y
	}
	d = e
z:
	a0 = m.G1
	if a0 == 2 {
		goto A
	}
	S = 0
B:
	a7 = m.G1
	if a7 == 0 {
		goto C
	}
	v = d
D:
	bc = m.G1
	Z = 0
	if base.B2i32(bc == Z)|base.B2i32(S == Z) != 0 {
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
e:
	bp = m.G1
	if bp == 1 {
		av = e
		aw = c
		ax = r
		ay = 0
		goto d
	}
	w = ac
	goto p
y:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	d = aZ
	goto z
H:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + ab
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = v
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + ab
	ac = 0
	goto e
A:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	S = a6
	goto B
C:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	T = a8 & 31
	U = 2
	if base.B2i32(uint32(U) <= uint32(T-U))&base.B2i32(T != 28) != 0 {
		goto c
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	i = d + 4
a:
	W = 0
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == W {
		u = W
		goto g
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if a9&8220 == 0 {
		goto I
	}
	X = o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(X+20)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ba&8220 != 0 {
		X = t
		goto J
	}
	u = t
g:
	if u == c {
		goto K
	}
	Y = 0
L:
	ac = Y
	goto e
c:
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	v = bb
	goto D
f:
	switch d {
	case 0:
		i = 18725124
		goto a
	default:
	case 2:
		goto M
	case 6:
		goto N
	}
	if d&1 != 0 {
		goto O
	}
	V = 18726620
P:
	i = V
	goto a
N:
	i = 18725120
	goto a
M:
	i = 18725116
	goto a
O:
	V = 18725052
	goto P
I:
	u = o
	goto g
K:
	Y = 6
	goto L
E:
	aa = 0
	m.StepsLeft = b - 1
	Fn3993(m, v, 16899645, aa)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto H
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = w
	goto r
s:
	if x == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	bv = *(*int32)(unsafe.Add(a, _consts[84]))
	bw = *(*int32)(unsafe.Add(a, _consts[50]))
	p = bw
	z = bv
	A = h + 12
	goto t
Q:
	bs = m.G0
	ad = 16
	y = bs - ad
	m.G0 = y
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ae
	bt = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	bu = Fn8588(m, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = y + ad
	if base.B2i32(bu != 0) == 0 {
		au = e
		goto w
	}
	goto R
u:
	B = 0
	by = m.G1
	if by == 2 {
		goto S
	}
	C = p
	D = z
	E = 1
	F = A
	af = B
	ag = B
T:
	bJ = m.G1
	if bJ == 2 {
		goto U
	}
	ah = B
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	L = af
	N = ag
X:
	bW = m.G1
	ao = 0
	if base.B2i32(bW == ao)|base.B2i32(ah == ao) != 0 {
		goto Y
	}
	aq = L
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = 1
	b9 = m.G1
	if b9 == as {
		av = p
		aw = z
		ax = A
		ay = as
		goto d
	}
	at = ar
	goto v
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = bD
	D = bI
	E = bE
	F = bF
	af = bG
	ag = bH
	goto T
ab:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ap
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	ar = 0
	goto h
U:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ah = bP
	goto V
W:
	bR = m.G0
	ai = 16
	G = bR - ai
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	bS = *(*int32)(unsafe.Add(a, uint32(H+8)))
	j = *(*int32)(unsafe.Add(a, uint32(bS+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	I = aj & 2147418113
	if I == 858980353 {
		k = 0
		goto b
	}
	if I == 1145307137 {
		k = 0
		goto b
	}
	if aj&2 == 0 {
		goto ac
	}
	am = j
	K = I
ad:
	if K == 858980353 {
		k = 0
		goto b
	}
	if K == 1145307137 {
		k = 0
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(am-4)))
	k = bU
b:
	*(*int32)(unsafe.Add(a, uint32(H+80))) = k
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	an = bV | 2048
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	L = an
	N = G
	goto X
ac:
	ak = j
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ak-4)))
	J = bT & -4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al&2 == 0 {
		ak = J
		goto ae
	}
	am = J
	K = al & 2147418113
	goto ad
Y:
	ap = 0
	m.StepsLeft = b - 1
	bX = Fn8649(m, C, D, E, F, ap)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ab
	}
	aq = bX
	goto Z
aa:
	m.G0 = N + 16
	ar = aq
	goto h
x:
	m.G0 = h + 16
	m.StepsLeft = b
	return au
}
func Fn7423(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, h, am, an, ao, ap, N, r, s, t, aq int32
	var u, ar, as, at, au, av, aw, ax, i, ay, O, P, az, aA, aB, aC int32
	var aD, aE, aF, Q, aG, aH, aI, aJ, aK, aL, aM, R, aN, aO, j, aP int32
	var S, aQ, aR, v, aS, aT, aU, aV, aW, aX, T, aY, aZ, a0, a1, a2 int32
	var U, a3, f, d, V, w, a4, a5, k, a6, x, a7, a8, a9, ba, bb int32
	var y, bc, bd, be, l, W, X, bf, bg, bh, bi, bj, bk, bl, z, bm int32
	var bn, c, A, bo, bp, n, e, B, bq, Y, br, bs, C, bt, o, D int32
	var bu, bv, Z, bw, aa, bx, ab, ac, ad, by, bz, bA, bB, bC, bD, E int32
	var bE, bF, bG, ae, af, bH, p, ag, bI, F, bJ, bK, bL, bM, G, bN int32
	var bO, H, I, J, K, L, bP, bQ, bR, bS, bT, bU, q, bV, bW, bX int32
	_ = bK
	g = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	N = l0
	r = g
	s = g
	t = g
f:
	aq = m.G1
	if aq != 0 {
		goto g
	}
	u = 18082000
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	i = g
j:
	ay = m.G1
	O = 0
	if base.B2i32(ay == O)|base.B2i32(i == O) != 0 {
		goto k
	}
	f = s
l:
	d = u
	V = r
	w = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	k = V
o:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	p = w
q:
	ag = 1
	bI = m.G1
	if bI != 0 {
		goto r
	}
	F = k<<(uint(ag)%32) | ag
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
w:
	bO = m.G1
	if bO == 0 {
		goto x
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
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = am
	r = an
	s = ap
	t = ao
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = L
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	m.StepsLeft = b
	return 0
g:
	u = N
	goto h
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = ax
	goto j
k:
	P = 0
	az = m.G1
	if az == 2 {
		goto y
	}
	Q = P
z:
	aG = m.G1
	if aG == 2 {
		goto A
	}
	R = P
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	j = Q
D:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(R == S) != 0 {
		goto E
	}
	v = j
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = m.G1
	if a3 == 1 {
		H = u
		I = r
		J = s
		K = t
		L = 0
		goto a
	}
	f = U
	goto l
y:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	Q = aF
	goto z
H:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + T
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + T
	U = 0
	goto b
A:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	R = aM
	goto B
C:
	aO = *(*int32)(unsafe.Add(a, _consts[76]))
	j = aO
	goto D
E:
	m.StepsLeft = b - 1
	aQ = Fn4463(m, j, 8, 40)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto H
	}
	v = aQ
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	U = v
	goto b
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	k = a5
	goto o
p:
	x = 0
	a7 = m.G1
	if a7 == 2 {
		goto I
	}
	l = d
	W = x
	X = x
J:
	bf = m.G1
	if bf == 2 {
		goto K
	}
	z = x
L:
	bm = m.G1
	if bm == 0 {
		goto M
	}
	n = l
	e = W
	B = X
N:
	bq = m.G1
	Y = 0
	if base.B2i32(bq == Y)|base.B2i32(z == Y) != 0 {
		goto O
	}
	C = n
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	o = C
	D = B
R:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(z == 1) != 0 {
		goto S
	}
	aa = o
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = 1
	bH = m.G1
	if bH == af {
		H = d
		I = k
		J = f
		K = w
		L = af
		goto a
	}
	p = ae
	goto q
I:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = bc
	W = be
	X = bd
	goto J
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ad
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	ae = 0
	goto c
K:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	z = bl
	goto L
M:
	bn = m.G0
	c = bn - 32
	m.G0 = c
	m.StepsLeft = b - 1
	A = Fn9840(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bo
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bp)
	n = c + 4
	e = c
	B = A
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn7529(m, n)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ab = n
		ac = B
		ad = 0
		goto d
	}
	C = br
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	o = e + 4
	D = e + 30
	goto R
S:
	m.StepsLeft = b - 1
	bv = Fn7513(m, 18726576, o, D)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bw = m.G1
	if bw == Z {
		ab = o
		ac = D
		ad = Z
		goto d
	}
	aa = bv
	goto T
U:
	m.G0 = e + 32
	ae = aa
	goto c
r:
	F = k
	goto s
t:
	m.StepsLeft = b - 1
	bK = Fn4775(m, f, p, F)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		H = d
		I = F
		J = f
		K = p
		L = 2
		goto a
	}
	goto u
v:
	G = d + 12
	bN = base.B2i32(uint32(G) < 18082408)
	if uint32(G) < 18082408 {
		d = G
		V = bN
		w = p
		goto m
	}
	goto w
x:
	m.StepsLeft = b
	return f
}
func Fn7511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, h, V, W, X, Y, d, i, p, q, Z int32
	var aa, ab, ac, ad, ae, af, j, ag, D, k, ah, ai, aj, ak, al, e int32
	var am, an, ao, ap, aq, r, s, l, E, F, ar, as, at, au, av, aw int32
	var ax, G, ay, az, t, H, aA, aB, aC, u, v, aD, I, aE, aF, J int32
	var aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, K, aQ, c, aR, L int32
	var aS, aT, w, g, aU, aV, N, aW, x, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, y, a6, a7, a8, a9, ba, bb, bc, bd, O, be, bf, bg, bh int32
	var bi, bj, bk, P, bl, bm, bn, bo, bp, bq, br, z, A, B, C, bs int32
	var bt, bu, bv, bw, bx, n, by, bz, bA int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	d = l0
	i = l1
	p = o
	q = o
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	j = o
g:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(j == D) != 0 {
		goto h
	}
	c = q
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	g = p
k:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	x = d
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	br = m.G1
	if br == 0 {
		goto r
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
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = V
	i = Y
	p = W
	q = X
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = C
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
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
	j = af
	goto g
h:
	k = 0
	ah = m.G1
	if ah == 2 {
		goto s
	}
	r = k
	s = 20
	l = 18082992
	E = k
	F = k
t:
	ar = m.G1
	if ar == 2 {
		goto u
	}
	G = k
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	u = E
	v = F
x:
	aD = m.G1
	I = 0
	if base.B2i32(aD == I)|base.B2i32(G == I) != 0 {
		goto y
	}
	J = l
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = m.G1
	if aQ == 1 {
		z = d
		A = p
		B = q
		C = 0
		goto a
	}
	c = K
	goto i
s:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = am
	s = an
	l = ao
	E = aq
	F = ap
	goto t
B:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 20
	K = 0
	goto b
u:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = ax
	goto v
w:
	az = m.G0
	t = az - 16
	m.G0 = t
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	aA = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+328)))
	u = aC
	v = t
	goto x
y:
	m.StepsLeft = b - 1
	aE = Fn4474(m, u, r, s, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto B
	}
	J = aE
	goto z
A:
	m.G0 = v + 16
	K = J
	goto b
j:
	L = c + 20
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aS&1 == 0 {
		goto C
	}
	w = L
D:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = d
	g = w
	goto k
C:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	w = aT
	goto D
l:
	m.StepsLeft = b - 1
	aV = Fn4475(m, i, 8)
	a = m.M
	b = m.StepsLeft
	N = 1
	aW = m.G1
	if aW == N {
		z = d
		A = g
		B = c
		C = N
		goto a
	}
	x = aV
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = i
	*(*int32)(unsafe.Add(a, uint32(g+16))) = x
	goto o
p:
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	y = c
F:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	O = 0
H:
	if base.B2i32(a6 == 0)|base.B2i32(O == 0) != 0 {
		goto I
	}
J:
	bf = m.G1
	if bf == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bq = m.G1
	if bq == 1 {
		z = x
		A = g
		B = c
		C = 2
		goto a
	}
	goto q
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	y = a5
	goto F
K:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + P
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + P
	goto c
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	O = bd
	goto H
I:
	m.StepsLeft = b - 1
	Fn6630(m, y)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto K
	}
	goto J
r:
	m.StepsLeft = b
	return c
}
func Fn7657(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, w, x, y, z, A, g, B, C, D, h, b, n, E, F, G int32
	var H, I, J, K, i, L, N, j, o, d, O, P, Q, p, R, S int32
	var k, T, e, U, q, V, r, W, s, X, t, u, v, Y, Z, aa int32
	var ab, ac, ad, l, ae, af, ag int32
	f = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	h = l0
	b = l1
	n = f
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	i = f
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	o = f
	d = n
h:
	O = m.G1
	if O == 0 {
		goto i
	}
j:
	Q = m.G1
	p = 0
	if base.B2i32(Q == p)|base.B2i32(i == p) != 0 {
		goto k
	}
	k = b
l:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	e = k
o:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	s = e
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = B
	b = C
	n = D
	goto d
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
	m.StepsLeft = c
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
	N = m.G0
	j = N - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	o = base.B2i32(b == 0)
	d = j
	goto h
i:
	if o != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P&31 == 5 {
		e = b
		goto o
	}
b:
	goto j
k:
	m.StepsLeft = c - 1
	R = Fn6094(m, b, 5, 16860765, 3377)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		u = b
		v = 0
		goto a
	}
	k = R
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	goto n
p:
	q = 0
	m.StepsLeft = c - 1
	V = Fn7658(m, h, e, q, q)
	a = m.M
	c = m.StepsLeft
	r = 1
	W = m.G1
	if W == r {
		u = e
		v = r
		goto a
	}
	s = V
	goto q
r:
	m.G0 = d + 16
	if s != -1 {
		goto s
	}
	t = 0
t:
	m.StepsLeft = c
	return t
s:
	t = 6
	goto t
}
func Fn7767(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, x, y, z, A, B, r, C, D, E, c, g, h, F, G, H int32
	var I, J, K, L, e, N, v, O, P, i, Q, R, j, S, T, w int32
	var U, s, V, d, f, W, X, k, Y, Z, aa, l, ab, ac, ad, n int32
	var o, p, q, ae, af, ag, ah, ai, aj, t, ak, al, am int32
	u = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	g = l1
	h = u
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	e = u
e:
	N = m.G1
	v = 0
	if base.B2i32(N == v)|base.B2i32(e == v) != 0 {
		goto f
	}
	i = g
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	j = i
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
	s = c
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	d = s
	f = j
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	k = h
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	l = f
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 3) != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = C
	g = E
	h = D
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
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	e = L
	goto e
f:
	m.StepsLeft = b - 1
	O = Fn7849(m, c, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		n = c
		o = g
		p = h
		q = 0
		goto a
	}
	i = O
	goto g
h:
	if i != 0 {
		d = c
		f = i
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	j = R
	goto i
j:
	m.StepsLeft = b - 1
	T = Fn7557(m, j, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	U = m.G1
	if U == w {
		n = c
		o = j
		p = h
		q = w
		goto a
	}
	s = T
	goto k
l:
	m.StepsLeft = b
	return s
n:
	X = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = X - f
	goto o
p:
	m.StepsLeft = b - 1
	Z = Fn7622(m, d, f, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		n = d
		o = f
		p = k
		q = 2
		goto a
	}
	l = Z
	goto q
r:
	m.StepsLeft = b - 1
	Fn7608(m, l, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		n = d
		o = l
		p = k
		q = 3
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return l
}
func Fn7768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, q, z, A, c, f, B, C, D, E, F, G int32
	var H, e, I, r, J, K, g, L, N, h, O, P, s, Q, o, R int32
	var d, p, S, T, i, U, V, W, j, X, Y, Z, k, l, n, aa int32
	var ab, ac, ad, ae, af, t, ag, ah, ai int32
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	f = l1
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	e = 0
e:
	I = m.G1
	r = 0
	if base.B2i32(I == r)|base.B2i32(e == r) != 0 {
		goto f
	}
	g = f
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	h = g
i:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
	o = c
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	d = o
	p = h
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	i = p
o:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	j = i
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
s:
	Z = m.G1
	if Z == 0 {
		goto t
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
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = z
	f = A
	goto c
a:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = n
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 8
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
	m.StepsLeft = b - 1
	J = Fn7850(m, c, f)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		k = c
		l = f
		n = 0
		goto a
	}
	g = J
	goto g
h:
	if g != 0 {
		d = c
		p = g
		goto m
	}
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	h = N
	goto i
j:
	m.StepsLeft = b - 1
	P = Fn7557(m, h, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	Q = m.G1
	if Q == s {
		k = c
		l = h
		n = s
		goto a
	}
	o = P
	goto k
l:
	m.StepsLeft = b
	return o
n:
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = T - p
	goto o
p:
	m.StepsLeft = b - 1
	V = Fn7622(m, d, 0, i)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		k = d
		l = i
		n = 2
		goto a
	}
	j = V
	goto q
r:
	m.StepsLeft = b - 1
	Fn7608(m, j, d)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		k = d
		l = j
		n = 3
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return j
}
func Fn7960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, L, N, O, f, P, Q, R, S, T, p, q, i, B int32
	var C, U, V, W, X, Y, Z, aa, j, ab, ac, d, r, s, ad, D int32
	var ae, af, ag, ah, ai, k, aj, ak, al, am, c, l, g, t, an, ao int32
	var ap, aq, ar, as, at, E, au, av, u, aw, F, v, ax, G, ay, az int32
	var w, aA, aB, aC, aD, aE, aF, aG, aH, n, aI, aJ, aK, H, aL, e int32
	var aM, x, aN, aO, aP, aQ, aR, I, aS, y, z, aT, aU, aV, aW, aX int32
	var aY, h, aZ, a0, a1 int32
	var A int64
	_ = aN
	o = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	p = l0
	q = l1
	i = l2
	B = o
	C = o
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	j = o
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	r = B
	s = C
i:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(j == D) != 0 {
		goto j
	}
	e = i
k:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 2) != 0 {
		goto n
	}
	I = e
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = P
	q = T
	i = Q
	B = R
	C = S
	goto e
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = z
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	j = aa
	goto g
h:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	r = d
	s = d + 8
	goto i
j:
	ae = m.G1
	if ae == 2 {
		goto q
	}
	c = s
	l = p
	g = q
	t = i
r:
	an = m.G1
	if an == 2 {
		goto s
	}
	E = 0
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	u = t
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	v = l
x:
	ax = m.G1
	G = 0
	if base.B2i32(ax == G)|base.B2i32(E == G) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	w = v
b:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = m.G1
	if aL == 1 {
		y = i
		z = 0
		goto a
	}
	e = H
	goto k
q:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = aj
	l = ak
	g = al
	t = am
	goto r
C:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 16
	H = 0
	goto c
s:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	E = at
	goto t
u:
	m.StepsLeft = b - 1
	av = Fn3564(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	u = av
	goto v
w:
	if l != 0 {
		w = l
		goto b
	}
	F = 17013876
	if g == 0 {
		w = F
		goto b
	}
	v = F
	goto x
y:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = u<<22 | -1073733627
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aB
	H = c
	goto c
l:
	x = 1
	m.StepsLeft = b - 1
	aN = Fn7931(m, e, x)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == x {
		y = e
		z = x
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	aQ = Fn7958(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		y = e
		z = 2
		goto a
	}
	I = aQ
	goto o
p:
	m.G0 = r + 32
	m.StepsLeft = b
	return I
}
func Fn7968(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, z, A, B, C, D, f, E, F, G, b, d, l, H, I, J int32
	var K, L, N, O, n, P, g, Q, h, o, p, q, r, s, t, u int32
	var e, i, R, v, w, S, T, x, U, V, W, X, Y, Z, aa, ab int32
	var j, ac, ad, ae int32
	var y int64
	k = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	b = l0
	d = l1
	l = k
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	n = k
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	g = l
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	e = d
	i = g
i:
	R = m.G1
	v = 0
	if base.B2i32(R == v)|base.B2i32(n == v) != 0 {
		goto j
	}
	x = e
k:
	U = m.G1
	if U == 0 {
		goto l
	}
a:
	V = m.G1
	if V == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = E
	d = F
	l = G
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
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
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
	n = O
	goto e
f:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	g = base.B2i32(d <= 0)
	goto g
h:
	if g != 0 {
		goto a
	}
	h = 2
	o = 3
	p = int32(uint32(d) >> (uint(o) % 32))
	q = p | int32(uint32(int32(uint32(d)>>(uint(h)%32))|d|p)>>(uint(h)%32))
	r = 4
	s = q | int32(uint32(q)>>(uint(r)%32))
	t = s | int32(uint32(s)>>8)
	u = (t|int32(uint32(t)>>16))<<(uint(h)%32) + r
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	e = u << (uint(o) % 32)
	i = b + 12
	goto i
j:
	w = 1
	m.StepsLeft = c - 1
	S = Fn4475(m, w, e)
	a = m.M
	c = m.StepsLeft
	T = m.G1
	if T == w {
		goto n
	}
	x = S
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	goto a
m:
	m.StepsLeft = c
	return b
}
func Fn8005(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, H, I, J, K, L, d, N, O, P, Q, R, S, T, f, p int32
	var q, r, s, t, u, U, V, W, X, Y, Z, aa, v, ab, w, x int32
	var y, z, A, k, B, g, h, l, C, ac, ad, D, i, n, ae, E int32
	var af, F, ag, ah, ai, G, j, aj, o, ak, al, am, an, ao, ap, aq int32
	var e, ar, as, at int32
	c = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	f = l0
	p = c
	q = c
	r = c
	s = c
	t = c
	u = c
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	v = c
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	y = q
	z = r
	A = s
	k = u
g:
	B = p
	g = y
	h = z
	l = A
	C = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	if ac == 0 {
		goto i
	}
	i = B
	n = C
j:
	ae = m.G1
	E = 0
	if i&base.B2i32(ae == E) == E {
		goto k
	}
	j = g
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 28
	L = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f = N
	p = T
	q = O
	r = P
	s = Q
	t = R
	u = S
	goto c
n:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 28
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
	v = aa
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w <= 0 {
		goto a
	}
	x = 0
	y = w
	z = x
	A = x
	k = f + 4
	goto g
i:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(h+ad)))
	i = base.B2i32(D == 0)
	n = D
	goto j
k:
	af = m.G1
	F = 0
	if base.B2i32(af == F)|base.B2i32(v == F) != 0 {
		goto o
	}
p:
	ah = m.G1
	if ah != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	G = ai
r:
	j = G
	goto l
o:
	m.StepsLeft = b - 1
	Fn4511(m, n)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto n
	}
	goto p
q:
	G = g
	goto r
m:
	o = l + 1
	ak = base.B2i32(o < j)
	if o < j {
		B = i
		g = j
		h = h + 4
		l = o
		C = ak
		goto h
	}
	goto a
	goto a
}
func Fn8156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, h, ay, az, aA, aB, x, y, N, z, aC int32
	var aD, aE, aF, aG, aH, aI, A, aJ, aK, i, j, k, aL, O, aM, aN int32
	var d, aO, l, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, c, e, g int32
	var P, aY, aZ, a0, a1, a2, a3, a4, B, a5, f, a6, a7, Q, R, S int32
	var o, p, a8, C, T, a9, U, ba, bb, bc, V, bd, W, q, r, be int32
	var bf, D, bg, X, bh, bi, Y, Z, aa, ab, bj, bk, bl, bm, bn, bo int32
	var s, bp, bq, br, ac, ad, bs, ae, bt, E, bu, F, t, G, u, af int32
	var ag, ah, ai, aj, H, ak, al, I, am, an, J, ao, ap, bv, K, aq int32
	var L, ar, as, bw, bx, by, bz, bA, bB, v, bC, bD, bE int32
	w = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	x = l0
	y = l1
	N = w
	z = w
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	A = w
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	j = y
	k = N
l:
	aL = m.G1
	O = 0
	if base.B2i32(aL == O)|base.B2i32(A == O) != 0 {
		goto m
	}
	d = j
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(A == 1) != 0 {
		goto o
	}
	ae = z
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = ay
	y = aB
	N = az
	z = aA
	goto h
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = as
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = z
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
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
	A = aI
	goto j
k:
	aK = m.G0
	i = aK - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	j = i + 12
	k = i
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn7957(m, j)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		ar = j
		as = 0
		goto b
	}
	d = aM
	goto n
o:
	l = 0
	aP = m.G1
	if aP == 2 {
		goto r
	}
	c = x
	e = 18089328
	g = l
	P = l
s:
	aY = m.G1
	if aY == 2 {
		goto t
	}
	B = l
u:
	a5 = m.G1
	if a5 != 0 {
		goto v
	}
	f = base.B2i32(c == 0)
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	S = l
	o = g
	p = f
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
A:
	a9 = m.G1
	U = 0
	if base.B2i32(a9 == U)|base.B2i32(B == U) != 0 {
		goto B
	}
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	q = o
	r = p
a:
	be = m.G1
	if be == 0 {
		goto G
	}
	D = e
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(B == 1) != 0 {
		goto I
	}
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bs = m.G1
	if bs == ad {
		ar = d
		as = ad
		goto b
	}
	ae = ac
	goto p
r:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = aU
	e = aV
	g = aX
	P = aW
	goto s
d:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	ac = 0
	goto c
t:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	B = a4
	goto u
v:
	f = P
	goto w
x:
	if f != 0 {
		q = g
		r = f
		goto a
	}
	if c&3 != 0 {
		q = g
		r = f
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		q = g
		r = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	S = R
	o = Q
	p = R
	goto y
z:
	C = S
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == C {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if T != 0 {
		C = T
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, p, e)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		Y = e
		Z = o
		aa = p
		ab = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	V = c + 20
	if o&1 != 0 {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bd
N:
	ac = W
	goto c
M:
	W = V
	goto N
G:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	D = bf
	goto H
I:
	m.StepsLeft = b - 1
	Fn4020(m, c, D)
	a = m.M
	b = m.StepsLeft
	X = 1
	bh = m.G1
	if bh == X {
		Y = D
		Z = q
		aa = r
		ab = X
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = 0
	if d == E {
		L = E
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	F = *(*int32)(unsafe.Add(a, uint32(bu+48)))
	if F == 0 {
		L = E
		goto e
	}
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G <= t {
		K = t
		goto f
	}
	if 174 < uint32(d) {
		goto O
	}
	u = d
P:
	af = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ag = 2
	ah = af + G<<(uint(ag)%32)
	ai = 1
	aj = G - ai
	H = u & aj
	ak = *(*int32)(unsafe.Add(a, uint32(ah+H<<(uint(ag)%32))))
	if u != int32(uint32(ak)>>(uint(ai)%32)) {
		goto Q
	}
	ap = H
R:
	bv = *(*int32)(unsafe.Add(a, uint32(af+ap<<2)))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bv
	K = 1
f:
	if K != 0 {
		goto S
	}
	aq = t
T:
	L = aq
e:
	m.G0 = k + 16
	m.StepsLeft = b
	return L
O:
	u = int32(uint32(d) >> 4)
	goto P
Q:
	al = H
	I = 1
	am = ak
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am&1 == 0 {
		K = t
		goto f
	}
	an = 1
	J = (al + I) & aj
	ao = *(*int32)(unsafe.Add(a, uint32(ah+J<<2)))
	if u != int32(uint32(ao)>>(uint(an)%32)) {
		al = J
		I = I + an
		am = ao
		goto U
	}
	ap = J
	goto R
S:
	aq = 6
	goto T
}
func Fn8195(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, x, y, z, A, e, B, C, D, j, k, l, E, F, G int32
	var H, I, J, K, n, L, N, f, o, p, O, g, h, c, P, q int32
	var Q, R, S, r, T, U, s, t, V, u, W, v, X, Y, Z, aa int32
	var ab, ac, ad, i, ae, af, ag int32
	_ = Q
	d = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	j = l0
	k = d
	l = d
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	n = d
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	g = j
	h = k
	c = l
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(n == q) != 0 {
		goto g
	}
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = B
	k = D
	l = C
	goto b
j:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 12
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
	n = K
	goto d
e:
	N = m.G0
	f = N - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o+28)))
	O = *(*int32)(unsafe.Add(a, uint32(p+184)))
	g = O
	h = f
	c = p
	goto f
g:
	m.StepsLeft = b - 1
	Q = Fn3080(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	goto h
i:
	r = c + 160
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = T & 127
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(U)
	s = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&8192 != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(s+12)))
	u = V
l:
	if u != 0 {
		goto m
	}
n:
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
k:
	u = int32(uint32(t)>>15) & 127
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(c+24)))
	v = W + 16
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X | 2
	goto n
}
func Fn8249(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aj, ak, al, am, an, z, ao, ap, aq, d, A, B, ar, as, at int32
	var au, av, aw, ax, s, ay, S, f, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, c, h, i, T, U, aJ, aK, aL, aM, aN, aO, aP, t int32
	var aQ, aR, V, e, j, aS, aT, W, X, C, k, l, aU, u, D, E int32
	var aV, Y, aW, aX, Z, aY, aa, aZ, v, a0, n, o, p, a1, ab, a2 int32
	var a3, ac, ad, ae, a4, a5, a6, F, a7, a8, a9, G, H, I, J, ba int32
	var bb, bc, bd, be, bf, q, bg, bh, bi, af, bj, K, bk, bl, bm, r int32
	var w, bn, ag, bo, bp, ah, bq, L, br, x, bs, bt, bu, ai, bv, N int32
	var O, P, Q, bw, bx, by, bz, bA, bB, R, bC, bD, bE int32
	y = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	d = l0
	A = y
	B = y
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	s = y
h:
	ay = m.G1
	S = 0
	if base.B2i32(ay == S)|base.B2i32(s == S) != 0 {
		goto i
	}
	K = A
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	r = K
	w = B
l:
	bn = m.G1
	ag = 0
	if w&base.B2i32(bn == ag) == ag {
		goto m
	}
	x = d
n:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 2) != 0 {
		goto o
	}
	ai = x
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = ao
	A = aq
	B = ap
	goto f
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = Q
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	m.StepsLeft = b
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
	f = 0
	az = m.G1
	if az == 2 {
		goto r
	}
	c = d
	h = f
	i = f
	T = f
	U = f
s:
	aJ = m.G1
	if aJ == 2 {
		goto t
	}
	t = f
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	e = T
	j = U
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	C = h
	k = i
	l = e
y:
	aU = m.G1
	if aU == 0 {
		goto z
	}
	E = C
A:
	aV = m.G1
	Y = 0
	if base.B2i32(aV == Y)|base.B2i32(t == Y) != 0 {
		goto B
	}
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	Z = E
E:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	n = Z
	o = k
	p = l
b:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	ac = n
	ad = o
	ae = p
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	F = ac
L:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
N:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bj = m.G1
	if bj == 1 {
		N = d
		O = A
		P = B
		Q = 0
		goto a
	}
	K = af
	goto j
r:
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
	T = aG
	U = aH
	goto s
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = J
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	af = 0
	goto d
t:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	t = aP
	goto u
v:
	aR = m.G0
	V = aR - 16
	m.G0 = V
	e = base.B2i32(c == 0)
	j = V
	goto w
x:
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
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	C = X
	k = W
	l = X
	goto y
z:
	u = C
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18085776 {
		Z = u
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto P
	}
	E = D
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18085776)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		G = E
		H = k
		I = l
		J = 0
		goto c
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aa = c + 20
	if k&1 == 0 {
		goto Q
	}
	v = aa
R:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a0&14336 == 6144 {
		ac = v
		ad = k
		ae = l
		goto J
	}
	m.G0 = j + 16
	af = v
	goto d
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = aZ
	goto R
G:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a2 = m.G1
	if a2 == ab {
		G = n
		H = o
		I = p
		J = ab
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a6 = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	F = a5
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16996176, j)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		G = F
		H = ad
		I = ae
		J = 2
		goto c
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(K+28))))
	bm = *(*int32)(unsafe.Add(a, _consts[85]))
	r = bm
	w = base.B2i32(bl&14336 != 2048)
	goto l
m:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	L = d
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	x = L
	goto n
S:
	m.StepsLeft = b - 1
	bp = Fn8295(m, 16936938, 21, d, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		N = d
		O = r
		P = w
		Q = ah
		goto a
	}
	L = bp
	goto T
U:
	m.StepsLeft = b
	return L
o:
	m.StepsLeft = b - 1
	bt = Fn8295(m, 16777481, 20, x, r)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		N = x
		O = r
		P = w
		Q = 2
		goto a
	}
	ai = bt
	goto p
q:
	m.StepsLeft = b
	return ai
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aa, ab, ac, ad, ae, g, af, ag, ah, ai, d, r, s, t, aj int32
	var ak, al, am, an, ao, ap, e, aq, F, G, ar, as, at, au, av, u int32
	var aw, ax, ay, h, v, H, az, aA, aB, aC, aD, aE, aF, I, aG, aH int32
	var w, aI, J, K, aJ, aK, L, aL, aM, aN, aO, aP, aQ, aR, x, aS int32
	var aT, aU, N, aV, c, aW, O, aX, aY, P, aZ, a0, Q, a1, a2, i int32
	var a3, R, a4, a5, a6, a7, a8, y, a9, ba, bb, z, A, S, bc, bd int32
	var be, bf, bg, bh, bi, B, bj, bk, f, bl, j, k, bm, T, bn, bo int32
	var U, bp, l, bq, C, br, bs, V, bt, W, X, bu, bv, bw, bx, by int32
	var bz, D, bA, bB, bC, Y, bD, Z, bE, n, o, p, bF, bG, bH, bI int32
	var bJ, bK, q, bL, bM, bN int32
	E = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	t = E
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	e = E
h:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(e == F) != 0 {
		goto i
	}
	c = t
j:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
l:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto m
	}
	Q = d
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	i = Q
p:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 3) != 0 {
		goto q
	}
	Z = i
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	r = ai
	s = ag
	t = ah
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = p
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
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
	e = ap
	goto h
i:
	G = 0
	ar = m.G1
	if ar == 2 {
		goto t
	}
	h = 16976865
	v = 26
	H = G
u:
	az = m.G1
	if az == 2 {
		goto v
	}
	I = G
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	w = H
y:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(I == J) != 0 {
		goto z
	}
	L = h
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		n = d
		o = t
		p = 0
		goto a
	}
	c = N
	goto j
t:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 12
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h = aw
	v = ax
	H = ay
	goto u
C:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	N = 0
	goto b
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = aF
	goto w
x:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	w = aH
	goto y
z:
	K = 0
	m.StepsLeft = b - 1
	aJ = Fn7552(m, w, h, v, K)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto C
	}
	L = aJ
	goto A
B:
	N = L
	goto b
k:
	m.StepsLeft = b - 1
	Fn8356(m, d, r, s, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aX = m.G1
	if aX == O {
		n = d
		o = c
		p = O
		goto a
	}
	goto l
m:
	P = 1
	m.StepsLeft = b - 1
	aZ = Fn7565(m, c, 16976825, P)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == P {
		n = d
		o = c
		p = 2
		goto a
	}
	Q = aZ
	goto n
o:
	a2 = *(*int32)(unsafe.Add(a, _consts[86]))
	i = a2
	goto p
q:
	R = 0
	a4 = m.G1
	if a4 == 2 {
		goto D
	}
	z = i
	A = c
	S = R
E:
	bc = m.G1
	if bc == 2 {
		goto F
	}
	B = R
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	j = A
	k = S
I:
	bm = m.G1
	T = 0
	if base.B2i32(bm == T)|base.B2i32(B == T) != 0 {
		goto J
	}
	U = j
K:
	bp = m.G1
	if bp != 0 {
		goto L
	}
	l = k + 8
M:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(B == 1) != 0 {
		goto N
	}
	V = l
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		n = i
		o = c
		p = 3
		goto a
	}
	Z = Y
	goto r
D:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = a9
	A = bb
	S = ba
	goto E
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = X
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	Y = 0
	goto c
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	B = bi
	goto G
H:
	bk = m.G0
	f = bk - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bl
	j = f + 8
	k = f
	goto I
J:
	m.StepsLeft = b - 1
	bn = Fn7606(m, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		W = j
		X = 0
		goto d
	}
	U = bn
	goto K
L:
	l = U
	goto M
N:
	C = 1
	m.StepsLeft = b - 1
	br = Fn6087(m, C, l, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == C {
		W = l
		X = C
		goto d
	}
	V = br
	goto O
P:
	m.G0 = k + 16
	Y = V
	goto c
s:
	m.StepsLeft = b
	return Z
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, B, C, D, E, c, F, G, H, I, J, K, f, k, g int32
	var l, r, s, L, N, O, P, Q, R, S, n, T, U, d, h, i int32
	var o, V, t, u, W, X, p, Y, Z, q, aa, ab, v, ac, w, ad int32
	var x, y, z, ae, af, ag, ah, ai, aj, e, ak, al, am int32
	j = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l0
	k = l1
	g = l2
	l = l3
	r = j
	s = j
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	n = j
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	h = k
	i = r
	o = s
g:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(n == t) != 0 {
		goto h
	}
	p = h
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	q = g
k:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
	w = f
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 24
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = F
	k = K
	g = G
	l = H
	r = I
	s = J
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 24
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
	n = S
	goto e
f:
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	h = d + 12
	i = d
	o = d + 8
	goto g
h:
	u = 1
	m.StepsLeft = b - 1
	W = Fn8362(m, u, h, o, g, l)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == u {
		x = h
		y = g
		z = 0
		goto a
	}
	p = W
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = Z
	goto k
l:
	m.StepsLeft = b - 1
	ab = Fn8363(m, q, f, p)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		x = p
		y = q
		z = v
		goto a
	}
	w = ab
	goto m
n:
	m.G0 = i + 16
	m.StepsLeft = b
	return w
}
func Fn8367(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, h, U, V, W, X, e, t, u, v, Y int32
	var Z, aa, ab, ac, ad, ae, o, af, ag, w, ah, ai, aj, i, d, j int32
	var p, ak, x, al, am, f, an, q, ao, k, ap, r, aq, ar, as, at int32
	var au, y, av, aw, l, z, ax, ay, az, aA, aB, aC, aD, A, aE, B int32
	var c, C, aF, aG, aH, D, aI, aJ, s, aK, E, aL, aM, aN, aO, aP int32
	var aQ, aR, F, aS, aT, aU, G, H, aV, I, aW, aX, J, K, aY, L int32
	var N, O, aZ, a0, a1, a2, a3, a4, n, a5, a6, a7 int32
	g = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	e = l0
	t = g
	u = g
	v = g
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	o = g
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	i = e
	d = t
	j = u
	p = v
i:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(o == x) != 0 {
		goto j
	}
	f = i
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	q = j
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	k = f
o:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	I = k
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	J = I
s:
	K = J
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = U
	t = X
	u = V
	v = W
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	o = ae
	goto g
h:
	ag = m.G0
	w = ag - 16
	m.G0 = w
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	i = aj
	d = w
	j = ah
	p = ai
	goto i
j:
	m.StepsLeft = b - 1
	al = m.T0[i].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		L = i
		N = j
		O = 0
		goto a
	}
	f = al
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	q = base.B2i32(f&-9 == 2)
	goto m
n:
	if q != 0 {
		K = f
		goto t
	}
	k = d + 12
	goto o
p:
	r = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	l = k
	z = r
w:
	ax = m.G1
	if ax == 2 {
		goto x
	}
	A = r
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	c = z
	C = r
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
C:
	aH = m.G1
	D = 0
	if base.B2i32(aH == D)|base.B2i32(A == D) != 0 {
		goto D
	}
	s = c
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
G:
	E = s
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = 1
	aV = m.G1
	if aV == H {
		L = k
		N = q
		O = H
		goto a
	}
	I = G
	goto q
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = av
	z = aw
	goto w
J:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	G = 0
	goto b
x:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	A = aD
	goto y
z:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	c = B
	C = base.B2i32(B == 0)
	goto A
B:
	if C != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 == 5 {
		E = c
		goto H
	}
c:
	goto C
D:
	m.StepsLeft = b - 1
	aI = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto J
	}
	s = aI
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	goto G
I:
	G = E
	goto b
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = aX
	goto s
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
}
func Fn8409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, v, e, f, w, x, y, g, l, H, z, h, i, c, A, I int32
	var n, o, p, B, C, D, q, E, r, s, J, t, u, j, k, F int32
	var G int32
	d = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if v == d {
		h = l0
		i = d
		c = l0
		goto a
	}
	e = l0 + 1
	f = v
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&255 != 32 {
		goto d
	}
e:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	x = e + 1
	if w != 0 {
		e = x
		f = w
		goto c
	}
	h = l0
	i = d
	c = x - 1
a:
	A = 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*int8)(unsafe.Add(b, uint32(I)+uint32(_consts[87]))))
	if n == -1 {
		goto f
	}
	if 10 <= n {
		u = A
		j = c
		k = d
		goto b
	}
	o = 0
	p = n
	B = c
	C = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	q = p + o*10
	if uint32(q) < uint32(p) {
		goto h
	}
	E = C
i:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(o)*10)>>32)) != 0 {
		goto j
	}
	r = E
k:
	s = B + 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	t = int32(*(*int8)(unsafe.Add(b, uint32(J)+uint32(_consts[87]))))
	if t == -1 {
		goto l
	}
	if t < 10 {
		o = q
		p = t
		B = s
		C = r
		goto g
	}
l:
	u = base.B2i32(r == 0)
	j = s
	k = q
b:
	if l1 != 0 {
		goto m
	}
n:
	if u == 0 {
		goto o
	}
	if i != 0 {
		goto p
	}
	G = k
q:
	m.StepsLeft = a
	return G
r:
	switch f&255 - 43 {
	case 0:
		y = e
		goto s
	default:
	case 2:
		goto t
	}
	y = e - 1
s:
	g = y
	l = 0
u:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H != 48 {
		h = l0
		i = l
		c = g
		goto a
	}
	z = g + 1
	h = z
	i = l
	c = z
	goto a
d:
	if uint32(base.I32_extend8_s(f)-14) < 4294967291 {
		goto r
	}
	goto e
t:
	g = e
	l = 1
	goto u
f:
	u = A
	j = c
	k = d
	goto b
h:
	E = D
	goto i
j:
	r = D
	goto k
m:
	if j == c {
		goto v
	}
	F = j
w:
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto n
v:
	F = h
	goto w
o:
	*(*int32)(unsafe.Add(b, _consts[33])) = 68
	m.StepsLeft = a
	return -1
p:
	G = 0 - k
	goto q
}
func Fn8557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, e, A, B, C, D, f, c, g, n, E int32
	var F, G, H, I, J, K, i, L, N, o, d, O, p, P, Q, R int32
	var S, j, T, U, q, k, V, W, r, X, Y, s, t, u, Z, aa int32
	var ab, ac, ad, ae, h, af, ag, ah int32
	_ = W
	l = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	f = l0
	c = l1
	g = l2
	n = l
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	i = l
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	d = n
h:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(i == p) != 0 {
		goto i
	}
j:
	Q = m.G1
	if Q == 0 {
		goto k
	}
	j = g
l:
	T = m.G1
	if T == 0 {
		goto m
	}
	k = c
n:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
a:
	Y = m.G1
	if Y == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
c:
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
	f = A
	c = B
	g = C
	n = D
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
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 16
	m.StepsLeft = b
	return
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
	N = m.G0
	o = N - 16
	m.G0 = o
	d = o
	goto h
i:
	m.StepsLeft = b - 1
	Fn8523(m, f, c, g)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		s = c
		t = g
		u = 0
		goto b
	}
	goto j
k:
	R = *(*int32)(unsafe.Add(a, _consts[82]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+200))))
	j = base.B2i32(S&1 == 0)
	goto l
m:
	if j != 0 {
		goto a
	}
	if c&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	U = Fn7945(m, c)
	a = m.M
	b = m.StepsLeft
	q = U
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	k = d + 12
	goto n
r:
	q = c<<8 | 14
	goto s
o:
	m.StepsLeft = b - 1
	W = Fn8686(m, f, 2929, k)
	a = m.M
	b = m.StepsLeft
	r = 1
	X = m.G1
	if X == r {
		s = k
		t = j
		u = r
		goto b
	}
	goto a
p:
	m.G0 = d + 16
	goto q
}
func Fn8596(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, ab, ac, ad, ae, H, af, ag, e, h, ah, ai, aj, ak, al int32
	var am, an, n, ao, w, ap, x, aq, I, y, J, ar, o, as, z, at int32
	var au, K, av, L, N, aw, p, ax, O, A, ay, az, aA, aB, aC, q int32
	var aD, aE, aF, aG, f, r, P, s, aH, aI, aJ, aK, aL, aM, aN, g int32
	var aO, aP, aQ, aR, aS, l, aT, aU, Q, aV, aW, c, aX, aY, aZ, t int32
	var a0, a1, R, a2, d, a3, a4, a5, a6, a7, a8, a9, ba, B, S, bb int32
	var bc, bd, be, i, j, k, bf, bg, bh, bi, bj, bk, u, bl, bm, bn int32
	var bo, bp, C, bq, T, br, bs, U, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, D, bG, bH, bI, bJ, bK, bL, bM, V, bN, W int32
	var bO, E, bP, X, bQ, bR, bS, bT, bU, bV, bW, Y, bX, bY, bZ, b0 int32
	var b1, b2, b3, F, G, b4, b5, b6, b7, b8, b9, Z, ca, cb, cc int32
	_, _ = a6, a9
	v = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	e = l0
	h = v
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	n = v
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	N = v
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	p = h
k:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(n == O) != 0 {
		goto l
	}
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	C = p
o:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	U = C
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = af
	h = ag
	goto e
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = G
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = F
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	m.StepsLeft = b
	return
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	n = an
	goto g
h:
	w = 0
	ap = m.G0
	x = ap - 16
	m.G0 = x
	aq = *(*int32)(unsafe.Add(a, _consts[82]))
	if aq != 0 {
		goto y
	}
	L = w
z:
	m.G0 = x + 16
	N = L
	goto i
y:
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	if I == 0 {
		goto A
	}
	o = I
B:
	if o != 0 {
		goto C
	}
D:
	z = o
c:
	m.StepsLeft = b - 1
	at = Fn4448(m, z)
	a = m.M
	b = m.StepsLeft
	K = at
E:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(K+16))))
	L = int32(uint32(av)>>6) & 1
	goto z
F:
	au = *(*int32)(unsafe.Add(a, uint32(o+328)))
	K = au
	goto E
A:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	if y == 0 {
		z = w
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if J == 0 {
		z = w
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(J+12)))
	o = ar
	goto B
C:
	as = *(*int32)(unsafe.Add(a, _consts[40]))
	if as == 0 {
		goto F
	}
	goto D
j:
	if N != 0 {
		C = h
		goto o
	}
	if 2 <= uint32(h) {
		U = h
		goto s
	}
	p = h ^ 1
	goto k
l:
	A = 0
	ay = m.G1
	if ay == 2 {
		goto G
	}
	f = e
	r = p
	P = A
	s = A
H:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	g = A
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	l = P
L:
	aT = m.G1
	if aT|r == 0 {
		goto M
	}
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(g == Q) != 0 {
		goto N
	}
	c = s
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
	t = r
Q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto R
	}
	d = t
S:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 2) != 0 {
		goto T
	}
U:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
W:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	B = d
	S = c
Z:
	bb = m.G1
	if bb == 0 {
		goto aa
	}
ab:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	be = m.G1
	if be == 0 {
		goto ae
	}
af:
	bo = m.G1
	if bo == 1 {
		F = p
		G = 0
		goto b
	}
	goto m
G:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aD
	r = aG
	P = aE
	s = aF
	goto H
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = k
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	goto af
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto J
K:
	aP = 2
	*(*uint8)(unsafe.Add(a, uint32(f+84))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+212)))
	l = aS
	goto L
M:
	B = l
	S = s
	goto Z
N:
	m.StepsLeft = b - 1
	aV = Fn9051(m, f)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = r
		j = s
		k = 0
		goto a
	}
	c = aV
	goto O
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	aZ = Fn6056(m, aY)
	a = m.M
	b = m.StepsLeft
	t = aZ
	goto Q
R:
	m.StepsLeft = b - 1
	a1 = Fn6068(m, t)
	a = m.M
	b = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		i = t
		j = c
		k = R
		goto a
	}
	d = a1
	goto S
T:
	m.StepsLeft = b - 1
	Fn6058(m, d, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = d
		j = c
		k = 2
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	a6 = Fn8500(m, d, 3537, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		i = d
		j = c
		k = 3
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	a9 = Fn8500(m, d, 3553, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = d
		j = c
		k = 4
		goto a
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(f+76))) = B
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4142(m, f, 6)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = B
		j = S
		k = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn4013(m, 16939024, 0)
	a = m.M
	b = m.StepsLeft
	T = 1
	br = m.G1
	if br == T {
		F = C
		G = T
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(e+84))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+216)))
	*(*int32)(unsafe.Add(a, uint32(e+76))) = bx
	goto u
v:
	bz = m.G1
	if bz == 2 {
		goto ag
	}
	D = e
ah:
	bG = m.G1
	if bG == 2 {
		goto ai
	}
	V = 0
aj:
	bN = m.G1
	if bN == 0 {
		goto ak
	}
	E = D
al:
	bP = m.G1
	X = 0
	if base.B2i32(bP == X)|base.B2i32(V == X) != 0 {
		goto am
	}
an:
	bR = m.G1
	if bR == 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if b2 == 1 {
		F = U
		G = 2
		goto b
	}
	goto w
ag:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	D = bF
	goto ah
aq:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + Y
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = E
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + Y
	goto ap
ai:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	V = bM
	goto aj
ak:
	W = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(W+16))) = 6
	bO = *(*int32)(unsafe.Add(a, uint32(W+8)))
	E = bO
	goto al
am:
	m.StepsLeft = b - 1
	Fn9661(m, E)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, e, x, y, z, A, c, f, d, l, B int32
	var C, D, E, F, G, H, j, I, n, J, k, g, K, o, L, N int32
	var p, O, P, Q, q, R, S, T, r, U, V, W, X, Y, Z, h int32
	var aa, ab, ac int32
	i = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	c = l0
	f = l1
	d = l2
	l = i
d:
	B = m.G1
	if B == 2 {
		goto e
	}
	j = i
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	k = i
	g = l
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	o = k
j:
	L = m.G1
	if L == 0 {
		goto k
	}
l:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(j == p) != 0 {
		goto m
	}
a:
	P = m.G1
	if P == 0 {
		goto n
	}
o:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	S = m.G1
	if S == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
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
	c = x
	f = y
	d = z
	l = A
	goto d
b:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = b
	return
e:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	j = H
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	k = base.B2i32(J&1 == 0)
	g = n
	goto h
i:
	if k != 0 {
		goto o
	}
	o = base.B2i32(d == 0)
	goto j
k:
	if o != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4467(m, g, d)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		r = 0
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f<<2+c))) = d
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn4544(m, g)
	a = m.M
	b = m.StepsLeft
	q = 1
	R = m.G1
	if R == q {
		r = q
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f<<2+c))) = d
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T & -9
	goto s
}
func Fn8719(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, A, B, C, D, E, e, F, G, H, I, d, f, r, s int32
	var J, K, L, N, O, P, Q, l, R, S, g, T, h, i, U, t int32
	var V, W, c, X, Y, Z, aa, n, o, ab, ac, u, ad, v, p, ae int32
	var w, x, y, z, af, ag, ah, ai, aj, ak, j, al, am, an int32
	k = 0
	q = 2
	A = m.G1
	if A == q {
		goto c
	}
	d = l0
	f = q
	r = k
	s = k
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = k
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	h = r
	i = s
h:
	U = m.G1
	t = 0
	if base.B2i32(U == t)|base.B2i32(l == t) != 0 {
		goto i
	}
	c = f
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	n = d
	o = i
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	v = c
n:
	p = v
a:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = I
	f = F
	r = G
	s = H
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
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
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
	S = m.G0
	g = S - 16
	m.G0 = g
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	h = g
	i = g + 12
	goto h
i:
	m.StepsLeft = b - 1
	V = Fn8716(m, f, d, i)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		w = d
		x = f
		y = i
		z = 0
		goto b
	}
	c = V
	goto j
k:
	if c == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Y != 0 {
		p = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = aa
	o = Z
	goto l
p:
	p = 0
	goto a
m:
	m.StepsLeft = b - 1
	ac = Fn8629(m, c, n, o)
	a = m.M
	b = m.StepsLeft
	u = 1
	ad = m.G1
	if ad == u {
		w = n
		x = c
		y = o
		z = u
		goto b
	}
	v = ac
	goto n
o:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
}
func Fn8769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, y, z, A, B, C, b, D, E, F, G, H, I, J, K, g int32
	var h, i, j, k, r, s, t, L, N, O, P, Q, R, S, u, T int32
	var U, l, n, V, W, v, f, o, p, q, X, w, Y, Z, x, aa int32
	var ab, ac, ad, ae, af, ag, c, ah, ai, aj int32
	e = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	g = l0
	h = l1
	i = l2
	j = l3
	k = l4
	r = e
	s = e
	t = e
b:
	L = m.G1
	if L == 2 {
		goto c
	}
	u = e
d:
	T = m.G1
	if T == 0 {
		goto e
	}
	f = k
	o = r
	p = s
	q = t
f:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(u == w) != 0 {
		goto g
	}
	x = f
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 32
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
	g = D
	h = E
	i = F
	j = G
	k = H
	r = K
	s = I
	t = J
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 32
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
	l = U - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	V = *(*int32)(unsafe.Add(a, uint32(n+8)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if k != 0 {
		goto k
	}
	v = 1
l:
	f = v
	o = W
	p = l
	q = n
	goto f
k:
	v = 4
	goto l
g:
	m.StepsLeft = d - 1
	Y = Fn8768(m, q, g, h, i, j, f, o)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	x = Y
	goto h
i:
	m.G0 = p + 16
	m.StepsLeft = d
	return x
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, y, z, A, B, C, b, D, E, F, G, H, I, J, K, g int32
	var h, i, j, k, r, s, t, L, N, O, P, Q, R, S, u, T int32
	var U, l, n, V, W, v, f, o, p, q, X, w, Y, Z, x, aa int32
	var ab, ac, ad, ae, af, ag, c, ah, ai, aj int32
	e = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	g = l0
	h = l1
	i = l2
	j = l3
	k = l4
	r = e
	s = e
	t = e
b:
	L = m.G1
	if L == 2 {
		goto c
	}
	u = e
d:
	T = m.G1
	if T == 0 {
		goto e
	}
	f = k
	o = r
	p = s
	q = t
f:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(u == w) != 0 {
		goto g
	}
	x = f
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 32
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
	g = D
	h = E
	i = F
	j = G
	k = H
	r = K
	s = I
	t = J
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 32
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
	l = U - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	V = *(*int32)(unsafe.Add(a, uint32(n+8)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if k != 0 {
		goto k
	}
	v = 0
l:
	f = v
	o = W
	p = l
	q = n
	goto f
k:
	v = 3
	goto l
g:
	m.StepsLeft = d - 1
	Y = Fn8768(m, q, g, h, i, j, f, o)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	x = Y
	goto h
i:
	m.G0 = p + 16
	m.StepsLeft = d
	return x
}
func Fn8821(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, W, X, Y, Z, aa, f, ab, ac, ad, ae, c, C, p, q, af int32
	var ag, ah, ai, aj, ak, al, g, am, an, D, d, ao, E, ap, aq, ar int32
	var as, at, F, au, av, h, r, aw, ax, ay, az, aA, aB, aC, aD, G int32
	var aE, aF, H, aG, aH, aI, aJ, aK, aL, aM, I, aN, aO, aP, J, aQ int32
	var i, aR, aS, j, aT, aU, aV, aW, aX, aY, K, aZ, a0, k, s, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, L, a9, ba, N, bb, bc, bd, be, bf int32
	var bg, bh, O, bi, bj, bk, P, Q, bl, t, bm, l, bn, bo, bp, bq int32
	var br, bs, u, bt, bu, bv, n, v, w, bw, bx, by, bz, bA, bB, bC int32
	var bD, R, S, bE, bF, T, bG, bH, bI, bJ, bK, bL, bM, x, bN, bO int32
	var bP, U, bQ, V, bR, y, z, A, B, bS, bT, bU, bV, bW, bX, o int32
	var bY, bZ, b0 int32
	e = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	C = e
	p = e
	q = e
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	g = e
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	d = C
j:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(g == E) != 0 {
		goto k
	}
	i = p
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	j = q
n:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	t = c
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	l = t
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	V = l
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = ab
	C = ac
	p = ae
	q = ad
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = B
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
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
	g = al
	goto h
i:
	an = m.G0
	D = an - 16
	m.G0 = D
	d = D
	goto j
k:
	ap = m.G1
	if ap == 2 {
		goto v
	}
	h = c
	r = 3601
w:
	aw = m.G1
	ax = m.G1
	if ax == 2 {
		goto x
	}
	G = 0
y:
	if base.B2i32(aw == 0)|base.B2i32(G == 0) != 0 {
		goto z
	}
	H = h
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = m.G1
	if aQ == 1 {
		y = c
		z = p
		A = q
		B = 0
		goto a
	}
	i = J
	goto l
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = au
	r = av
	goto w
C:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = r
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	J = 0
	goto b
x:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	G = aD
	goto y
z:
	m.StepsLeft = b - 1
	aE = Fn8485(m, h, r, 2)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto C
	}
	H = aE
	goto A
B:
	J = H
	goto b
m:
	aS = *(*int32)(unsafe.Add(a, _consts[88]))
	j = aS
	goto n
o:
	aU = m.G1
	if aU == 2 {
		goto D
	}
	k = c
	s = j
E:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto F
	}
	L = 0
G:
	if base.B2i32(a1 == 0)|base.B2i32(L == 0) != 0 {
		goto H
	}
	N = k
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	bl = m.G1
	if bl == Q {
		y = c
		z = i
		A = j
		B = Q
		goto a
	}
	t = P
	goto p
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = aZ
	s = a0
	goto E
K:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = s
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	P = 0
	goto c
F:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	L = a8
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn8485(m, k, s, 2)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto K
	}
	N = a9
	goto I
J:
	P = N
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	l = d + 12
	goto r
s:
	bo = m.G1
	if bo == 2 {
		goto L
	}
	n = 1
	v = l
	w = i
M:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto N
	}
	R = 0
O:
	if base.B2i32(bw == 0)|base.B2i32(R == 0) != 0 {
		goto P
	}
	T = n
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		y = l
		z = i
		A = j
		B = 2
		goto a
	}
	V = U
	goto t
L:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 12
	bs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	n = bt
	v = bu
	w = bv
	goto M
S:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = S
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	U = 0
	goto d
N:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	R = bD
	goto O
P:
	S = 0
	m.StepsLeft = b - 1
	bE = Fn7435(m, n, v, w, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto S
	}
	T = bE
	goto Q
R:
	U = T
	goto d
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return V
}
func Fn8850(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, O, P, Q, R, u, S, T, v, w, U, V, W, X, Y int32
	var Z, aa, x, ab, ac, o, h, ad, ae, y, z, A, i, p, B, C int32
	var af, q, j, ag, D, ah, r, k, ai, E, aj, F, ak, s, al, G int32
	var d, g, am, H, an, ao, l, ap, I, aq, ar, c, f, t, as, J int32
	var K, at, au, n, av, aw, ax, ay, az, aA, aB, L, aC, aD, aE int32
	e = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	v = e
	w = e
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	x = e
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	A = e
	i = v
	p = w
	B = e
	C = e
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	t = i
l:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(x == J) != 0 {
		goto m
	}
n:
	au = m.G1
	if au == 0 {
		goto o
	}
	n = t
b:
	av = m.G1
	if av == 0 {
		goto p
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
	u = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = T
	w = S
	goto f
q:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = K
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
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
	x = aa
	goto h
i:
	ac = m.G0
	o = ac - 16
	m.G0 = o
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = ad + ae<<2
	z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	A = z
	i = 0
	p = o
	B = y
	C = base.B2i32(uint32(y) <= uint32(z))
	goto j
k:
	if C != 0 {
		n = i
		goto b
	}
	q = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+16)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag&128 == 0 {
		goto s
	}
	D = q + 28
	if uint32(D) < uint32(B) {
		q = D
		goto r
	}
	n = i
	goto b
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah&2 == 0 {
		goto t
	}
	G = j
u:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if g == d {
		c = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(am)>>12)&31 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		c = d
	case 5:
		goto x
	}
a:
	f = c
c:
	if f != 0 {
		n = f
		goto b
	}
	t = f
	goto l
t:
	r = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if k == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ai)>>12)&31 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto z
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(r-4)))
	s = ak & -4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al&2 == 0 {
		r = s
		goto y
	}
	G = s
	goto u
z:
	E = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aj&15 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if F != 0 {
		c = F
		goto a
	}
	goto d
w:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ap)>>12)&31 - 1 {
	case 0:
		goto A
	default:
		c = d
		goto a
	case 5:
		goto B
	}
v:
	f = g
	goto c
x:
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if an&15 != 0 {
		c = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+12)))
	f = ao
	goto c
A:
	c = l
	goto a
B:
	I = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq&15 != 0 {
		c = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I+12)))
	f = ar
	goto c
m:
	K = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16882559, K)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = p + 16
	m.StepsLeft = b
	return n
}
func Fn8873(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, q, aE, bw, aF, aG, C, bx, aH, r, aI, D, by, E, aJ int32
	var F, aK, bz, s, bA, G, bB, bC, H, d, bD, bE, bF, bG, bH, aL int32
	var aM, e, aN, p, aO, I, bI, J, aP, K, aQ, bJ, t, bK, L, bL int32
	var bM, N, f, bN, bO, bP, bQ, bR, aR, O, bS, aS, P, bT, Q, aT int32
	var R, aU, bU, u, bV, S, bW, bX, T, g, bY, bZ, b0, b1, b2, aV int32
	var aW, b3, U, b4, aX, V, b5, W, aY, X, aZ, b6, v, b7, Y, b8 int32
	var b9, Z, h, ca, cb, cc, cd, ce, a0, a1, cf, a2, a3, cg, a4, ch int32
	var a5, aa, ci, ab, a6, ac, a7, cj, w, ck, ad, cl, cm, ae, i, cn int32
	var co, cp, cq, cr, a8, cs, a9, ba, af, ct, ag, bb, ah, bc, cu, x int32
	var cv, ai, cw, cx, aj, j, cy, cz, cA, cB, cC, bd, be, ak, cD, al int32
	var bf, am, bg, cE, y, cF, an, cG, cH, ao, k, cI, cJ, cK, cL, cM int32
	var bh, bi, bj, ap, cN, aq, bk, ar, bl, cO, z, cP, as, cQ, cR, at int32
	var l, cS, cT, cU, cV, cW, bm, bn, au, cX, av, bo, aw, bp, cY, A int32
	var cZ, ax, c0, c1, ay, n, c2, c3, c4, c5, c6, bq, br, az, c7, aA int32
	var bs, aB, bt, c8, B, c9, aC, da, db, aD, o, dc, dd, de, df, dg int32
	var bu int32
	bv = m.G0
	c = bv - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto k
	}
	aE = 4
	bw = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	aF = 2
	aG = q + bw<<(uint(aF)%32)
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(C+aE)))
	aH = (bx - q) >> (uint(aF) % 32)
	if 0 < aH {
		goto H
	}
I:
	if C == aG {
		goto k
	}
	e = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 16
	p = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	aO = e + 12
	I = 0
	bI = m.G0
	J = bI - aN
	m.G0 = J
	aP = *(*int32)(unsafe.Add(a, _consts[38]))
	if aP == I {
		goto K
	}
	t = aP
L:
	if t != 0 {
		goto M
	}
N:
	L = t
l:
	m.StepsLeft = b - 1
	bL = Fn4448(m, L)
	a = m.M
	b = m.StepsLeft
	N = bL
O:
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	if f == 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bN == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+36)))
	if bP == N {
		goto m
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bQ&128 == 0 {
		goto a
	}
m:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR&31 != 30 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = aR
a:
	m.G0 = J + 16
	O = e + 8
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bS
	aS = c + 12
	P = 0
	bT = m.G0
	Q = bT - 16
	m.G0 = Q
	aT = *(*int32)(unsafe.Add(a, _consts[38]))
	if aT == P {
		goto P
	}
	u = aT
Q:
	if u != 0 {
		goto R
	}
S:
	S = u
n:
	m.StepsLeft = b - 1
	bW = Fn4448(m, S)
	a = m.M
	b = m.StepsLeft
	T = bW
T:
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	if g == 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bY == 0 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+36)))
	if b0 == T {
		goto o
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if b1&128 == 0 {
		goto b
	}
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b2&31 != 30 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
b:
	m.G0 = Q + 16
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if aW != b3 {
		goto U
	}
V:
	U = e + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	aX = c + 8
	V = 0
	b5 = m.G0
	W = b5 - 16
	m.G0 = W
	aY = *(*int32)(unsafe.Add(a, _consts[38]))
	if aY == V {
		goto W
	}
	v = aY
X:
	if v != 0 {
		goto Y
	}
Z:
	Y = v
p:
	m.StepsLeft = b - 1
	b8 = Fn4448(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = b8
aa:
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	if h == 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ca == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+36)))
	if cc == Z {
		goto q
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if cd&128 == 0 {
		goto c
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce&31 != 30 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 == h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = a0
c:
	m.G0 = W + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if a1 != cf {
		goto ab
	}
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a2&2 != 0 {
		goto r
	}
	a3 = 4
	cg = *(*int32)(unsafe.Add(a, uint32(p-a3)))
	a4 = cg & -4
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if ch&a3 != 0 {
		goto ad
	}
	a9 = a2
ae:
	if a9&4 == 0 {
		goto r
	}
	ba = p + 4
	af = 0
	ct = m.G0
	ag = ct - 16
	m.G0 = ag
	bb = *(*int32)(unsafe.Add(a, _consts[38]))
	if bb == af {
		goto af
	}
	x = bb
ag:
	if x != 0 {
		goto ah
	}
ai:
	ai = x
s:
	m.StepsLeft = b - 1
	cw = Fn4448(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = cw
aj:
	j = *(*int32)(unsafe.Add(a, uint32(ba)))
	if j == 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cy == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+36)))
	if cA == aj {
		goto t
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if cB&128 == 0 {
		goto d
	}
t:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if cC&31 != 30 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bd == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bd
d:
	m.G0 = ag + 16
	be = p - 8
	ak = 0
	cD = m.G0
	al = cD - 16
	m.G0 = al
	bf = *(*int32)(unsafe.Add(a, _consts[38]))
	if bf == ak {
		goto ak
	}
	y = bf
al:
	if y != 0 {
		goto am
	}
an:
	an = y
u:
	m.StepsLeft = b - 1
	cG = Fn4448(m, an)
	a = m.M
	b = m.StepsLeft
	ao = cG
ao:
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	if k == 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	cI = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cI == 0 {
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+36)))
	if cK == ao {
		goto v
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cL&128 == 0 {
		goto e
	}
v:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM&31 != 30 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bh == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bh
e:
	m.G0 = al + 16
r:
	bi = e + 28
	if bi != aG {
		e = bi
		goto J
	}
k:
	bj = l0 + 60
	ap = 0
	cN = m.G0
	aq = cN - 16
	m.G0 = aq
	bk = *(*int32)(unsafe.Add(a, _consts[38]))
	if bk == ap {
		goto ap
	}
	z = bk
aq:
	if z != 0 {
		goto ar
	}
as:
	as = z
w:
	m.StepsLeft = b - 1
	cQ = Fn4448(m, as)
	a = m.M
	b = m.StepsLeft
	at = cQ
at:
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cS == 0 {
		goto x
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+36)))
	if cU == at {
		goto x
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(at+16))))
	if cV&128 == 0 {
		goto f
	}
x:
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if cW&31 != 30 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bm == l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bm
f:
	m.G0 = aq + 16
	bn = l0 + 92
	au = 0
	cX = m.G0
	av = cX - 16
	m.G0 = av
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	if bo == au {
		goto au
	}
	A = bo
av:
	if A != 0 {
		goto aw
	}
ax:
	ax = A
y:
	m.StepsLeft = b - 1
	c0 = Fn4448(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = c0
ay:
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	if n == 0 {
		goto g
	}
	if n&3 != 0 {
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if c2 == 0 {
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(n&-65536)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+36)))
	if c4 == ay {
		goto z
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+16))))
	if c5&128 == 0 {
		goto g
	}
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c6&31 != 30 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bq == n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bq
g:
	m.G0 = av + 16
	br = l0 + 96
	az = 0
	c7 = m.G0
	aA = c7 - 16
	m.G0 = aA
	bs = *(*int32)(unsafe.Add(a, _consts[38]))
	if bs == az {
		goto az
	}
	B = bs
aA:
	if B != 0 {
		goto aB
	}
A:
	aC = B
B:
	m.StepsLeft = b - 1
	da = Fn4448(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = da
aC:
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	if o == 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if dc == 0 {
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+36)))
	if de == aD {
		goto C
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aD+16))))
	if df&128 == 0 {
		goto h
	}
C:
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if dg&31 != 30 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bu == o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bu
h:
	m.G0 = aA + 16
	m.G0 = c + 16
	m.StepsLeft = b
	return
H:
	r = q
	aI = aH
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	by = m.G0
	E = by - 16
	m.G0 = E
	aJ = *(*int32)(unsafe.Add(a, _consts[38]))
	if aJ == D {
		goto aE
	}
	s = aJ
aF:
	if s != 0 {
		goto aG
	}
aH:
	G = s
D:
	m.StepsLeft = b - 1
	bB = Fn4448(m, G)
	a = m.M
	b = m.StepsLeft
	H = bB
aI:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bD == 0 {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+36)))
	if bF == H {
		goto E
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if bG&128 == 0 {
		goto i
	}
E:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH&31 != 30 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == d {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
i:
	m.G0 = E + 16
	aM = aI - 1
	if aM != 0 {
		r = r + 4
		aI = aM
		goto aD
	}
	goto I
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(s+328)))
	H = bC
	goto aI
aE:
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F == 0 {
		G = D
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if aK == 0 {
		G = D
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	s = bz
	goto aF
aG:
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	if bA == 0 {
		goto aJ
	}
	goto aH
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(t+328)))
	N = bM
	goto O
K:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	if K == 0 {
		L = I
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if aQ == 0 {
		L = I
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	t = bJ
	goto L
M:
	bK = *(*int32)(unsafe.Add(a, _consts[40]))
	if bK == 0 {
		goto aK
	}
	goto N
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(u+328)))
	T = bX
	goto T
P:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	if R == 0 {
		S = P
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if aU == 0 {
		S = P
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	u = bU
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, _consts[40]))
	if bV == 0 {
		goto aL
	}
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	goto V
aM:
	b9 = *(*int32)(unsafe.Add(a, uint32(v+328)))
	Z = b9
	goto aa
W:
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aZ == 0 {
		Y = V
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	v = b6
	goto X
Y:
	b7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b7 == 0 {
		goto aM
	}
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(U))) = a1
	goto ac
ad:
	a5 = a4 + 4
	aa = 0
	ci = m.G0
	ab = ci - 16
	m.G0 = ab
	a6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a6 == aa {
		goto aN
	}
	w = a6
aO:
	if w != 0 {
		goto aP
	}
aQ:
	ad = w
F:
	m.StepsLeft = b - 1
	cl = Fn4448(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = cl
aR:
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	if i == 0 {
		goto j
	}
	if i&3 != 0 {
		goto j
	}
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cn == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+36)))
	if cp == ae {
		goto G
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if cq&128 == 0 {
		goto j
	}
G:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if cr&31 != 30 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a8 == i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = a8
j:
	m.G0 = ab + 16
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = cs
	goto ae
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ae = cm
	goto aR
aN:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	if ac == 0 {
		ad = aa
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if a7 == 0 {
		ad = aa
		goto F
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	w = cj
	goto aO
aP:
	ck = *(*int32)(unsafe.Add(a, _consts[40]))
	if ck == 0 {
		goto aS
	}
	goto aQ
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aj = cx
	goto aj
af:
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	if ah == 0 {
		ai = af
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if bc == 0 {
		ai = af
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	x = cu
	goto ag
ah:
	cv = *(*int32)(unsafe.Add(a, _consts[40]))
	if cv == 0 {
		goto aT
	}
	goto ai
aU:
	cH = *(*int32)(unsafe.Add(a, uint32(y+328)))
	ao = cH
	goto ao
ak:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	if am == 0 {
		an = ak
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bg == 0 {
		an = ak
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	y = cE
	goto al
am:
	cF = *(*int32)(unsafe.Add(a, _consts[40]))
	if cF == 0 {
		goto aU
	}
	goto an
aV:
	cR = *(*int32)(unsafe.Add(a, uint32(z+328)))
	at = cR
	goto at
ap:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ar
	if ar == 0 {
		as = ap
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if bl == 0 {
		as = ap
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	z = cO
	goto aq
ar:
	cP = *(*int32)(unsafe.Add(a, _consts[40]))
	if cP == 0 {
		goto aV
	}
	goto as
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(A+328)))
	ay = c1
	goto ay
au:
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = aw
	if aw == 0 {
		ax = au
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if bp == 0 {
		ax = au
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	A = cY
	goto av
aw:
	cZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if cZ == 0 {
		goto aW
	}
	goto ax
aX:
	db = *(*int32)(unsafe.Add(a, uint32(B+328)))
	aD = db
	goto aC
az:
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	if aB == 0 {
		aC = az
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bt == 0 {
		aC = az
		goto B
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	B = c8
	goto aA
aB:
	c9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c9 == 0 {
		goto aX
	}
	goto A
	goto A
}
func Fn8982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, w, x, y, z, A, b, B, C, D, E, F, G, H, I, g int32
	var h, d, i, p, q, r, s, J, K, L, N, O, P, Q, t, R int32
	var S, T, U, V, W, j, k, l, n, o, X, u, Y, Z, v, aa int32
	var ab, ac, ad, ae, af, ag, c, ah, ai, aj int32
	f = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	p = f
	q = f
	r = f
	s = f
b:
	J = m.G1
	if J == 2 {
		goto c
	}
	t = f
d:
	R = m.G1
	if R == 0 {
		goto e
	}
	j = d
	k = p
	l = q
	n = r
	o = s
f:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(t == u) != 0 {
		goto g
	}
	v = g
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 32
	A = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = B
	h = C
	d = D
	i = E
	p = I
	q = F
	r = G
	s = H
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 32
	m.StepsLeft = e
	return 0
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	t = Q
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = W
	k = V
	l = S
	n = T
	o = U
	goto f
g:
	m.StepsLeft = e - 1
	Y = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, k, j)
	a = m.M
	e = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	v = Y
	goto h
i:
	m.StepsLeft = e
	return v
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, T, U, V, W, X, g, Y, Z, aa, ab, h, f, q, r, ac int32
	var ad, ae, af, ag, ah, ai, i, aj, ak, E, al, am, s, t, F, G int32
	var an, ao, ap, aq, j, ar, H, I, as, at, e, au, u, av, aw, ax int32
	var ay, az, k, aA, aB, aC, aD, d, l, J, v, aE, aF, aG, aH, aI int32
	var aJ, aK, w, aL, aM, n, aN, K, aO, aP, c, aQ, x, aR, aS, L int32
	var aT, aU, N, aV, O, P, Q, aW, aX, aY, aZ, a0, a1, o, a2, a3 int32
	var a4, y, R, a5, z, a6, a7, a8, S, a9, A, B, C, ba, bb, bc int32
	var bd, be, bf, p, bg, bh, bi int32
	D = 0
	T = m.G1
	if T == 2 {
		goto f
	}
	h = l0
	f = l1
	q = l2
	r = l3
g:
	ac = m.G1
	if ac == 2 {
		goto h
	}
	i = D
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	E = D
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	j = h
m:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(i == H) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	e = j
d:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	z = f
r:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	S = e
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = Y
	f = Z
	q = aa
	r = ab
	goto g
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = C
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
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
	i = ai
	goto i
j:
	ak = *(*int32)(unsafe.Add(a, _consts[38]))
	E = ak
	goto k
l:
	if E != 0 {
		e = h
		goto d
	}
	am = m.G0
	s = 16
	t = am - s
	m.G0 = t
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F+28)))
	an = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(G+s)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	m.G0 = t + s
	if ap == an {
		e = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[89]))
	j = aq
	goto m
n:
	I = 0
	m.StepsLeft = b - 1
	Fn3993(m, j, 16820765, I)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = j
		B = f
		C = I
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	u = 0
	av = m.G1
	if av == 2 {
		goto v
	}
	d = f
	l = q
	J = u
	v = u
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	w = u
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	n = J
A:
	aN = m.G1
	K = 0
	if base.B2i32(aN == K)|base.B2i32(w == K) != 0 {
		goto B
	}
	c = n
C:
	aQ = m.G1
	if aQ != 0 {
		goto D
	}
	x = base.B2i32(d <= 0)
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
G:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
b:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = 1
	a5 = m.G1
	if a5 == R {
		A = e
		B = f
		C = R
		goto a
	}
	z = y
	goto r
v:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = aA
	l = aD
	J = aB
	v = aC
	goto w
e:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	y = 0
	goto c
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	w = aK
	goto y
z:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aM
	goto A
B:
	m.StepsLeft = b - 1
	aO = Fn3063(m, n, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		O = n
		P = v
		Q = 0
		goto e
	}
	c = aO
	goto C
D:
	x = v
	goto E
F:
	if x != 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, l, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aT = m.G1
	if aT == L {
		O = c
		P = x
		Q = L
		goto e
	}
	goto I
J:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N&-4161537 | d<<15
	y = c
	goto c
K:
	y = c
	goto c
s:
	m.StepsLeft = b - 1
	a7 = m.T0[r].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		A = e
		B = z
		C = 2
		goto a
	}
	S = a7
	goto t
u:
	m.StepsLeft = b
	return S
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, K, L, N, O, P, d, Q, R, S, T, U, g, v, c, j int32
	var k, V, W, X, Y, Z, aa, ab, l, ac, ad, h, ae, af, n, o int32
	var w, x, y, ag, z, A, ah, i, p, ai, B, C, aj, ak, e, q int32
	var al, am, an, ao, r, s, t, ap, aq, D, ar, E, as, F, G, H int32
	var I, J, at, au, av, aw, ax, ay, f, az, aA, aB int32
	u = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	g = l0
	v = l1
	c = l2
	j = l3
	k = u
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	l = u
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	h = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	i = g
	p = h
j:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(l == B) != 0 {
		goto k
	}
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	e = i
	q = p
a:
	al = m.G1
	if al == 0 {
		goto n
	}
	r = q
	s = c
	t = k
o:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	E = e
q:
	as = m.G1
	if as == 0 {
		goto r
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Q
	v = R
	c = S
	j = T
	k = U
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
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
	ad = *(*int32)(unsafe.Add(a, _consts[38]))
	h = ad
	goto h
i:
	if h != 0 {
		e = g
		q = h
		goto a
	}
	af = m.G0
	n = 16
	o = af - n
	m.G0 = o
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w+28)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(x+n)))
	z = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	m.G0 = o + n
	A = base.B2i32(z == y)
	if z == y {
		e = g
		q = A
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	i = ah
	p = A
	goto j
k:
	C = 0
	m.StepsLeft = b - 1
	Fn3993(m, i, 16820765, C)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		F = i
		G = p
		H = c
		I = k
		J = C
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = am
	s = ao
	t = an
	goto o
p:
	m.StepsLeft = b - 1
	aq = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, r, t, s)
	a = m.M
	b = m.StepsLeft
	D = 1
	ar = m.G1
	if ar == D {
		F = e
		G = r
		H = s
		I = t
		J = D
		goto b
	}
	E = aq
	goto q
r:
	m.StepsLeft = b
	return E
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, x, y, z, A, B, b, C, D, E, F, G, H, I, J, g int32
	var p, c, h, q, r, s, t, K, L, N, O, P, Q, R, u, S int32
	var T, U, V, W, X, Y, i, j, k, l, n, o, Z, v, aa, ab int32
	var w, ac, ad, ae, af, ag, ah, ai, d, aj, ak, al int32
	f = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	g = l0
	p = l1
	c = l2
	h = l3
	q = f
	r = f
	s = f
	t = f
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	u = f
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	i = p
	j = c
	k = q
	l = r
	n = s
	o = t
f:
	Z = m.G1
	v = 0
	if base.B2i32(Z == v)|base.B2i32(u == v) != 0 {
		goto g
	}
	w = g
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 32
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
	g = C
	p = D
	c = E
	h = F
	q = J
	r = G
	s = H
	t = I
	goto b
j:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 32
	m.StepsLeft = e
	return 0
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = R
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	W = *(*int32)(unsafe.Add(a, uint32(c+12)))
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = T
	j = Y
	k = X
	l = U
	n = V
	o = W
	goto f
g:
	m.StepsLeft = e - 1
	aa = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, k, j)
	a = m.M
	e = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto j
	}
	w = aa
	goto h
i:
	m.StepsLeft = e
	return w
}
func Fn9077(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aE, aF, aG, aH, aI, p, aJ, aK, aL, aM, q, r, E, F, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, T, c, aV, aW, aX, aY, aZ, h int32
	var a0, a1, a2, a3, a4, s, U, V, W, X, a5, a6, a7, a8, a9, ba int32
	var bb, t, bc, bd, Y, Z, aa, G, be, bf, i, j, k, u, bg, ab int32
	var v, bh, ac, bi, bj, l, bk, ad, d, ae, bl, af, w, bm, bn, ag int32
	var bo, e, bp, H, bq, ah, br, bs, I, bt, bu, ai, bv, J, K, L int32
	var N, bw, bx, by, bz, bA, bB, n, bC, bD, bE, aj, bF, f, bG, ak int32
	var bH, bI, bJ, bK, bL, al, bM, bN, x, am, bO, bP, bQ, bR, bS, bT int32
	var bU, an, bV, bW, O, bX, ao, ap, bY, bZ, aq, b0, b1, b2, b3, b4 int32
	var b5, b6, ar, b7, b8, b9, as, at, ca, P, cb, cc, au, y, cd, ce int32
	var cf, Q, cg, av, ch, ci, cj, ck, cl, aw, cm, cn, z, ax, co, cp int32
	var cq, cr, cs, ct, cu, ay, cv, cw, R, cx, az, aA, cy, cz, aB, cA int32
	var cB, cC, cD, cE, cF, cG, aC, cH, cI, cJ, aD, cK, S, cL, cM, A int32
	var B, C, cN, cO, cP, cQ, cR, cS, D, cT, cU, cV int32
	o = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	q = l0
	r = o
	E = o
	F = o
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	g = o
i:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(g == T) != 0 {
		goto j
	}
	f = E
k:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	P = r
m:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto n
	}
	au = base.B2i32(P == 2)
o:
	if base.B2i32(cb == 0)&au == 0 {
		goto p
	}
q:
	cM = m.G1
	if cM == 0 {
		goto r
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
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aJ
	r = aM
	E = aK
	F = aL
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = C
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = F
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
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
	g = aT
	goto i
j:
	c = 0
	aV = m.G1
	if aV == 2 {
		goto s
	}
	s = c
	U = c
	V = c
	W = c
	X = c
t:
	a5 = m.G1
	if a5 == 2 {
		goto u
	}
	t = c
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	i = U
	j = V
	k = W
	u = X
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	v = s
z:
	bh = m.G1
	ac = 0
	if base.B2i32(bh == ac)|base.B2i32(t == ac) != 0 {
		goto A
	}
	l = i
B:
	bk = m.G1
	if bk == 0 {
		goto C
	}
	d = v
	ae = l
D:
	bl = m.G1
	if bl == 0 {
		goto E
	}
	w = ae
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
	e = w
H:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	H = j
J:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
	I = d
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
N:
	ai = e
O:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		A = r
		B = E
		C = 0
		goto a
	}
	f = aj
	goto k
s:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = a0
	U = a4
	V = a1
	W = a2
	X = a3
	goto t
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	aj = 0
	goto c
u:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	t = bb
	goto v
w:
	bd = m.G0
	Y = bd - 16
	m.G0 = Y
	Z = s + 17
	aa = 24
	if uint32(aa) < uint32(Z) {
		goto Q
	}
	G = aa
R:
	m.StepsLeft = b - 1
	be = Fn4579(m, G)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	i = base.B2i32(be == 0)
	j = G
	k = Y
	u = bf
	goto x
Q:
	G = Z
	goto R
y:
	if i != 0 {
		d = s
		ae = i
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	v = ab
	goto z
A:
	m.StepsLeft = b - 1
	bi = Fn4462(m, v, u, 5, j)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		J = v
		K = i
		L = j
		N = 0
		goto b
	}
	l = bi
	goto B
C:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l+16))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l+12))) = ad
	ai = l
	goto O
E:
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = af
	w = af
	goto F
G:
	m.StepsLeft = b - 1
	bn = Fn4462(m, w, u, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bo = m.G1
	if bo == ag {
		J = d
		K = w
		L = j
		N = ag
		goto b
	}
	e = bn
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 0
	H = e + 16
	goto J
K:
	ah = 1
	m.StepsLeft = b - 1
	br = Fn4617(m, d, ah)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == ah {
		J = d
		K = e
		L = H
		N = 2
		goto b
	}
	I = br
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bu)
	goto N
P:
	m.G0 = k + 16
	aj = ai
	goto c
l:
	ak = 0
	bH = m.G1
	if bH == 2 {
		goto S
	}
	x = q
	am = ak
T:
	bO = m.G1
	if bO == 2 {
		goto U
	}
	an = ak
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	O = am
X:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(an == ao) != 0 {
		goto Y
	}
	aq = x
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	ca = m.G1
	if ca == at {
		A = r
		B = f
		C = at
		goto a
	}
	P = as
	goto m
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(al)))
	bN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	x = bM
	am = bN
	goto T
ab:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ap
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = O
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	as = 0
	goto d
U:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	an = bU
	goto V
W:
	bW = *(*int32)(unsafe.Add(a, _consts[90]))
	O = bW
	goto X
Y:
	ap = 0
	m.StepsLeft = b - 1
	bY = Fn5041(m, O, -1, ap, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ab
	}
	aq = bY
	goto Z
aa:
	as = aq
	goto d
n:
	au = F
	goto o
p:
	y = P
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto ad
	}
	Q = y
ae:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto af
	}
	S = Q
ag:
	cL = m.G1
	if base.B2i32(cL == 0)&base.B2i32(S != 2) != 0 {
		y = S
		goto ac
	}
	goto q
ad:
	m.StepsLeft = b - 1
	ce = Fn7633(m, f, y)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		A = y
		B = f
		C = 2
		goto a
	}
	Q = ce
	goto ae
af:
	av = 0
	ch = m.G1
	if ch == 2 {
		goto ah
	}
	z = q
	ax = av
ai:
	co = m.G1
	if co == 2 {
		goto aj
	}
	ay = av
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	R = ax
am:
	cx = m.G1
	az = 0
	if base.B2i32(cx == az)|base.B2i32(ay == az) != 0 {
		goto an
	}
	aB = z
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		A = Q
		B = f
		C = 3
		goto a
	}
	S = aD
	goto ag
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aw)))
	cn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	z = cm
	ax = cn
	goto ai
aq:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aA
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = R
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 8
	aD = 0
	goto e
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ay = cu
	goto ak
al:
	cw = *(*int32)(unsafe.Add(a, _consts[90]))
	R = cw
	goto am
an:
	aA = 0
	m.StepsLeft = b - 1
	cy = Fn5041(m, R, -1, aA, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aq
	}
	aB = cy
	goto ao
ap:
	aD = aB
	goto e
r:
	m.StepsLeft = b
	return f
}
func Fn9127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, s, L, N, O, P, Q, R, S, t int32
	var T, U, h, u, c, f, i, V, W, v, w, x, j, X, k, l int32
	var Y, Z, n, aa, y, g, ab, o, ac, e, ad, ae, af, ag, z, d int32
	var ah, ai, p, q, A, aj, r, ak, B, C, al, am, an, ao, ap, aq int32
	var ar, D, as, at, au, av, aw int32
	E = m.G1
	if E == 2 {
		goto e
	}
	s = l0
f:
	L = m.G1
	if L == 2 {
		goto g
	}
	t = 0
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	r = s
j:
	ak = m.G1
	B = 0
	if base.B2i32(ak == B)|base.B2i32(t == B) != 0 {
		goto k
	}
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	s = K
	goto f
n:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = C
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + D
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + D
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
	t = S
	goto h
i:
	U = m.G0
	h = U - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	c = *(*int32)(unsafe.Add(a, uint32(u+72)))
	if c == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[73]))
		r = aj
		goto j
	}
	f = c + 24
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if V == 0 {
		goto o
	}
	A = i
p:
	m.G0 = h + 16
	m.StepsLeft = b
	return A
o:
	if i != 0 {
		d = i
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = 16
	w = c + v
	x = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(W+v)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		goto q
	}
	y = j
r:
	g = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if g == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ab)>>12)&31 - 2 {
	case 0:
		goto s
	default:
	case 4:
		e = g
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if z != 0 {
		d = z
		goto c
	}
	p = 2
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	q = p
d:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	A = q
	goto p
c:
	if d&3 != 0 {
		q = d
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&31 != 28 {
		q = d
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = ai
	goto t
b:
	if w != 0 {
		goto u
	}
v:
	if x != 0 {
		goto w
	}
x:
	if f == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	goto a
q:
	k = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if l != 0 {
		goto z
	}
A:
	Z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	n = Z & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa&2 == 0 {
		k = n
		goto y
	}
	y = n
	goto r
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y&126976 == 24576 {
		e = l
		goto b
	}
	goto A
s:
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if o == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac&126976 != 24576 {
		goto a
	}
	e = o
	goto b
u:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	goto x
k:
	C = 0
	m.StepsLeft = b - 1
	Fn3993(m, r, 16888673, C)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, G, H, I, J, c, K, L, N, O, P, Q, g, i, d int32
	var n, t, u, R, S, T, U, V, W, X, v, Y, Z, e, aa, o int32
	var w, j, h, x, p, y, ab, z, A, q, B, r, s, k, ac, C int32
	var ad, ae, af, ag, ah, ai, aj, ak, f, al, am, an int32
	var ao, D, E, ap int64
	l = 0
	F = m.G1
	if F == 2 {
		goto a
	}
	g = l0
	i = l1
	d = l2
	n = l3
	t = l
	u = l
b:
	R = m.G1
	if R == 2 {
		goto c
	}
	v = l
d:
	Y = m.G1
	if Y == 0 {
		goto e
	}
	r = g
	s = t
	k = u
f:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(v == C) != 0 {
		goto g
	}
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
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
	g = K
	i = L
	d = N
	n = O
	t = Q
	u = P
	goto b
k:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 24
	m.StepsLeft = b
	return
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	v = X
	goto d
e:
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(g+172)))
	o = aa + i
	if d != 0 {
		goto l
	}
	q = 0
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	if q != 0 {
		goto n
	}
	B = d
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	ap = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ap
	r = g + 276
	s = g + 4
	k = e
	goto f
l:
	w = 0
	j = o
	h = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < 8 {
		goto q
	}
	x = 8
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	D = ao ^ base.I64_extend_i32_u(w)*72340172838076673
	E = -9187201950435737472
	if (72340172838076672-D|D)&E == E {
		j = j + x
		h = h - x
		goto p
	}
r:
	p = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = p + j
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ab == w {
		A = y
		goto t
	}
	z = p + 1
	if h != z {
		p = z
		goto s
	}
u:
	A = 0
t:
	q = A
	goto m
q:
	if h == 0 {
		goto u
	}
	goto r
n:
	B = q - o
	goto o
g:
	m.StepsLeft = b - 1
	Fn9231(m, s, r, i, d, n, k)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto k
	}
	goto h
i:
	m.G0 = k + 16
	goto j
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, ag, ah, ai, aj, q, ak, al, am, an, h, i, d, y, ao, ap int32
	var aq, ar, as, at, au, z, av, A, aw, ax, ay, az, r, B, aA, J int32
	var aB, aC, j, aD, C, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, b int32
	var k, e, K, aN, aO, aP, aQ, aR, aS, aT, D, aU, aV, aW, L, aX int32
	var aY, f, N, aZ, a0, g, a1, a2, a3, O, a4, P, Q, t, l, R int32
	var S, a5, T, a6, a7, a8, U, u, a9, ba, n, E, bb, bc, V, o int32
	var p, bd, be, bf, F, G, H, I, bg, W, bh, X, Y, Z, aa, ab int32
	var bi, bj, bk, bl, bm, bn, v, bo, bp, bq, ac, br, bs, w, bt, ad int32
	var ae, bu, bv, bw, bx, by, bz, x, bA, bB, bC int32
	var bD int64
	af = m.G1
	if af == 2 {
		goto g
	}
	h = l0
	i = l1
	d = l2
	y = l3
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	z = 0
j:
	av = m.G1
	if av != 0 {
		goto k
	}
	A = base.B2i32(y != 2)
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	r = d
	B = A
n:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(z == J) != 0 {
		goto o
	}
	j = r
p:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	w = j
c:
	bt = m.G1
	if bt == 0 {
		goto t
	}
u:
	m.StepsLeft = c
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = ak
	i = al
	d = am
	y = an
	goto h
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = B
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	m.StepsLeft = c
	return
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto j
k:
	A = y
	goto l
m:
	if A != 0 {
		w = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+196)))
	if ax != 3 {
		w = d
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ay == 4 {
		w = d
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	r = az
	B = (l4 + 1) & 65535
	goto n
o:
	m.StepsLeft = c - 1
	aB = Fn9475(m, i, r, B)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		ad = r
		ae = 0
		goto e
	}
	j = aB
	goto p
q:
	C = 0
	aE = m.G1
	if aE == 2 {
		goto v
	}
	b = i
	k = j
	e = 1
	K = C
w:
	aN = m.G1
	if aN == 2 {
		goto x
	}
	D = C
y:
	aU = m.G1
	if aU == 0 {
		goto z
	}
	f = K
	N = C
A:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto B
	}
	switch f {
	case 0:
		goto C
	default:
		o = e
		p = f
	case 8:
		goto D
	case 9:
		goto E
	}
b:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	F = b
	G = k
	H = o
	I = p
G:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(D == 1) != 0 {
		goto H
	}
a:
	ac = 1
	br = m.G1
	if br == ac {
		ad = j
		ae = ac
		goto e
	}
	goto r
v:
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
	b = aJ
	k = aK
	e = aL
	K = aM
	goto w
f:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ab
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	goto a
x:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = aT
	goto y
z:
	if e != 0 {
		goto I
	}
J:
	aW = *(*int32)(unsafe.Add(a, uint32(b+320)))
	L = aW << 3
	aX = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aY = *(*int32)(unsafe.Add(a, uint32(L+aX)))
	f = aY - 16
	N = L
	goto A
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if aV == 54 {
		goto a
	}
	goto J
d:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	V = n
L:
	o = V
	p = E
	goto b
B:
	t = e
	l = f
	R = N
M:
	if R != 0 {
		goto N
	}
	S = 1
O:
	if S != 0 {
		goto P
	}
	u = t
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	n = u
	E = l
	goto d
E:
	a4 = base.B2i32(e == 0)
	if e == 0 {
		o = a4
		p = f
		goto b
	}
	P = b + 196
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	t = Q
	l = P
	R = base.B2i32(Q != 15)
	goto M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	O = a3 - 3
	switch O {
	case 0, 8:
		goto a
	default:
		o = O
		p = f
		goto b
	}
D:
	g = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a1 = base.B2i32(17 < uint32(g))
	if 17 < uint32(g) {
		n = g
		E = a1
		goto d
	}
	a2 = base.B2i32(int32(1)<<(uint(g)%32)&165896 == 0)
	if int32(1)<<(uint(g)%32)&165896 == 0 {
		n = g
		E = a2
		goto d
	}
	goto a
N:
	S = aZ
	goto O
P:
	a5 = m.G1
	T = 0
	if base.B2i32(a5 == T)|base.B2i32(D == T) != 0 {
		goto S
	}
T:
	a7 = m.G1
	if a7 != 0 {
		goto U
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	U = a8
V:
	u = U
	goto Q
S:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		X = b
		Y = k
		Z = t
		aa = l
		ab = 0
		goto f
	}
	goto T
U:
	U = t
	goto V
R:
	ba = base.B2i32(u == 17)
	if u == 17 {
		goto a
	}
	o = ba
	p = l
	goto b
K:
	bc = base.B2i32(n == 54)
	if n == 54 {
		goto a
	}
	V = bc
	goto L
F:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	F = b + 276
	G = bf
	H = b + 4
	I = be
	goto G
H:
	m.StepsLeft = c - 1
	Fn9227(m, H, F, I, G, 299)
	a = m.M
	c = m.StepsLeft
	W = 1
	bh = m.G1
	if bh == W {
		X = F
		Y = G
		Z = H
		aa = I
		ab = W
		goto f
	}
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	m.StepsLeft = c
	return
t:
	bD = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bD
	goto u
}
func Fn9540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, r, s, t, u, v, e, w, x, y, z, f, c, i, l, A int32
	var B, C, D, E, F, G, n, H, I, b, J, K, o, L, N, O int32
	var j, g, P, p, Q, R, q, S, T, U, V, W, X, Y, h, Z int32
	var aa, ab int32
	var ac int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	c = l1
	i = l2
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
	j = f
	g = l
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	q = c
h:
	S = m.G1
	if S == 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = w
	c = z
	i = x
	l = y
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
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 16
	m.StepsLeft = d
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
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	J = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	L = *(*int32)(unsafe.Add(a, uint32(f+336)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(N)
	ac = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ac
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = O
	g = b
	goto f
g:
	m.StepsLeft = d - 1
	Q = Fn9541(m, g, i, j, c)
	a = m.M
	d = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	q = Q
	goto h
i:
	m.G0 = g + 32
	m.StepsLeft = d
	return q
}
func Fn9562(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, P, Q, R, S, i, T, U, V, W, d, r, s, t, X int32
	var Y, Z, aa, ab, ac, ad, n, ae, af, ag, u, f, j, c, ah, ai int32
	var k, aj, v, ak, al, o, am, e, w, an, ao, ap, aq, ar, as, at int32
	var au, x, av, y, z, aw, ax, A, ay, az, B, aA, aB, C, D, aC int32
	var aD, aE, p, aF, E, aG, aH, aI, aJ, aK, aL, aM, g, F, aN, G int32
	var q, aO, H, aP, I, J, K, L, N, aQ, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY int32
	h = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	d = l0
	r = h
	s = h
	t = h
f:
	X = m.G1
	if X == 2 {
		goto g
	}
	n = h
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	f = r
	j = s
	c = t
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
	k = j
l:
	aj = m.G1
	v = 0
	if base.B2i32(aj == v)|base.B2i32(n == v) != 0 {
		goto m
	}
	o = f
n:
	am = m.G1
	if am == 0 {
		q = o
		goto o
	}
	e = o
	w = k
p:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	G = e
r:
	q = G
o:
	aO = m.G1
	if aO == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = T
	r = W
	s = U
	t = V
	goto f
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = N
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = b
	return
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto h
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+61))))
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	f = u
	j = base.B2i32(af != 1)
	c = ag - u
	goto j
k:
	if j != 0 {
		e = f
		w = j
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+40)))
	k = ai
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn9237(m, k, f, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = f
		L = k
		N = 0
		goto c
	}
	o = ak
	goto n
q:
	ao = m.G1
	if ao == 2 {
		goto u
	}
	x = 0
v:
	av = m.G1
	y = 0
	if base.B2i32(av == y)&base.B2i32(y <= c) != 0 {
		goto w
	}
	aF = m.G1
	E = 0
	if base.B2i32(aF == E)|base.B2i32(x == E) != 0 {
		goto x
	}
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = 1
	aN = m.G1
	if aN == F {
		K = e
		L = w
		N = F
		goto c
	}
	G = g
	goto r
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	g = 0
	goto a
u:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	x = au
	goto v
w:
	z = 0
	if c == z {
		p = z
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[91]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[92]))))
	if A == 0 {
		goto B
	}
	if c == 1 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[91]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(az+A<<4)+uint32(_consts[92]))))
	if B == 0 {
		goto C
	}
	if c == 2 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[91]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aB+B<<4)+uint32(_consts[92]))))
	if C == 0 {
		goto D
	}
	if c == 3 {
		goto b
	}
	D = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[91]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+C<<(uint(D)%32))+uint32(_consts[92]))))
	if aE == 0 {
		p = D
		goto d
	}
b:
	p = 0
d:
	g = p
	goto a
B:
	g = 1
	goto a
C:
	g = 2
	goto a
D:
	g = 3
	goto a
x:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto A
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = d + 12
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1
	if uint32(q) <= uint32(I) {
		goto E
	}
	J = q
F:
	*(*int32)(unsafe.Add(a, uint32(H))) = aP + J
	goto t
E:
	J = I
	goto F
}
func Fn9635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Q, R, S, T, U, g, V, W, X, Y, d, r, s, t, Z int32
	var aa, ab, ac, ad, ae, af, n, ag, u, v, h, i, j, ah, k, ai int32
	var aj, ak, al, w, o, x, y, am, z, an, ao, ap, aq, ar, A, as int32
	var at, c, B, au, av, aw, ax, ay, az, aA, C, aB, aC, p, aD, aE int32
	var q, aF, D, E, aG, aH, F, G, aI, aJ, aK, aL, aM, aN, aO, H int32
	var aP, aQ, aR, I, J, aS, e, aT, K, aU, aV, aW, L, aX, N, aY int32
	var O, P, aZ, a0, a1, a2, a3, a4, l, a5, a6, a7 int32
	f = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	d = l0
	r = f
	s = f
	t = f
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	n = f
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	h = r
	i = s
	j = t
h:
	ah = m.G1
	k = 0
	ai = m.G1
	if base.B2i32(j&base.B2i32(ah == k) == k)&(base.B2i32(ai == k)|base.B2i32(n == k)) != 0 {
		goto i
	}
j:
	ak = m.G1
	al = m.G1
	if al != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	o = w
	x = base.B2i32(w == 2)
l:
	if x != 0 {
		goto m
	}
	y = 1
n:
	if y != 0 {
		goto o
	}
	N = h
p:
	aY = m.G1
	if aY == 0 {
		goto q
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
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = V
	r = Y
	s = W
	t = X
	goto d
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	n = af
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = 2
	h = v
	i = u
	j = base.B2i32(u == v)
	goto h
i:
	m.StepsLeft = b - 1
	Fn4734(m, i, 5036, d)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		O = i
		P = 0
		goto a
	}
	goto j
k:
	o = i
	x = j
	goto l
m:
	y = ak
	goto n
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	e = h
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
u:
	N = e
	goto p
r:
	z = 0
	an = m.G1
	if an == 2 {
		goto v
	}
	c = o
	B = z
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	C = z
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	p = B
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	q = p
C:
	aF = m.G1
	D = 0
	if base.B2i32(aF == D)|base.B2i32(C == D) != 0 {
		goto D
	}
	F = c
E:
	G = F
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = 1
	aS = m.G1
	if aS == J {
		O = o
		P = J
		goto a
	}
	e = I
	goto s
v:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	at = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = as
	B = at
	goto w
H:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
	I = 0
	goto b
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	C = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	p = base.B2i32(aC&18432 == 2048)
	goto A
B:
	if p != 0 {
		G = c
		goto F
	}
	m.StepsLeft = b - 1
	aE = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	q = aE
	goto C
D:
	E = 1
	m.StepsLeft = b - 1
	aG = Fn7532(m, q, c, E)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == E {
		goto H
	}
	F = aG
	goto E
G:
	I = G
	goto b
t:
	K = e + 16
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aV&32 != 0 {
		goto I
	}
	L = K
J:
	aX = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	Fn9587(m, aU+8, L, aX)
	a = m.M
	b = m.StepsLeft
	goto u
I:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aW
	goto J
q:
	m.StepsLeft = b
	return N
}
func Fn9689(m *base.Module, l0 int32, l1 int64, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var H, b, I, l, e, J, n, i, o int32
	var p, f, q, r, j, s, t, u, g, v, w, x, y, z, A, K int64
	var L, B, h, d, C, k, D, E, F, G, N, O int64
	H = m.G0
	b = H - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1|int64(-9223372036854775807-1) == 0 {
		goto a
	}
	if uint64(l1) < 2 {
		goto b
	}
	I = m.G0
	l = 16
	e = I - l
	m.G0 = e
	J = m.G0
	n = J - l
	m.G0 = n
	p = 3087900671
	f = 3671234140
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(f) {
		goto d
	}
	j = f
e:
	s = -4 - j*-1266874889709551616
	t = 4000000000
	u = base.I64_div_u_s(s, t)
	g = u
	v = s - u*t
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(g) {
		goto g
	}
	y = g
h:
	z = y + j<<32
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	A = 9223372036
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	i = 16
	m.G0 = n + i
	o = b + i
	*(*int64)(unsafe.Add(a, uint32(o))) = z
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = A
	m.G0 = e + i
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(K == 0)&base.B2i32(uint64(L) < uint64(l1)) != 0 {
		goto a
	}
b:
	B = 1000000000
	h = 0
	d = 32
	C = int64(uint64(l1) >> (uint(d) % 64))
	k = 4294967295
	D = l1 & k
	E = D * B
	F = int64(uint64(E)>>(uint(d)%64)) + D*h
	G = B*C + F&k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h + h*l1 + C*h + int64(uint64(F)>>(uint(d)%64)) + int64(uint64(G)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = E&k | G<<(uint(d)%64)
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	q = f - 1
	r = p + 4000000000
	if uint64(r) < 4294967296 {
		p = r
		f = q
		goto c
	}
	j = q
	goto e
g:
	w = g - 1
	x = v + 4000000000
	if uint64(x) < 4294967296 {
		g = w
		v = x
		goto f
	}
	y = w
	goto h
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, w, x, y, z, d, A, B, C, D, E, i, j, e, o int32
	var p, F, G, H, I, J, K, L, q, N, O, r, c, s, k, P int32
	var h, Q, t, R, S, l, T, U, u, n, V, W, X, Y, Z, aa int32
	var ab, f, ac, ad, ae int32
	g = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	i = l0
	j = l1
	e = l2
	o = g
	p = g
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	q = g
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	c = o
	s = g
	k = p
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	h = k
i:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(q == t) != 0 {
		goto j
	}
	l = e
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	u = h
m:
	n = u
a:
	V = m.G1
	if V == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = A
	j = B
	e = C
	o = E
	p = D
	goto c
o:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 20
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
	q = L
	goto e
f:
	O = m.G0
	r = O - 16
	m.G0 = r
	c = r
	s = base.B2i32(0 <= e)
	k = -1
	goto g
h:
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		h = c + 12
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	n = k
	goto a
j:
	m.StepsLeft = b - 1
	R = Fn9715(m, i, j, e, h)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	l = R
	goto k
l:
	if l == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(c)+12))
		u = U
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = l
	n = -1
	goto a
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
}
func Fn9699(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, c, u, v, w, x, y, z, A, B int32
	var f, C, D, E, F, G, H, I, d, J, K, L, N, O, P, Q int32
	var R, g, S, T, h, U, V, W, X, Y, Z, i, aa, ab, ac, ad int32
	var ae, j, af, e, ag, k, ah, ai, aj, ak, al, l, am, an, ao, ap int32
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
	f = 0
e:
	if base.B2i32(u == 0)|base.B2i32(f == 0) != 0 {
		goto f
	}
	e = c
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
	f = B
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
	g = 0
m:
	if base.B2i32(J == 0)|base.B2i32(g == 0) != 0 {
		goto n
	}
	h = d
o:
	U = m.G1
	if U == 0 {
		j = h & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	af = m.G1
	if af == 1 {
		goto i
	}
	e = j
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
p:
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
	g = R
	goto m
n:
	m.StepsLeft = b - 1
	S = m.Wasi_snapshot_preview1.Fd_sync(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto p
	}
	h = S
	goto o
h:
	if e == 0 {
		goto q
	}
	if e == 76 {
		goto r
	}
	k = e
s:
	*(*int32)(unsafe.Add(a, _consts[33])) = k
	m.StepsLeft = b
	return -1
q:
	m.StepsLeft = b
	return 0
r:
	k = 28
	goto s
}
func Fn9782(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, n, o, b, c, i, p, q, r, s, g, j, t float64
	var h, k, u float64
	var y int32
	var l, v, w, x int64
	_ = y
	d = base.F64_abs(l0)
	e = base.F64_abs(l1)
	y = base.B2i32(uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)))
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto b
	}
	f = e
c:
	l = base.I64_reinterpret_f64(f)
	v = int64(uint64(l) >> 52)
	if v != 2047 {
		goto d
	}
	u = f
e:
	return u
b:
	f = d
	goto c
d:
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto f
	}
	a = d
g:
	if l == 0 {
		goto h
	}
	w = base.I64_reinterpret_f64(a)
	x = int64(uint64(w) >> 52)
	if x == 2047 {
		goto i
	}
	if 65 <= base.I32_wrap_i64(x)-base.I32_wrap_i64(v) {
		goto j
	}
	if 6908521828386340864 <= uint64(w) {
		goto k
	}
	if 2580562586483294207 < uint64(l) {
		b = a
		c = f
		i = float64(1)
		goto a
	}
	o = float64(5.260135901548374e+210)
	b = base.F64_mul(a, o)
	c = base.F64_mul(f, o)
	i = float64(1.90109156629516e-211)
a:
	p = base.F64_mul(b, b)
	q = base.F64_mul(c, c)
	r = float64(1.34217729e+08)
	s = base.F64_mul(c, r)
	g = base.F64_add(s, base.F64_sub(c, s))
	j = base.F64_sub(c, g)
	t = base.F64_mul(b, r)
	h = base.F64_add(t, base.F64_sub(b, t))
	k = base.F64_sub(b, h)
	u = base.F64_mul(i, base.F64_sqrt(base.F64_add(p, base.F64_add(q, base.F64_add(base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(base.F64_add(g, g), j), base.F64_sub(base.F64_mul(g, g), q))), base.F64_add(base.F64_mul(k, k), base.F64_add(base.F64_mul(base.F64_add(h, h), k), base.F64_sub(base.F64_mul(h, h), p))))))))
	goto e
f:
	a = e
	goto g
h:
	return a
i:
	return a
j:
	return base.F64_add(d, e)
k:
	n = float64(1.90109156629516e-211)
	b = base.F64_mul(a, n)
	c = base.F64_mul(f, n)
	i = float64(5.260135901548374e+210)
	goto a
}
func Fn9797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[93]))
	if f != 0 {
		goto f
	}
	g = 18890564
	*(*int32)(unsafe.Add(b, _consts[93])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = 25
l:
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = 25
	goto l
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn9804(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, x, y, z, e, A, B, C, D, c, h, i, j, E int32
	var F, G, H, I, J, K, k, L, p, N, O, l, P, Q, n, R int32
	var S, q, T, r, U, V, f, o, W, X, s, t, u, Y, Z, aa int32
	var ab, ac, ad, g, ae, af, ag int32
	d = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
	h = d
	i = d
	j = d
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	k = d
e:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(k == p) != 0 {
		goto f
	}
	l = i
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	n = h
i:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	r = j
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
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = A
	h = B
	i = D
	j = C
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
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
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
	k = K
	goto e
f:
	m.StepsLeft = b - 1
	N = Fn9805(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		s = h
		t = i
		u = 0
		goto a
	}
	l = N
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = Q
	goto i
j:
	m.StepsLeft = b - 1
	S = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	T = m.G1
	if T == q {
		s = n
		t = l
		u = q
		goto a
	}
	r = S
	goto k
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V&1 == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return l | r
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o != 0 {
		goto o
	}
p:
	if f != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, _consts[94]))
	if c == W {
		goto s
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn9849(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = f
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = o
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[94])) = f
	goto t
}
